# 아키텍처

이 문서는 Orai의 책임 경계, 식별·상태 모델, 데이터 흐름을 소유한다. 명령 사용법과 장애 대응은 [운영 안내](operations.md), 지원 버전은 [호환성](compatibility.md), 추출 이력은 [이력](history.md)이 소유한다.

## 정의와 경계

Orai는 서로 다른 코딩 에이전트 CLI(Codex, Claude Code)를 **역할 세션**으로 실행하는 프로젝트 하네스다. 세션끼리는 프로젝트 메일함으로 메시지를 주고받으며 협업한다. 하네스는 Go와 mise 두 축 위에 짓는다. Orai 자체는 런타임 의존이 없는 Go 단일 실행 파일이고, 설치·올리기·작업 실행은 mise에 맡긴다. Orai가 제공하는 것은 다음과 같다.

1. 역할 세션 실행과 **정확한 대화 복구**
2. 프로젝트 **메일함**(AMQ와 같은 디스크 형식)
3. 새 메시지 **알림** 전달 (알림만 하고 메시지를 대신 소비하지 않는다)
4. 에이전트용 **메시지와 작업 액션** (`orai inbox|send|reply`, `orai todo`, `orai review`, `orai handoff`)
5. 테스트·빌드를 프로젝트에 하나씩(레인을 두면 레인마다) 돌리고 결과를 나누는 **job** (`orai job run <mise task>`)
6. 프로젝트 탐색 도구(shelf, CodeGraph)와 스펙 도구(OpenSpec)의 설정·진단·복구
7. 프로젝트의 일을 한 화면에 모으는 읽기 전용 **현황** (`orai board`)
8. 위 항목의 **진단** (`doctor`, 메시지 하나를 따라가는 `trace`)

소유권은 아래처럼 나뉜다. Orai는 다른 쪽의 책임을 다시 구현하지 않는다.

| 대상 | 소유자 | Orai의 역할 |
|---|---|---|
| 메일함, 배달, receipt, thread | Orai (`internal/mail`) | AMQ schema 1과 같은 디스크 형식이라 `amq`도 같은 메일함을 읽고 쓴다. AMQ 설치는 필요 없다 |
| 대화 내용, transcript, 모델 실행 | Codex / Claude | 정확한 세션 ID로 시작·재개 |
| 역할 조직, 업무 규칙, 승인, 이슈 트래커 정책 | 소비 프로젝트 | `orai.toml`과 역할 지침 경로를 읽어 전달만 함 |
| 문서 검색, 코드 그래프 | Orai(내장 키워드 검색), 선택 시 QMD / CodeGraph | 프로젝트별 격리 설정, 상태 진단, 명시적 복구, 통합 검색(`orai search`), 세션 중 갱신 |
| Orai·Go·외부 도구의 설치와 올리기, 역할 환경, 개발 작업(task) | mise | 프로젝트 `mise.toml`에 `github:oXpace/orai = "latest"`(고정하지 않음), `orai upgrade`가 `mise upgrade`, setup이 `mise use -g`로 도구 설치, 역할 = mise 환경, `orai job run`이 `mise run`으로 task를 실행 |
| 스펙 형식, 변경의 검증·보관 CLI | OpenSpec | 전역 스킬을 함께 설치하는 init 한 번(`--tools claude,codex --scope global`), 작업 흐름은 OpenSpec 스킬에 맡김, 시작 규칙(`openspec/config.yaml`) 한 번, 텔레메트리 기본값, 상태 진단 |

범위 밖: 자체 범용 MCP 서버, GUI, 클라우드 스케줄러, 플러그인 프레임워크. CLI와 진단이 완성되기 전에는 추가하지 않는다.

## 세 가지 위치

| 개념 | 정의 | 결정 방법 |
|---|---|---|
| 설치 위치 | `orai` 실행 파일이 있는 곳 | 실행 중인 바이너리 경로(`os.Executable`). 소스 checkout 경로를 추정하지 않는다 |
| 프로젝트 루트 | `orai.toml`과 로컬 상태를 소유하는 main checkout | `--project` → 없으면 cwd에서 가장 가까운 `orai.toml`. Git worktree 안이면 main worktree에 `orai.toml`이 있을 때 main을 루트로 삼는다 |
| 역할 worktree | 역할 CLI가 작업하는 디렉터리 | `roles.<name>.worktree` (루트 기준 상대경로. `../repo-dev` 같은 형제 worktree도 가능) |

`orai.toml`이 없는 디렉터리에서는 프로젝트를 추측하지 않고 오류로 끝낸다. 메일함은 항상 `<프로젝트 루트>/.agent-mail/<session>`이며 프로젝트 루트에서만 결정된다. 호출 셸의 `AM_*`·`ORAI_*` 환경변수나 전역 설정이 다른 프로젝트의 메일함을 가리키게 할 수 없다. 역할 세션 안에서는 `ORAI_PROJECT`가 신원에 묶여 있으므로 다른 `--project`로 메시지 명령을 실행할 수 없다.

## 프로젝트 ID와 이동·복사 정책

프로젝트 ID는 `<이름 slug>-<루트 절대경로 sha256 앞 10자리>`다. 이 ID로 shelf의 QMD index 이름과 기본 포트를 정한다. 같은 저장소의 worktree는 모두 main checkout으로 해석되므로 ID가 같다. 서로 다른 경로에 있는 프로젝트는 ID가 다르다.

- **복사**: 복사본은 경로가 다르므로 새 ID를 받는다. 원본의 메일·포트·shelf 서버와 충돌하지 않는다. 함께 복사된 `.orai/project.json`의 `root`가 현재 경로와 다르면 `doctor`가 degraded로 보고한다.
- **이동**: 이동도 복사와 같이 새 ID가 된다. 저장된 세션은 기록된 `cwd`와 달라져 재개가 거부된다. `orai setup`으로 로컬 상태를 다시 연결한 뒤 `--fresh`로 새 대화를 시작한다. 이전 대화는 provider에 그대로 남는다.

## 설정과 로컬 상태

공유 설정(`orai.toml`, 커밋 대상)에는 이식 가능한 사실만 둔다. schema 버전, 메일함 세션 이름, 역할(provider, 상대경로, 선택적 model·effort·branch), 연동 설정이 여기에 해당한다. 모델과 effort는 코어에 기본값이 없다. 값이 없으면 각 provider의 기본값을 쓴다. 모르는 키, 절대경로, 루트를 벗어나는 지침 경로, 예약어 역할명(`setup`, `run`, `msg`, `shelf`, `user` 등 CLI 명령과 사용자 handle)은 거부한다. 현재 schema는 2다. schema 1(0.3 이하, 문서 검색 표의 이름이 `[integrations.wiki]`)은 0.7.0부터 읽지 않고, 고칠 두 줄을 알려 주며 거부한다. Orai는 `orai.toml` 본문을 고치지 않는다.

이 컴퓨터만의 설정은 `orai.toml` 옆의 `orai.local.toml`(커밋 제외, 없어도 된다)에 둔다. 역할 worktree에서 실행해도 프로젝트는 main checkout이므로 이 파일의 자리는 main checkout 한 곳이다. 읽는 순서는 다음과 같다.

1. `orai.toml`을 혼자서 검증한다. 그래서 로컬 파일이 없는 checkout은 언제나 동작하고, 로컬 파일이 공유 파일의 오류를 가리지 못한다.
2. 로컬 파일을 키 단위로 겹친다. 표는 같은 이름의 표와 합치고, 그 밖의 값은 공유 값을 대신한다.
3. 겹친 결과를 파일 하나를 읽을 때와 같은 규칙으로 검증한다. 여기서 난 오류는 로컬 파일의 것으로 보고한다.

로컬 파일은 `leader`와 `roles`, `integrations`, `jobs` 아래의 모든 키를 정할 수 있다. `[docs]`는 프로젝트가 함께 쓰는 표라 정할 수 없다. `schema`, `name`, `session`도 정할 수 없다. 프로젝트 ID, 색인 이름, 메일함 경로가 여기서 나오므로 한 컴퓨터에서만 바뀌면 자기 색인과 메일함을 잃는다. 선언을 지우는 방법은 없다(TOML에 "없음"을 뜻하는 값이 없고, 임의의 표식을 만들지 않았다). 목록 값(레인의 task 등)은 합치지 않고 통째로 대신한다.

로컬 파일이 정한 키는 설정과 함께 기록되어 `orai doctor`의 `project` 항목과 `orai status`가 보여 준다. 진단과 실행은 모두 겹친 결과를 기준으로 한다. 커밋되는 생성물(`.gitignore` 블록)만 공유 설정으로 계산한다. 그러지 않으면 사람마다 블록이 달라진다. 로컬 설정 때문에 더 무시해야 하는 경로(로컬 역할의 worktree 등)는 저장소의 `.git/info/exclude`에 같은 방식의 블록으로 넣는다.

로컬 상태(`.orai/`, 0700, 커밋 제외) 구조는 다음과 같다.

```
.orai/
  project.json              root, 초기화 버전·시각 (이동·복사 감지)
  roles/<role>.json         provider, cwd, nonce, status, session_id, transcript, captured_at
  roles/<role>.lock         역할당 하나의 실행 (flock; 자식 프로세스에 상속)
  roles/<role>.delivery.json / .channel.json   알림 준비 상태 (run nonce 단위), 알렸지만 받지 않은 ID(notified)와 시각
  open-requests/<role>.json, .sent.json      inbox --close 표시 (이 컴퓨터만)
  open-requests/<role>.undelivered.json      일부만 배달된 메시지의 받지 못한 수신자
  open-requests/<role>.reply.lock            결정 요청의 회신을 한 번에 하나씩 보내는 짧은 잠금
  roles/<role>.channel.lock                     Claude 역할의 알리는 채널 하나 (flock)
  roles/<role>.channel.standby.json             잠금을 기다리는 같은 역할의 다른 채널 (pid/nonce별 항목)
  roles/<role>.notified.jsonl (+ .1)            알린 기록: 알린 ID마다 한 줄(시각, provider, pid, nonce). 256 KiB에서 회전본 하나
  roles/<role>.hook.json                        마지막 SessionStart hook 캡처 시각과 처리한 orai 버전, 그 뒤 거부한 시각·까닭 (실행·--fresh에 지우지 않음)
  roles/<role>.turn.json                        역할의 마지막 턴 끊김(Interrupt·StopFailure hook 값, 세션 ID). 같은 세션의 Stop hook이 지운다
  roles/<role>.reminded.json                    턴 끝에 이미 알린 답하지 않은 요청(ID → 시각). 닫히면 지운다 (실행·/clear·--fresh에 지우지 않음)
  roles/user.notice.lock, user.notice.json      user 메일함 데스크톱 알림의 패스 잠금과 이미 알린 받지 않은 ID
  codex-config.lock         Codex 역할의 `.codex/config.toml`과 `.git/info/exclude`를 고치는 짧은 잠금 (동시에 시작한 역할)
  history/                  --fresh나 /clear로 교체된 이전 상태
  backups/<stamp>/          setup 실행 하나가 바꾼 것: 원본(프로젝트 밖은 outside/<절대경로>)과 manifest.json
  shelf/                    QMD를 켰을 때 이 프로젝트 전용 설정·DB
  jobs/run.lock             job 실행 자리 (flock; mise와 task 자식에 상속(`ORAI_JOB_SLOT`), `orai job detach`로 띄운 것은 제외, 내용은 보유 job ID). default 레인의 첫 자리
  jobs/slots/<레인>-<n>.lock 다른 레인·자리, <레인>-wt-<해시>.lock은 여러 자리 레인의 worktree별 잠금
  jobs/resources/<자원>-<n>.lock  자원 자리 (`[jobs.resources]`, 모든 레인·worktree 공통, 실행 자리와 같은 규칙)
  jobs/admit.lock           자리를 잡는 시도 하나(레인 자리 → 자원 이름순, 모두 아니면 모두 놓음)와 잡은 자리에 job ID 쓰기를 묶는 짧은 잠금
  jobs/waiting/<ID>         자원을 요구하며 기다리는 job의 표시 (양보 판정이 읽는다, 끝나면 지움)
  jobs/running/<ID>         `memory`를 적은 실행 중 job의 예약(바이트). 예산 판정은 Orai가 살아 있는 것만 더한다
  jobs/<ID>/files/          `[jobs] collect`가 자리를 놓기 전에 복사한 결과 파일
  jobs/<ID>/cancel          `orai job cancel`의 표시 (job의 Orai가 읽고 그룹을 끝냄)
  jobs/<ID>/job.json        job 기록: task, 레인·자리, 요구·잡은 자원, 예상 메모리, 대기 사유, 모은 파일, 남은 프로세스와 확인하지 못한 이유(`process_note`), 역할, worktree, 상태, 시각, task 종료 코드, 요청·시작 때의 HEAD·내용 해시, 프로세스 그룹, 요약
  jobs/<ID>/alive.lock      job을 관리하는 Orai의 생존 표시 (자식에 넘기지 않음)
  jobs/<ID>/output.log      mise 출력
  jobs/<ID>/detached.json   task가 `orai job detach`로 띄운 프로세스: pid, 명령, 시각, 로그 (취소·제한 시간에 끝내지 않음)
  jobs/<ID>/detached.log    detach한 프로세스의 기본 출력
.agent-mail/<session>/       프로젝트 메일함 (AMQ schema 1 호환, 0700/0600)
  meta/config.json          {"agents": [...], "created_utc", "version": 1}
  agents/<handle>/inbox/{tmp,new,cur}/<id>.md
  agents/<handle>/outbox/sent/<id>.md, dlq/{tmp,new,cur}/, receipts/<id>__<handle>__drained.json
  agents/<handle>/follow-ups/<id>.json     --follow-up 타이머 (AMQ follow-up schema 1)
```

모든 상태 파일은 임시 파일에 쓰고 fsync한 뒤 rename으로 원자적으로 교체하며, 권한은 0600으로 만든다. 메시지 배달은 `inbox/tmp`에 쓴 뒤 `link(2)`로 `inbox/new`에 게시하므로 기존 메시지를 덮어쓰지 않는다. 메시지 파일은 `---json` 머리말(schema, id, from, to, thread, subject, created, refs, priority, kind)과 본문으로 되어 있다. 1:1 thread 이름은 `p2p/<작은 handle>__<큰 handle>`이다. 답장은 원본의 thread를 잇고 refs에 원본 ID를 넣으며, question에는 answer, review_request에는 review_response, todo에는 status kind를 붙인다(AMQ 0.124.0과 같다). `inbox --all`(drain)과 `inbox <ID>`(read)는 메시지를 `cur/`로 옮기고 drained receipt를 남긴다. 옮긴 뒤 receipt 쓰기가 실패해도 메시지는 돌려주고(`receipt_error`), 그 메시지를 다음에 ID로 읽을 때 receipt를 쓴다. 인자 없는 `inbox`(`--headers`, `--peek`)와 알림은 목록만 읽으며, 알림은 파일 이름(`<id>.md`)에서 ID를 얻고 머리말(앞 4KB)만 읽는다. 파싱할 수 없는 파일은 목록에서 빠지고, drain이나 그 ID의 read가 원본 그대로 `dlq/new/`로 옮긴다(`dead_lettered`). 그래서 깨진 파일 하나가 뒤의 메시지나 알림을 막지 않는다. 배달·이동·dlq 이동은 파일과 함께 디렉터리도 fsync하고, dlq는 복사본을 만든 뒤 원본을 지운다.

## setup 흐름과 되돌리기

`orai setup`은 계획(`scaffold.Plan`, 쓰기 없음, 충돌이면 전부 거부) → 적용 → 도구 단계(OpenSpec, shelf, codegraph) → 진단 순서다. 적용은 실행마다 백업 실행 하나(`.orai/backups/<stamp>/`, 같은 초면 `-2`)로 기록된다. 바꾸기 전 원본을 그 폴더에 두고, `manifest.json`에 항목을 일어난 순서대로 적는다. 항목은 경로(프로젝트 안은 상대, 밖은 절대), 한 일(`create`, `update`, `edit`, `move`, `returned`, `run`), 원본의 백업 경로, setup이 남긴 내용의 해시(링크는 대상 문자열, 폴더는 트리)다. 바꾼 것이 없는 실행은 폴더를 만들지 않는다. `--restore <stamp>`는 항목을 거꾸로 되돌린다. 지금 상태를 먼저 새 실행(`restore_of`)으로 남겨 되돌리기도 되돌릴 수 있고, 해시가 달라진 항목(setup 뒤에 고친 파일)이나 자리를 다른 것이 차지한 항목은 건너뛴다. 옮긴 것은 복사해 되돌려 예전 실행의 기록을 온전히 둔다. 명령(git init, 서버 정지, `mise use`)은 되돌리지 않는다.

**대화형 setup.** 표준 입력과 출력이 모두 터미널(문자 장치이고 `/dev/null`이 아님)이고, `CI`가 없고, 역할 세션 밖이고, `--dry-run`·`--no-interactive`가 없을 때 묻는다. 그 밖에는 같은 질문 흐름을 묻지 않고 기본값으로 돈다(`Guide.Auto`). 기본값은 추천 변경이고(2026-12-13 결정: 그대로 둘 거면 물을 필요가 없다), 사용자 폴더 항목만 기본이 남기기다(다른 프로젝트에 영향). 그래서 대화형에서 Enter만 누른 결과와 비대화형 결과가 같다. 질문은 번호 목록과 `> ` 한 줄 입력이다(외부 의존성 없음). 순서는 설정을 읽기 전에 처리할 흔적(schema 1), `mise.toml`에 Orai 더하기(`mise use github:oXpace/orai`, 릴리스 빌드이고 mise가 있을 때), 역할(선언된 역할과 `--role`·`--preset`이 없을 때), 문서 검색 엔진(이 컴퓨터만 `orai.local.toml` 또는 프로젝트 전체 `orai.toml`), 없는 연결 표(`[integrations.openspec]`, `[integrations.codegraph]`), 겹치는 외부 지침(프로젝트 것 다음 사용자 폴더 것, 항목마다), 버전 흔적이다. 다 물은 뒤 계획 전체를 한 번 보이고 진행·다시 고르기·취소를 받는다. 진행 전에는 아무것도 쓰지 않으며, 취소와 입력 끝은 종료 코드 1이다. 설정 파일은 다시 인코딩하지 않고 줄 단위로 고친다(키는 표 머리 바로 아래, 하위 표 앞). 고친 뒤 설정을 다시 읽어 깨졌으면 원본으로 되돌린다. 지시 블록은 짝이 맞는 표식 사이만, Claude 설정의 hook은 그 항목만 지우고(파일은 2칸 들여쓰기로 다시 쓴다), 스킬은 폴더나 링크째 백업으로 옮긴다(링크는 링크만). `.agents/skills/orai` 자체가 심볼릭 링크면 setup은 스킬 파일을 쓰지 않고 그렇다고 안내하며, doctor는 링크를 따라 읽기만 해서 이 버전과 다르면 링크를 관리하는 쪽에서 고치라고 알린다: mise `[skills]`(2026.12, experimental)는 스킬을 사용자 홈의 공유 캐시에 받아 링크하므로, 링크를 따라 쓰면 그 커밋을 쓰는 모든 프로젝트의 스킬이 바뀐다(2026-12-15 mise 2026.12.6에서 확인). 반대로 Orai가 만든 진짜 폴더는 mise가 건너뛴다. 진행을 고르면 쓰기 전에 `orai.toml`과 `orai.local.toml`을 질문 전에 읽은 내용과 비교하고, 다르면 아무것도 바꾸지 않고 멈춘다.

**버전 흔적(`internal/migrate`).** 예전 버전이 남긴 것을 마지막 setup 버전 같은 기록이 아니라 파일과 프로세스 상태로 감지한다. 그래서 몇 버전을 건너뛰었든, 어느 컴퓨터든 같은 답이 나오고, 정리한 흔적은 다시 감지되지 않는다. 목록은 코드의 평범한 slice이고 항목마다 ID, 생긴 버전, 설명, 적용 방법, 같은 증상을 이미 알리는 doctor 검사(Owner)가 있다. Owner가 있는 흔적은 그 검사의 다음 단계에 대화형 `orai setup`을 더하고, 없는 것만 `setup.migrations`에 모은다. 적용은 대화형 setup에서 고른 것만(기본은 적용 안 함), 같은 백업 실행에 기록해 `--restore`로 되돌릴 수 있다. 비대화형 setup은 참고 줄로만 알린다. 첫 목록: `config-schema-1`(두 줄만 바꿈), `shelf-registration-left`(내장 검색인데 `.mcp.json`·`.codex/config.toml`에 shelf 등록), `shelf-server-left`(내장 검색인데 QMD 서버가 떠 있음), `shelf-engine-unset`(엔진이 어디에도 없는데 색인이 있음, 엔진과 파일을 묻는다), `shelf-index-left`(내장 검색인데 `.orai/shelf`가 남음, 백업으로 옮김), `role-name-reserved`(안내만), `codegraph-pid-copied`(0.8.0이 복사한 PID 파일, 그 역할이 실행 중이면 적용하지 않음).

## 세션 수명주기

```
orai run <role>
  ├─ 설정·worktree·branch 검증, 저장 상태 검증(provider·cwd·정확한 transcript)
  ├─ role lock 획득 → 메일함 준비(없는 handle 추가) → state{nonce, status=starting}
  ├─ provider 직접 실행 (role lock은 orai가 쥐고 provider를 기다린다: 자식에 넘기면 provider가 띄운 데몬이 물려받아 끝난 뒤에도 남는다(#141). 끝난 실행(status=stopped)의 잠금이 남아 있으면 잠금 파일을 바꿔 새로 잡는다. SIGTERM·SIGHUP은 자식에 전달)
  │     환경: 호출 셸의 AM_*·AMQ_GLOBAL_ROOT·ORAI_* 제거 후 ORAI_ROLE/PROJECT/SESSION/RUN_NONCE/MAIL_ROOT,
  │           AMQ 호환을 위한 AM_ROOT/AM_ME/AM_SESSION 설정. mise가 있으면 MISE_ENV=<사용자 목록>,<역할>로
  │           바꾸고 작업 폴더의 `mise env --json` 값을 넣는다(역할 mise 환경, 신원 변수는 Orai 값이 이긴다)
  │           git 작성자·커미터 이름에는 역할을 붙인다(`GIT_AUTHOR_NAME`·`GIT_COMMITTER_NAME`, 역할 mise 환경의 값이 이긴다)
  │     전역 설정은 바꾸지 않는다. Claude는 프로세스 인자, Codex는 프로젝트 설정 파일의 Orai 블록
  │       - SessionStart hook: command -v orai … || exit 0; exec orai _capture
  │                 (같은 명령을 Interrupt·Stop, Claude는 StopFailure hook으로도 받는다: 끊긴 턴 기록, Stop은 답하지 않은 요청 알림)
  │                 (Claude는 $CLAUDE_ENV_FILE에 mise hook-env 줄을 한 번 적어 Bash 도구가 역할 환경을 받게 한다)
  │       - Codex:  resume <UUID> | 새 대화와 --add-dir, --no-daemon, --model. 재개에는 --add-dir를 넘기지 않는다(Codex 0.178.0+가
  │                 저장한 작업 폴더를 되살리고, 확인 못 한 --add-dir는 거부). hook은 main checkout의 .codex/config.toml,
  │                 추론 강도·MCP는 역할 작업 폴더의 .codex/config.toml(같은 폴더면 한 파일)
  │       - Claude: --session-id <새 UUID> | --resume <UUID>, --settings, --mcp-config(orai 채널 + QMD를 켰으면 shelf)
  ├─ (Codex) notifier: 메일함 변경 이벤트(kqueue/inotify) + 2초 보조 주기 → codex queue --thread <UUID>
  └─ 종료: status=stopped, lock 해제
```

**Codex 설정 파일.** Codex의 `-c`는 deprecated이고, 하나라도 있으면 TUI가 공유 app-server 대신 내장 서버로 돈다(Codex 0.177.4 `tui/src/daemon_startup.rs`). 그래서 0.12.0부터 Codex 역할의 설정은 Codex가 신뢰된 프로젝트에서 읽는 `.codex/config.toml`에 쓴다. Codex는 linked worktree의 hook을 main checkout의 같은 자리 `.codex/config.toml`에서 읽고 worktree 파일의 `hooks`는 버린다(`config/src/loader/local.rs`). 그래서 hook(SessionStart는 이름 `Orai session context`, Interrupt·Stop은 `Orai turn record`)은 main checkout의 파일에, 추론 강도와 MCP 서버는 역할 작업 폴더의 파일에 둔다. Orai는 표식(`# orai:begin …`~`# orai:end`) 안만 다시 쓰고 나머지 줄은 바꾸지 않는다. 파일이 이미 같은 키(`model_reasoning_effort`, 같은 이름의 `mcp_servers`)를 정하면 그쪽을 두고 경고한다. 저장소가 그 파일을 추적하면 쓰지 않고 실행을 멈춘다. 추적하지 않는 파일은 git이 무시하지 않으면 `.git/info/exclude`에 넣는다. 프로젝트를 Codex에서 신뢰하지 않으면 Codex가 이 파일을 읽지 않는다. 같은 폴더를 쓰는 Codex 역할이 여럿이면 마지막에 실행한 역할의 추론 강도·MCP가 남는다. 격리한 `CODEX_HOME`에서 확인한 결과(#115): 이 방식으로 hook·MCP·추론 강도·`codex queue` 알림이 모두 동작한다.

**Codex 공유 daemon을 쓰지 않는다.** Codex TUI는 기본으로 공유 app-server daemon에 붙고, hook과 셸 명령은 그 서버 프로세스에서 서버를 처음 띄운 실행의 환경변수로 돈다. daemon은 그 실행이 끝나도 남는다(#141). 그대로 쓰면 나중에 연 역할의 SessionStart hook이 옛 run nonce로 돌아 신원 기록을 거부당하고(`stale launch hook`), 다른 역할·프로젝트의 명령이 처음 띄운 역할의 `ORAI_*` 신원으로 돈다. 그래서 0.15.4부터 Codex 역할은 새 대화와 재개 모두 `--no-daemon`으로 실행한다. 역할의 서버는 그 실행의 환경으로 돌고 역할과 함께 끝난다. `codex queue --thread`는 daemon 없는 TUI에도, 공용 daemon이 떠 있을 때도 들어간다(Codex 0.179.0 실측). 대화 ID로 역할을 찾아 공용 daemon을 쓰는 방식은 `/clear` 뒤에 역할의 mise 환경을 줄 방법이 없어 뺐다. 역할마다 `codex app-server --listen`을 띄우고 `--remote`로 붙이는 방식은 되지만, 지금보다 나은 점은 원격 제어뿐이고 역할별 서버에 휴대폰·데스크톱이 붙는지는 미확인이다. 실험 결과는 [이력](history.md#0180-끝을-알-수-있는-역할과-job-2026-12-29)에 있다.

**신원 캡처.** provider의 SessionStart hook이 PATH의 `orai _capture`를 호출한다. hook 명령은 모든 프로젝트·버전에서 같은 고정 문자열이다(`command -v orai >/dev/null 2>&1 || exit 0; exec orai _capture`). Codex는 넘겨받은 hook의 신뢰를 명령 hash로 저장하므로, 실행 파일 경로나 프로젝트를 넣으면 업그레이드와 프로젝트마다 다시 묻게 된다. 그래서 프로젝트는 역할 세션 환경의 `ORAI_PROJECT`로 정하고(hook의 cwd는 세션의 `cd`를 따라간다), PATH에 `orai`가 없으면(업그레이드 중) 아무것도 하지 않고 성공한다. 대가로 신뢰가 특정 실행 파일에 묶이지 않는다. 신원은 여전히 run nonce로만 받는다. `orai <역할>`은 시작 전에 PATH에서 `orai`를 찾고, 없으면 시작하지 않는다. 찾은 것이 지금 실행 중인 파일이 아니면(mise shim은 `mise` 자체를 가리키므로 경로로는 판단할 수 없다) 역할 작업 폴더에서 `orai version`을 실행해, 다른 버전이면 경고하고 실행하지 못하면 hook이 대화를 기록하지 못할 수 있다고 경고한다. `_capture`는 환경변수의 run nonce가 상태 파일의 nonce와 같을 때만 세션 ID·transcript를 기록한다. 이전 실행이 남긴 낡은 hook은 nonce가 달라 거부되고, 신원을 덮어쓰지 못한다. 신원을 처음 기록하거나 바꾸는 hook은 cwd가 역할 worktree 밖이면 거부한다. 하위 폴더는 안으로 본다(양쪽 심볼릭 링크를 푼 뒤 비교하므로, worktree 안의 링크로 밖을 가리킨 폴더는 밖이다). 세션이 자기 작업 폴더의 하위 폴더로 옮긴 뒤 `/clear`해도 새 대화를 이어받는다. hook의 cwd는 세션의 `cd`를 따라가므로, 기록된 ID와 같은 ID로 온 compact·resume hook은 cwd를 보지 않고 문맥을 다시 넣되, 이미 기록된 transcript는 바꾸지 않는다. provider 설정의 hook은 서브에이전트 안에서도 실행되므로, 입력에 `agent_id`가 있는 hook(Claude Code의 서브에이전트·팀원)은 아무것도 하지 않고 성공한다. 이미 기록된 ID와 다른 ID는 `source=clear`이고 transcript 경로가 있을 때만 받는다. 이때 이전 상태를 `history/`에 남긴 뒤 ID와 transcript를 함께 바꾸고, 그 밖의 다른 ID는 거부한다. hook 출력은 역할·기준 경로 한 줄(300자 미만)만 복원하며 지침 전체를 다시 주입하지 않는다.

**정확한 재개.** 기본 동작은 캡처된 UUID로 재개하는 것이다. provider, cwd, 기록된 transcript 파일이 모두 일치해야 한다. "가장 최근 대화"를 추측하거나 writer lock을 지워 복구하지 않는다. `orai run`의 새 대화는 `--fresh`로만 시작하며, 이때 이전 상태는 `history/`로 옮긴다. 실행 중 `/clear`로 생긴 대화는 신원 캡처가 이어받으므로 다음 실행은 그 대화로 재개한다.

**부트스트랩 분리.** 새 세션 시작, 재개 안내, compact hook, clear hook, 메시지 알림은 서로 다른 경로다. 알림은 메시지 ID와 묶음별 개수만 전달한다.

세션 문구는 짧게 두고 절차는 Orai 스킬에 맡긴다(0.12.0, 사용자 요청). 문구는 스킬을 `$orai`로 지목해 "세션 시작" 절을 따르게 한다. Codex는 입력 글의 `$<스킬>` 언급을 찾아 그 본문을 넣고(0.177.4 `skills/src/selection.rs`), 목록 예산 때문에 설명이 잘려도 지목한 스킬은 실린다. 다음 턴에는 들고 가지 않으므로 매 턴 규칙(턴 끝 확인, 수락만 하고 끝내지 않기, 묻기는 메시지로)은 역할 블록에 둔다. 명령과 옵션은 문구에 쓰지 않는다.

| 문구 | 담는 것 |
|---|---|
| 새로 연 세션, clear 뒤 | 제목 줄, `프로젝트 폴더 <절대 경로> · 역할 지침 <경로>`, 받은편지함 줄, 뒤처진 지침(있으면), `` `$orai` 스킬의 "세션 시작"을 따른다. `` |
| 다시 연 세션 | 제목 줄(`… 재개 …`), 받은편지함 줄, 뒤처진 지침, 스킬 안내 |
| SessionStart startup·resume | 없음. 프롬프트가 담는다 |
| SessionStart compact | 제목 줄, 경로 줄, 받은편지함 줄 |

받은편지함 줄은 `새 메시지 N · 답할 요청 N (시한 지남 M) · 인계 N`이다. 0인 항목은 빼고, 모두 0이면 `비어 있음`, 세지 못하면 `확인 못 함`이다. 인계는 새 대화에만 센다. 스킬의 "세션 시작" 절이 지침 읽기, 역할 지침의 "세션 시작"과 Claude 역할의 `channel_ready`, 인계 읽기, `orai inbox`와 `--open`을 안내한다. 경로는 `orai.toml`에 적힌 그대로 프로젝트 폴더 기준이라, 어느 worktree에서 일하는 역할이든 같은 경로를 받는다.

**인계.** 대화 기록은 provider가 소유하므로 Orai는 대화를 옮기지 않는다. 역할이 `orai handoff`로 직접 쓴 짧은 인계만 다음 세션에 이어 준다. 인계는 자기 메일함에 자기에게 보낸 메시지(label `handoff`, thread `handoff/<역할>[/<작업>]`)이고, 갱신·종료는 이전 인계를 refs로 가리키는 새 메시지다(AMQ의 `pinned`·`standing-order`와 같은 방식, 디스크 형식 그대로). 새 세션과 clear 뒤 문구의 받은편지함 줄이 열린 인계 수를 알리고, 스킬의 "세션 시작" 절이 읽는 법을 안내한다. 재개·compact는 같은 대화라 세지 않는다.

`orai run <역할> --dry-run`으로 실제 프롬프트를 볼 수 있다.

## 알림

알림 문구는 개수 줄과 묶음별 ID 줄이다.

```
오라이: 새 메시지 3건 (요청 1, 상태·답 2)
요청 IDs: ab12cd34
상태·답 IDs: ef567890, 01234567
```

묶음은 머리말로 나눈다. `notify: passive`면 `상태·답`, 아니면 kind가 todo·review_request·question·decision·brainstorm이면 `요청`, status·answer·review_response면 `상태·답`, 그 밖(kind 없음, 모르는 kind, 머리말을 읽지 못함)은 `기타`다. 줄은 요청, 기타, 상태·답 순서이고 빈 묶음은 빠진다. 묶음 안은 도착 순서다. 턴이 끝난 뒤 한꺼번에 넘어오는 알림에서 답할 요청이 상태 회신 사이에 묻히지 않게 하려는 것이다(AMQ 알림도 개수와 보낸 사람별 개수를 싣는다). 짧은 ID는 메시지 ID 끝의 무작위 16진수 8자리이고, ID를 받는 명령이 자기 메일함에서 그것으로 끝나는 메시지를 찾는다. Claude 채널은 서버 이름(`orai:`)을 앞에 붙여 보여 주므로 첫 줄의 `오라이: `를 뺀다. 본문, 보낸 사람, 제목은 싣지 않는다.

새 메시지를 찾으면 1초 기다려 잇달아 온 ID를 한 알림에 담는다. 새로 알릴 깨우는 ID가 모두 `상태·답`이면 처음 본 때부터 10초(`SettleReplies`)까지 더 모은다. 그사이 요청이나 기타가 오면 기다리지 않고 함께 알린다. 대기는 확인 패스를 막지 않으므로 다시 알림, 채널 소유 확인, user 알림은 그대로 돈다. 확인이 2초 보조 주기로 돌아 실제 대기는 10~12초다. 구조(낮은 우선순위는 미루고 뒤에 온 메시지가 기한을 당긴다)는 AMQ wake의 `hold_low`를 따르고, 10초는 Orai의 값이다(AMQ 기본은 보류 없음). todo의 완료·반려·막힘 회신도 status라 이 대기를 거치지만 알림은 간다. notifier와 채널은 `inbox/new` 목록과 새 파일의 머리말(앞 4KB까지, 본문은 읽지 않는다)만 읽으므로 메시지 소비와 receipt는 역할이 `orai msg inbox <ID>`를 실행할 때만 생긴다. 알림 성공, 큐 적재, 소비, 업무 완료는 모두 다른 상태다.

**다시 알림.** 한 연결은 ID마다 한 번 알리지만, 알린 뒤 3분이 지나도 받지 않은 ID는 한 번만 다시 알린다. 진행 중인 턴이나 확인 대화상자에 묻힌 알림을 사람이 보기 전에 되살리려는 것이다(AMQ `re_ring_after`, 기본 3분). 그 사이에 받았으면 다시 알리지 않고, 두 번째 뒤에는 더 알리지 않는다. 한 번 제한은 연결 안에서만 지킨다. 다시 알린 것은 알린 기록에 `re_ring: true`로 남는다.

**규칙 변경 알림.** `orai setup` 뒤, 역할 실행, SessionStart hook(PATH의 orai가 돈다)에서 실행 중인 역할마다 규칙 버전(orai 버전 + Orai 스킬과 그 역할 지침의 내용 해시)을 `.orai/roles/<역할>.rules.json`의 기록과 비교한다. 다르면 그 역할 메일함에 label `rules-changed`인 passive status를 하나 넣는다(AMQ #2381). 역할별 잠금 아래에서 판정하고, 배달이 실패하면 기록하지 않아 다음에 다시 보낸다. 처음 보는 역할과 새 대화는 기록만 한다. 개발 빌드는 알리지 않는다.

**깨울 필요 없는 메시지.** 머리말에 `notify: passive`(AMQ와 같은 필드·값)가 있는 메시지만 새로 왔으면 알리지 않는다. 받는 쪽이 할 일이 없는 메시지에 턴을 쓰지 않으려는 것이다. 그 ID는 다음에 깨우는 메시지를 알릴 때 `상태·답 IDs:` 줄에 함께 실린다. passive만 남아 있어도 `orai status`의 새 메시지 수와 `orai inbox`에는 나온다. 머리말을 읽지 못하거나 깨졌거나 4KB를 넘으면 깨우는 메시지로 본다. 같은 ID의 머리말은 한 연결 동안 한 번만 읽는다. Orai가 passive로 보내는 것은 `orai todo accept`의 수락 회신 하나다. 반려·막힘·완료는 보낸 쪽이 행동해야 하므로 깨운다. AMQ가 보낸 passive 메시지도 같은 뜻으로 읽는다.

| provider | 경로 | 준비 조건 |
|---|---|---|
| Codex | 런처 안의 notifier가 `codex queue --thread <UUID>` 호출 | 같은 nonce로 신원 캡처 완료 |
| Claude | `orai _channel` (stdio MCP, `claude/channel` capability) | initialize + `channel_ready` 도구 호출. `channel_ready`는 Orai가 제공하는 MCP 도구이며 Claude의 API 이름이 아니다 |

두 경로 모두 새 메시지를 파일 변경 이벤트로 즉시 감지하고, 이벤트를 놓쳐도 2초 보조 주기로 확인한다. 연결 중에 이미 알린 ID는 다시 알리지 않는다. 전달이 실패하면 다음 주기에 재시도하고, 재연결하면 남아 있는 ID를 다시 알린다.

**Claude Code가 버리는 알림.** Claude Code는 인터넷에서 받는 기능 플래그가 있어야 channel을 켠다. 꺼도 MCP 연결과 `channel_ready`는 그대로 되고 서버에 알리지 않는다(`initialize` 내용도 같다). 그래서 Orai는 플래그를 끄는 환경변수로 판정한다(`providers.ChannelsOffBy`). 시작 화면은 역할에 줄 환경을, 채널은 자기 환경을 본다. Claude Code가 설정 파일의 `env`를 합쳐 서버를 띄우므로 채널 쪽이 더 정확하다. 채널은 상태 파일에 `off_by`를 쓰고 준비되지 않은 것으로 남으며 알림을 보내지 않는다. 시한 알림 전환과 `user` 데스크톱 알림은 계속한다.

**역할마다 알리는 채널은 하나다.** Codex notifier는 런처 안에서 역할 잠금과 수명이 같아 역할당 하나뿐이다. Claude 채널은 Claude가 띄우는 MCP 서버라, 같은 역할의 대화가 둘이면 채널도 둘이 된다(#82). 그래서 채널은 시작할 때 `<역할>.channel.lock`을 non-blocking으로 잠그고, 잡은 채널(소유자)만 알리고 `<역할>.channel.json`을 쓴다. 역할 잠금은 런처와 provider가 이미 쥐고 있어 채널이 다시 잡을 수 없으므로 따로 둔다. 잠금을 못 잡은 채널은 대기한다. MCP 요청에는 답하되 메일함을 읽지 않고, `channel_ready` 결과(오류가 아니라 결과)로 다른 채널(pid)이 알림을 맡고 있으니 다른 터미널에서도 같은 역할을 열었는지 확인하라고 알린다. 대기 채널은 `<역할>.channel.standby.json`에 자기 항목을 두고 2초마다 잠금을 다시 시도해, 소유자가 끝나면 이어받아 남은 ID를 알린다. 소유자는 알리기 전마다(2초 주기 포함) 역할 상태의 nonce가 자기 실행의 것인지 확인한다. 다르면 두 번째 `orai <역할>`이 새 실행을 등록한 것이므로 알리지 않고 잠금을 놓은 뒤 대기 항목에 `not the current run`을 적고 다시 잡지 않는다. 그래서 등록된 실행의 채널이 이어받는다.

**알린 기록.** 소유자 채널과 Codex notifier는 상태 파일에 `notified`(받지 않은 ID → 처음 알린 Unix 초)와 `last_notified_at`을 쓰고, `inbox/new`에서 사라진 ID는 지운다. 채널은 알린 직후와 목록이 줄었을 때만 쓴다. 이 기록은 Orai가 그 연결로 알림을 보냈다는 것까지만 뜻하고, provider가 대화에 보였는지나 처리했는지는 알 수 없다. `orai status`는 실행 중인 역할의 알림 항목에 "알렸지만 받지 않음 N건 (가장 오래된 것 M분 전)"과 살아 있는 대기 채널(pid의 명령줄에 `_channel`이 있는 것만)을 덧붙이고, JSON에 `notified_pending`, `oldest_notified_at`, `standby_channels`를 더한다. 대기 채널이 살아 있으면 알림이 사람이 보는 대화로 간다고 보장할 수 없으므로 `delivery_ready`는 false다. `orai doctor`는 대기 채널이 있거나, 알린 지 10분(AMQ 대화상자 hook의 주의 기준)이 지나도록 받지 않은 메시지가 있으면 `role.<역할>`을 degraded로 알린다. 받지 않은 메시지를 주기적으로 다시 알리지는 않는다.

**끊긴 턴.** 역할은 SessionStart와 같은 hook 명령을 `Interrupt`(사람·다른 세션·시스템이 턴을 끊음, Claude Code 2.1.335부터), `StopFailure`(API 오류로 턴이 끝남, Claude만), `Stop`(턴이 정상으로 끝남)으로도 받는다. `_capture`는 지금 실행(nonce)의 기록된 세션에서 온 것만 받아, 앞의 둘은 hook 값(`source`·`reason`·`via`·`error`)을 가공하지 않고 `roles/<역할>.turn.json`에 쓰고 `Stop`은 지운다. 다른 실행·서브에이전트·세션의 hook은 오류 없이 무시한다(오류를 내면 Claude가 턴마다 hook 오류를 보인다). `orai status`는 실행 중인 역할의 기록이 지금 세션의 것이면 알림 항목에 "마지막 턴 끊김 (user, stop, terminal · 3m 전)" 또는 "마지막 턴 실패 (server_error · …)"를 붙이고 JSON에 `turn_cut`을 더한다. 끊겨도 다시 깨우지 않는다(사람의 Esc는 의도다). Codex는 `Interrupt`에 `source`·`reason`·`via`를 주지 않아 경과 시간만 보인다. 모델 요청이 오류로 끝난 Codex 턴에는 아무 hook도 돌지 않아 알 수 없다. 끊김 표시가 없다고 정상으로 끝났다는 뜻은 아니다. Codex는 서브에이전트의 끝을 `SubagentStop`으로 따로 보내고 서브에이전트의 끊김에는 hook을 돌리지 않는다(0.180.0 소스 `core/src/hook_runtime.rs`). 2026-12-28 Codex 0.180.0에서 Esc의 `Interrupt`, 다음 턴의 `Stop`, `/clear` 뒤 새 대화의 `Interrupt`를 확인했다. 2026-12-15 Claude Code 2.1.347에서 Esc는 `source:"user", reason:"stop", via:"terminal"`, SDK 중단은 `via:"client"`, API 연결 실패는 `StopFailure`의 `error:"server_error"`로 오는 것을 확인했다.

**턴 끝 알림.** 정상으로 끝난 턴의 `Stop`에서 `_capture`는 역할이 열어 본 열린 요청 가운데 `답 없음`인 것을 찾는다(`internal/runtime/remind.go`). 있으면 `roles/<역할>.reminded.json`에 먼저 쓰고 `{"decision":"block","reason":…}`을 내어 턴을 한 번 잇는다. 요청마다 한 번이고, `stop_hook_active`인 `Stop`, 받지 않은 메시지, 상시 지시·인계, 14일 넘은 요청은 지나간다. 메일함 읽기가 0.5초를 넘거나(4,200건에 약 0.16초, 12,600건에 약 0.45초) 실패하고, 기록을 쓰지 못하면 턴을 그대로 끝낸다. hook 명령은 그대로라 Codex가 신뢰를 다시 묻지 않는다. 0.14.0의 "턴 끝에 깨우지 않는다"는 결정을 0.21.0에서 바꿨다([이력](history.md#0210-답이-빠지지-않게-2026-12-31)).

**알린 기록과 trace.** 위 기록은 받으면 지워져 지난 메시지가 어느 대화로 알려졌는지 남지 않는다(#82). 그래서 소유자 채널과 Codex notifier는 알릴 때마다 `<역할>.notified.jsonl`에 ID마다 한 줄(UTC 시각, provider, pid, 실행 nonce)을 덧붙인다. 알림이 성공한 뒤 쓰고 실패를 무시한다. `orai trace <ID>`는 이 기록과 메일함 헤더(보낸 편지함 사본, 수신자마다 `inbox/new`·`cur`·`dlq`, drained 영수증, refs로 이어진 회신)만 잇는 읽기 전용 명령이다(AMQ `amq trace`). 근거가 없는 단계를 성공으로 추정하지 않고, 다른 메일함의 본문은 읽지 않는다. 배달 위치는 파일이 있는지로 정하므로 헤더를 읽지 못한 사본(dlq 포함)도 그 자리에 보이고 이유는 적재 단계에 적힌다. 역할 이름 바꾸기·지우기는 알린 기록, hook 기록, 턴 끝에 알린 요청 기록을 다른 상태 파일처럼 옮기거나 보관한다.

**user 메일함 데스크톱 알림.** 실행 중인 notifier(알림을 맡은 Claude 채널, Codex notifier)는 매 패스에 `user.notice.lock`을 비차단으로 잡아 보고, 잡은 쪽만 `user` 메일함의 받지 않은 ID 가운데 `user.notice.json`에 없는 것을 "user에게 새 메시지 N건 (보낸 역할)"로, 답할 요청이 있으면 건수 뒤에 종류와 수(`(결정 1)`)를 붙여 띄운다(macOS `osascript`, Linux `notify-send`가 있을 때, 2초 제한, AMQ `desktopnotice`). 본문과 ID는 담지 않고 passive 메시지는 혼자 알리지 않는다. 알림이 실패하면 `retry_after`(1분)까지 어느 notifier도 다시 띄우지 않는다. 띄운 알림은 `user`의 알린 기록에 provider `<notifier>/desktop`으로 남는다.

**follow-up.** `orai todo|review --follow-up`은 보낸 쪽 메일함 `follow-ups/<요청-ID>.json`에 AMQ와 같은 타이머를 둔다. 채널과 Codex notifier는 대기 ID를 읽기 직전에, `orai inbox`(목록과 `--all`)는 보이거나 받기 직전에 타이머 폴더를 본다. 시한 지난 타이머가 없으면 그것으로 끝이고(메시지를 파싱하지 않는다), 있을 때만 보낸 요청 판정(`orai inbox --open --sent`와 같다)을 읽어 열린 요청이면 label `follow-up`인 알림을 고정 ID로 `inbox/new`에 넣는다. 이미 같은 ID가 있으면 넣지 않으므로 두 프로세스가 같이 처리해도 알림은 하나다. 알림은 보통 메시지처럼 알린다(kind status라 `상태·답` 묶음이다). 보낸 쪽이 자기에게 넣은 알림은 그 요청의 답으로 세지 않는다.

**현황 (`orai board`).** 저장 상태 없이 부를 때마다 원천을 읽는다: 모든 handle의 메일함과 닫기 표시, 역할 상태(`orai status`와 같은 판정), 역할 worktree의 `openspec list --json`, 실행 중이거나 하루 안에 바뀐 job 기록. 요청은 받은 쪽 기준으로 한 번만 세고 `orai inbox --open`과 같은 함수(`work.OpenIn`)로 판정한다. 다른 역할의 메일함을 읽는 명령이므로 경계를 둔다: 받음·닫기·보내기를 하지 않고, follow-up 타이머를 알림으로 바꾸지 않으며, 머리말 값과 판정한 상태만 옮긴다. 제목과 본문은 출력에 없고, 회신 본문의 `상태:` 줄은 Orai가 쓰는 값일 때만 보인다. 시한은 타이머에서, 타이머가 알림으로 바뀐 뒤에는 보낸 쪽 메일함의 그 알림에서 읽는다(세션 문구의 `시한 지남`도 같다).

**결정 요청.** kind `decision`이고 thread가 `decision/`로 시작하며 `refs`가 없는 메시지다. 회신도 kind와 thread가 같으므로 `refs`로 가른다(`work.IsRequest`). 받은 쪽이 `refs`로 가리키는 `decision`이나 `answer`를 보내면 닫힌다. 같은 사람의 두 번째 답은 `orai reply`가 거부한다(`work.Reply`, `<역할>.reply.lock`으로 순서를 정한다). 앞선 답을 읽지 못하거나 잠금을 얻지 못하면 보낸다.

## 탐색 도구 연동

코어(세션·메시지)는 연동 없이도 동작한다. 연동이 실패하면 숨기지 않고 보고하며, 에이전트는 `rg`와 원문 읽기로 작업을 이어간다.

**shelf (문서 검색).** 표준 엔진은 내장 키워드 검색(`internal/lexical`)이다. 선언한 묶음의 파일을 매번 읽으므로 색인, 서버, MCP, sync가 없다. QMD는 의미 검색을 더하는 선택형 엔진이다. `engine = "qmd"`이면 QMD, `engine = "builtin"`이면 내장 검색이다. `engine`이 없으면 이 컴퓨터에 QMD 색인(`.orai/shelf`의 DB와 설정)이 있을 때만 QMD를 이어 쓴다. 0.6.0까지는 QMD뿐이라 `engine`을 적지 않았으므로, 쓰던 의미 검색이 업그레이드로 꺼지지 않게 하기 위해서다. 판정은 `shelf.UsesQMD` 한 곳에 있다.

**shelf의 QMD 엔진 (선택).** 아래는 QMD를 켰을 때의 동작이다. shelf는 등록한 문서 폴더를 찾아볼 수 있게 하는 색인이다. 지식을 정리하거나 소유하지 않으며, 원본은 저장소의 파일이다. 사용자와 에이전트는 `shelf`라는 이름만 본다(`orai shelf …`, `[integrations.shelf]`, MCP 서버 `shelf`, 진단 항목 `shelf.*`). MCP 서버 이름은 모든 프로젝트에서 같다. 세션은 자기 프로젝트의 서버 하나에만 연결되므로 이름으로 프로젝트를 구분할 필요가 없고, 같은 이름이어야 지침과 도구 허용(`mcp__shelf__*`)을 프로젝트마다 다시 쓰지 않는다. 묶음(collection)은 폴더이거나 폴더의 일부(`{ path, pattern }`)이며, `orai.toml`이 선언이고 색인은 그 결과다. `init`과 `refresh`는 색인을 선언에 맞추고(추가, 다시 등록, 삭제), `recover`는 서버만 켜므로 차이를 알려 주기만 한다. 문서 내용이 바뀐 것은 묶음 선언과 무관하므로 `sync`가 서버를 멈추지 않고 색인과 임베딩만 갱신한다. 서버와 CLI가 같은 SQLite 파일을 쓰고, 서버는 다음 검색에서 갱신된 색인을 읽는다. 폴더별 설명(context, `[integrations.shelf.context]`)도 선언이 원천이다. 엔진은 설명을 묶음별로 `.orai/shelf/`의 자기 설정에 두는데 이것은 로컬 상태라 새 checkout에는 없다. 그래서 설명은 폴더 경로로 선언하고, Orai가 그 폴더를 포함하는 묶음과 그 폴더 안에 있는 묶음에 나눠 적용한다. 설명은 다시 색인할 필요가 없고 실행 중인 서버가 다음 검색부터 읽으므로 `init`, `refresh`, `recover`가 모두 적용한다. 표를 선언하지 않은 프로젝트의 설명은 건드리지 않는다. 검색 결과는 MCP 응답의 구조화된 부분에 실리는데 이를 모델에 넘기는지는 provider가 정한다. Orai는 그 사이에 끼지 않으므로, 지침은 어느 provider에서나 성립하는 "shelf로 찾고 원문은 파일로 읽는다"를 기준으로 한다. 프로젝트마다 index 이름 `orai-<project id>`를 쓴다. QMD 2.8.3 소스를 확인한 결과, `--index <name>`을 주면 daemon PID/로그 파일이 `~/.cache/qmd/mcp-<name>.pid|log`로 분리되고 설정 파일도 `<name>.yml`이 된다. 여기에 `QMD_CONFIG_DIR`과 `INDEX_PATH`로 설정과 DB를 `.orai/shelf/` 안에 둔다. 모델 캐시는 공유하므로 프로젝트마다 모델을 다시 받지 않는다. 서버는 `127.0.0.1`에만 열고, 포트는 설정값이 없으면 ID에서 유도한다(18200–18999). 이미 열린 포트는 MCP `status`의 컬렉션 중 하나 이상이 이 프로젝트의 절대경로이고 다른 경로인 것이 없을 때만 재사용한다(QMD는 문서가 없는 묶음을 `status`에서 빼므로 빠진 묶음은 불일치로 보지 않는다). 중지는 index 범위의 `qmd --index <ours> mcp stop`만 쓴다. 역할 실행 시에는 MCP 서버 `shelf`를 프로세스 인자로 주입하므로 전역·worktree 설정 파일을 바꾸지 않는다. 역할 세션 밖에서 쓰려고 사용자가 프로젝트 MCP 설정(`.mcp.json`, `.codex/config.toml`)에 주소를 적어 둔 경우, Orai는 그 파일을 읽기만 하고 주소가 이 프로젝트 서버와 맞는지 진단한다(`shelf.registration`).

**OpenSpec (스펙).** 스펙의 형식, 검증·보관 CLI, 단계(탐색·제안·구현·보관)를 안내하는 스킬은 OpenSpec이 소유한다. Orai는 `[integrations.openspec]`이 있을 때 네 가지만 한다. (1) `setup`의 파일 단계에서 `openspec/config.yaml`이 없으면 테스트 우선 시작 규칙으로 만든다. OpenSpec이 이 파일의 `context`·`rules`·`operations`를 모든 워크플로 지시에 넣고, `init`은 있는 파일을 보존하므로 이 순서가 성립한다. 이후로는 프로젝트 소유이고, Orai는 표식 블록만 관리한다. OpenSpec은 새 설정을 마지막 키 뒤, 곧 블록 안에 쓰므로, Orai가 쓰지 않은 최상위 키는 블록 뒤로 옮겨 남긴다. (2) 그 블록에 lifecycle 동작 `orai-report`와 `orai-docs`를 둔다: 구현이 끝나면 Orai 역할 세션일 때만 받은 todo에 완료를 보고하고, 보관하기 전에 `docs.stale`이 이름 댄 문서를 고친다. OpenSpec이 오케스트레이터용으로 연 확장점이고, 파일이 자기 `lifecycle:`을 가지면 더하지 않는다. 연결한 preset이 이 동작을 주면 블록을 걷어낸다. 양쪽에 있으면 OpenSpec이 그 preset의 change에 동작을 하나도 주지 않기 때문이다. 판정은 `scaffold.Plan` 한 곳에서 하고(setup과 `guidance` 진단이 같은 답을 낸다), 알 수 없으면 파일을 바꾸지 않는다. (3) 도구 단계에서 `openspec/changes`가 없거나 이 컴퓨터에 OpenSpec 스킬이 없으면 `openspec init --tools claude,codex --scope global`을 실행한다. 스킬은 사용자 폴더에 한 벌 깔리고 `openspec update`가 갱신한다. 이 명령은 프로젝트에 커밋한 OpenSpec 스킬을 지우므로, 스킬이 프로젝트에 있거나 `skillsScope: project`면 실행하지 않고 `openspec/changes`가 없을 때만 `init --tools none`으로 폴더를 만든다. (4) 역할 세션의 환경과 Orai 자신의 실행에 `OPENSPEC_TELEMETRY=0`을 넣는다(`telemetry = true`면 넣지 않는다). Orai 스킬은 OpenSpec 절차를 복사하지 않고, 역할 세션에서 OpenSpec 스킬이 사용자에게 묻는 곳을 Orai 메시지로 바꾸는 표와 역할 사이 흐름(`references/roles.md`)만 담는다. 승인 주체와 완료 기준은 프로젝트 규칙이 정한다. 흐름을 강제하는 hook은 두지 않는다.

**CodeGraph (코드 그래프).** 엔진은 사용자가 설치한 CodeGraph이고, Orai는 운영을 맡는다. 그래프는 checkout마다 따로 둔다(`.codegraph/`). 역할이 자기 worktree에서 고친 파일은 그 checkout에만 있으므로, 프로젝트 폴더의 그래프를 보여 주면 다른 브랜치의 코드를 현재 코드처럼 읽게 된다. 그래서 `orai code init`과 `orai setup`은 프로젝트 폴더와 존재하는 역할 worktree마다 그래프를 만들고, CodeGraph가 다시 지으라고 하는 그래프(`reindexRecommended`, 끝나지 않은 색인)는 그 status를 물은 실행 파일의 `codegraph index --quiet`로 다시 짓고, `orai code sync`는 만들어진 것을 모두 갱신한다. 역할 실행 시에는 그 역할의 작업 폴더에 그래프가 있을 때만 MCP 서버 `codegraph`(`codegraph serve --mcp --path <작업 폴더>`)를 프로세스 인자로 주입한다. 그래프가 없으면 주입하지 않는다(서버가 엉뚱한 트리를 만들거나 읽지 않게). 이 서버는 파일 감시로 그래프를 스스로 갱신하므로 세션 중 코드 sync는 Orai가 따로 하지 않는다. Orai는 `codegraph install`을 실행하지 않고 전역 에이전트 설정도 바꾸지 않는다. 사용자가 전역에 같은 이름을 등록해 둔 경우의 우선순위는 provider가 정하며 확인하지 않았다. 진단은 `codegraph status --json`(완성 여부, 미동기화, `reindexRecommended`), 역할 worktree의 그래프 유무와 재색인 권고(`codegraph.worktrees`), (deep 모드에서) 알려진 심볼 조회다. 진단은 읽기만 하고 `orai code init`을 안내한다. 역할 세션과 주입하는 서버 정의의 `env`에는 `CODEGRAPH_TELEMETRY=0`을 넣는다(`[integrations.codegraph] telemetry = true`면 넣지 않는다). Codex는 MCP 서버에 부모 환경을 모두 넘기지 않으므로 서버 정의에도 넣는다.

**검색과 읽기 (`orai search`, `orai read`).** 에이전트가 쓰는 찾기 입구는 MCP가 아니라 CLI다. 셸 출력은 어느 provider든 모델에 그대로 넘어가지만, MCP 결과는 provider가 일부만 넘길 수 있기 때문이다([호환성](compatibility.md#shelf-결과가-모델에-전달되는-범위)). `orai search`는 문서(shelf), 자기 메일함, 코드 그래프를 소스별로 검색해 상태 줄과 결과를 글로 찍는다. 소스마다 점수 체계가 달라 한 순위로 섞지 않는다. 문서는 기본으로 내장 키워드 검색이 답한다(종료 코드 0). QMD를 켰으면 shelf 서버에 lex+vec 질의를 보내고 결과의 `file`·`line`·`snippet`·`context`를 프로젝트 기준 경로로 바꿔 보여 준다. 서버가 없거나, 꺼졌거나, 다른 프로젝트 것이거나, 실패하면 선언한 묶음의 파일을 직접 키워드로 훑고(`internal/lexical`), 상태 줄에 이유와 고칠 명령을 적고 종료 코드 1로 끝난다. 키워드 검색은 색인 없이 매번 파일을 읽는다. 문서를 Markdown 제목으로 절을 나누고, 낱말마다 묶음 안에서 드문 정도(IDF)로 무게를 준다. 문서 제목·경로·절 제목에 맞으면 본문보다 무겁게, 한 줄에 여러 낱말이 모이면 더 무겁게 센다. 문서마다 가장 나은 절과 그 안의 줄을 결과로 낸다. 낱말 두 개 이하의 질문은 모든 낱말이, 그보다 긴 질문은 묶음에 있는 낱말 무게의 절반 이상이 맞아야 한다. `--also`로 받은 다른 표현은 각각 순위를 매긴 뒤 순위 역수(RRF)로 합친다. 첫 결과가 질문 무게의 60%에 못 미치면 `weak`로 알리고, 어느 문서에도 없는 낱말을 함께 적는다. 서버에는 표현마다 lex+vec 질의를 함께 보낸다. 마지막 `init`·`refresh`·`sync`가 남긴 표식(`.orai/shelf/synced-at`)보다 새 문서가 있으면 색인이 뒤처졌다고 알린다. 메일은 색인하지 않는다. 역할별 메일함을 공유 색인에 넣으면 신원 경계가 흐려지기 때문이다. 역할 세션에서는 그 역할의, 밖에서는 `--as user`일 때 사용자의 받은 메시지(`inbox/cur`)와 보낸 메시지(`outbox/sent`)만 키워드로 찾는다. 받지 않은 메시지(`inbox/new`)는 개수만 알리고 본문은 보이지 않는다. 코드는 검색하는 위치에서 가장 가까운 그래프에 `codegraph query --json`을 묻는다. 검색과 읽기는 상태를 바꾸지 않는다. 메시지를 받지 않고(수신은 `orai inbox`만 한다), 서버를 켜거나 색인을 갱신하지 않는다. `orai read`는 프로젝트 안의 파일 줄 범위나, 이미 받았거나 보낸 메시지를 보여 준다. 받지 않은 메시지 ID는 `orai inbox <ID>`를 안내하고 거부한다. 그래서 "알림은 본문 없이, 한 번만 수신" 계약이 어느 명령이 먼저 닿든 유지된다. `orai inbox|send|reply`는 `orai msg inbox|send|reply`와 같은 함수이고, 같은 출력을 내는지 계약 테스트가 확인한다.

**역할 세션 중 문서 자동 sync.** QMD를 쓰는 프로젝트에서만 동작한다. 역할 세션이 떠 있는 동안 런처가 3초마다 shelf 묶음의 문서 목록과 수정 시각을 확인하다가, 문서가 바뀌고 3초간 조용하면 `orai shelf sync`와 같은 동작을 실행한다(꺼진 서버도 켠다). 세션 시작 때 표식보다 새 문서가 있으면 한 번 따라잡는다. 출력은 터미널이 아니라 `.orai/shelf/autosync.log`로 간다. 만들어지지 않은 shelf는 만들지 않는다. 역할이 여럿 떠 있어도 확인은 `.orai/shelf/autosync.lock`(flock)을 잡은 호스트 하나만 하고, 나머지는 주기마다 잠금을 시도해 그 호스트가 끝나면 넘겨받는다(이슈 #44). 확인 주기마다 `autosync` 설정을 다시 읽어 떠 있는 세션도 끄고 켠다(#47). sync 자체는 shelf 명령의 잠금이 순서를 정하고, 다른 sync가 이미 반영한 변경은 표식으로 알아보고 건너뛴다. 확인 대상은 묶음 패턴에 맞고 QMD가 색인하며 git이 무시하지 않는 문서다(`git ls-files --cached --others --exclude-standard`, git 밖이면 QMD가 건너뛰는 폴더를 뺀 탐색). 파일 변경 감시(fsnotify)를 쓰지 않는 이유: macOS kqueue는 감시 폴더의 파일마다 파일 핸들을 하나씩 열어, 큰 저장소에서 시스템 파일 표를 채웠다(이슈 #36). 확인은 끝나면 핸들을 남기지 않는다.

## 진단 모델

`doctor`는 읽기 전용이다. 구성요소마다 `component`, `status`, `reason`, `next_action`, `checked_at`을 낸다. 기본 출력은 사람이 읽는 표와 순서 있는 조치 목록이고, `--json`은 같은 내용에 `detail`을 더한 JSON이다. 두 출력의 종료 코드는 같다. `next_action`은 실행할 명령이나 전체 URL로 적는다. Orai를 쓰는 프로젝트에는 이 저장소의 문서가 없으므로 `docs/...` 같은 상대 경로로 안내하지 않는다.

| status | 의미 |
|---|---|
| healthy | 확인한 범위에서 정상 |
| degraded | 동작하지만 일부 기능이나 신뢰도가 떨어짐 |
| not-ready | 설정은 됐지만 아직 준비 전 (색인 없음·비어 있음, 의미 검색 미실행 등) |
| blocked | 이 구성요소를 사용할 수 없음 |
| not-configured | 설정하지 않음 |
| not-checked | 이 모드에서 일부러 실행하지 않음 (예: `--deep` 없이 의미 검색). 전체 상태에 영향 없음 |
| unsupported | 설치된 버전에 필요한 기능이 없음 |

생성 지침의 진단(`guidance`)은 `setup`의 계획을 그대로 세워, 스킬 파일과 AGENTS.md의 Orai 블록 가운데 없거나 이 버전이 만들 내용과 다른 것, 역할 지침에 남은 이전 버전의 Orai 블록을 알린다. 아무것도 쓰지 않으며, 판정 기준이 `setup`과 같으므로 `setup` 직후에는 healthy다. 역할 지침은 프로젝트 소유다(2026-12-13 결정): Orai는 프리셋 예시를 한 번 쓸 뿐 고치지 않고, 역할 사실(이름, 다른 역할, 리더, 작업 폴더)은 세션 시작 문구로, 매 턴 규칙은 AGENTS.md 블록으로 준다.

내장 검색의 진단은 문서 수와(`shelf`), QMD를 끈 뒤 남은 서버(PID 파일로만 보는 `shelf.server`), `--deep`의 smoke 문서 검색(`shelf.search`), 남아 있는 MCP 등록(`shelf.registration`)이다. QMD를 켰을 때의 shelf 진단은 원인별로 나눈다. 연결 거부, 샌드박스 접근 거부, 다른 프로젝트 서버, MCP handshake 실패, 빈 색인, embedding 미완료, vector 검색 실패, lex+vec·본문 조회 실패가 각각 다른 항목으로 보고된다. 색인이 선언과 다른 경우(`orai.toml`에서 지운 묶음이 남아 있음, 두 묶음이 같은 문서를 덮음)는 `shelf.collections`로, 선언한 폴더 설명이 색인과 다른 경우는 `shelf.context`로(설명을 선언한 프로젝트에만 나오고, 엔진에 물어볼 수 없으면 not-checked다), 프로젝트 MCP 설정의 주소 불일치는 `shelf.registration`으로 보고한다. 기본 doctor는 모델을 불러오지 않으므로 의미 검색 항목을 not-checked로 표시한다. not-checked는 검증했다는 뜻이 아니지만, 문제로 세지도 않는다. 의미 검색까지 확인하려면 `--deep`을 쓴다. 한 환경(예: 샌드박스 밖)에서 성공했다고 다른 환경에서도 성공했다고 확대하지 않는다.

**역할 지침 사본(`guide.<역할>`).** 역할 세션은 프로젝트 폴더의 지침 사본을 읽는다. doctor는 그 파일을 `git merge-base HEAD @{u}`의 같은 경로와 비교해, 추적 브랜치 쪽이 바뀌었으면 뒤처짐, 작업 파일이 HEAD와 다르면 커밋하지 않은 수정, HEAD가 공통 조상과 다르면 올리지 않은 커밋으로 알린다. 커밋하지 않은 차이가 Orai 블록 안뿐이면(`orai setup`이 쓴 것) 프로젝트 폴더가 이미 새 지침을 읽으므로 healthy와 커밋 안내만 보이고 status·세션 문맥에는 붙이지 않는다. 마지막 fetch 기준이고 fetch·pull은 하지 않는다(프로젝트 폴더는 여러 역할이 쓴다). 비교할 수 없으면(저장소 아님, 추적 브랜치 없음, 추적하지 않는 파일) not-checked다. 뒤처지거나 로컬 수정이 있으면 `orai status`의 `지침` 칸과 재개·clear 문맥에도 한 줄이 붙는다.

**문서 낡음(`docs.stale`).** 절차서가 기능 변경을 따라가는지는 프로젝트가 정한 대응표로 본다. `orai.toml`의 `[docs.owners]`가 경로 패턴마다 그것을 설명하는 문서를 적고, doctor는 문서의 마지막 커밋이나 확인 기록(커밋 메시지의 trailer `Docs-Checked: <문서>`)의 이력에 들지 않으면서 그 경로를 건드린 커밋(`git rev-list --no-merges HEAD --not <문서 커밋> <기록 커밋…> -- ':(glob)<패턴>'`)과 커밋하지 않은 변경을 센다. 시각이 아니라 커밋 조상 관계로 비교하므로 rebase로 날짜가 바뀌어도, 두 커밋이 서로 다른 브랜치에 있어도 맞다. 기록을 저장소 파일이 아니라 커밋 메시지에 두는 것은 브랜치끼리 충돌하지 않게 하려는 것이다. 문서를 고치는 중(커밋하지 않은 수정)이면 알리지 않는다. 문서 자리에 절(`문서#제목`)을 적으면 그 절의 글이 부모 커밋과 다른 커밋만 갱신으로 본다. 제목은 GitHub 앵커로 바꿔 비교하고, 문서의 이력은 `git log --raw`와 `git cat-file --batch`로 문서마다 한 번, 필요한 데까지만 읽는다. `[docs] ignore`의 경로는 pathspec에서 뺀다. 내용이 맞는지는 판단하지 않으므로 healthy와 Optional 안내로만 보인다. 맞는 파일이 없는 패턴이나 비교할 수 없는 문서(없음, 커밋되지 않음)가 있으면 not-checked로 이름을 보이고 나머지는 비교한다. 저장소가 아니거나 얕은 clone이면 전체가 not-checked다. OpenSpec 쪽에서는 lifecycle 동작 `orai-docs`가 보관 직전에 이 항목을 읽게 한다. Orai는 문서를 고치지 않는다. 비교하는 곳은 부른 쪽의 checkout이다. 역할은 자기 worktree에서 코드와 문서를 고치므로 main checkout을 보면 그 change의 변경이 빠진다. `orai review`와 `orai todo done`은 같은 비교에서 기준 커밋(`refs/remotes/origin/HEAD`, worktree면 main checkout의 `HEAD`도)의 이력을 더 빼, 이번 작업이 바꾼 것만 한 줄로 보인다(`docowners.InThisWork`). 기준이 없거나 실패하면 아무것도 보이지 않는다.

**Codex hook 신뢰(`hook.codex`).** Orai hook 명령은 모든 역할·프로젝트가 같으므로 한 번만 묻는다. 이 컴퓨터에서 상태 파일이 있는 Codex 역할이 있으면, 그 작업 폴더에서 역할 Codex와 같은 hook 덮어쓰기로 `codex app-server`(read-only, 승인 없음, 5초 제한)를 띄워 `hooks/list`를 묻고, Orai hook 명령과 같은 항목의 `trustStatus`만 본다(AMQ `coop_exec_codex_hooks.go`). SessionStart·Interrupt·Stop이 모두 trusted·managed면 healthy, 하나라도 untrusted·modified면 degraded와 `/hooks` 안내다. 신뢰는 hook마다 따로 저장되므로 Interrupt·Stop을 신뢰하지 않아도 대화 기록과 알림은 된다. 설정 파일에 Interrupt·Stop이 아직 없으면(올린 뒤 Codex 역할을 열지 않음) degraded와 다시 열라는 안내다. 묻지 못하거나 Orai hook이 목록에 없으면 unknown(not-checked)과 `<역할>.hook.json`에 기록된 마지막 hook 실행 시각을 보인다.

종료 코드: 0 healthy / 1 degraded(또는 코어가 not-configured) / 2 사용법·설정 오류 / 3 코어 blocked. 메시지 명령은 성공 0, 실패 1, 사용법 오류 2다. `orai trace`는 메시지를 찾지 못하면 결과를 모두 보인 뒤 3으로 끝난다(AMQ와 같다).

## 모듈 지도

| 패키지 | 책임 |
|---|---|
| `cmd/orai` | 진입점 (빌드한 바이너리의 종단 테스트 포함) |
| `internal/cli` | 인자 파싱, `orai <role>` 별칭, 출력, 종료 코드, 명령 표(`commands.go`: `--help`와 `docs/cli.md`의 원천) |
| `internal/project` | 프로젝트 루트·worktree 해석, ID, 이동·복사 감지, setup 대상, 안내하는 명령의 `--project`·`--as user`(`Next`) |
| `internal/config` | `orai.toml` schema 검증 |
| `internal/state` | 원자적 저장, 역할 lock, 이전 상태 이력 |
| `internal/mail` | AMQ 호환 메일함: 전송·답장·목록·수신·읽기, 변경 감시, 받은·보낸 메시지 검색과 보기, 보내는 본문의 비밀값 경고(경고만) |
| `internal/work` | `orai todo`, `orai review`: 맡기기·회신·검토 요청·판정의 형식, 자기 메일함의 todo 목록, 열린 요청 판정, 요청자의 시한(다른 메일함에서는 이것만 읽는다) |
| `internal/board` | `orai board`: 열린 요청·멈춘 근거·change·job 모으기(읽기만) |
| `internal/job` | `orai job`: mise task 실행, 레인별 실행 자리와 생존 잠금, 프로세스 그룹·취소, 제한 시간, 요청·시작 때의 코드 상태 해시, 요약 task, 자리를 넘기지 않는 detach와 자리를 쥔 프로세스 표시, 기록 |
| `internal/runtime` | 실행·캡처·재개 검증, status, 프로젝트 진단 |
| `internal/docowners` | `docs.stale`: `[docs.owners]`의 경로가 문서보다 나중에 바뀌었는지 git 기록으로 본다(읽기만) |
| `internal/backup` | setup이 바꾸기 전 원본의 보관과 되돌리기(`orai setup --restore`) |
| `internal/migrate` | 옛 버전이 남긴 것 찾기(읽기만)와 대화형 setup에서의 처리 |
| `internal/upgrade` | `orai upgrade`(`mise upgrade` 뒤 새 orai의 setup), 하루 한 번 새 Release 확인 |
| `internal/uninstall` | `orai setup --uninstall`의 계획: setup이 넣은 것을 한 백업 실행으로 걷어낸다 |
| `internal/tools` | setup의 도구 단계(`mise use -g`로 없는 도구 설치), doctor `install.path`(PATH의 `npm -g` 사본·mise 것보다 앞선 사본) |
| `internal/roleenv` | 역할 mise 환경: 선택 파일, `MISE_ENV`, `mise env --json` 합치기, 신원 키·겹침 진단, setup의 trust·install 단계 |
| `internal/proc` | 외부 명령을 제한 시간 안에서 실행(자식이 출력을 쥐고 있어도 돌아온다) |
| `internal/providers` | Codex·Claude 인자, Codex queue notifier |
| `internal/channel` | Claude MCP 채널 (`orai _channel`) |
| `internal/shelf` | 엔진 선택, 내장 검색과 진단, QMD 수명주기·진단·MCP 주입·자동 sync |
| `internal/codegraph` | CodeGraph 운영: checkout별 그래프 init·sync, 역할별 MCP 주입, 심볼 검색, 진단 |
| `internal/search` | `orai search`: 소스별 검색 실행과 글 출력 |
| `internal/lexical` | 색인 없이 찾을 때의 키워드 매칭(메일, 문서 대체 검색) |
| `internal/openspec` | OpenSpec 진단, setup 단계(전역 스킬을 함께 설치하는 init, 스킬을 가진 프로젝트에서는 폴더만), schema 진단, preset과 lifecycle 동작 읽기, 텔레메트리 환경 |
| `internal/doctor` | 진단 상태 모델, 사람용·JSON 출력, 설치 안내 문구, 도구 capability·로그인 검사 |
| `internal/scaffold` | `orai setup`의 파일 계획·적용, 내장 템플릿(`go:embed`), 템플릿과 preset의 lifecycle 동작 비교(`openspec.lifecycle`) |
| `internal/setup` | `orai setup` 전체 흐름: 파일 → OpenSpec → shelf → 코드 그래프 → 진단 |
| `internal/style` | 터미널 출력의 색(터미널이 아니거나 `NO_COLOR`이면 끔) |
| `internal/desktop` | 데스크톱 알림 한 건(macOS `osascript`, Linux `notify-send`) |
| `internal/version` | 버전 (릴리스 빌드 시 `-ldflags`로 주입) |
