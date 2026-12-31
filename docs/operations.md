# 운영 안내

이 문서는 설치, 초기화, 시작·중지, 진단, 복구 절차를 소유한다. 설계 근거는 [아키텍처](architecture.md), 버전 요구는 [호환성](compatibility.md)을 따른다. 명령과 옵션의 원문은 [CLI](cli.md)(생성 문서)에 있다. 에이전트가 읽는 실행법은 `orai setup`이 배포하는 스킬 `.agents/skills/orai/`에 있다.

## 설치

Orai는 **프로젝트 단위**로 설치하고 버전은 고정하지 않는다. `mise.toml`에는 `latest`가 적히고, 올리기는 `orai upgrade`가 맡는다.

```sh
mkdir my-app && cd my-app
mise use github:oXpace/orai        # mise.toml에 "latest"로 적고 받는다
orai setup                         # 기본 세팅
```

mise는 막 나온 Release를 24시간 숨긴다(`minimum_release_age`, 공급망 방어 기본값). 그동안 `mise use`는 이전 버전을 받는다. 바로 받으려면 `orai upgrade --now`. 늘 바로 받으려면 mise 설정에 `minimum_release_age_excludes = ["github:oXpace/orai"]`를 둔다. 특정 버전이 필요하면 `mise use github:oXpace/orai@0.13.0`처럼 번호를 붙인다(태그에 `v`가 없다). 번호를 박은 프로젝트는 `orai upgrade`가 올리지 않고 알린다.

- mise github backend는 `oXpace/orai`의 GitHub Release에서 현재 플랫폼(darwin/arm64, linux/amd64, linux/arm64)의 `orai_<버전>_<os>_<arch>.tar.gz`를 받는다. 실행에 Go나 다른 런타임은 필요 없다. 게시 전 변경은 Orai checkout에서 `go run ./cmd/orai --project <경로> setup`으로 시험한다.
- `setup`은 프로젝트 `mise.toml`에 Orai가 없으면 `mise use github:oXpace/orai` 안내를 출력한다.
- Release에는 `SHA256SUMS`와 build provenance가 붙고, mise github backend가 받을 때 확인한다.
- PATH에 다른 `orai`(예: 예전 전역 링크)가 있으면 doctor `install.path`가 알린다.

Codex와 Claude Code는 사용자가 설치한다. OpenSpec, CodeGraph와 선택형인 QMD는 없으면 `orai setup`이 mise 전역으로 설치하고(`mise use -g`), `orai upgrade --tools`가 올린다. AMQ는 필요 없다(메일함은 Orai가 관리하며 형식만 AMQ와 호환된다). 필요한 버전은 [호환성](compatibility.md)에 있다.

Orai 자체를 개발하는 checkout에서는 다음과 같이 준비한다.

```sh
mise install && mise run setup    # Go latest, go mod download
mise run build                    # dist/orai
```

## 버전 올리기와 마이그레이션

모든 버전에 공통인 절차는 다음과 같다. 무엇이 바뀌었는지는 [릴리스 노트](https://github.com/oXpace/orai/releases)에 있고, 이 절은 올릴 때 **해야 할 일**만 적는다. 0.10.0부터 예전 버전이 남긴 것(schema 1 설정, 내장 검색인데 남은 shelf 등록·서버·색인, 0.8.0이 복사한 코드 그래프 PID 파일 등)은 `orai doctor`가 알리고 터미널의 `orai setup`이 항목마다 물어 정리한다. 아래 버전별 절에서 그런 항목은 그렇게 처리하면 되고, 여기에는 감지할 수 없는 일만 남긴다.

```sh
orai upgrade --dry-run              # mise가 올릴 것 확인
orai upgrade                        # mise upgrade github:oXpace/orai → 새 orai로 orai setup → 진단
orai upgrade --now                  # 24시간 숨김 중인 Release를 바로 받을 때 (--minimum-release-age 0s)
orai upgrade --tools                # OpenSpec·CodeGraph·QMD도 올리고 openspec update. 알려진 설치 이름만 올리고, 못 찾은 도구는 알린다
orai upgrade --check                # 올릴 것이 있으면 종료 코드 1
git add -A && git commit -m "Update Orai"
```

`orai doctor`의 `orai.version`이 새 Release를 알린다. GitHub에 하루 한 번만 묻고, 역할 세션 안에서는 묻지 않으며, `ORAI_NO_UPDATE_CHECK`가 있으면 묻지 않는다.

- `setup`은 자기가 만든 부분(생성 표식이 있는 스킬, `orai:begin`~`orai:end` 블록)만 갱신하고, 바꾸기 전 원본을 `.orai/backups/`에 둔다. `orai.toml`, 역할 지침, 블록 밖 내용은 고치지 않는다.
- 저장된 대화, 메일함, shelf 색인은 그대로 남는다. 실행 중인 역할 세션은 예전 버전으로 계속 돌므로, 끝낸 뒤 `orai <역할>`로 다시 연다. 같은 대화로 이어진다.
- 0.12.0부터 `orai setup` 뒤, 역할 실행, SessionStart hook에서 실행 중인 역할마다 스킬·지침이나 orai 버전이 바뀐 것을 한 번 알린다(label `rules-changed`, passive라 혼자서는 깨우지 않고 다음 알림과 함께 보인다).
- 같은 저장소를 쓰는 다른 사람은 변경을 받은 뒤 `mise install`과 `orai setup`을 실행한다.
- 되돌리려면 `mise use github:oXpace/orai@<이전 번호>`와 `orai setup`. `mise upgrade`는 이전 버전을 24시간 남겨 두므로 바로 돌아간다. 문제가 풀리면 `mise use github:oXpace/orai`로 다시 latest를 따른다.

### 0.20.1 → 0.21.0

| 대상 | 해야 할 일 |
|---|---|
| 생성 스킬 | `orai upgrade`가 이어서 실행하는 `orai setup`이 갱신한다. 커밋하고 실행 중인 역할을 다시 연다 |
| 답하지 않은 요청이 쌓인 역할 | 첫 턴 끝에 한 번에 알린다(셋은 이름, 나머지는 건수). 다른 경로로 끝낸 요청은 `orai inbox --close <ID>`로 미리 닫아도 된다 |
| 텔레메트리나 기능 플래그를 끈 컴퓨터의 Claude 역할 | 전에는 알림이 오지 않아도 `준비됨`으로 보였다. 이제 변수 이름과 함께 `준비 안 됨`으로 보이고 `orai doctor`의 종료 코드가 1이 된다. 그 변수를 빼고 다시 연다 |

### 0.20.0 → 0.20.1

| 대상 | 해야 할 일 |
|---|---|
| 생성 스킬 | `orai upgrade`가 이어서 실행하는 `orai setup`이 갱신한다. 커밋하고 실행 중인 역할을 다시 연다 |
| 같은 결정 요청에 `orai reply`를 두 번 부르는 스크립트 | 두 번째는 종료 코드 2로 거부된다. 바뀐 결정은 `--kind status` 회신으로 보낸다 |

### 0.19.0 → 0.20.0

| 대상 | 해야 할 일 |
|---|---|
| `[docs.owners]`에서 큰 문서를 가리키는 프로젝트 (선택) | `docs/operations.md#진단`처럼 절로 좁힌다. 파일만 적은 표는 그대로 동작한다. 처음 좁히면 그동안 가려져 있던 절이 한꺼번에 나올 수 있다. 읽고 고치거나 `Docs-Checked`로 기록한다 |
| `[docs.owners]`를 쓰는 프로젝트 | `orai doctor`의 `docs.stale`이 not-checked로 바뀌면 이름 댄 패턴이나 문서를 `orai.toml`에서 고친다. 전에는 틀린 표도 정상으로 보였다. 종료 코드는 그대로다 |
| 역할 worktree에서 읽는 `docs.stale` | 전에는 main checkout을 봐서 그 역할이 고친 코드와 문서가 보이지 않았다. 이제 그 worktree를 본다. 할 일은 없다 |
| `openspec/config.yaml`에 자기 `lifecycle:`이 있거나 Orai 동작을 preset으로 옮긴 프로젝트 | 아래 "OpenSpec" 절의 `orai-docs`를 다시 옮겨 적는다(`Docs-Checked` 안내가 더해졌다). Orai 블록을 쓰는 프로젝트는 `orai setup`이 고친다 |

### 0.18.0 → 0.19.0

| 대상 | 해야 할 일 |
|---|---|
| 저장소에 OpenSpec 스킬을 커밋한 프로젝트 | 0.13.0~0.18.0의 `orai setup`은 전역 OpenSpec 스킬이 없는 컴퓨터에서, 또는 `openspec/changes`가 없을 때 그 스킬을 지웠다. `git status`에 `openspec`으로 시작하는 스킬이 삭제로 나오면 `git restore <경로>`로 되돌린다. 삭제까지 커밋했으면 `git log --diff-filter=D --oneline -- .agents/skills .claude/skills`로 커밋을 찾아 `git restore --source '<커밋>^' -- <경로>`. `config.yaml`의 `skillsScope`도 확인한다 |
| 자기 schema나 preset을 쓰는 프로젝트 | `orai doctor`의 `openspec.schema`·`openspec.lifecycle`이 degraded면 전에 깨끗하던 종료 코드가 1이 된다. 보인 조치를 따른다 |
| 생성 스킬 | `orai upgrade`가 이어서 실행하는 `orai setup`이 갱신한다. 커밋하고 실행 중인 역할을 다시 연다 |

### 0.17.0 → 0.18.0

| 대상 | 해야 할 일 |
|---|---|
| Codex 역할 | `orai upgrade` 뒤 `orai <역할>`로 다시 열면 Codex가 `/hooks`에서 새 hook 둘(Interrupt, Stop)을 검토하라고 한 번 더 묻는다. 신뢰하면 끊긴 턴이 `orai status`와 `orai board`에 보인다. 신뢰하지 않아도 대화 기록과 알림은 그대로 된다 |
| 역할의 커밋 | 다시 연 역할부터 커밋 이름이 `<이름> (<역할>)`로 남는다. 작성자 이름을 검사하는 hook이나 CI가 있으면 맞추거나 `mise.<역할>.toml`에 이름을 정한다 |
| 생성 스킬 | `orai upgrade`가 이어서 실행하는 `orai setup`이 갱신한다. 커밋하고 실행 중인 역할을 다시 연다 |

### 0.16.0 → 0.17.0

| 대상 | 해야 할 일 |
|---|---|
| 생성 스킬 | `orai upgrade`가 이어서 실행하는 `orai setup`이 갱신한다. 커밋하고 실행 중인 역할을 다시 연다 |
| `orai todo list`를 읽는 스크립트 | 요청자가 정리·대체하거나 `--close`로 닫은 todo가 기본 목록에서 빠졌다. 닫힌 것까지 읽으려면 `--all` |
| `[jobs] collect`를 쓰는 프로젝트 | task를 시작한 뒤 새로 생겼거나 달라진 파일만 모은다. 빌드 도구가 결과를 다시 쓰지 않고 건너뛰면 그 파일은 모이지 않는다 |
| `orai upgrade --tools` | 알려진 설치 이름의 전역 도구만 올린다. 찾지 못했다고 알린 도구는 설치한 방법으로 직접 올린다 |

### 0.15.4 → 0.16.0

| 대상 | 해야 할 일 |
|---|---|
| `orai status`의 `미결`·`작업` 항목, `orai status --changes` | `orai board`, `orai board --changes`로 옮겼다. 옛 옵션은 새 명령을 알리고 종료 코드 2로 끝난다 |
| `orai status --json`을 읽는 스크립트 | `open_requests`, `open_requests_error`, `changes`, `changes_error`가 없어졌다. `orai board --json`의 `mine`·`stalled`·`waiting`, `changes`, `unknown`을 읽는다 |
| 이름이 `board`인 역할 | 예약어가 됐다. `orai.toml`(또는 `orai.local.toml`)에서 이름을 바꾸고 `orai role rename board <새 이름>` |
| 지난 결정 요청 | thread가 `decision/`로 시작하는 `decision`도 답할 때까지 `orai inbox --open`에 나온다. `orai reply`가 아닌 새 메시지로 답해 남은 것은 `orai inbox --close --kind decision --before 14d --dry-run`으로 본 뒤 `--dry-run` 없이 닫는다 |
| `decision/` thread에 공지로 보내던 `decision` | 답할 요청으로 센다. 공지는 `--kind status`로 보낸다 |
| 생성 스킬·AGENTS.md 블록 | `orai upgrade`가 이어서 실행하는 `orai setup`이 갱신한다. 커밋하고 실행 중인 역할을 다시 연다 |

### 0.15.3 → 0.15.4

| 대상 | 해야 할 일 |
|---|---|
| Codex 역할 | `orai upgrade` 뒤 `orai <역할>`로 다시 연다. 이제 공유 daemon 없이 돈다. 이미 떠 있는 daemon은 Orai 역할이 쓰지 않으므로 그대로 둬도 된다 |

### 0.15.2 → 0.15.3

| 대상 | 해야 할 일 |
|---|---|
| CodeGraph 재색인 권고 | `orai upgrade`가 이어서 실행하는 setup이 권고된 그래프를 다시 짓는다. 할 일 없음 |

### 0.15.1 → 0.15.2

| 대상 | 해야 할 일 |
|---|---|
| Codex 역할 | `orai upgrade` 뒤 `orai <역할>`로 다시 연다. 같은 대화로 이어진다. Codex가 0.178.0 미만이면 `orai doctor`의 `tool.codex`가 degraded로 알리므로 Codex를 올린다 |

### 0.15.0 → 0.15.1

| 대상 | 해야 할 일 |
|---|---|
| 생성 스킬 | `orai upgrade` 뒤 `orai setup`으로 갱신하고 커밋한다(목록 뒤 한 건씩 열기, 본문 자리 `-`). 실행 중인 역할은 다시 연다 |
| 인자 없는 `orai inbox`로 메시지를 받던 스크립트 | 이제 목록만 보이고 읽음 처리하지 않는다. 예전처럼 한꺼번에 받으려면 `orai inbox --all`(`--limit`은 `--all`과 함께)을 쓴다. `orai inbox --json`은 받은 결과 객체 대신 목록 배열을 낸다(`--all --json`이 예전 형태) |
| 본문으로 글자 `-` 하나를 보내던 호출 | 이제 표준 입력을 읽는다. 글자 그대로 보내려면 `--body -` |

### 0.14.0 → 0.15.0

| 대상 | 해야 할 일 |
|---|---|
| 생성 스킬 | `orai upgrade` 뒤 `orai setup`으로 갱신하고 커밋한다(job 대기 사유 안내, 진단 표의 `미결`) |
| `orai status --json`을 읽는 스크립트 | 역할마다 `open_requests`(`review_request`, `question`, `todo`, `late`)나 `open_requests_error`가 추가됐다. 있던 필드는 그대로다 |
| `ORAI_JOB_SLOT`을 읽는 task | 자원을 요구한 job에서는 자리 파일이 `:`로 이어진 목록이다. 자원 설정이 없으면 예전처럼 하나다 |
| job을 쓰는 프로젝트 | 할 일 없음. 자원·예산·결과 모으기는 `[jobs.resources]`, `[jobs.tasks]`, `[jobs.budget]`, `[jobs] collect`를 적을 때만 동작한다. 이 설정을 적으면 0.14 이하의 Orai는 `orai.toml`을 읽지 못하므로 같은 저장소의 사람이 모두 올린 뒤 적는다 |

### 0.13.2 → 0.14.0

| 대상 | 해야 할 일 |
|---|---|
| 생성 스킬·AGENTS.md 블록 | `orai upgrade` 뒤 `orai setup`으로 갱신하고 커밋한다(알림 묶음, 비밀값 경고, 끊긴 턴 진단) |
| 실행 중인 Claude 역할 | 끊긴 턴 표시는 새 hook으로 동작한다. 역할을 다시 시작해야 hook을 받는다 |
| Claude Code | 2.1.335보다 낮으면 doctor가 degraded로 알린다. `claude update` |
| mise skills로 스킬을 링크한 프로젝트 | setup이 링크를 건드리지 않는다. 내용이 다르면 doctor 안내대로 `mise skills upgrade`·`mise skills sync` |

### 0.13.1 → 0.13.2

| 대상 | 해야 할 일 |
|---|---|
| 생성 스킬·AGENTS.md 블록 | `orai upgrade` 뒤 `orai setup`으로 갱신하고 커밋한다(job·진단 안내, "예시 흐름" 문구). 역할 세션은 규칙 변경 알림을 받는다 |

### 0.13.0 → 0.13.1

| 대상 | 해야 할 일 |
|---|---|
| job 뒤에도 남겨 재사용하는 프로세스 (선택) | 에뮬레이터·서버처럼 job이 끝난 뒤에도 살아야 하는 것은 task에서 `orai job detach -- <명령>`으로 띄운다. 그냥 띄우면 실행 자리를 쥐어 다음 job이 기다린다. 이미 쓰던 `3>&-` 우회도 그대로 동작하지만 fd 번호에 기대므로 바꾼다 |
| `job.json`·`orai job … --json`의 시작 시각을 읽는 스크립트 | 0.13.0이 쓴 `onStartat`을 읽었다면 `started_at`으로 바꾼다. Orai는 0.13.0 기록도 그대로 읽는다 |

### 0.12.0 → 0.13.0

| 대상 | 해야 할 일 |
|---|---|
| Orai 버전 | 고정하지 않는다. `mise use github:oXpace/orai`로 `mise.toml`을 `latest`로 바꾼다. 이후 올리기는 `orai upgrade` |
| 역할 지침 | `orai setup`이 지침 끝의 Orai 블록을 백업한 뒤 걷어낸다. 역할 지침은 이제 프로젝트 소유이고, 공통 규칙은 AGENTS.md 블록과 스킬, 역할 사실은 세션 시작 문구에 있다. 바뀐 지침을 커밋한다 |
| 역할 작업 폴더 | 자기 worktree가 없는 역할은 `orai setup`이 브랜치 `orai/<역할>`로 만든다. 이미 손으로 만든 worktree는 그대로 쓴다 |
| Orai 스킬 | `orai setup`이 스킬을 새 구성(`SKILL.md`, `references/messages.md`·`roles.md`·`search.md`·`diagnosis.md`, `agents/openai.yaml`)으로 바꾸고, 예전 `references/workflow.md`와 `openspec-license.txt`를 백업으로 옮긴다. 바뀐 파일을 커밋한다 |
| OpenSpec 스킬 | `orai setup`이 이 컴퓨터에 OpenSpec 스킬이 없으면 `openspec init --tools claude,codex --scope global`을 실행한다(`~/.claude/skills`, `~/.agents/skills`). 스펙 단계는 이제 OpenSpec 스킬이 안내한다. OpenSpec을 올린 뒤에는 프로젝트 밖에서 `openspec update`로 스킬을 갱신한다 |
| `openspec/config.yaml` | `orai setup`이 끝에 Orai lifecycle 블록(`orai-report`, 보관 전 문서 확인 `orai-docs`)을 더한다. 파일에 자기 `lifecycle:`이 있으면 더하지 않고 알린다. 아래 "OpenSpec" 절의 동작을 그 아래에 직접 옮겨 적는다 |
| 역할 세션 | 수락 회신은 이제 선택이다. 다시 연 세션부터 새 스킬을 따른다 |
| 문서 낡음 (선택) | 코드와 문서의 대응을 `orai.toml`의 `[docs.owners]`에 적으면 doctor와 OpenSpec 보관 전에 낡았을 수 있는 문서를 알린다(아래 "문서 낡음") |
| job (선택) | 레인·요약은 `orai.toml`의 `[jobs]`(`orai job --help`). 적지 않으면 예전처럼 프로젝트에 하나씩 돈다. 프로젝트 자체 실행 큐를 쓰고 있었다면 레인·`orai job cancel`로 옮길 수 있다 |

### 0.11.0 → 0.12.0

| 대상 | 해야 할 일 |
|---|---|
| Codex 역할 | 이제 `-c` 대신 `.codex/config.toml`의 Orai 블록으로 설정한다. 처음 실행하면 Codex가 `/hooks`에서 "Orai session context" hook 검토를 한 번 묻는다. 신뢰해야 대화가 기록되고 알림이 온다(`orai doctor`의 `hook.codex`). 저장소가 `.codex/config.toml`을 추적하면 실행이 멈추므로 추적을 끊고 무시 목록에 넣는다. 프로젝트를 Codex에서 신뢰하지 않으면 이 파일을 읽지 않는다 |
| 역할 이름 `handoff` | `orai handoff`가 생겨 예약어가 됐다. 그 이름의 역할이 있으면 새 이름으로 바꾼 뒤 `orai role rename handoff <새 이름>` |
| 역할 세션 | `orai setup`으로 스킬과 역할 블록을 갱신한다. 실행 중인 역할은 규칙이 바뀌었다는 passive 메시지를 한 번 받는다. 새 시작 문구와 `-c` 없는 Codex 실행은 다시 연 세션부터 적용된다 |
| OpenSpec 스킬 | 이제 doctor와 setup이 겹침으로 알리지 않는다. OpenSpec 단계는 OpenSpec 스킬이 맡고, 역할 세션은 그 스킬의 질문을 Orai 메시지로 보낸다(역할 블록) |
| 스크립트 | 형식은 고정하지 않는다. `inbox` 글 출력에 `닫기:` 줄이 생겼고, `orai trace --json`은 못 찾으면 `searched`를 싣는다 |

### 0.10.1 → 0.11.0

| 대상 | 해야 할 일 |
|---|---|
| 역할 이름 `trace` | `orai trace`가 생겨 예약어가 됐다. 그 이름의 역할이 있으면 `orai.toml`을 읽지 못하고 `orai doctor`·`orai setup`이 알린다. 새 이름을 정해 `orai.toml`(또는 `orai.local.toml`)을 고친 뒤 `orai role rename trace <새 이름>` |
| 역할 세션 | `orai setup`으로 스킬을 갱신하고 실행 중인 역할을 다시 연다. 새 작업 흐름(턴을 끝내기 전 `orai inbox --open` 확인, 수락만 하고 끝내지 않기)과 세션 문맥의 `답할 요청 N건` 줄은 다시 연 세션부터 적용된다 |
| `orai doctor` 종료 코드 | `hook.codex`(Codex hook을 신뢰하지 않음)와 `guide.<역할>`(역할 지침이 추적 브랜치보다 뒤처짐·로컬 수정)이 degraded가 될 수 있어, 전에 깨끗하던 doctor가 종료 코드 1이 될 수 있다. `hook.codex`는 다음에 Codex 역할을 열 때 `/hooks`에서 신뢰하고, `guide.<역할>`은 `git pull` 또는 로컬 수정을 정리한다. 지침 비교는 마지막 fetch 기준이며 Orai는 fetch하지 않는다. 상태 파일이 있는 Codex 역할이 있으면 doctor가 `codex app-server`를 최대 5초 띄운다 |
| user 데스크톱 알림 | 역할이 실행 중이면 `user` 메일함 도착을 데스크톱에 알린다. macOS는 처음에 `osascript`(스크립트 편집기) 알림 허용을 물을 수 있고, 거부하면 알림이 뜨지 않는다(시스템 설정 → 알림). Linux는 `notify-send`가 있어야 한다. 끄는 설정은 없다 |
| 스크립트에서 `send`·`todo` | 여러 받는 사람 가운데 일부에게만 배달되면 이제 종료 코드 1과 `delivery`(`--json`)를 낸다. 성공(0)만 보던 스크립트는 확인한다 |
| `orai trace`의 알림 단계 | 알린 기록(`.orai/roles/<역할>.notified.jsonl`)은 0.11.0으로 실행한 역할이 알린 것부터 남는다. 그 전 메시지에 알림 근거가 없는 것은 정상이다 |
| 내릴 때 | `--follow-up` 타이머(메일함 `follow-ups/`)와 `settled-through` 표식은 0.10.x가 처리하지 않는다. 내리면 타이머가 알리지 않고, 표식으로 닫은 요청이 `--open`에 다시 보인다 |

### 0.10.0 → 0.10.1

| 대상 | 해야 할 일 |
|---|---|
| 쌓인 열린 요청 | 0.10.0에서 `orai inbox --open`에 잡힌 지난 요청(다른 경로로 끝낸 것)은 `orai inbox --close --before <날짜|14d> --dry-run`으로 대상과 건수를 본 뒤 `--dry-run` 없이 닫는다. 보낸 요청은 `--sent`를 붙인다. 닫은 표시는 이 컴퓨터에만 남고 아무에게도 메시지가 가지 않는다 |
| 역할 세션 | `orai setup`으로 스킬을 갱신한 뒤 역할을 다시 열면 새 "요청 닫기" 절을 따른다 |

### 0.9.x → 0.10.0

| 대상 | 해야 할 일 |
|---|---|
| Codex 역할 | hook 명령이 `command -v orai >/dev/null 2>&1 \|\| exit 0; exec orai _capture`로 바뀌어 올린 뒤 처음 열 때 한 번 다시 신뢰한다(`/hooks`). 이 명령에는 버전도 프로젝트 경로도 없으므로 이후 업그레이드나 다른 프로젝트에서는 다시 묻지 않는다 |
| 역할을 실행하는 터미널 | hook이 PATH의 `orai`를 실행하므로, 역할을 여는 셸의 PATH에 `orai`가 있어야 한다(`mise activate` 또는 설치 폴더). 없으면 `orai <역할>`이 시작하지 않고 알린다 |
| 역할 지침 | `setup` 뒤 `.agents/.gitignore`의 `/roles/` 블록이 비고 지침이 untracked로 보인다. 컴퓨터마다 내용이 달랐다면 팀이 맞춘 뒤 커밋한다(`setup`이 `git add` 명령을 알린다). 계속 컴퓨터마다 두려면 그 역할을 `orai.local.toml`로 옮긴다 |
| `[integrations.codegraph] telemetry` | 새 선택 키다. 넣으면 0.9.x가 그 `orai.toml`을 읽지 못한다 |

### 0.8.x → 0.9.0

- 공통 절차(`orai setup`)만 하면 된다. 역할 지침의 Orai 블록이 갱신된다.
- 리더를 지침 블록으로 관리하려면 `orai.toml`에 `leader = "<역할 또는 user>"`를 더하고 `orai setup`을 실행한다(`orai doctor`의 `guidance`가 안내한다). 이 키를 넣으면 0.8.x로 내릴 때 그 파일을 읽지 못한다.

### 0.8.0 → 0.8.1

- 0.8.0의 `orai code init`으로 그래프를 복사한 worktree의 `.codegraph/`에 `writer.pid`나 `daemon.pid`가 있으면, 그 worktree의 역할 세션을 끝낸 뒤 두 파일을 지우고 다시 연다. 원본 서버의 파일이라 그대로 두면 그 worktree의 그래프가 고친 코드를 따라가지 않는다.
- 그 밖에는 공통 절차만 하면 된다.

### 0.7.x → 0.8.0

- `job`, `todo`, `review`, `role`이 예약어가 됐다. 역할 이름이 그중 하나면 `orai.toml`에서 이름을 바꾼다(메일함과 대화는 옛 이름에 남는다).
- 그 밖에는 공통 절차(`orai setup`)만 하면 된다.

### 0.6.0 → 0.7.0

0.3 이하에서는 바로 올릴 수 없다([0.3 이하에서 올릴 때](#03-이하에서-올릴-때)).

| 대상 | 해야 할 일 |
|---|---|
| `search`, `read`, `code`, `openspec`이라는 이름의 역할 | 올리기 전에 `orai.toml`(또는 `orai.local.toml`)에서 이름을 바꾼다. 남아 있으면 모든 명령이 설정을 거부한다 |
| `todo` 답장의 kind를 읽는 스크립트 | 기본값이 `todo`에서 `status`로 바뀌었다. 이전처럼 보내려면 `--kind todo`를 붙인다 |
| `orai inbox`·`send`·`reply`·`status`의 출력을 읽는 스크립트 | 기본 출력이 JSON에서 글로 바뀌었다. 이전 JSON은 `--json`을 붙이면 그대로 나온다(`send`·`reply` 결과에 `kind`가 더해졌다). 읽을 수 없는 메시지는 `dlq/new`로 옮겨지고 `dead_lettered`에, receipt 쓰기 실패는 `receipt_error`에 나온다 |
| Codex 역할 | 올린 뒤 처음 열 때 hook을 다시 신뢰한다(`/hooks`). 실행 파일 경로에 버전이 들어 있고 0.7.0부터 hook이 `clear`에도 실행되므로 0.6.0에서 한 신뢰가 무효가 된다. 건너뛰면 세션 ID 수집과 알림이 되지 않는다 |
| `orai <역할>`의 실행 안내나 `orai status`를 읽는 스크립트 | 실행 안내는 stdout에서 stderr로 옮기고 문구가 바뀌었다. `orai status`에 붙인 인자는 이제 역할 이름으로 읽어, 없는 이름이면 종료 코드 2다 |
| 전역에 등록한 `codegraph` MCP | 그대로 둔다. 그래프가 있는 역할 세션에는 Orai가 같은 이름으로 그 작업 폴더의 서버를 넘긴다 |
| QMD 색인을 쓰던 컴퓨터 | 없다. 색인(`.orai/shelf`)이 있으면 QMD를 계속 쓰고, 0.7.1부터 doctor가 `shelf.engine`으로 그 사실을 알린다. 팀 전체가 QMD를 쓰려면 `engine = "qmd"`를, 끄려면 `engine = "builtin"`을 `[integrations.shelf]`에 적는다(끈 뒤 `orai shelf stop`) |
| QMD 색인이 없는 컴퓨터와 새 checkout | 내장 키워드 검색이 쓰인다. `orai shelf init`은 `engine = "qmd"`를 적어야 동작하고, MCP `shelf`와 `mcp__shelf__*` 도구는 없다 |
| `orai search`의 종료 코드와 `docs` 상태 줄을 읽는 스크립트 | 내장 검색은 `built-in keyword search`와 종료 코드 0이다. `keyword scan`과 1은 QMD를 켰는데 답하지 못했을 때만 나온다 |
| Intel Mac | 0.7.0부터 바이너리가 없어 `mise use github:oXpace/orai@0.7.0`이 실패한다. 0.6.0에 머물거나 Apple Silicon Mac·Linux로 옮긴다 |
| 역할 지침(`.agents/roles/*.md`) | `orai setup`이 끝에 Orai 블록(협업 수칙, 메시지 kind)을 더한다. 원본은 `.orai/backups/`에 남는다. 블록과 겹치는 기존 "협업" 절은 지워도 된다 |
| 새로 만든 `orai.toml` | 0.7.1부터 `engine = "builtin"`이 적혀 있어 0.6.0 이하가 읽지 못한다. 같은 저장소의 사람이 모두 0.7 이상을 쓴다 |
| 0.6.0으로 되돌릴 때 | `orai.toml`과 `orai.local.toml`에서 `[integrations.openspec]`과 `engine = "builtin"`을 먼저 지운다. 0.6.0은 둘 다 거부한다 |

#### 통합 검색과 코드 그래프

`orai setup`이 `AGENTS.md`의 Orai 블록과 스킬을 바꾼다. 에이전트가 쓰는 명령이 `orai search`, `orai read`, `orai inbox`, `orai send`, `orai reply`로 바뀌고, `orai msg …`는 같은 명령으로 계속 동작한다. 코드 그래프를 쓰는 프로젝트는 `orai code init`으로 역할 worktree의 그래프를 만든다. 실행 중인 역할 세션은 끝낸 뒤 다시 열어야 문서 자동 sync와 `codegraph` 서버가 붙는다.

#### 기존 프로젝트에서 OpenSpec 연동 켜기

새 `orai.toml`에는 `[integrations.openspec]`과 shelf 묶음 `specs`가 들어 있다. `setup`은 기존 `orai.toml`을 고치지 않으므로, 이미 있는 프로젝트는 아래를 직접 넣는다. 이 표를 읽지 못하는 이전 Orai는 `orai.toml`을 거부하므로 같은 저장소를 쓰는 사람 모두 새 버전으로 올린 뒤 넣는다.

```toml
[integrations.shelf]
collections = { docs = "docs", specs = "openspec/specs" }   # 기존 묶음에 specs를 더한다

[integrations.shelf.context]
"openspec/specs" = "OpenSpec 스펙: 기능별 요구(SHALL)와 시나리오(WHEN/THEN). 구현과 테스트의 기준"

[integrations.openspec]
```

그다음 `orai setup`을 실행하면 `openspec/config.yaml`(테스트 우선 시작 규칙, 이미 있으면 건드리지 않는다)을 만들고 `openspec init --tools claude,codex --scope global`을 실행한다(OpenSpec 스킬은 사용자 폴더에 한 번 깔리고 프로젝트에는 들어가지 않는다. `openspec/changes`가 이미 있고 스킬도 있으면 실행하지 않는다). QMD를 쓰면 `orai shelf stop && orai shelf refresh`로 새 묶음을 등록한다(내장 검색은 할 일이 없다). OpenSpec을 이미 쓰던 프로젝트는 기존 `openspec/`과 `config.yaml`이 그대로 남는다. 작업 흐름은 Orai 스킬이 안내한다. 프로젝트에 커밋해 둔 `openspec-*` 스킬은 그대로 쓰고, 이때는 전역 스킬을 깔지 않는다.

### 0.5.x → 0.6.0

`orai setup`이 `AGENTS.md`의 Orai 블록과 스킬을 새 구성으로 바꾼다. 블록은 진입점만 남고, 실행법은 스킬(`SKILL.md`)과 참조 문서(`references/search.md`, `references/diagnosis.md`)로 옮겨졌다. 새 파일은 커밋한다.

| 대상 | 해야 할 일 |
|---|---|
| `AGENTS.md`의 Orai 블록, `.agents/skills/orai/` | 없다. `setup`이 바꾸고 원본을 `.orai/backups/`에 둔다 |
| 이미 만들어진 역할 지침 | `setup`은 고치지 않는다. 메시지 명령을 적어 둔 문장은 그대로 동작한다. 줄이려면 "메시지 실행법은 `.agents/skills/orai/SKILL.md`에 있다" 한 줄로 바꾼다 |
| 프로젝트 지침에 옮겨 적은 예전 블록의 문장 | 블록 밖 내용은 `setup`이 건드리지 않는다. 중복이면 직접 지운다 |
| `--preset pm-staff` | 그대로 동작한다. `--preset manager-engineer:manager=pm,engineer=staff`와 같다 |
| 실행 중인 역할 세션 | 끝낸 뒤 `orai <역할>`로 다시 연다. 시작 프롬프트가 스킬을 "Orai 사용법"으로 가리킨다 |

### 0.5.0 → 0.5.1

문서를 고친 뒤의 갱신 명령이 `orai shelf stop && orai shelf refresh`에서 `orai shelf sync`로 바뀌었다. 0.5.0까지의 안내는 문서를 고칠 때마다 서버를 다시 시작하게 했고, 그때마다 연결된 세션의 shelf 연결이 끊겼다. `orai setup`이 `AGENTS.md` 블록의 안내를 새 명령으로 바꾼다. 프로젝트 지침이나 스크립트에 예전 명령을 직접 적어 두었다면 고친다. `refresh`는 그대로 있고 `collections`를 바꿨을 때만 쓴다.

### 0.4.x → 0.5.0

반드시 해야 할 일은 없다. `orai setup`이 `AGENTS.md`의 Orai 블록과 `.gitignore` 블록을 새 내용으로 바꾼다.

| 대상 | 해야 할 일 |
|---|---|
| 컴퓨터마다 다른 설정(역할의 모델, 포트, 나만 쓰는 역할) | 새 기능이다. `orai.toml` 옆에 `orai.local.toml`을 만들어 적는다([공유 설정과 로컬 설정](#공유-설정과-로컬-설정)). 만들지 않으면 지금과 똑같이 동작한다. `orai setup`이 `.gitignore` 블록에 이 파일을 더한다 |
| `orai.toml`에 개인 값이 섞여 있을 때 | 옮기는 일은 직접 한다. 예를 들어 `[roles.pm]`의 `model`·`effort` 줄을 `orai.local.toml`의 `[roles.pm]`으로 옮긴다. 공유 기본값으로 남겨 두고 로컬에서 덮어써도 된다. Orai가 값을 자동으로 옮기지 않으므로 동작이 저절로 바뀌지 않는다 |
| 역할을 쓰지 않는 컴퓨터의 `orai doctor` | 이 컴퓨터에서 한 번도 시작하지 않았고 작업 폴더도 없는 역할은 문제로 세지 않고 선택 항목(`-`)으로 나온다. 전에는 degraded였다 |
| `orai status`를 읽는 스크립트 | 역할마다 `worktree`, `model`, `effort`, `local`이 추가됐다. 있던 필드는 그대로다 |
| 폴더별 설명(context)을 쓰고 싶을 때 | 새 기능이다. `orai.toml`에 `[integrations.shelf.context]`를 적고 `orai shelf recover`를 실행한다([폴더에 설명 달기](#폴더에-설명-달기-context)) |
| `qmd context add`로 직접 넣어 둔 설명이 있을 때 | 표를 적지 않는 동안에는 그대로 남는다. 표를 적으면 색인의 설명은 표와 같아지므로, 남길 설명을 먼저 `orai.toml`에 옮겨 적는다. 표에 없는 설명은 다음 `recover`·`refresh`가 본문을 출력한 뒤 지운다 |
| `orai doctor --json`을 읽는 스크립트 | 설명을 선언한 프로젝트에 `shelf.context` 항목이 추가된다. 로컬 파일이 있으면 `project.detail.local`(`file`, `keys`)이 추가된다. 시작한 적 없는 역할의 `role.<이름>`은 `degraded`가 아니라 `not-configured`다 |

### 0.3 이하에서 올릴 때

0.7.0부터 0.3 이하의 형식을 읽거나 옮기는 경로가 없다. 0.3 이하의 프로젝트는 먼저 0.6.0으로 올려 [0.6.0의 마이그레이션 안내](https://github.com/oXpace/orai/blob/0.6.0/docs/operations.md#버전-올리기와-마이그레이션)를 따른 뒤 0.7.0 이상으로 올린다. 바로 올리면 다음처럼 멈춘다.

| 남아 있는 것 | 0.7.0의 동작 |
|---|---|
| `orai.toml`의 `schema = 1`, `[integrations.wiki]` | 모든 명령이 읽기를 거부하고 고칠 두 줄을 알려 준다(`orai doctor`는 `project` blocked). Orai는 본문을 대신 고치지 않는다 |
| 색인 폴더 `.orai/wiki/` | 옮기지 않는다. shelf는 처음 준비하는 것처럼 보이고 `orai shelf init`이 색인을 새로 만든다. 예전 서버가 같은 포트를 쓰고 있으면 0.6.0의 `orai shelf recover`로 먼저 옮긴다 |
| 예전 명령 이름(`orai wiki`, `orai qmd`, `orai init`) | 새 이름을 안내하지 않고 역할 이름으로 해석돼 종료 코드 2로 끝난다. 이 이름들은 계속 예약어라 역할 이름으로 쓸 수 없다 |
| `mise.toml`의 `pypi:oXpace/orai`(0.1.0) | Orai 설치로 보지 않는다. `mise use github:oXpace/orai`로 바꾼다 |

## 프로젝트 준비 (`orai setup`)

```sh
orai setup                        # 역할 없이 준비 (여러 번 실행해도 안전)
orai setup --role lead=codex --role dev=claude   # 역할을 정해 준비
orai setup --role reviewer=claude # 기존 프로젝트에 역할 추가
orai setup --preset manager-engineer   # --role manager=codex --role engineer=claude 의 줄임
orai setup --preset manager-engineer:manager=pm,engineer=staff   # 같은 구성을 원하는 역할 이름으로
orai setup --dry-run              # 바꿀 내용만 출력
orai setup --no-tools             # 파일만 준비 (OpenSpec·shelf 서버·코드 그래프 생략, CI 등)
orai setup --branch <이름>        # 새 저장소의 기본 브랜치 (기본 trunk)
orai setup --backups              # setup이 바꾼 실행 목록
orai setup --restore <시각>       # 그 실행 되돌리기 (--dry-run이면 계획만)
orai setup --apply <ID>[,<ID>…]   # doctor가 알린 정리 항목을 묻지 않고 적용 (--dry-run이면 계획만, 사용자 폴더 항목은 --user-scope)
orai setup --help                 # 옵션과 예시
```

**터미널에서 실행하면 묻는다.** 사람이 터미널에서 `orai setup`을 실행하면(CI, 역할 세션, `--dry-run`, `--no-interactive`가 아닐 때) 먼저 번호를 고르는 질문을 차례로 한다: `mise.toml`에 Orai 더하기(latest), 역할 추가(선언된 역할이 없을 때), 문서 검색 엔진 바꾸기, 없는 `[integrations.openspec]`·`[integrations.codegraph]` 더하기, 겹치는 외부 지침(AMQ 스킬, CodeGraph 블록·hook) 걷어내기, 예전 버전이 남긴 흔적 정리. 기본값은 추천 변경이다(Orai·연동 표 더하기, 프로젝트 안 겹침 걷어내기, 흔적 적용). 사용자 폴더(`~/.claude`, `~/.agents` 등)의 항목은 다른 프로젝트에도 영향이 있어 기본이 "남기기"다. 다 답하면 할 일 전체를 한 번 보여 주고 진행·다시 고르기·취소를 묻는다. 진행 전에는 아무것도 바꾸지 않는다. **터미널이 없으면**(에이전트, CI, 역할 세션) 묻지 않고 모든 기본값을 적용한다. 그래서 두 모드의 결과가 같다(2026-12-13 결정). 터미널이 아닌데 `--interactive`를 붙이면 종료 코드 2로 거부한다. 질문하는 동안 `orai.toml`이나 `orai.local.toml`이 바뀌면 아무것도 바꾸지 않고 종료 코드 1로 멈춘다. 다시 실행한다.

**엔진 바꾸기.** 대화형 setup의 엔진 질문에서 바꾸고 "이 컴퓨터만"(`orai.local.toml`, 기본) 또는 "프로젝트 전체"(`orai.toml`)를 고른다. 고른 파일의 `[integrations.shelf]`에 `engine` 한 줄만 쓴다. QMD로 바꾸면 같은 실행의 shelf 단계가 색인과 서버를 준비하고, 내장 검색으로 바꾸면 이 프로젝트의 QMD 서버를 멈춘다. 색인(`.orai/shelf`)은 남겨 두며, 쓰지 않는 색인은 다음 setup이 흔적으로 묻는다.

**되돌리기.** setup이 무언가를 바꾼 실행은 모두 `.orai/backups/<시각>/`에 원본과 `manifest.json`을 남긴다. `orai setup --backups`가 실행 목록(시각, 바뀐 경로, 되돌릴 수 있는지)을, `orai setup --restore <시각>`이 그 실행을 거꾸로 되돌린다(`--dry-run`이면 계획만). 되돌리기 직전 상태도 새 실행으로 남아 되돌리기를 다시 되돌릴 수 있다. 중간에 실패하면 그때까지 되돌린 것도 같은 방식으로 남고, 출력에 그 시각이 나온다. setup 뒤에 고친 파일과 자리가 바뀐 항목은 건너뛰고 알리며 종료 코드 1이다. 서버 정지 같은 명령은 되돌리지 않는다. Orai 고정을 되돌린 뒤에는 `mise install`이 필요할 수 있다. 0.9 이전 백업 폴더는 기록이 없어 목록에 "not restorable"과 폴더 경로로 나오고, 손으로 복사해 되돌린다. 사용자 폴더 항목의 백업도 이 프로젝트의 `.orai/backups/`에 있으므로 그 프로젝트를 지우면 되돌릴 수 없다. 오래된 백업은 자동으로 지우지 않는다.

**역할 정하기.** `--role 이름=provider[:작업폴더]`를 역할마다 붙인다. provider는 `codex` 또는 `claude`다.

- 이름은 소문자로 시작하는 영숫자·하이픈이며 명령 이름(`setup`, `run`, `user` 등)은 쓸 수 없다.
- 작업 폴더를 생략하면 프로젝트의 첫 역할은 프로젝트 폴더(`.`)를, 그다음 역할부터는 `.worktrees/<이름>`을 쓴다. 직접 정하려면 `--role dev=claude:../app-dev`처럼 적는다. `:.`은 프로젝트 폴더를 함께 쓴다.
- 새 역할마다 `orai.toml`에 `[roles.<이름>]`과 메일함이 생긴다. 역할 지침은 프로젝트가 쓴다: 필요하면 파일을 만들고 `guide = "<경로>"`를 적는다. `--preset manager-engineer`는 예시 지침을 한 번 만든다. Orai는 역할 지침에 쓰지 않는다. 역할 이름, 다른 역할, 리더, 작업 폴더는 세션 시작 문구가 알리고, 모든 역할이 지킬 규칙은 AGENTS.md의 Orai 블록과 스킬에 있다.
- 이미 `orai.toml`이 있으면 새 역할의 표만 파일 끝에 덧붙인다. 원본은 `.orai/backups/`에 남는다. 이미 선언된 역할은 그대로 두고, provider가 다르면 충돌로 보고한 뒤 아무것도 바꾸지 않는다.
- 세션을 열 때의 공통 단계(지침 읽기, Claude 역할의 `channel_ready`, 인계와 메시지 확인)는 세션 문구가 가리키는 `$orai` 스킬의 "세션 시작" 절에 있다. 일부 역할에만 필요한 단계는 역할 지침의 "세션 시작" 절에 둔다. 이 절은 프로젝트가 쓴다. provider를 바꿀 때 따로 할 일은 없다(스킬이 Claude 역할에만 `channel_ready`를 부르게 한다).
- 역할 지침(`.agents/roles/`)은 0.10.0부터 저장소로 공유한다. `setup`은 지침을 git에서 빼지 않고, 아직 커밋하지 않은 공유 역할 지침이 있으면 `git add <경로>` 명령을 알린다(커밋은 사람이 한다). `orai.local.toml`에만 선언한 역할의 지침은 `.git/info/exclude`의 Orai 블록으로 뺀다. 0.9 이전에 만든 프로젝트는 `setup` 뒤 `.agents/.gitignore`의 `/roles/` 블록이 비고 지침이 untracked로 보인다. 컴퓨터마다 내용이 달랐다면 먼저 커밋하는 쪽의 내용이 공유본이 되므로, 커밋 전에 팀이 내용을 맞춘다. 지침을 계속 컴퓨터마다 두려면 그 역할을 `orai.local.toml`로 옮긴다.
- 역할 이름을 바꾸거나 역할을 없앨 때는 `orai.toml`의 `[roles.<이름>]` 표를 직접 고치거나 지운 뒤 `orai setup`을 실행한다. 새 이름의 메일함이 만들어진다. 예전 이름의 메일함과 지침 파일, 저장된 대화는 지우지 않는다. `orai doctor`가 `roles.leftover`로 남은 것과 받지 않은 메시지 수, 그 메시지가 있는 `inbox/new` 폴더, 지울 `rm -r` 명령을 알려 준다. 받지 않은 메시지나 저장된 대화가 있으면 degraded이고, 비어 있으면 정보(Optional)로만 나온다. 필요한 메시지를 읽은 뒤 직접 정리한다. 이름을 바꾼 역할은 새 대화로 시작한다. 프리셋으로 만든 프로젝트도 이 방법으로 원하는 구성으로 바꾼다.
- 별도 작업 폴더를 쓰는 역할은 `setup`이 git worktree로 만든다(대화형·비대화형 같음). 브랜치는 `orai/<이름>`: 로컬 브랜치가 있으면 그것, `origin/orai/<이름>`이 있으면 그것을 추적, 둘 다 없으면 HEAD에서 새로. 첫 커밋 전이면 만들지 않고 알리며, 커밋 뒤 `orai setup`이 만든다. 추가한 worktree는 백업 실행에 남아 `orai setup --restore`가 되돌린다(변경이 없을 때만, 브랜치는 남긴다). 이 컴퓨터에서 한 번도 시작하지 않은 역할은 선택 항목으로, 시작한 적이 있는데 폴더가 없어진 역할은 문제로 나온다.
- 이 컴퓨터에서만 쓸 역할은 `--local`을 붙인다. `orai.toml` 대신 `orai.local.toml`에 선언된다([공유 설정과 로컬 설정](#공유-설정과-로컬-설정)).

### 걷어내기 (`orai setup --uninstall`)

```sh
orai setup --uninstall --dry-run     # 걷어낼 것 미리 보기
orai setup --uninstall               # 걷어내기 (한 백업 실행, --restore로 되돌림)
orai setup --uninstall --purge       # 메일함과 로컬 상태(저장된 대화, 로그, QMD 색인)까지
```

setup의 반대다. Orai 스킬과 Claude 링크, AGENTS.md·`.gitignore`·`.git/info/exclude`·`openspec/config.yaml`·`.codex/config.toml`의 Orai 블록, AGENTS.md만 가져오는 CLAUDE.md, 역할 worktree의 `.miserc.local.toml`을 걷어낸다. `orai.toml`, 역할 지침, 역할 worktree, 전역 mise 설정의 도구는 남는다(다른 프로젝트도 쓴다). 실행 중인 역할이 있으면 거부한다. 다시 쓰려면 `orai setup`.

### 역할 mise 환경

역할마다 다른 환경 변수·도구·task는 mise 환경으로 둔다. 환경 이름은 역할 이름이다.

| 파일 | 누가 | 내용 |
|---|---|---|
| `mise.<역할>.toml` | 팀(커밋) | `[env]`, `[tools]`, `[tasks]`. `mise set --env <역할> KEY=VALUE`, `mise use --env <역할> node@24`로 고친다 |
| `mise.<역할>.local.toml` | 이 컴퓨터(커밋 안 함) | 키·경로처럼 컴퓨터마다 다른 값 |
| `<역할 worktree>/.miserc.local.toml` | Orai(`setup`) | `env = ["<역할>"]`. 그 worktree 안의 셸·`mise run`(`orai job`)·hook-env가 역할 환경을 고른다. 사용자가 둔 다른 환경은 앞에 남는다 |

- **역할 세션**: `orai <역할>`은 `MISE_ENV`를 호출 셸의 목록(역할 이름은 뺀다)과 역할 이름으로 다시 쓰고, 작업 폴더에서 `mise env --json`의 값을 provider 환경에 넣는다. Claude 역할은 SessionStart hook이 `$CLAUDE_ENV_FILE`에 `eval "$(mise hook-env -s bash)"`를 적어 Bash 도구가 cd를 따라 같은 값을 받는다. Codex는 provider 환경을 셸 명령에 넘긴다.
- **프로젝트 폴더를 쓰는 역할**(`worktree = "."`)은 선택 파일을 두지 않는다(main의 모든 셸이 역할 값을 받게 되므로). 역할 세션에서만 받는다.
- **신원 변수**: `ORAI_*`·`AM_*`·`AMQ_*`는 Orai가 실행마다 넣는다. 역할 환경 파일에 두면 doctor가 알리고, Orai 값이 이긴다.
- **git 이름**: 역할 세션의 커밋은 작성자와 커미터 이름이 `<이름> (<역할>)`로 남는다. email은 그대로라 GitHub 계정 연결이 유지된다. 다른 이름을 쓰려면 `mise.<역할>.toml`에 `GIT_AUTHOR_NAME`·`GIT_COMMITTER_NAME`을 둔다. 프로젝트의 `mise.toml`이나 사용자 mise 설정이 이 변수를 정해도 그 값이 이기므로 역할이 붙지 않는다. 커밋이나 태그를 항상 GPG로 서명하면서 `user.signingkey`가 없으면 git이 커미터 이름으로 키를 찾으므로 작성자 이름만 바꾼다. `git commit -S`로만 서명한다면 `user.signingkey`를 정해 둔다.
- **신뢰**: main checkout에서 `mise trust` 한 번이면 같은 저장소의 worktree도 신뢰된다. 신뢰가 없거나 `MISE_PARANOID`면 mise가 멈추므로, 역할은 경고와 함께 시작하고 `orai doctor`의 `role.<역할>.env`가 고칠 명령을 보인다. Orai가 부르는 mise에는 `MISE_YES`를 넘기지 않는다(대신 신뢰하지 않는다).
- **겹침**: 같은 이름의 환경은 사용자 설정(`~/.config/mise/config.<역할>.toml`), 시스템 설정, 프로젝트 위 폴더의 `mise.<역할>.toml`에서도 읽힌다. 역할 이름이 플랫폼 이름(`macos`, `linux-arm64` 등)이면 mise의 플랫폼 파일과 섞인다. doctor는 막지 않고 알리기만 한다.
- **이름 바꾸기·지우기**: `orai role rename`은 `mise.<옛 이름>.toml`·`.local.toml`을 새 이름으로 옮기고, `orai role remove`는 보관한다. 선택 파일은 다음 `orai setup`이 맞춘다.

### 공유 설정과 로컬 설정

| 파일 | 담는 것 | 커밋 |
|---|---|---|
| `orai.toml` | 프로젝트가 공유하는 설정: 묶음, 폴더 설명, CodeGraph 사용 여부, 팀이 정한 역할과 그 기본값 | 한다 |
| `orai.local.toml` | 이 컴퓨터만의 설정. `orai.toml` 옆(main checkout)에 둔다. 없어도 된다 | 안 한다 |

로컬 파일은 공유 파일 위에 키 단위로 겹친다. 값은 공유 값을 대신하고, 로컬에만 있는 역할·묶음·설명은 더해진다.

```toml
# orai.toml (공유)
[roles.pm]
provider = "codex"
worktree = "."
guide = ".agents/management/PM.md"   # model이 없으면 provider 기본값

[roles.dev]
provider = "claude"
worktree = ".worktrees/dev"
model = "opus"                 # 팀 기본값. 버전 없는 별칭은 최신 Opus를 따라간다

[integrations.shelf]
collections = { docs = "docs" }
port = 18338
```

```toml
# orai.local.toml (이 컴퓨터)
[roles.dev]
model = "sonnet"               # dev의 모델만 바뀐다. provider와 작업 폴더는 공유 값 그대로
effort = "high"

[roles.scratch]                # 이 컴퓨터에만 있는 역할
provider = "claude"
worktree = ".worktrees/scratch"

[integrations.shelf]
port = 18401                   # 이 컴퓨터에서 포트가 겹칠 때
```

- **우선순위**: 로컬이 이긴다. 표(`[roles.dev]`, `[integrations.shelf.collections]` 등)는 같은 이름의 표와 합치고, 그 밖의 값은 목록도 통째로 대신한다.
- **경로**: 어느 파일에 적든 프로젝트 폴더 기준이다.
- **정할 수 있는 것**: `leader`, `roles`, `integrations`, `jobs`. `schema`, `name`, `session`은 프로젝트 ID, 색인 이름, 메일함 경로가 여기서 나오고 `[docs]`는 프로젝트가 함께 쓰므로 정할 수 없다.
- **지우기**: 로컬 파일로 공유 선언을 지우거나 끌 수는 없다. 더하거나 바꾸기만 한다. 쓰지 않는 역할은 그대로 둬도 `orai doctor`가 문제로 세지 않는다.
- **오류**: `orai.toml`은 혼자서도 유효해야 한다. 겹친 결과가 잘못되면 명령이 설정 오류(종료 코드 2)로 멈추고 `orai.local.toml`을 짚는다. 조용히 무시하지 않는다.
- **적용 값 확인**: `orai doctor`의 `project` 항목이 로컬 파일이 정한 키를 나열한다. `orai status`는 역할마다 적용 중인 `provider`, `worktree`, `model`, `effort`와, 그중 로컬 파일이 정한 것(`local`)을 보여 준다. `orai <역할> --dry-run`은 실제 실행 명령을 보여 준다.
- **setup**: `orai.local.toml`을 만들거나 고치지 않는다. `orai setup --role 이름=provider --local`일 때만 그 역할을 로컬 파일에 덧붙인다(없으면 만든다). `--local`이 없으면 지금처럼 `orai.toml`에 덧붙인다.
- **Git**: 커밋되는 `.gitignore` 블록은 공유 설정만으로 계산하므로 사람마다 달라지지 않는다. 로컬 설정 때문에 더 무시해야 하는 경로(로컬 역할의 작업 폴더 등)는 `setup`이 `.git/info/exclude`의 Orai 블록에 넣는다. 저장소 최상위가 아닌 프로젝트(모노레포 하위)에서는 넣지 않고 경로를 알려 준다.
- **바꾼 뒤**: `model`·`effort`는 다음 `orai <역할>`부터 적용되고 저장된 대화는 그대로 이어진다. `provider`나 `worktree`를 바꾸면 저장된 대화와 맞지 않아 재개를 거부하므로 `--fresh`로 시작한다(`orai.toml`을 고쳤을 때와 같다). `port`를 로컬에서 바꾸면 커밋된 `.mcp.json`·`.codex/config.toml`의 주소와 어긋난다. `orai doctor`의 `shelf.registration`이 알려 준다. shelf 설정을 바꾼 뒤의 명령은 [shelf](#shelf-문서-검색) 절과 같다.
- **새 checkout**: 로컬 파일 없이 공유 설정 전부가 복구된다. 로컬에만 둔 역할과 개인 값은 그 컴퓨터에만 있다.

대상 폴더는 `--project`로 지정할 수 있다. 지정하지 않으면 현재 저장소의 기존 프로젝트, 없으면 저장소의 main checkout, Git 밖이면 현재 폴더가 대상이다. 저장소 바깥 상위 폴더의 `orai.toml`은 다른 프로젝트로 보고 사용하지 않는다. 모노레포 하위 프로젝트를 처음 만들 때는 `--project`로 지정한다.

`setup`은 먼저 모든 파일 변경의 충돌을 모아 보고한다. 충돌이 하나라도 있으면 아무 파일도 바꾸지 않는다. 적용 순서는 다음과 같다.

1. **Git 저장소**: 저장소 밖이면 `git init -b trunk`로 만든다. 이미 저장소 안이면(모노레포 포함) 건드리지 않는다.
2. **파일**:
   - `orai.toml`: 없으면 만든다. 있으면 검증하고, `--role`로 요청한 새 역할만 덧붙인다. `orai.local.toml`은 읽기만 하고, `--local`로 요청한 역할만 덧붙인다.
   - `AGENTS.md`, `.gitignore`, `.agents/.gitignore`: `orai:begin`/`orai:end` 관리 블록만 추가하거나 교체한다. 블록 밖 내용은 바꾸지 않는다. `AGENTS.md` 블록은 Orai의 목적, 할 일별로 쓰는 도구와 실행법이 있는 스킬 파일, 설정 위치만 담는다. 역할 권한, 완료 기준, 보고·승인 절차는 정하지 않는다. `.agents/.gitignore`는 0.9 이전 버전이 역할 지침을 빼려고 쓴 블록이 있을 때만 빈 블록으로 줄인다(역할 지침은 저장소로 공유한다).
   - `.agents/skills/orai/`: `SKILL.md`(경우별 진입, 받기·보내기·닫기, 묻지 않고 계속하기, OpenSpec과 함께, 찾기, job, 이어받기, 턴 끝 점검), `references/messages.md`(kind·thread·정리), `references/roles.md`(기본 역할 흐름, 받은 메시지별 턴 끝, 멈출 때, 보고 형식), `references/search.md`(문서와 코드 찾기), `references/diagnosis.md`(상태 확인과 복구), `agents/openai.yaml`(Codex 스킬 목록의 이름과 설명). 생성 표식이 있는 파일만 갱신한다. 표식 없이 사용자가 만든 파일이 있으면 충돌로 보고한다. 이전 버전이 만든 `references/workflow.md`·`openspec-license.txt`는 표식이 있으면 백업으로 옮긴다. `.agents/skills/orai`가 심볼릭 링크면(mise `[skills]`가 건 링크 등) 그 안에는 쓰지 않는다. 링크는 다른 프로젝트와 함께 쓰는 캐시를 가리킬 수 있어서다. 그때 setup은 링크에 쓰지 않았다고 안내하고, 스킬 버전은 링크를 건 도구가 맞춘다. `orai doctor`의 `guidance`는 링크를 따라 읽은 스킬이 이 버전과 다르면 degraded와 `mise skills upgrade`·`mise skills sync`를 알린다.
   - `.claude/skills/orai` 심볼릭 링크를 만든다.
   - `CLAUDE.md`: 없을 때만 `@AGENTS.md`로 만든다.
   - 역할 지침: `--preset`으로 더한 역할의 예시 지침만 한 번 만든다. 이전 버전이 지침 끝에 넣은 Orai 블록이 있으면 백업한 뒤 걷어낸다. 그 밖에는 역할 지침을 쓰지 않는다.
   - shelf에 등록한 폴더가 없으면 `docs/README.md` 시작 페이지를 만든다. `openspec/` 아래 폴더에는 시작 페이지 대신 빈 `.gitkeep`을 둔다(OpenSpec이 읽는 폴더다).
   - `[integrations.openspec]`이 있고 `openspec/config.yaml`이 없으면 테스트 우선 시작 규칙으로 만든다. OpenSpec이 이 파일의 `context`, `rules`, `operations`를 모든 워크플로 지시에 넣는다. 이후로는 프로젝트 소유이고, `setup`은 `# orai:begin` 블록만 맞춘다(아래 "OpenSpec"의 lifecycle).
   - `.orai/project.json`을 기록한다.
   - 기존 파일을 바꿀 때는 원본을 `.orai/backups/<시각>/`에 먼저 저장한다.
3. **메일함과 역할 작업 폴더** (역할이 있는 프로젝트): `.agent-mail/<session>`에 역할과 `user`의 메일함을 만든다. 기존 메일함이 있으면 없는 handle만 추가하고 메시지는 건드리지 않는다. 자기 작업 폴더가 없는 역할의 worktree를 만들고, 그 안에 `.miserc.local.toml`(역할 mise 환경 선택)을 둔다. 프로젝트에 mise 설정이 있으면 없는 `mise.<역할>.toml`을 틀로 만든다(커밋한다). `.gitignore` 블록에 `/.agent-mail/`, `/.miserc.local.toml`, 루트 안의 역할 worktree가 추가된다.
4. **도구**: 켠 연동의 도구(OpenSpec, CodeGraph, QMD를 켰으면 QMD) 중 PATH에 없는 것을 `mise use -g`로 설치한다(버전 없음 = latest). 실패한 OpenSpec은 `npm:` backend로 한 번 더 받는다. mise가 없으면 건너뛰고 알린다. 더한 것은 `mise unuse -g <spec>`으로 되돌린다.
5. **OpenSpec**: `openspec` 2.0 이상이 설치돼 있고, `openspec/changes`가 없거나 이 컴퓨터에 OpenSpec 스킬(`~/.claude/skills/openspec`, `~/.agents/skills/openspec`)이 없으면 `openspec init --tools claude,codex --scope global --no-animation --no-copilot-cloud`을 실행한다. `openspec/specs`, `openspec/changes`를 만들고 OpenSpec 스킬을 사용자 폴더에 한 벌 깐다(프로젝트에는 깔지 않는다). 기존 `config.yaml`은 그대로 둔다. 프로젝트에 OpenSpec 스킬이 있거나 `config.yaml`이 `skillsScope: project`면 전역 init은 실행하지 않는다(그 스킬을 지우기 때문이다). `openspec/changes`가 없으면 `openspec init --tools none`으로 폴더만 만든다.
6. **역할 환경**: mise가 있으면, 프로젝트의 mise 설정이 신뢰되지 않았을 때 프로젝트 폴더에서 `mise trust`를 한 번 실행하고(linked worktree는 신뢰를 이어받는다), 자기 worktree를 가진 역할마다 그 안에서 `mise install`을 실행한다.
7. **shelf**: 내장 검색이면 아무것도 실행하지 않는다. QMD를 켰고 설치돼 있으며 문서가 있으면 색인이 없을 때 `orai shelf init`을, 있으면 `orai shelf recover`를 실행한다. 두 경우 모두 서버를 시작하고 검증한다.
8. **코드 그래프**: CodeGraph가 설치돼 있으면 `orai code init`과 같은 일을 한다. 색인이 없는 checkout에 만들고, CodeGraph가 다시 지으라고 하는 색인은 다시 짓는다.
9. **진단**: `orai doctor`와 같은 형식으로 문제 항목과 남은 조치(Next steps)만 보여준다.

설치하지 못한 도구의 단계는 건너뛰고 이유를 출력한다. 도구 단계가 실패하면 종료 코드 1로 끝난다.

## 역할 실행

```sh
orai run <role>            # 또는 orai <role>. 기본은 캡처된 대화의 정확한 재개
orai run <role> --fresh    # 새 대화 (이전 대화는 provider에 남고 상태는 .orai/history로)
orai run <role> --dry-run  # 실행할 명령·경로·큐만 출력, 아무것도 만들지 않음
orai run <role> --quiet    # -q. 실행·종료 안내 없이 경고와 오류만
orai status                # 역할마다 실행 여부, 대화, 알림 준비, 새 메시지 수 (--json은 JSON)
orai status <role>         # 그 역할의 상태 항목표
```

**Codex 역할의 설정 파일.** Codex 역할을 실행하면 Orai가 main checkout의 `.codex/config.toml`에 SessionStart hook(이름 `Orai session context`)과 Interrupt·Stop hook(`Orai turn record`, 끊긴 턴 기록과 답하지 않은 요청 알림)을, 역할 작업 폴더의 `.codex/config.toml`에 추론 강도와 MCP 서버를 표식 블록(`# orai:begin …`~`# orai:end`)으로 쓴다. 블록 밖의 줄은 바꾸지 않는다. 처음 한 번 Codex가 `/hooks`에서 이 hook들을 검토하라고 묻는다. SessionStart를 신뢰해야 대화가 기록되고 알림이 오고, Interrupt·Stop을 신뢰해야 `orai status`가 끊긴 턴을 보이고 턴 끝에 답하지 않은 요청을 알린다(`orai doctor`의 `hook.codex`가 확인한다). 프로젝트를 Codex에서 신뢰하지 않으면 Codex가 이 파일을 읽지 않는다. 저장소가 `.codex/config.toml`을 추적하면 Orai는 쓰지 않고 실행을 멈춘다. 추적을 끊고(`git rm --cached .codex/config.toml`) 무시 목록에 넣은 뒤 다시 실행한다. 같은 키를 그 파일이 이미 정하면 그 값을 두고 실행 안내에 경고한다. 역할은 `--no-daemon`으로 실행하므로 Codex 공유 app-server daemon이 떠 있어도 그 서버에 붙지 않고 자기 서버로 돈다.

실행하면 stderr에 세 줄, 끝나면 이어가는 명령이 나온다. 실행 중에는 provider 화면이 시작 안내를 가릴 수 있어 경고는 끝난 뒤에 낸다.

```text
● app › dev  이어서 3f2a91c4
  Claude · opus · high
  .worktrees/dev · 새 메시지 2
○ app › dev 종료 · 이어가기: orai dev
```

| 종료 뒤 경고 | 뜻과 조치 |
|---|---|
| `! 이어갈 수 없음 → orai <role> --fresh` | 세션 ID나 transcript가 없어 재개할 수 없다. 새 대화로 시작한다 |
| `! 이어갈 수 없음 → orai <role> --fresh 후 hook 승인` | 이번 Codex 실행에서 hook이 실행되지 않았거나 실패했다(대개 미승인). 새 대화로 시작해 첫 화면(또는 `/hooks`)에서 승인한다 |
| `! 이번엔 알림 꺼짐 → 다음 실행에서 hook 승인` | 재개는 되지만 이번 Codex 실행은 hook이 실행되지 않았거나 실패해 알림을 받지 못했다. 다음 실행의 첫 화면(또는 `/hooks`)에서 승인한다 |
| `! 다시 실행할 수 없음 → orai doctor` | 작업 폴더, 브랜치, 상태 파일 문제다. `--fresh`로 풀리지 않는다 |

역할마다 터미널 하나에서 실행한다. 실행 중인 역할을 두 번 시작하면 거부된다. 최초 실행 때 Codex는 `/hooks`에서 `_capture` hook 신뢰를, Claude는 `server:orai` development channel 동의를 요구할 수 있다. 이 동의가 일반 도구 권한을 우회하지는 않는다. 조직 정책으로 channels가 막혀 있으면 Claude 알림은 동작하지 않는다.

세션 안에서 `/clear`하면 Orai가 새 세션 ID를 따라가므로 `--fresh`로 다시 열지 않아도 된다. 이전 상태는 `.orai/history`에 남는다.

| provider | 따라가는 명령 | 새 ID를 받는 때 | 따라가지 않는 것 |
|---|---|---|---|
| Claude | `/clear`, 별칭 `/new`·`/reset` | 바로 | `/branch`, 세션 안 `/resume` |
| Codex | `/clear` | clear 뒤 첫 입력 | `/new`, `/fork`, 세션 안 `/resume` |

Codex에서 `/clear`한 뒤에는 한 번 입력한다. 그 전에는 알림이 이전 대화로 가고, 그대로 종료하면 다음 실행은 이전 대화로 재개된다. 두 provider 모두 hook이 끝나기 전에 종료하면 새 ID가 기록되지 않을 수 있다.

중지는 해당 CLI를 정상 종료한다. SIGTERM·SIGHUP은 자식 CLI에 전달되고, 종료 후 상태는 `stopped`가 된다. PID만 보고 lock 파일을 지우지 않는다.

**역할 추가.** `orai setup --role <이름>=<provider>`를 실행한다. `orai.toml`을 직접 고친 경우에는 `orai setup` 또는 `orai run <새 역할>`을 실행하면 새 handle의 메일함이 추가된다. 기존 메시지는 건드리지 않으며, 이미 등록된 handle(은퇴한 역할 포함)은 `meta/config.json`에서 빠지지 않는다.

## 현황 (`orai board`)

```sh
orai board               # 내 차례, 멈춘 것, 기다리는 요청, 변경, job
orai board --changes     # 활성 change 전부
orai board --json        # 같은 내용을 줄이지 않은 JSON으로
```

`orai inbox`는 내가 처리하는 곳, `orai board`는 프로젝트의 일이 어디까지 갔는지, `orai status`는 역할 세션과 도구가 도는지를 보인다. board는 부를 때마다 메일함, OpenSpec, job 기록을 읽을 뿐 메시지를 받거나 닫지 않고 아무것도 저장하지 않는다. 볼 것이 없는 묶음은 빠진다.

| 묶음 | 내용 |
|---|---|
| 내 차례 | 받지 않은 메시지 수와, 내가 받아 아직 닫지 않은 요청, 내가 남긴 열린 인계(작업 이름과 읽는 명령만, 첫 줄은 보이지 않음). 역할 세션이면 그 역할, 밖이면 `user`가 `나`다 |
| 멈춘 것 | 남이 받은 요청 가운데 근거가 있는 것: 받은 역할이 실행 중이 아님·일시정지·마지막 턴 끊김, 알린 지 10분이 지나도록 받지 않음, 시한 지남, 막힘, 수락한 뒤 하루 넘게 회신 없음. 근거와 다음에 할 명령 하나를 보인다. 원인은 추정하지 않는다 |
| 기다리는 요청 | 그 밖에 역할들과 `user`가 받은 열린 요청 |
| 변경 | `[integrations.openspec]`이 있으면 역할 worktree마다 활성 change의 체크한 task 수/전체 task 수와 역할. 모두 체크했지만 보관하지 않은 것은 `보관 전`이다. OpenSpec이 셀 과제를 찾지 못한 change는 `과제 없음`이고 끝난 것으로 세지 않는다. 폴더마다 `openspec list --json`(5초 제한)을 한 번 실행하므로 병합 전 진행도 보인다 |
| job | 실행 중·대기(기다리는 이유 포함)와 24시간 안에 실패한 최근 셋 |

- 요청의 열림 판정은 받은 쪽의 `orai inbox --open`과 같고 이 컴퓨터의 `--close` 표시도 따른다. 오래 머문 것부터 보인다.
- 다른 역할의 메일함은 머리말과 판정한 상태만 쓴다. 제목과 본문은 글에도 `--json`에도 없다.
- 묶음마다 10건까지 보이고, 넘으면 나머지 수와 전부 보는 명령을 적는다.
- 읽지 못한 것은 `확인 못 함 (<이유>)`이다. 없다는 뜻이 아니다. 이때도 종료 코드는 0이고, `--json`은 `unknown`에 대상과 이유를 싣는다.

## 찾기와 읽기

```sh
orai search <낱말이나 질문> [--also <다른 표현>]... [--in docs,mail,code] [--limit N] [--json] [--as user]
orai read <경로>[:N[-M]] | <메시지-ID> ... [--json] [--as user]
```

`orai search`는 문서(shelf), 자기 메일함, 코드 그래프를 한 번에 찾아 글로 출력한다. 출력은 소스마다 상태 줄 하나와 `note:`(색인이 뒤처짐, 받지 않은 메시지가 더 맞음), 소스별 결과, 결과를 여는 `orai read` 명령 순서다. 설정하지 않은 소스는 `not searched`로 나오고 문제로 세지 않는다. 역할 세션 밖에서는 `--as user`를 붙여야 메일도 찾는다. `--also`는 같은 질문의 다른 표현이다. 문서는 표현마다 순위를 매겨 합치므로 여러 표현이 함께 가리키는 문서가 앞에 온다. 메일과 코드는 첫 표현만 쓴다. 키워드 검색 결과가 약하면 `note: weak match …`가 붙고, 어느 문서에도 없는 낱말을 알려 준다.

| 상태 줄 | 뜻 | 조치 |
|---|---|---|
| `docs: built-in keyword search` | 내장 검색이 답했다 | 없음 |
| `docs: keyword + meaning (shelf :<포트>)` | shelf 서버가 답했다 | 없음 |
| `docs: keyword scan of the files … Fix: …` | 서버가 없거나 꺼졌거나 다른 프로젝트 것이거나 색인에 없는 묶음이 있어 파일을 직접 훑었다 | 줄에 적힌 명령 (`orai shelf init`, `recover`, `sync`, `refresh`, `doctor`) |
| `note: collection folder(s) missing: …` | 선언한 묶음 폴더가 없어 그 묶음은 찾지 않았다 | 폴더를 만들거나 `collections`를 고친다 |
| `note: N document(s) are in paths QMD does not index …` | QMD가 색인하지 않는 경로(`node_modules`, `vendor`, `dist`, `build`, 점으로 시작하는 이름)의 문서는 찾지 않았다 | 그 문서는 `rg`로 찾거나 내장 검색을 쓴다 |
| `note: N document(s) changed since the last sync` | 마지막 `sync` 뒤에 문서가 바뀌었다 | `orai shelf sync` (역할 세션 중에는 자동) |
| `note: N message(s) not received yet also match` | 받지 않은 메시지도 맞는다. 본문은 보이지 않는다 | `orai inbox`로 목록을 보고 `orai inbox <ID>`로 연다 |
| `code: FAILED — no code graph is built …` | 이 checkout에 그래프가 없다 | `orai code init` |
| `note: N file(s) changed since the graph was synced` | 코드 그래프가 뒤처졌다 | `orai code sync` (역할 세션의 `codegraph` 서버는 스스로 따라간다) |

검색은 아무것도 바꾸지 않는다. 메시지를 받지 않고, 서버를 켜거나 색인을 갱신하지 않는다. 모든 소스가 답하면 0, 소스 하나라도 실패하거나 대체 검색을 썼으면 1(결과는 그대로 출력), 사용법 오류는 2로 끝난다. 빈 결과는 대상이 없다는 근거가 아니다.

`orai read`는 프로젝트 안의 파일을 줄 번호와 함께 보여 준다. 범위가 없으면 처음 400줄, `:N`이면 N부터 80줄, `:N-M`이면 그 범위다. 경로는 현재 폴더, 프로젝트 폴더 순으로 찾고, shelf 결과의 `<묶음>/<경로>` 형식도 받는다. 프로젝트 밖은 읽지 않는다. 메시지 ID를 주면 이미 받았거나 보낸 메시지의 머리말과 본문을 보여 준다. 받지 않은 메시지는 보여 주지 않고 `orai inbox <ID>`를 안내한다.

## 메시지

```sh
orai inbox                          # 받지 않은 메시지 목록(읽음 처리 안 함)
orai inbox <ID> [<ID>...] [--again] # 한 건씩 열어 받는다
orai inbox --all [--limit N]        # 한꺼번에 받는다(스크립트용)
orai send <role|user>[,<role>...] [본문] [--kind K] [--thread T]   # 본문: 인자(`-`는 표준 입력), --body, --file, 표준 입력 중 하나
orai reply <받은-ID> [본문] [--kind K]
```

알림은 메시지 ID 끝 8자리를 묶음별 줄(`요청 IDs:`, `기타 IDs:`, `상태·답 IDs:`)로 싣고 첫 줄에 개수를 붙인다(본문 없음). `orai inbox`, `read`, `reply`, `todo`·`review`의 회신은 그 8자리를 받아 자기 메일함에서 찾는다(겹치면 후보를 알리고 멈춘다). `orai reply --thread <thread>`는 그 thread에서 받은 마지막 메시지에 답한다. 제목 없는 메시지에 답하면 원본 첫 줄이 제목이 된다. 인자 없는 `orai inbox`(같은 뜻 `--headers`, `--peek`)는 받지 않은 메시지의 머리말(ID, 보낸 쪽, kind, thread, 제목)만 보여 주고 받지 않는다. 반복해도 목록은 그대로이고, `orai inbox <ID>`로 연 메시지만 받음 처리되어 목록에서 빠진다. 긴 출력에서 건너뛴 메시지가 확인 전에 읽음 처리되지 않게 하기 위해서다. `orai inbox --all`은 받지 않은 메시지를 `--limit`(기본 20)건까지 본문과 함께 한꺼번에 받는다(스크립트용). `orai inbox`와 `--all`은 끝에 받고 아직 닫히지 않은 요청의 kind별 수(`unanswered: 1 question, 2 todo (orai inbox --open)`)를 알린다. `orai inbox --open`은 새 메시지가 0건이어도 그 요청을 하나씩 보인다(짧은 ID, 보낸 사람, kind, thread, 시각, 제목, 상태: `답 없음`, 답했지만 닫지 않은 `답함, 최종 답 대기`·`답함, 결정 대기`·`답함, 판정 대기`, 마지막 진행 상태 `수락`·`막힘`, `답 있음, 상태 미확인`). 본문은 내지 않고 메시지를 받음 처리하지 않는다(`orai inbox <ID> --again`으로 다시 읽는다). `--open --sent`는 내가 보내고 답을 기다리는 요청이다. 요청은 질문이면 답장(kind answer), todo면 형식과 상관없이 마지막 `상태:` 줄이 `완료`·`반려`인 회신(`orai todo done|reject`가 쓴다), `orai review` 형식 검토 요청이면 판정 줄 회신(형식 없는 검토 요청은 review_response)으로 닫힌다. 수락·막힘 회신으로는 닫히지 않고 그 상태가 보인다. 진행 상황, 되묻기, `--deviation`처럼 닫지 않는 회신만 있으면 `답함, … 대기`이고, 상태 줄 없는 회신만 있는 todo는 `답 있음, 상태 미확인`이다. `답 없음`은 받은 쪽이 아무 회신도 하지 않았다는 뜻이다. 여럿에게 보낸 todo·검토 요청은 수신자마다 그 수신자가 보낸 답으로 판정해 모두 닫아야 닫히고, 그 전에는 상태 칸에 `2명 중 1명 닫힘 · design 완료 · pm 막힘`처럼 수신자마다의 상태를 보인다(질문은 답 하나로 닫힌다). `--open --sent --json`은 보낸 요청마다 `recipients`(이름, 상태, 닫힘, 최근 회신 시각)를 낸다. AMQ에서 온 답의 닫는 label(todo는 `done`·`merged`·`closed`·`wontfix`, 검토 요청은 `done`·`merged`·`closed`, 질문은 `done`·`closed`)도 닫는 답이다. `orai todo a,b <change>`는 같은 todo 하나를 여럿에게 보낸다. 여러 수신자에게 보낸 메시지가 일부에게만 배달되면 `send`·`todo`는 배달된 수신자와 받지 못한 수신자(`--json`의 `delivery`: `delivered`, `failed`, `pending`, `error`)를 알리고 종료 코드 1로 끝나며 다시 보내지 않는다. 보낸 쪽 사본은 남고, 받지 못한 수신자는 `.orai/open-requests/<역할>.undelivered.json`에 적혀 `--open --sent`에 `배달 안 됨`으로 보이며 닫힘 판정에서 빠진다. `orai todo --batch`를 다시 실행하면 받지 못한 수신자에게만 보낸다. `--open`의 줄 끝에는 마지막 회신(없으면 보낸 때)부터 머문 시간(`수락 · 3일`, JSON `since`)이 붙고, 오래 머문 것부터 나온다. `--open`은 `--kind`, `--thread`, `--before`·`--since`(날짜 `2026-12-01` 또는 나이 `14d`), `--stale <기간>`(`3d`, `12h`, `30m`만큼 넘게 머문 것), `--limit N`(가장 오래 머문 N개)으로 좁힌다. `orai inbox --settle --before <W> [--to <역할>] [--thread T] [--dry-run]`은 내가 W 전에 보낸 열린 요청을 (thread, 받는 사람)마다 label `settled-through`인 decision 표식 하나(깨우지 않는다)로 정리한다. 표식은 양쪽 `--open`에서 그 쌍·thread의 표식 시점까지 요청을 닫는다(AMQ `thread settle`과 같은 표식). `orai todo`·`orai review`의 `--follow-up <기간>`은 받는 사람 하나인 요청에 시한을 걸어 보낸 쪽 메일함 `follow-ups/<요청-ID>.json`(AMQ와 같은 형식)에 타이머를 둔다. 시한이 지나도 열려 있으면 역할의 알림기나 `orai inbox`가 label `follow-up`인 알림을 내 메일함에 한 번 넣어 깨우고, 닫혔으면 타이머만 지운다. 이 컴퓨터의 `--close --sent` 표시는 타이머 판정에 쓰지 않는다. 라벨 `pinned`, `standing-order`, `standing-order-withdrawn`, `handoff`가 붙은 요청은 조건으로 고르는 `--close`와 `--settle`에서 빠지고(출력이 뺀 건수와 ID를 알린다) `settled-through` 표식으로도 닫히지 않는다. ID를 직접 주면 닫는다. `--open --json`은 요청의 `labels`를 싣는다. `--open --why`(또는 `--close … --dry-run --why`)는 요청마다 그 요청을 refs로 가리키는 메시지를 근거로(ID, 보낸 쪽, kind, 시각, label, 상태 줄, 대체·이탈 이유), 같은 thread에서 요청 뒤에 오간 나머지를 참고로 나눠 보인다(JSON `evidence`, `related`). 본문은 내지 않고 받거나 닫지 않는다. `orai inbox --settle <옛-ID> --superseded-by <새-ID> --reason <이유>`는 내가 보낸 열린 요청을 내가 보낸 더 새 요청으로 대체한다. 옛 요청의 열린 수신자에게 AMQ와 같은 `settled-through` 표식(context `superseded_by`, `settlement_reason`, 깨우지 않음)을 보내 양쪽 목록에서 닫고, `orai trace`가 후속과 이유를 보인다. 같은 thread·수신자에 더 먼저 보낸 열린 요청이 있으면(표식이 함께 닫는다) 거부한다. 받은 쪽은 `orai reply <ID> --deviation '<이유>'`로 label `deviation`인 status 회신을 보내 요청대로 하지 않는 이유를 남긴다. 요청은 열린 채로 남는다. 답 없이 처리한 요청은 `orai inbox --close <ID> [<ID>...]`로 이 컴퓨터의 `.orai/open-requests/<역할>.json`(보낸 요청은 `--sent`, `<역할>.sent.json`)에 적어 목록에서 뺀다. ID 대신 조건(`--before`, `--since`, `--kind`, `--thread`)을 주면 그 조건에 맞는 열린 요청을 모두 닫고, `--dry-run`은 대상과 건수만 보인다. 메시지는 보내지 않는다. 받은 열린 요청이 10건 이상이면 `unanswered:` 줄이 일괄 정리 명령을 함께 알린다. 보내는 메시지가 10MB를 넘으면 배달하지 않고 거부한다. 메시지를 쓰는 모든 명령(`send`, `reply`, `todo`, `review`, `handoff`, `--deviation`, 정리 표식)은 본문에 비밀값처럼 보이는 것(PEM 개인 키, `sk-` API 키, GitHub·Slack 토큰, AWS `AKIA` 키, 이름이 `TOKEN`·`SECRET`·`_KEY`·`PASSWORD`로 끝나는 변수에 값을 넣은 줄)이 있으면 stderr에 `orai: warning: the message body may hold a secret: github token (line 3)`처럼 종류와 줄 번호만 알린다. 값은 싣지 않고, 본문을 바꾸거나 막지 않는다(AMQ v0.266.0과 같은 동작). 메일함은 커밋에서 빠지지만 받은 역할의 대화로 퍼지므로, 경고를 보면 값을 바꾸거나 회수 방법을 정한다. 자기 메일함만 읽는다. 알림은 새 메시지를 찾은 뒤 1초 기다려 잇달아 온 것까지 한 번에 보낸다. 새로 온 것이 모두 상태·답(status, answer, review_response)이면 10초까지 모으고, 그사이 요청이 오면 바로 보낸다. 알린 뒤 3분이 지나도 받지 않은 메시지는 같은 연결에서 한 번만 다시 알린다(AMQ `re_ring_after`와 같은 기본값). 다시 알린 것은 알린 기록에 `re_ring: true`로 남고 `orai trace`의 알림 단계에 "받지 않아 다시 알림"으로 보인다. 재개 때 받지 않은 메시지가 있으면 재개 문맥이 그 수를 알린다. 재개·compact·clear 문맥은 받고 닫지 않은 요청이 있으면 받은편지함 줄에 `답할 요청 N (시한 지남 M)`을 알리고(시한은 맡긴 쪽 `--follow-up` 타이머), 판정하지 못하면 0건으로 두지 않고 `답할 요청을 확인하지 못함`을 알린다. `orai inbox <ID> <ID>…`는 알림 하나의 ID를 한 번에 받는다. ID마다 받거나 `already received`라고 하거나 찾지 못했다고 하고, 찾지 못한 것이 있으면 나머지를 받은 뒤 종료 코드 1로 끝난다. `orai send a,b --thread <thread>`는 한 메시지를 여럿에게 보낸다(여럿이면 thread가 필요하다. 하나라도 선언되지 않은 이름이면 아무에게도 보내지 않는다).

`orai msg inbox|send|reply`도 같은 명령이고 출력도 같다. 이미 받은 메시지를 ID로 다시 받으면 본문 없이 머리말과 `already received`, 받은 시각만 나온다(`--json`은 `"already_received": true`). 알림은 보낸 뒤 회수할 수 없어서, 에이전트가 `--all`이나 다른 ID 묶음으로 먼저 받은 메시지의 알림이 뒤늦게 도착할 수 있다. 이때 같은 일을 두 번 하지 않게 하기 위해서다. 일부러 다시 읽으려면 `orai read <ID>`나 `--again`을 쓴다.

역할 세션 밖(Desktop)에서는 사용자 권한으로 `--as user`를 붙인다. 역할 세션 안에서는 `--as`를 쓸 수 없다. 본문 자리에 `-`를 주면 표준 입력에서 본문을 읽는다(`orai send pm - <<'EOF'` … `EOF`, `todo`·`review`·`handoff`와 그 회신도 같다). `-`와 `--body`·`--file`을 함께 주면 거부한다. 본문 없이(또는 `-`로) 대화형 터미널에서 실행하면 기다리지 않고 바로 오류를 낸다. 결과는 글로 출력한다. 메시지는 `orai read`와 같은 모양이고 보내기와 회신은 한 줄이다. `--json`을 붙이면 기록 전체를 JSON으로 출력한다(형태는 AMQ의 `send`/`list`/`drain`/`read`/`reply` 출력과 같다). 성공 0, 실패 1, 사용법 오류 2로 끝난다.

**결정은 한 번.** 결정 요청에 이미 답했으면 `orai reply <ID>`는 두 번째 답을 보내지 않고 종료 코드 2로 끝난다. 결정을 바꾸려면 오류가 보이는 명령(`orai reply <ID> --kind status '결정 변경: …'`)을 쓴다. 되묻기(`--kind question`)는 답으로 세지 않는다.

**다른 폴더에서.** `--project <경로>`로 다른 프로젝트를 지정하면 Orai가 안내하는 명령에도 `--project`가 들어간다. 그대로 붙여 넣는다.

**user에게 온 메시지 데스크톱 알림.** 역할이 하나라도 실행 중이면, `user` 메일함에 새 메시지가 올 때 데스크톱 알림 "user에게 새 메시지 N건 (보낸 역할)"이 뜬다(macOS 알림 센터, Linux는 `notify-send`가 있을 때). 답할 요청이 있으면 "2건 (결정 1) (dev, lead)"처럼 종류와 수를 붙인다. 본문, 제목, ID는 담지 않는다. `orai inbox --as user`로 목록을 보고 `orai inbox <ID> --as user`로 연다. 역할이 여럿 실행 중이어도 메시지마다 한 번이고, passive 메시지만 오면 띄우지 않는다. 알림이 실패하면 1분 뒤 다시 시도한다. macOS에서 처음 뜰 때 알림 권한(스크립트 편집기·osascript)을 묻거나 집중 모드에 가려질 수 있다.

### 작업 맡기기와 검토 (`orai todo`, `orai review`)

```sh
orai todo <role|user> <change>[:<번호>] [본문]       # kind todo, thread change/<change>, 첫 줄을 Orai가 쓴다
orai todo <role|user> --name <짧은 이름> <완료 조건>   # change 없는 일 (thread todo/<이름>)
orai todo accept|reject|block|done <받은-ID> [본문]   # 둘째 줄 상태: 수락|반려|막힘|완료 (reject·block·done은 본문 필수). 수락 회신은 받는 쪽을 깨우지 않는다(notify: passive)
orai todo list [--all] [--json]                      # 내 메일함의 열린 받은·보낸 todo와 마지막 상태 (--all은 닫힌 것까지)
orai todo --batch <파일|-> [--json]                  # JSON 배열의 여러 todo를 한 번에 (아래)
orai review <role|user> <change> [본문] [--again <판정-ID>]   # 첫 줄 change: <change> commit: <HEAD>
orai review <role|user> <change> --commit <커밋>       # HEAD 대신 그 커밋. change가 그 커밋 안에 있어야 한다
orai review <role|user> <change> --target <URL|경로> [--revision <판본>]   # 첫 줄 change: <change> target: <대상> rev: <판본>
orai review <role|user> --name <짧은 이름> --target <URL|경로>   # change 없는 검토 (thread review/<이름>, 첫 줄 review: <이름> target: …)
orai review approve|changes <받은-ID> [본문]           # 둘째 줄 판정: 승인|수정 요청 (changes는 본문 필수)
# todo done, review 요청, approve|changes는 --job <ID>(여러 번)로 job 결과 줄을 덧붙인다
```

- **여러 todo 한 번에** (`--batch`): 하루 계획을 여러 역할에 나눠 맡길 때 쓴다. 입력은 JSON 배열이고 항목마다 `to`, `change`(선택 `task`) 또는 `name`, `body` 또는 `file`을 적는다(모르는 키는 거부). 예: `[{"to":"engineer","change":"add-x","task":"1.1"},{"to":"reviewer","name":"check-a","body":"완료 조건"}]`. 보내기 전에 모든 항목(받는 사람, change 존재, 필드 조합)을 검사하고 하나라도 틀리면 항목 번호와 이유를 알리고 아무것도 보내지 않는다(종료 코드 2). 각 항목은 단건 `orai todo`와 같은 kind·thread·첫 줄로 간다. 내가 이미 보낸 todo 가운데 받는 사람·thread·첫 줄이 같은 것이 있으면 `skipped`와 그 ID를 내므로, 일부가 실패한 목록을 그대로 다시 실행하면 실패분만 간다(같은 과제를 일부러 다시 보내려면 단건 `orai todo`). 배달 실패는 `failed`로 적고 다음 항목을 보낸다(하나라도 실패하면 종료 코드 1).
- change는 호출한 worktree의 `openspec/changes/<change>`에 있어야 한다. 검토 요청은 커밋하지 않은 변경(추적 밖 파일 포함)이 있으면 거부한다. `--commit`과 `--target`은 지금 worktree의 상태와 무관하다. 다음 작업으로 넘어간 뒤 앞 커밋을 검토받거나(`--commit 1a2b3c4`), 이슈의 계획(`--target https://github.com/…/issues/7`)이나 빌드(`--target dist/app.zip --revision 42`)를 검토받을 때 쓴다. 없는 커밋이나 잘못 섞은 옵션은 HEAD로 대신하지 않고 종료 코드 2로 거부한다. `--target`이 실제로 열리는지는 확인하지 않는다.
- 회신은 자기가 받은 메시지에만 할 수 있고, kind가 맞아야 한다(todo에는 `todo`, 검토 요청에는 `review`). 회신해도 원본은 받음 처리되지 않는다.
- `orai todo <내 역할> --name <이름> '조건'`은 자기 대기 목록이다. 자기에게 보낸 메시지는 받은 것으로 들어가 알림이 오지 않는다.
- `todo done|reject|block`, `review approve|changes`, `orai reply`는 보낸 결과 뒤에 `남은 일`을 붙인다: 내가 받아 아직 닫지 않은 요청과 열린 인계를 오래된 것부터 셋씩, 나머지는 건수와 볼 명령. 없으면 붙이지 않는다. 읽지 못하면 `확인 못 함`이고 회신은 이미 갔으므로 종료 코드는 0이다. `--json`에는 넣지 않는다.
- `review <role> <change>`와 `todo done`은 이번 작업이 바꾼 경로를 설명하는데 고치지도 확인을 기록하지도 않은 문서가 있으면 `문서 확인: docs/operations.md#진단, README.md. …` 한 줄을 붙인다(셋까지, 나머지는 건수. `--json`은 `docs_to_check`에 모두). 요청이나 회신은 이미 갔고 종료 코드도 그대로다. 이번 작업은 원격 기본 브랜치(`origin/HEAD`)와, 역할 worktree면 main checkout이 체크아웃한 커밋에도 없는 커밋과 커밋하지 않은 변경이다. 견줄 기준이 없거나 비교하지 못하면 붙이지 않는다. `--commit`·`--target` 검토에도 붙이지 않는다. 표는 `[docs.owners]`다([진단](#진단)의 "문서 낡음").
- `todo`와 `review`는 첫 줄을 제목으로 보내므로 답장 제목이 `Re: change: ...`가 된다.
- `todo list`는 `orai inbox --open`처럼 정리한 요청을 뺀다. `--all`은 완료·반려와 함께 `대체됨 → <새 ID>`(`--settle --superseded-by`), `정리됨`(`--settle`), `닫음`(`--close`, 이 컴퓨터에만 있는 표시)을 보인다.
- `todo list`는 자기 메일함만 읽는다. 다른 역할의 진행은 그 역할이 보낸 회신으로만 보인다.
- 메일 형식과 kind는 그대로다(AMQ schema 1). `orai send --kind todo`도 계속 쓸 수 있다.

### 인계 (`orai handoff`)

```sh
orai handoff [--work <이름>] [본문 | --body T | --file F]   # 다음 세션에 남길 인계
orai handoff --show [--work <이름>] [--json]               # 최신 열린 인계의 본문
orai handoff --list [--json]                               # 작업마다 최신 인계(끝낸 것 포함)
orai handoff --close [--work <이름>] [이유]                 # 인계를 끝낸다
```

- 역할 세션에서만 쓴다. 인계는 자기 메일함에 자기에게 보낸 메시지(kind `status`, label `handoff`, thread `handoff/<역할>[/<이름>]`)라 알림도 대기 메시지도 없고, `amq`와 다른 컴퓨터에서도 보인다. 같은 작업으로 다시 쓰면 refs로 이전 인계를 대체한다. 본문은 16 KiB까지다.
- 새 세션과 `/clear` 뒤 문구의 받은편지함 줄이 열린 인계 수를 알리고, 스킬의 "세션 시작" 절이 `orai handoff --show`로 읽게 한다. 재개·compact는 세지 않는다. 제목과 본문은 넣지 않는다.
- 하던 일을 멈추고 다른 요청을 먼저 처리할 때도 쓴다. `orai handoff --work <이름> $'다음 행동: …\n<TODO ID>'`로 남기면 `orai board`의 `내 차례`와 회신 직후의 `남은 일`에 나온다. todo를 끝내도 인계는 저절로 끝나지 않으므로 `--close`한다.
- `--close`는 label `handoff-closed`인 메시지를 더한다. 원문은 지우지 않는다. 인계 메시지는 요청이 아니어서 `--open`에 나오지 않고 승인·완료·수신 상태를 바꾸지 않는다. 요청에 label `handoff`가 붙어 있으면 일괄 정리에서 빠진다.

## 역할 이름 바꾸기와 지우기

```sh
# orai.toml에서 [roles.dev]를 [roles.engineer]로 바꾸고 dev 세션을 끝낸 뒤
orai role rename dev engineer --dry-run   # 옮길 것 보기
orai role rename dev engineer             # 메일함(받지 않은 메시지 포함), 저장된 대화, 지침을 engineer로
# orai.toml에서 [roles.old]를 지운 뒤
orai role remove old                      # .orai/archive/old-<시각>/로 옮긴다. 지우지 않는다
```

- Orai는 `orai.toml`을 고치지 않는다. 표를 먼저 바꾸고, 두 역할 모두 세션이 꺼져 있어야 한다.
- 다른 역할이 보낸 메시지 머리말의 옛 이름은 그대로다. 새 역할의 작업 폴더가 옛 것과 다르면 다음 실행에서 `--fresh`가 필요할 수 있다.
- 옛 이름에게 보내거나 옛 이름이 보낸 메시지에 답하면 보내지 않고 새 이름(또는 지웠다는 것과 보관 위치)을 알린다. 기록은 `.orai/renamed-roles.json`에 있고, 그 이름을 다시 선언하면 쓰지 않는다. 새 이름으로 자동으로 보내지는 않는다.
- 리더는 `orai.toml`의 `leader`가 정하고, 새 대화의 세션 시작 문구가 역할 이름·다른 역할과 함께 알린다. `leader`가 없으면 리더를 말하지 않는다. 지침 본문이 리더를 적은 예전 프로젝트에는 `orai doctor`가 키를 더하라고 안내한다.

## job (테스트·빌드 실행)

```sh
orai job run <task> [--timeout 60m] [--wait-timeout D] [--require-same-source] [-- ARGS]   # 현재 폴더의 mise task 하나, -- 뒤는 task 인자
orai job list
orai job show <job-ID>
orai job wait <job-ID> [--timeout 60m]                     # 이미 띄운 job이 끝날 때까지 기다린다
orai job cancel <job-ID>
orai job detach [--log FILE] -- <명령…>                    # task 안에서만: job 뒤에도 살 프로세스를 실행 자리 없이 띄움
```

- 프로젝트의 모든 worktree를 통틀어 job은 하나씩 돈다. `orai.toml`에 레인을 두면 레인마다 따로 돈다(아래 "레인"). task 이름은 `mise tasks ls`의 이름과 정확히 같아야 하고, 패턴·여러 task는 받지 않는다(종료 코드 2). task 인자는 `--` 뒤에만 쓰고 그대로 넘긴다. 의존 task는 mise가 같은 job 안에서 돌린다.
- 명령은 호출한 프로세스의 자식으로, 호출한 폴더와 권한에서 돈다. 표준 입력은 받지 않는다. 출력은 `.orai/jobs/<ID>/output.log`에 쓰면서 화면에 보여 준다.
- 기다림: 앞 job의 Orai가 살아 있거나 실행 기한 안이면 끝날 때까지 기다린다. 앞 job이 이미 끝났거나 Orai 없이 기한을 넘겼는데 자리가 1분 넘게 잡혀 있으면 `wait_timeout`으로 끝난다. 기다리기 시작할 때와 끝날 때 자리를 쥔 프로세스의 pid·명령 이름(`lsof`·`ps`, 기다리는 다른 Orai는 빼고)과, job 뒤에도 살아야 하면 `orai job detach`로 띄우고 끝내려면 `orai job cancel <ID>`라고 알린다. Orai는 그 프로세스를 스스로 죽이지 않는다.
- detach: task의 자식은 실행 자리와 자원 자리(`ORAI_JOB_SLOT`에 `:`로 나열한 잠금 파일)를 물려받아, 살아 있는 동안 다음 job이 기다린다. 빌드 자식이 남으면 직렬화되는 것이 의도다. 에뮬레이터·서버처럼 job 뒤에도 재사용할 것은 task에서 `orai job detach [--log FILE] -- <명령…>`으로 띄운다. 자리 파일을 연 fd를 번호가 아니라 파일(dev/inode)로 찾아 넘기지 않고, 새 세션·표준 입력 없음·`ORAI_JOB*` 환경 없이 띄운 뒤 pid를 출력하고 바로 끝난다. 출력은 `--log` 또는 `.orai/jobs/<ID>/detached.log`, 기록은 `.orai/jobs/<ID>/detached.json`이고 `orai job show`가 pid·명령·생존을 보인다. 취소·실행 제한은 detach한 프로세스를 끝내지 않으므로 필요 없어지면 직접 끝낸다. job 밖에서는 종료 코드 2.
- 결과: `passed`(0), `failed`, `changed`(실행 중 HEAD나 무시되지 않는 파일이 바뀜), `timeout`, `wait_timeout`, `interrupted`, `cancelled`, `source_mismatch`, `error`(1). 다시 실행하지 않는다. `list`와 `show`는 지금 그 worktree가 같은 코드인지 함께 보여 준다.
- 이미 띄운 job 기다리기: `orai job wait <ID>`는 job이 어떤 결과로든 끝나면 `run`과 같은 결과 줄과 종료 코드(`passed`만 0, 나머지 1)로 끝난다. 이미 끝난 job이면 바로 끝난다. 끝났는지는 로그가 아니라 기록과 그 job의 Orai가 살아 있는지로 보므로 요약 task까지 끝난 뒤 돌아오고, Orai가 죽은 job은 `interrupted`다. 상한(`--timeout`, 기본 60분)에 닿으면 job을 그대로 두고 지금 상태와 기다리는 이유를 보인 뒤 종료 코드 124로 끝난다. 기다리는 쪽을 끊어도 job은 계속 돈다. 출력에서 결과 낱말을 찾는 반복문은 `timeout` 같은 결과를 빠뜨려 끝나지 않을 수 있다.
- 기다리는 사이의 코드 변경: 요청할 때와 시작할 때의 HEAD·내용 해시를 모두 기록한다(`queued_source`, `source`, `changed_while_waiting`). 다르면 시작할 때 알리고 결과에 "the code changed while it waited"를 붙인다. `--require-same-source`를 주면 task를 돌리지 않고 `source_mismatch`와 원인(HEAD 이동, 같은 HEAD에서 파일 변경)을 남긴다. Git 밖에서는 이 옵션을 거부한다(종료 코드 2).
- 취소: `orai job cancel <ID>`는 기다리는 job을 바로 끝내고, 실행 중인 job은 task의 프로세스 그룹 전체에 TERM, 10초 뒤 KILL을 보낸 뒤 `cancelled`로 남긴다. mise는 task마다 프로세스 그룹을 따로 만들므로, Orai는 mise의 그룹과 그 아래 모든 프로세스의 그룹에 신호를 보낸다. 중단 신호·실행 제한도 같다. job의 Orai가 이미 없고 task만 자리를 잡고 있으면 자리 파일을 쥔 프로세스(`lsof`, 없으면 기록된 그룹만)의 그룹을 끝내고(그 자리를 기다리는 다른 Orai와 그 그룹은 빼고) `cancelled`로 기록한다. 끝난 job이 남긴 자식이 자리를 쥐고 있을 때도 `orai job cancel <ID>`가 그 그룹을 끝낸다. detach한 프로세스는 어느 경우에도 끝내지 않는다. 실제 mise 2026.12.6에서 TERM을 무시하는 자식까지 끝나는 것을 확인했다. 정상 종료한 task가 남긴 프로세스(빌드 데몬 등)는 건드리지 않는다.
- 요약: `[jobs] summary`에 mise task를 적으면 job이 끝난 뒤 그 task를 30초 제한으로 돌리고(`ORAI_JOB_ID`, `ORAI_JOB_TASK`, `ORAI_JOB_STATUS`, `ORAI_JOB_LOG`, `ORAI_JOB_FILES`(모은 파일 폴더, 없으면 빈 값), `ORAI_JOB_RECORD`(job.json), `ORAI_JOB_CWD`, `ORAI_JOB_STARTED_AT`) 첫 30줄을 결과의 요약으로 남긴다. `run`의 출력과 `show`에 보인다. 요약 task의 실패는 알리기만 하고 결과를 바꾸지 않는다. 테스트 수·실패 항목처럼 도구마다 다른 출력은 프로젝트의 요약 task가 읽는다.
- 결과 파일 모으기: `[jobs] collect = ["build/test-results/**/*.xml"]`(job 폴더 기준 glob, `**`는 여러 폴더)에 맞고 task를 시작하기 직전과 비교해 새로 생겼거나 달라진 파일을(수정 시각·크기·inode로 본다. 앞 job의 파일은 빠진다), 자리를 놓기 전에 `.orai/jobs/<ID>/files/`로 복사한다. 다음 job이 같은 경로의 XML을 덮어써도 앞 job의 결과가 남는다. 요약 task는 복사본(`ORAI_JOB_FILES`)을 읽는다. 실패·취소·시간 초과에도 모으고, 1000개·64MiB를 넘는 파일은 복사하지 않고 기록의 `collect_note`와 출력에 적는다. 패턴의 glob 앞 폴더(`build/test-results`)만 훑으므로 `*.xml`처럼 최상위부터 쓰면 worktree 전체를 훑는다. `.git`과 `.orai`는 보지 않는다.
- 남은 프로세스: task가 끝났을 때 detach하지 않은 자손이 살아 있으면 기록의 `leftover`(pid·명령)에 남긴다. 자리를 놓았는데 남았으면(핸들을 닫은 자식) 경고한다. 다음 job은 그 옆에서 시작할 수 있다. Orai는 실행 중 1초마다 본 자손만 안다. 그 사이에 생겼다 그룹을 떠난 자식은 모른다. 스스로 끝난 task에만 본다(취소·제한 뒤에는 보지 않는다). `ps`가 실패해 확인하지 못하면 기록의 `process_note`와 경고로 알린다. 이때 `leftover`가 비어 있어도 남은 것이 없다는 뜻이 아니다.
- 공유: job ID를 `orai send`나 `reply` 본문에 적는다.
- 기록은 자동으로 지우지 않는다. 필요 없으면 `.orai/jobs/<ID>/`를 지운다. 실행 중이거나 기다리는 job의 폴더는 지우지 않는다.
- 신뢰되지 않은 mise 설정은 `mise tasks ls`가 실패해 `error`로 끝난다. 그 worktree에서 `mise trust`를 실행한다.

**레인.** 빌드처럼 worktree마다 따로 돌아도 되는 일과 기기처럼 하나만 써야 하는 일을 나눈다. task는 설정한 레인에서만 돌아 호출하는 쪽이 레인을 잘못 고를 수 없다. 레인끼리는 서로 기다리지 않는다. 자리가 둘 이상인 레인은 worktree마다 한 job만 돈다(같은 worktree의 빌드 출력이 겹치지 않게). 이 컴퓨터의 코어 수에 맞추려면 `orai.local.toml`에서 `slots`만 바꾼다.

```toml
[jobs.lanes.build]
slots = 2
tasks = ["test", "build"]

[jobs.lanes.device]
tasks = ["test-android-ui"]    # slots = 1
```

레인에 없는 task는 `default` 레인(자리 하나, `[jobs.lanes.default] slots`로 바꿈)에서 돈다. `default`의 첫 자리는 예전과 같은 `.orai/jobs/run.lock`이고, 나머지는 `.orai/jobs/slots/<레인>-<번호>.lock`이다.

**자원.** 레인이 다른 task가 같은 것(Gradle 데몬, 기기)을 쓰면 자원으로 선언한다. 자원은 프로젝트의 모든 레인·worktree가 함께 쓴다. task는 자기 레인의 자리와 요구한 자원의 자리를 모두 잡아야 시작하고, 하나라도 없으면 잡은 것을 모두 놓고 다시 기다린다. 기다리는 동안 자원 일부를 쥐지 않으므로 빈 기기를 쓰는 다른 task는 진행한다.

```toml
[jobs.resources.gradle]
slots = 1

[jobs.resources.android-device]
values = ["emulator-5554", "emulator-5556"]   # 값마다 자리 하나

[jobs.tasks.test-android-ui]
requires = ["gradle", "android-device"]

[jobs.tasks.test-jvm]
requires = ["gradle"]
```

- `values`가 있으면 자리 수는 값의 수다(`slots`를 함께 쓰면 같아야 한다). task는 잡은 자리의 값을 `ORAI_RESOURCE_<이름>`(대문자, `-`는 `_`)으로 받는다. 예: `adb -s "$ORAI_RESOURCE_ANDROID_DEVICE" …`.
- 없는 자원 이름, `slots` 0, 같은 자원을 두 번, 개수가 다른 `values`는 `orai.toml`을 읽을 때 오류다. 설정이 없으면 예전과 같다.
- 양보: 자원을 기다리는 job이 `yield_after`(`[jobs] yield_after`, 기본 `"2m"`)보다 오래 기다리면, 뒤에 온 job은 그 job이 요구하는 자원을 잡지 않는다(`waiting_reason` `yield`). 겹치지 않는 자원만 쓰는 job은 그대로 진행한다. 레인·예산·압력을 기다리는 job에게는 양보하지 않는다(자원이 놀게 된다). 가장 오래 기다린 job은 누구에게도 양보하지 않으므로 서로 기다리지 않는다. 그 밖의 순서는 보장하지 않는다. 그래서 자원을 많이 요구하는 job은 `yield_after`까지 밀릴 수 있다.
- 대기 사유: 기다리는 job의 기록과 `orai job show`·`list`·`--json`에 `waiting_reason`(`lane`, `worktree`, `resource`, `yield`, `stale`, `budget`, `pressure`)과 `waiting_on`(레인 또는 자원, 쥔 job ID, 그 job의 프로세스 pid·명령)이 있다. `show`에서는 `waiting:  resource gradle (job <ID>, pid 4312 java)`처럼 보인다. `stale`은 쥔 쪽이 살아 있는 job이 아니라는 뜻이고 1분 뒤 `wait_timeout`으로 끝난다. 시작하면 지운다. 잡은 자원은 `resources`(이름, 자리, 값)에 남는다.
- 자리를 모두 잡은 직후 task를 시작하기 전에 취소와 `--wait-timeout`을 다시 본다. 실행 제한은 시작한 때부터 센다(기다린 시간을 빼지 않는다).

**메모리 예산.** 무거운 task의 예상 사용량을 적고, 이 컴퓨터의 예산은 `orai.local.toml`에 둔다.

```toml
# orai.toml 또는 orai.local.toml
[jobs.tasks.test-android-ui]
memory = "8GiB"

# orai.local.toml
[jobs.budget]
memory = "12GiB"
pause_on_memory_pressure = true
```

- `memory`를 적은 task는 자리와 자원을 모두 잡은 뒤, 실행 중인 job들의 `memory` 합과 자기 것이 예산 안일 때만 시작한다. 아니면 잡은 것을 모두 놓고 기다린다(`waiting_reason` `budget`, `waiting_on.detail`에 합계). 판정과 예약은 자리를 잡는 짧은 잠금 안에서 한다. 예약은 그 job의 Orai가 살아 있는 동안만 센다(강제 종료된 runner의 예약은 사라진다).
- 한 task의 `memory`가 예산보다 크면 기다리지 않고 바로 `error`로 끝난다.
- `pause_on_memory_pressure`: 시스템이 메모리 압력(macOS 경고·위험, Linux PSI)을 알리는 동안 `memory`를 적은 job을 미룬다(`pressure`). 경고(`warn`)에서는 `memory`를 예약한 다른 job이 실행 중일 때만 기다리고, 혼자면 바로 시작한다. 위험(`critical`)에서는 혼자여도 기다린다. `waiting:` 줄에 단계, 요청량, 예약량, 예산이 나온다. "혼자"는 이 프로젝트의 job만 본다. 압력은 컴퓨터 전체의 값이므로 두 프로젝트의 job이 경고 중에 함께 시작할 수 있다. 읽지 못하는 환경에서는 예산만 쓴다. 근거와 값은 [호환성](compatibility.md#메모리-압력-job).
- `memory`를 적지 않은 task는 예산과 압력에 묶이지 않는다. 파일 전송 같은 가벼운 task에는 적지 않는다. 실행 중인 job은 예산이나 압력 때문에 끝내지 않는다. `memory`는 예약에만 쓰는 예상값이고 실제 사용량을 재지 않는다.

**잠금이 따라가는 범위.** 실행·자원 자리는 task가 물려받은 파일 핸들로 유지된다. 그래서 다음을 지킨다.

- 핸들을 닫고 띄운 자식(Python `subprocess`의 기본값 `close_fds=True` 등)은 자리를 쥐지 않는다. task가 끝나면 그 자식이 살아 있어도 다음 job이 시작한다. 같은 출력 폴더나 기기를 계속 쓰는 자식은 task가 끝나기 전에 직접 기다린다.
- 다음 job과 함께 살아도 되는 것(에뮬레이터, 공유 서버)은 `orai job detach`로 띄운다.
- 프로세스 이름만 보고 데몬을 한꺼번에 끝내지 않는다. 다른 job이 쓰는 데몬까지 끝난다. 끝낼 것은 `orai job cancel <ID>`가 그 job의 그룹과 자리를 쥔 프로세스만 끝낸다.
- Gradle 빌드 안의 동시 사용 제한(빌드 서비스의 `maxParallelUsages`, `org.gradle.workers.max`)은 Gradle에, worktree와 레인 사이의 제한은 Orai 자원에 맡긴다.

## 진단

- `install.path`는 PATH가 찾는 orai와 도구가 Node 버전 안의 `npm -g` 사본이거나 mise 것보다 앞선 다른 사본인지 본다. 지울 명령을 보인다.
- `role.<역할>.env`는 역할 mise 환경(선택 파일, 신원 키, 신뢰, 겹침)을 본다([역할 mise 환경](#역할-mise-환경)).
- `openspec.schema`와 `openspec.lifecycle`은 프로젝트가 자기 schema나 preset을 쓸 때만 나온다([OpenSpec](#openspec-스펙)).
- `guidance`는 생성한 지침이 이 버전과 다른지, `guidance.overlap`은 다른 도구가 넣은 지침이 Orai와 겹치는지 본다(CodeGraph 지시 블록과 프롬프트 훅, AMQ 스킬. 프로젝트와 사용자 폴더. OpenSpec 스킬은 겹침이 아니다). 겹침은 알리기만 하고 파일은 바꾸지 않는다. `orai <역할>`도 지침이 낡았으면 시작할 때 한 줄로 알린다.

```sh
orai doctor           # 읽기 전용. 모델을 불러오지 않음
orai doctor --deep    # shelf의 실제 검색(vector, lex+vec, 본문 조회), CodeGraph 심볼 조회, OpenSpec 스펙과 프로젝트 schema 검증까지
orai doctor --json    # 같은 내용을 JSON으로 (detail 포함, 스크립트·에이전트용)
orai doctor --help    # 표시와 종료 코드 설명
```

기본 출력은 사람이 읽는 형식이다. 터미널에서는 표시에 색을 쓰고, 파이프·`NO_COLOR`·`TERM=dumb`에서는 끈다. 구성요소마다 한 줄씩 상태와 이유를 보여주고, 끝에 남은 조치를 실행할 명령으로 순서대로 적는다.

```text
  ✓ project         orai.toml is valid
  ✗ tool.claude     blocked: claude is not on PATH
  ! role.dev        degraded: missing role worktree: .worktrees/dev
  · shelf.search    not-checked: search itself was not run (it loads the search models)

Status: blocked (2 to fix)

Next steps:
  1. tool.claude: Install Claude Code (Orai does not install it), then `claude auth login`
  2. role.dev: `orai setup` (adds the worktree .worktrees/dev on branch orai/dev)

Optional:
  - shelf.search: `orai doctor --deep` runs real searches
```

| 표시 | 상태 | 뜻 |
|---|---|---|
| `✓` | healthy | 확인했고 정상 |
| `✗` | blocked, unsupported | 이 기능을 쓸 수 없음. 도구 없음, 로그인 안 됨, 필요한 옵션이 없는 버전 |
| `!` | degraded, not-ready | 일부만 동작하거나 아직 준비 전 |
| `-` | not-configured | `orai.toml`에서 켜지 않은 선택 기능. 문제가 아님 |
| `·` | not-checked | 이번 실행에서 확인하지 않음(`--deep` 필요). 문제도 검증도 아님 |

"Next steps"는 고쳐야 하는 항목이고 "Optional"은 해도 되고 안 해도 되는 항목이다. shelf와 코드 그래프는 선택 기능이므로, 쓰지 않을 프로젝트는 `orai.toml`에서 해당 `[integrations.*]` 표를 지우면 진단에서 빠진다.

**`--deep`이 확인하는 내용 정하기.** 설정이 없으면 `--deep`은 검색 결과가 나오는지만 확인한다. 올바른 문서가 나오는지까지 확인하려면 `orai.toml`에 이 프로젝트 문서에만 있는 사실을 적는다.

```toml
[integrations.shelf.smoke]
lex = "nonce"                                   # 그 문서에만 나오는 낱말
vec = "세션 ID를 어떻게 안전하게 수집하는가"        # 그 문서가 답하는 질문
expect = "docs/architecture.md"                 # 두 검색이 모두 돌려줘야 하는 문서 (프로젝트 폴더 기준 경로)

[integrations.codegraph]
smoke_symbol = "ValidateSaved"                  # 색인에 반드시 있어야 하는 심볼 이름
```

`[integrations.codegraph]`에는 `telemetry`도 있다. 없거나 `false`면 역할 세션과 그 세션의 `codegraph` 서버에 `CODEGRAPH_TELEMETRY=0`을 넣어 CodeGraph의 사용 보고를 끈다. `true`면 넣지 않는다. 전역 CodeGraph 설정은 바꾸지 않는다. 이미 떠 있는 CodeGraph daemon은 시작할 때의 환경을 유지하므로, 처음 끈 뒤에는 그 daemon을 다시 시작해야 적용된다. 이 키가 든 `orai.toml`은 0.9.x가 읽지 못한다.

**CodeGraph 재색인 권고.** CodeGraph를 올리면 `codegraph status --json`이 `reindexRecommended: true`를 낼 수 있다(1.6.6·1.6.7). `orai setup`(`orai upgrade` 포함)과 `orai code init`은 그 폴더나 색인이 끝나지 않은 폴더(`index.state`가 complete가 아님)를 검사에 쓴 실행 파일의 `codegraph index --quiet <폴더>`로 다시 짓는다. 몇 분 걸릴 수 있고, 실행 중인 역할 세션의 `codegraph` 서버는 CodeGraph가 잠시 비켜나게 한다. setup에서 실패하면 `codegraph: rebuild failed: …`로 알리고 나머지는 이어간다. `orai doctor`와 `orai code check`는 읽기만 하며, 프로젝트 폴더면 `codegraph`, 역할 worktree면 `codegraph.worktrees`를 degraded로 알리고 `orai code init`을 안내한다(실행 파일 경로는 `--json`의 `detail.binary`). 값이 없는 옛 버전은 판단하지 않는다.

| 종료 코드 | 의미 |
|---|---|
| 0 | 모든 확인 항목 healthy (선택 연동의 not-configured 포함) |
| 1 | 일부 degraded / not-ready / 선택 연동 blocked, 또는 프로젝트를 찾지 못함 |
| 2 | 사용법·설정 오류 |
| 3 | 코어(사용 중인 provider와 로그인, 메일함) blocked |

**낡은 지침(`guidance`).** AGENTS.md의 Orai 블록, 스킬 파일이 실행 중인 Orai가 만들 내용과 다르거나, 역할 지침에 이전 버전의 Orai 블록이 남아 있으면 degraded이고 그 파일을 알린다. Orai를 올린 뒤나 생성 파일을 손으로 고쳤을 때 나온다. `orai setup`이 그 파일과 블록만 다시 쓰고 원본을 `.orai/backups/`에 남긴다.

**문서 낡음(`docs.stale`).** `orai.toml`의 `[docs.owners]`가 경로 패턴(git glob, 프로젝트 폴더 기준)마다 그것을 설명하는 문서를 적는다. doctor는 문서마다 마지막으로 커밋된 뒤 그 경로를 바꾼 커밋 수와 커밋하지 않은 변경을 보고, 있으면 Optional에 문서와 경로를 보인다. 문서 자신에 커밋하지 않은 수정이 있으면 고치는 중으로 보고 알리지 않는다. 참고용이라 종료 코드를 바꾸지 않고, 문서를 다시 커밋하거나 확인을 기록하면 사라진다. 맞는 파일이 없는 패턴, 없거나 커밋되지 않은 문서는 not-checked로 이름을 보이고 나머지는 비교한다. 저장소가 아니거나 얕은 clone이면 전체가 not-checked다. 표가 없으면 not-checked와 함께 적는 법을 알린다. 표의 형식은 `orai setup --help`의 "documents that describe code"에 있고, 이 저장소의 `orai.toml`이 예다. GitHub CODEOWNERS가 경로 패턴으로 검토자를 정하는 것과 같은 모양이며, 사람 대신 문서를 가리킨다. 역할 worktree에서 실행하면 그 worktree의 `orai.toml`과 문서, 이력을 비교하고 이유에 폴더를 적는다. doctor의 다른 항목은 프로젝트 폴더를 본다.

```toml
[docs]
ignore = ["**/*_test.go"]

[docs.owners]
"internal/cli/doctor.go" = ["docs/operations.md#진단", "README.md"]
```

- **절**: `문서#제목`은 그 제목부터 같거나 높은 단계의 다음 제목 앞까지(하위 절 포함)다. 그 절의 글이 바뀐 커밋만 갱신으로 본다. 다른 절을 고치거나 절의 자리만 옮긴 커밋은 갱신이 아니다. 큰 문서는 절로 적어야 다른 절의 수정이 낡은 절을 가리지 않는다.
- **제목 적는 법**: 문서에 적힌 제목이나 GitHub 앵커를 쓴다. 대소문자와 백틱·괄호 같은 기호의 차이는 무시하고, 일부만 적은 것은 맞지 않는다. `#`으로 시작하는 제목만 읽고 코드 블록 안은 건너뛴다. 맞는 제목이 없거나 둘 이상이면 not-checked로 알린다. 제목을 바꾸면 표도 고친다.
- **빼는 경로**: `[docs]`의 `ignore`에 맞는 파일의 변경은 세지 않는다. 테스트처럼 문서가 설명하지 않는 파일을 적는다.

문서를 읽어 보니 고칠 것이 없으면 커밋 메시지에 `Docs-Checked: <알린 이름>`을 남긴다. 그 커밋까지의 변경은 확인한 것으로 본다. `문서#제목`은 그 절만, `문서`는 그 문서의 모든 절을 확인한 것이다. 이름마다 한 줄이다.

```sh
git commit --trailer 'Docs-Checked: docs/operations.md#진단' --trailer 'Docs-Checked: README.md'
git commit --allow-empty -m "Check documents" --trailer 'Docs-Checked: README.md'   # 커밋할 것이 없을 때
```

- git은 메시지의 **마지막 문단**만 trailer로 읽는다. `Co-Authored-By:` 같은 줄이 있으면 빈 줄 없이 그 옆에 둔다.
- squash merge하면서 커밋 메시지를 지우거나 줄이 마지막 문단에서 밀려나면 기록도 사라지고 문서가 다시 나온다. 합친 커밋의 메시지 끝에 다시 적는다.
- 브랜치를 합친 merge 커밋은 문서 갱신으로도 코드 변경으로도 세지 않는다. 합쳐진 커밋을 각각 본다.

**역할 지침 뒤처짐(`guide.<역할>`).** 역할 지침을 worktree에서 고쳐 올렸는데 프로젝트 폴더를 갱신하지 않았으면 "is behind origin/trunk (as of the last fetch)"로 알린다(status와 세션 안내는 "origin/trunk보다 뒤처짐 (마지막 fetch 기준)"). 그 폴더를 쓰는 다른 역할을 확인한 뒤 프로젝트 폴더에서 `git pull`하면 다음 세션부터 새 지침으로 열린다. Orai는 fetch·pull을 하지 않으므로, 원격의 최신 상태를 보려면 먼저 `git fetch`한다. `orai status`의 `지침` 칸과 세션을 열 때의 안내도 같은 내용을 보인다. 프로젝트 폴더에서 고쳤으면 커밋하지 않은 수정("has uncommitted changes" → 커밋한 뒤 push)과 올리지 않은 커밋("has commits not pushed" → push)을 나눠 알린다. `orai setup`이 이전 버전의 Orai 블록을 걷어낸 것처럼 블록 안만 바뀐 것은 문제가 아니다: doctor는 Optional에 커밋할 파일만 보인다.

**Codex hook 신뢰(`hook.codex`).** 이 컴퓨터에서 실행한 Codex 역할이 있으면 Codex에게 Orai hook(SessionStart, Interrupt, Stop)의 신뢰 상태를 묻는다. degraded(untrusted·modified)면 다음에 Codex 역할을 열 때 `/hooks`에서 Orai hook을 신뢰한다. "unknown"은 Codex가 답하지 않았다는 뜻이며 신뢰됐다는 뜻이 아니다. 함께 보이는 마지막 hook 실행 시각은 그때 hook이 돌았다는 것만 뜻한다. 멈춘 Codex 역할의 `orai status` 알림 칸에도 그 시각이 보인다.

**메시지 하나 따라가기(`orai trace`).** 메시지가 어느 단계에서 멈췄는지 보려면 `orai trace <ID>`(끝 8자리도 된다)를 쓴다. 적재(보낸 사본), 배달(수신자마다 받지 않음·받음·dlq), 알림(언제, 어느 provider·프로세스·실행이 알렸는지), 수신(영수증), 회신을 단계마다 `evidence`·`no_evidence`·`error`로 보이고, 근거가 없으면 다음 단계를 붙인다. 알림 기록은 0.11.0부터, 역할이 실행 중일 때만 남는다. 그 전 메시지나 passive 메시지에 기록이 없는 것은 정상이다. 다른 메일함은 헤더만 읽는다. 메시지를 찾지 못하면 종료 코드 3. `--json`은 스키마 `orai/trace/v1`.

JSON의 `next_action`이 "Next steps"에 나오는 조치다. `doctor`는 아무 상태도 바꾸지 않는다. 복구는 아래의 명시적 명령으로 한다.

## shelf (문서 검색)

shelf는 등록한 Markdown 폴더(기본 `docs/`)를 찾아보는 프로젝트 문서 검색이다. 문서를 옮기거나 정리하지 않는다.

| 엔진 | 준비 | 되는 것 | 쓰는 때 |
|---|---|---|---|
| 내장 키워드 검색 (표준) | 없음 | `orai search`의 절·줄 단위 키워드 결과, `--also`. 고친 문서가 바로 검색된다 | `engine`이 없고 이 컴퓨터에 QMD 색인이 없을 때, 또는 `engine = "builtin"` |
| QMD (선택) | 설치, 모델, 서버, 색인 | 의미 검색, MCP `shelf`, 자동 sync | `engine = "qmd"`, 또는 `engine`이 없고 이 컴퓨터에 색인이 이미 있을 때 |

내장 검색만 쓰면 이 절에서 `collections`, `context`, `smoke` 설정만 보면 된다. "처음 준비", "평소 사용", "명령", "역할 세션 밖에서 쓰기"는 QMD를 켠 경우의 절차다. 지금 쓰는 엔진은 `orai doctor`의 `shelf` 항목에 나온다.

원본은 저장소의 파일이다. 같은 안내가 `orai shelf --help`에 있다.

### 처음 준비

QMD를 켤 때만 한다. 먼저 `orai.toml`의 `[integrations.shelf]`에 `engine = "qmd"`를 적는다.

1. **QMD 설치**: `orai setup`이 설치한다(`mise use -g 'npm:@tobilu/qmd[node=24]'`).
2. **문서 넣기**: `docs/`(또는 `collections`에 적은 폴더)에 Markdown 파일을 둔다. `orai setup`은 폴더가 없으면 시작 페이지 `docs/README.md`를 만든다.
3. **색인 만들기**: `orai shelf init`. QMD를 켰고 설치돼 있으며 문서가 있으면 `orai setup`이 이 단계를 대신 실행한다.
   - 첫 실행 때 임베딩 모델(약 0.6 GB)을, 첫 실제 검색(`orai doctor --deep` 포함) 때 검색용 모델(약 2 GB)을 `~/.cache/qmd/models`에 받는다. 모델은 프로젝트끼리 공유하므로 한 번만 받는다.
   - 색인과 설정은 이 프로젝트의 `.orai/shelf/`에만 생긴다.
4. **확인**: `orai doctor`에서 `shelf.*` 항목이 `✓`인지 본다. 실제 검색까지 확인하려면 `orai doctor --deep`을 쓴다.

### 설정 (`orai.toml`의 `[integrations.shelf]`)

| 키 | 기본값 | 설명 |
|---|---|---|
| `engine` | 없음 | `"qmd"`는 QMD, `"builtin"`은 내장 검색. 없으면 이 컴퓨터에 QMD 색인이 있을 때만 QMD |
| `collections` | `{ docs = "docs" }` | 검색할 묶음. `이름 = "폴더"`(프로젝트 폴더 기준)는 그 폴더 아래의 모든 `.md`를 넣는다. 폴더의 일부만 넣으려면 `이름 = { path = "폴더", pattern = "패턴" }`으로 쓴다 |
| `port` | 프로젝트 경로에서 계산 (18200~18999) | 서버 포트를 고정한다. 주소를 설정 파일에 적어 둘 때([역할 세션 밖에서 쓰기](#역할-세션-밖에서-쓰기))와 계산된 포트를 다른 서버가 쓰고 있을 때 지정한다 |
| `embed_model` | Qwen3-Embedding-0.6B Q8 | 첫 `orai shelf init` 때만 읽는다. 이후 변경은 아래 "모델 변경"을 따른다 |
| `[integrations.shelf.smoke]` | 없음 | `--deep`이 올바른 문서가 검색되는지 확인할 질의. [진단](#진단) 참고 |
| `[integrations.shelf.context]` | 없음 | 폴더별 한 줄 설명. 검색 결과에 `context`로 붙는다. [폴더에 설명 달기](#폴더에-설명-달기-context) 참고 |

`[integrations.shelf]` 표가 없으면 shelf를 쓰지 않는 프로젝트로 본다.

**폴더를 나눠 등록하기.** 묶음을 나누면 에이전트가 검색 범위를 좁힐 수 있다. 한 폴더와 그 하위 폴더를 따로 묶으려면 바깥 폴더에 하위 폴더로 내려가지 않는 패턴을 준다.

```toml
[integrations.shelf.collections]
core = { path = "docs", pattern = "*.md" }   # docs 바로 아래 문서만
adr = "docs/adr"                             # docs/adr 아래 전부 (패턴 생략 = "**/*.md")
product = "docs/product"
```

- 패턴은 그 폴더 기준이다. `*.md`는 그 폴더의 파일만, `**/*.md`는 하위 폴더까지 포함한다.
- 쉼표로 대안을 나열하거나(`*.md,*.txt`) 중괄호로 묶는다(`{guides,adr}/**/*.md`). 내장 검색과 QMD가 패턴을 같게 읽는다(QMD가 색인하지 않는 경로는 내장 검색만 찾는다).
- 폴더나 파일 이름 하나를 통째로 `!(archive|notes)`로 쓰면 그 이름들이 아닌 것에 맞는다(`!(archive)/**/*.md`). `!`로 시작하는 항목은 제외다(`**/*.md,!notes/**`). 제외만 있으면 아무것도 고르지 않는다.
- 그 밖의 extglob(`@(…)`, `+(…)`, `*(…)`, `?(…)`, 이름 일부에 섞인 `!(…)`)은 내장 검색이 읽지 못한다. 그런 묶음은 `orai doctor`의 `shelf.patterns`가 알린다.
- 패턴 없이 `docs`와 `docs/adr`을 함께 적으면 `docs/adr`의 문서가 두 번 색인된다. `orai doctor`가 `shelf.collections`로 알려 준다.
- `collections`를 고친 뒤에는 `orai shelf stop && orai shelf refresh`를 실행한다. 새 묶음을 추가하고, 폴더나 패턴이 바뀐 묶음을 다시 등록하고, `orai.toml`에서 지운 묶음을 색인에서 뺀다. 다른 묶음과 모델, DB 파일은 그대로 둔다.
- `recover`는 서버만 다시 켜므로 색인을 고치지 않는다. 선언과 색인이 다르면 무엇이 다른지 알려 주고 위 명령을 안내한다.

### 폴더에 설명 달기 (context)

폴더의 문서가 무엇을 위한 것인지 한 줄로 적어 두면, 그 폴더에서 나온 검색 결과마다 설명이 `context`로 붙는다. 읽는 쪽은 문서를 열기 전에 결정 기록인지 제품 스펙인지 구분할 수 있다. 묶음을 나누지 않고도 문서의 종류를 알려 줄 수 있는 가벼운 방법이다.

```toml
[integrations.shelf.context]
"docs/product" = "화면별 제품 스펙: 사용자 흐름, 동작, 수용 기준"
"docs/adr" = "설계 결정의 배경, 대안, 선택 이유. 지금도 유효한지는 본문에서 확인한다"
"docs/troubleshooting" = "오류 증상, 원인, 재현 조건, 복구 절차"
```

- 키는 프로젝트 폴더 기준 경로다(`"."`은 전체). 묶음에 속하거나 묶음을 포함하는 경로여야 한다. 설명은 한 줄이다.
- 설명은 묶음이 아니라 폴더에 붙는다. 나중에 `docs/adr`을 따로 묶어도 같은 선언이 그대로 적용된다. 바깥 폴더의 설명과 안쪽 폴더의 설명은 바깥 것부터 차례로 함께 붙는다.
- 고친 뒤에는 `orai shelf recover`를 실행한다. 서버를 멈추지 않고 색인도 다시 만들지 않으며, 다음 검색부터 반영된다. `init`과 `refresh`도 같이 적용하므로 새 checkout이나 색인을 다시 만든 뒤에도 설명이 복원된다.
- 표가 있으면 색인의 설명은 표와 같아진다. 표에 없는 설명은 본문을 출력한 뒤 지운다. 표가 없으면 Orai는 색인의 설명을 건드리지 않는다. 빈 표(`[integrations.shelf.context]`만 적음)는 "설명 없음"을 선언한 것이다.
- 선언과 색인이 다르면 `orai doctor`가 `shelf.context`로 알려 준다. 설명을 선언하지 않은 프로젝트에는 이 항목이 나오지 않는다.
- 설명은 어떤 문서가 검색되는지와 순위를 바꾸지 않는다(QMD 2.8.3은 설명을 임베딩과 재순위에 넣지 않고 결과에 붙이기만 한다). 설명의 내용은 프로젝트가 소유한다. 규칙이나 판정 근거가 아니라 문서의 용도와 범위를 알려 주는 글로 쓴다.

**세션이 실제로 보는 것.** 검색 결과 전체가 모델에 전달되는지는 provider마다 다르다([호환성](compatibility.md#shelf-결과가-모델에-전달되는-범위)). 확인한 버전의 Codex는 결과에서 경로·제목·점수만 보고 `context`와 발췌, `get`이 돌려준 본문은 보지 못한다. 그래서 프로젝트 지침은 "shelf로 찾고, 원문은 파일로 읽는다"를 기준으로 한다. 결과의 경로는 `묶음 이름/묶음 안 경로`이므로 묶음의 폴더(`orai.toml`)를 앞에 붙이면 실제 파일이다. 폴더별 설명도 `orai.toml`에 있으므로 어느 provider든 읽을 수 있다.

### 평소 사용

| 상황 | 명령 |
|---|---|
| 문서를 추가하거나 고치거나 지웠다 | 역할 세션이 떠 있으면 자동으로 갱신된다(아래). 세션 밖에서 바로 찾으려면 `orai shelf sync` (서버는 계속 돈다) |
| `collections`를 바꿨다 | `orai shelf stop && orai shelf refresh` |
| 폴더 설명(`context`)을 고쳤다 | `orai shelf recover` |
| 재부팅 뒤 서버가 꺼졌다 (`shelf.server`가 `✗`) | `orai shelf recover` |
| 지금 검색이 되는지 확인 | `orai shelf check` |
| 서버 끄기 | `orai shelf stop` |

역할 세션이 떠 있는 동안 Orai는 3초마다 묶음의 문서를 확인하다가 문서가 바뀌고 3초간 조용하면 `orai shelf sync`와 같은 동작을 실행한다. 꺼진 서버도 켠다. 결과는 `.orai/shelf/autosync.log`에 남고 터미널에는 찍지 않는다. 아직 `orai shelf init`을 하지 않은 프로젝트에서는 아무것도 하지 않는다. `.gitignore` 등 git이 무시하는 문서와 QMD가 건너뛰는 폴더(`build`, `node_modules` 등)의 변경에는 반응하지 않는다. 무시된 문서를 고쳤다면 `orai shelf sync`를 직접 실행한다.

역할이 여럿 떠 있어도 문서를 확인하는 것은 한 역할의 호스트뿐이다(`.orai/shelf/autosync.lock`을 잡은 쪽). 그 역할이 끝나면 다른 역할이 다음 주기에 넘겨받는다. `orai doctor`의 `shelf.autosync`가 확인하는 역할과 마지막 sync 시각을, `orai status`가 역할마다 확인 중인지 대기 중인지를 보여 준다.

자동 sync만 끄려면 `[integrations.shelf]`에 `autosync = false`를 넣는다(이 컴퓨터만이면 `orai.local.toml`). 떠 있는 세션도 다음 주기(3초) 안에 멈춘다. QMD 검색과 `orai shelf sync`는 그대로 쓴다.

### 명령

```sh
orai shelf init      # 설정이 없을 때만 생성(기본 모델 Qwen3-Embedding-0.6B Q8), update·embed, 서버 시작, 검증
orai shelf recover   # 기존 설정·DB·모델 보존, 꺼진 서버 시작, 폴더 설명 적용, 검증 (재부팅 후 필요)
orai shelf sync      # 바뀐 문서의 색인·임베딩 갱신, 폴더 설명 적용, 검증. 서버를 멈추지 않고, 꺼져 있으면 켠다
orai shelf refresh   # 묶음을 orai.toml에 맞추고 문서·임베딩 갱신 후 시작·검증 (서버가 떠 있으면 거부)
orai shelf check     # 상태 변경 없이 전체 검증 (vector-only → lex+vec → 본문)
orai shelf stop      # 이 프로젝트 index의 서버만 중지
```

- 서버는 `127.0.0.1:<프로젝트 포트>`에서 실행하고, 포트는 `orai doctor`의 `shelf.server.detail.endpoint`로 확인한다. PID와 로그는 `~/.cache/qmd/mcp-orai-<id>.pid|log`에 있다. 다른 프로젝트 서버와 기존 Pockets `8181` 서버는 건드리지 않는다.
- 포트가 다른 index의 서버에 점유돼 있으면 거부하고 그대로 둔다. `orai.toml`의 `integrations.shelf.port`로 다른 포트를 지정한다.
- `sync`는 서버가 떠 있는 채로 실행한다. 연결된 세션이 끊기지 않고 다음 검색부터 바뀐 문서가 나온다. 묶음 선언이 색인과 다르면 색인을 고치지 않고 `refresh`를 안내한다.
- `init`·`refresh`는 묶음을 지우고 다시 등록할 수 있으므로 검색이 없는 시점에 `orai shelf stop`을 먼저 실행한 뒤 수행한다. 서버를 다시 시작하면 연결돼 있던 세션은 shelf에 다시 연결해야 할 수 있다.
- 손상되었거나 다른 프로젝트의 DB를 자동으로 지우지 않는다. 검색 도중 자동 재색인, 모델 다운로드, 서버 재시작도 하지 않는다.
- **모델 변경**은 명시적 재구축 작업이다. 서버를 중지하고, `.orai/shelf/orai-<id>.yml`의 `models.embed`를 바꾼 뒤 `QMD_CONFIG_DIR=.orai/shelf INDEX_PATH=.orai/shelf/index.sqlite qmd --index orai-<id> embed -f`를 실행하고 `orai shelf recover`로 검증한다. 모델 이름, revision, 파일 fingerprint, 메모리 요구량을 기록한다.
- 기본 모델은 한국어·영어 혼합 문서용 초기 후보일 뿐이며 한국어 품질을 보장하지 않는다. `integrations.shelf.smoke`에 이 프로젝트 문서에만 있는 사실을 넣어 recall을 점검한다.
- 현재 한계: 재부팅하면 서버가 내려간다. 첫 버전은 수동 `recover`만 제공하고, 상시 supervisor(launchd)는 필요와 지원 범위를 확인한 뒤 추가한다. CPU fallback(`QMD_FORCE_CPU=1`)은 설치된 바이너리에서 아직 검증하지 않았다.

### 역할 세션 밖에서 쓰기

역할 세션(`orai <역할>`)에는 MCP 서버 `shelf`가 자동 연결된다(Claude는 프로세스 인자, Codex는 역할 작업 폴더 `.codex/config.toml`의 Orai 블록). 이름은 모든 프로젝트에서 `shelf`다. Desktop 앱이나 그냥 실행한 `claude`·`codex`처럼 역할 세션이 아닌 곳에서 쓰려면 프로젝트의 MCP 설정에 직접 적는다.

```toml
# .codex/config.toml (Codex)
[mcp_servers.shelf]
url = "http://127.0.0.1:18338/mcp"
```

```sh
claude mcp add --transport http --scope project shelf http://127.0.0.1:18338/mcp   # Claude Code, .mcp.json에 기록
```

주소를 파일에 적었으면 `orai.toml`에 포트를 고정한다. 기본 포트는 프로젝트 경로에서 계산하므로 다른 컴퓨터나 다른 경로의 checkout에서는 달라진다.

```toml
[integrations.shelf]
port = 18338
```

`orai doctor`의 `shelf.registration`이 이 두 파일을 읽어 확인한다. Orai는 이 파일들을 고치지 않는다.

Claude Code에 프로젝트 범위로 등록하면 Claude 역할 세션에서는 `shelf`가 두 곳(프로젝트 설정과 Orai가 넘긴 인자)에 있게 된다. 두 주소가 같으면 어느 쪽이 쓰여도 같은 서버이므로, 이 진단이 주소가 같은지를 확인한다. 이름이 겹칠 때 Claude Code가 경고나 오류를 내는지는 실제 세션으로 확인하지 못했다.

| 상태 | 뜻 | 조치 |
|---|---|---|
| `-` not-configured | 두 파일 어디에도 없다. 역할 세션만 쓴다면 문제가 아니다 | 필요하면 Optional에 나오는 주소로 등록한다 |
| `✓` healthy | `shelf`가 이 프로젝트 서버 주소로 적혀 있고 포트가 `orai.toml`에 고정돼 있다 | 없음 |
| `!` degraded | 주소가 다르다, 이 서버가 다른 이름(예전 `wiki-<프로젝트>`)으로 적혀 있다, 파일을 읽을 수 없다, 주소는 맞지만 포트가 고정돼 있지 않다 | Next steps에 고칠 파일과 값이 나온다 |

`--deep`에서는 Claude 역할이 있을 때 `claude mcp get shelf`로 Claude Code의 사용자·로컬 범위도 확인한다. 같은 이름의 서버가 다른 주소로 등록돼 있으면 알린다. 그런 경우 역할 세션이 어느 쪽을 쓰는지는 Claude Code 문서에 나와 있지 않고 직접 확인하지도 못했다.

## OpenSpec (스펙)

OpenSpec은 프로젝트의 스펙 계층이다. 기능별 스펙은 `openspec/specs/<기능>/spec.md`(요구 `### Requirement:`와 시나리오 `#### Scenario:` WHEN/THEN)에, 진행 중인 변경은 `openspec/changes/<변경>/`(proposal, 스펙 델타, design, tasks)에 둔다. 탐색부터 보관까지의 단계는 OpenSpec 스킬이 안내한다. 역할 세션에서 그 스킬이 사용자에게 묻는 곳을 메시지로 바꾸는 법은 Orai 스킬의 "OpenSpec과 함께", 역할 사이 인계·보고 형식은 `references/roles.md`에 있다.

```sh
orai setup                                   # init과 OpenSpec 스킬 전역 설치 (없을 때만)
openspec update                              # OpenSpec을 올린 뒤, 프로젝트 밖에서: 전역 스킬 갱신
openspec list                                # 진행 중인 변경
openspec validate --specs                    # 본 스펙 검증 (`orai doctor --deep`도 실행한다)
```

- **규칙 두는 곳**: 프로젝트 규칙은 `openspec/config.yaml`의 `context`, `rules`(산출물별), `operations`(apply·archive 안내)에 둔다. 새 프로젝트의 시작값에는 proposal(하는 것과 하지 않는 것), design(있던 동작을 바꿀 때 쓰는 곳과 유지·변경·제거), tasks(따로 판정할 수 있는 항목) 규칙이 들어 있다. `orai setup`은 이미 있는 규칙을 바꾸지 않으므로 필요하면 직접 옮긴다.
- **lifecycle**: `orai setup`은 `config.yaml`의 `# orai:begin`~`# orai:end` 블록에 동작 두 개를 둔다. OpenSpec이 이 블록 안에 쓴 설정(`skillsScope`, `githubCopilot` 등)은 setup과 `setup --uninstall`이 블록 뒤로 옮겨 남긴다. `orai-report`는 구현이 끝나면(`change.apply.completed`, `auto`) Orai 역할 세션일 때만 받은 todo에 완료를 보고하게 한다. `orai-docs`는 보관하기 전에(`change.archive.before`, `auto`) `orai doctor`의 `docs.stale`이 이름 댄 문서를 이 change에서 고치거나 확인을 기록하게 한다(아래 "문서 낡음"). OpenSpec은 최상위 `lifecycle:`을 하나만 읽으므로, 파일에 자기 `lifecycle:`이 있으면 Orai는 블록을 더하지 않는다. 그때는 아래를 그 `actions`·`triggers`에 옮겨 적는다(`openspec lifecycle actions`로 확인).

```yaml
  actions:
    orai-report:
      title: Orai 역할에 완료 보고
      description: 역할 세션에서 구현이 끝나면 맡긴 역할에게 완료를 보고한다
      instructions: |
        Orai 역할 세션(환경변수 ORAI_ROLE이 있다)에서만 한다. 아니면 아무것도 하지 않는다.
        이 change로 받은 열린 todo(`orai inbox --open`)가 있으면 검증한 뒤 `orai todo done <ID> --file <보고>`로 보고한다.
        보고 형식은 .agents/skills/orai/references/roles.md의 "보고 형식"이다. 받은 todo가 없으면 하지 않는다.
    orai-docs:
      title: 소유 문서 갱신 확인
      description: 보관하기 전에 바뀐 경로를 설명하는 문서가 따라 갱신됐는지 본다
      instructions: |
        `orai doctor --json`에서 component가 `docs.stale`인 항목의 `detail`을 본다. 항목이나 `detail`이 없으면 넘어간다.
        `stale`: 문서마다 이 change가 바꾼 동작을 설명하는 문장을 찾아 이 change에서 고친다.
        고칠 문장이 없으면 커밋 메시지의 마지막 문단에 `Docs-Checked: <알린 이름>`을 남긴다(`git commit --trailer`, 이름마다 한 줄).
        `unmatched`·`unchecked`: `orai.toml`의 `[docs.owners]`에서 틀린 경로를 고친다. 사용자에게 묻지 않는다.
  triggers:
    - on: change.apply.completed
      action: orai-report
      mode: auto
    - on: change.archive.before
      action: orai-docs
      mode: auto
```
- **preset**: `config.yaml`이 `presets:`로 preset(2.4.0부터)을 연결하면 setup과 doctor가 `openspec lifecycle actions --json`을 읽는다. OpenSpec은 같은 동작이 프로젝트와 preset 양쪽에 있으면 그 preset을 쓰는 change에 동작을 하나도 주지 않으므로, preset이 `orai-report`나 `orai-docs`를 주면 `orai setup`은 프로젝트의 Orai 블록을 걷어낸다(`openspec preset extract` 뒤에 `orai setup`을 한 번 실행한다). 그때부터 두 동작은 preset 소유다. Orai는 preset 파일을 고치지 않고, 이 버전의 내용과 다르면 doctor가 알린다. 위 YAML로 고친다. preset을 읽지 못하면 setup은 `config.yaml`을 그대로 두고 알린다.
- **schema**: doctor는 `config.yaml`의 `schema`가 OpenSpec이 찾지 못하는 이름이면 쓸 수 있는 이름과 함께 알린다. `--deep`은 `openspec/schemas`를 `openspec schema validate`로 검증한다. `openspec schema`는 실험 기능이라 결과를 읽지 못하면 확인하지 못한 것(`·`)으로만 보인다. 어떤 schema를 쓸지는 프로젝트가 정한다.
- **기록할 곳**: 스펙은 요구와 동작 계약, change는 설계·기술 결정과 구현 단계, 이슈 트래커는 실검증·재검증·테스트 보강·버그를 담는다. 새 프로젝트의 시작 규칙에 들어 있고, 기존 `config.yaml`에는 직접 적는다.
- **텔레메트리**: OpenSpec은 명령 이름과 버전을 보낸다. Orai는 역할 세션과 자기 실행에 `OPENSPEC_TELEMETRY=0`을 넣는다. 켜려면 `[integrations.openspec]`에 `telemetry = true`를 적는다. 역할 세션 밖에서 직접 실행할 때는 사용자의 설정을 따른다.
- **스킬을 프로젝트에 두기**: 팀이 스킬을 저장소에 함께 두려면 `openspec init --tools claude,codex --scope project`를 실행하고 커밋한다. Orai는 그 스킬을 지우거나 고치지 않고, 갱신은 프로젝트 안에서 `openspec update`로 한다. 전역으로 돌아가려면 `openspec init --tools claude,codex --scope global`을 직접 실행한다(프로젝트의 스킬이 지워진다).
- **전역 파일**: `openspec init`은 OpenSpec 자체의 프로젝트 목록(`~/.local/share/openspec/projects.json`)을 갱신하고 스킬을 `~/.claude/skills`·`~/.agents/skills`에 깐다. 프로젝트에 있는 스킬 구성에 맞춰 `~/.config/openspec/config.json`의 profile도 바꿀 수 있다. Orai는 그 스킬과 `~/.config/openspec/`을 직접 고치지 않는다.
- **쓰지 않으려면**: `orai.toml`에서 `[integrations.openspec]`을 지운다. 진단에서 빠지고, 스킬의 흐름은 프로젝트 규칙이 정한 스펙 위치를 따른다.

## CodeGraph

CodeGraph는 없으면 `orai setup`이 설치한다(`mise use -g codegraph`). 색인, 갱신, 역할 세션 연결도 Orai가 맡는다.

```sh
orai setup         # 없으면 CodeGraph 설치와 그래프 만들기
orai code init     # 프로젝트 폴더, 역할 worktree, 지금 있는 worktree마다 그래프 만들기 (orai setup도 한다)
orai code sync     # 만든 그래프를 파일에 맞게 갱신 (역할 세션 밖에서 바로 찾을 때)
orai code check    # 진단과 smoke 심볼 조회
```

- 그래프는 checkout마다 따로 둔다(`.codegraph/`). 역할이 자기 worktree에서 고친 코드는 그 checkout의 그래프에만 반영되기 때문이다. `git worktree add`로 역할 작업 폴더나 하위 세션용 worktree를 새로 만들었으면 그 안에서 `orai code init`을 실행한다. 그래프가 있는 같은 저장소의 worktree 가운데 가장 적게 다른 것(바뀐 파일과 커밋하지 않은 파일 수가 가장 적은 것, 같으면 메인 checkout)의 그래프를 복사하고 `codegraph sync`로 맞춘다. 복사하는 것은 `codegraph.db`와 `codegraph.db-wal`뿐이다(원본 서버의 `writer.pid`·`daemon.pid`를 옮기면 복사본 서버가 auto-sync 없이 뜬다, 0.8.1에서 고침). 복사할 그래프가 없거나 복사본이 열리지 않으면 처음부터 만든다. 그래프가 있는지는 `.codegraph/codegraph.db`로 판단한다(`.codegraph/.gitignore`만 커밋된 폴더는 그래프가 아니다). `orai doctor`의 `codegraph.worktrees`가 빠진 곳을 알려 준다. 역할 세션의 `codegraph` 서버는 역할 worktree 경로로 시작하므로, 하위 세션이 자기 worktree를 물으려면 codegraph 도구 호출에 그 worktree의 절대경로를 `projectPath`로 넘긴다(`orai code init`이 끝에 알려 준다). `orai search --in code`는 현재 폴더를 쓰므로 따로 할 일이 없다.
- CodeGraph를 올렸거나 색인이 끝나지 않아 CodeGraph가 재색인을 권하면, `orai code init`과 `orai setup`이 그 그래프를 다시 짓는다([진단](#진단)의 "CodeGraph 재색인 권고").
- 역할 세션에는 그 역할의 작업 폴더에 그래프가 있을 때만 MCP 서버 `codegraph`가 연결된다(`codegraph serve --mcp --path <작업 폴더>`). 이 서버가 파일 변경을 감시해 그래프를 스스로 갱신한다.
- Orai는 `codegraph install`을 실행하지 않고 전역 에이전트 설정을 바꾸지 않는다. 전역에 직접 등록한 `codegraph`가 따로 있으면 Orai가 넘긴 쪽이 쓰인다(Codex 0.171.0의 유효 설정, Claude Code 2.1.325의 비대화형 실행에서 확인. 역할 세션 TUI와, 전역 설정의 도구별 승인(`tools.*`)이 남는지는 미검증).
- `orai search --in code`는 검색하는 위치에서 가장 가까운 그래프를 쓴다. 빈 검색이나 부정확한 호출 관계를 코드가 없다는 근거로 삼지 않는다.

## 복구 표

| 증상 | 조치 |
|---|---|
| `already running` | 기존 터미널을 사용한다. lock을 강제로 지우지 않는다 |
| `상태 일시정지` (`suspended: true`, doctor `role.<역할>` degraded) | 그 역할 터미널에서 Ctrl+Z로 멈춘 세션이다. 역할을 잡고 있지만 답하지 않고 알림도 받지 못한다. 그 터미널에서 `fg`로 되살린 뒤 이어 쓰거나 끝낸다 |
| `orai inbox --open`에 지난 요청이 많다 | 다른 경로로 끝낸 요청이면 `orai inbox --close --before 14d --dry-run`으로 본 뒤 닫는다. 앞으로는 끝낸 요청에 닫는 답을 보낸다(스킬의 "요청 닫기") |
| 저장된 대화 없음·경로 변경 | transcript나 worktree를 되살리거나 `--fresh`. 최근 대화를 추측하지 않는다 |
| Codex가 hook 신뢰를 다시 묻는다 | `/hooks`에서 명령을 확인하고 신뢰한다. Codex는 Orai가 넘긴 hook의 신뢰를 컴퓨터에 하나만 저장하고 그 hash에 명령이 들어간다(Codex 0.171.0에서 확인). 0.10.0부터 명령이 버전·프로젝트와 무관한 고정 문자열이라 0.10.0으로 올린 뒤 한 번만 묻는다 |
| `/clear` 했는데 다음 실행이 이전 대화로 재개된다 | Codex는 clear 뒤 첫 입력이 있었는지와 `/hooks` 신뢰를, Claude는 SessionStart hook 오류를 확인한다 |
| 세션 ID 미수집 | Codex `/hooks` 신뢰, Claude SessionStart hook 오류를 확인한 뒤 `--fresh` |
| `준비 안 됨 · <까닭>`, 보낸 뒤 `<역할> is running but gets no notification` | 메시지는 메일함에 남아 있고 준비되면 알린다. 다시 보내지 않는다. `hook이 아직 돌지 않음`: Codex는 `/hooks` 신뢰를 확인하고 첫 입력을 보낸다. `hook이 신원 기록을 거부함`·`알림 실패`: 뒤에 붙은 오류를 보고 그 역할을 끝낸 뒤 `orai <역할>`로 다시 연다. `알림 연결이 아직 준비되지 않음`: Claude는 `/mcp`에서 orai 채널을 확인한다. `Claude Code가 알림을 받지 않음: <변수>`: 아래 행을 본다. 연 지 1분이 지나면 `orai doctor`가 `role.<역할>`을 degraded로 알린다 |
| `Claude Code가 알림을 받지 않음: <변수>`, 시작할 때 `<변수>가 켜져 있어 …` | Claude Code가 기능 플래그를 받지 않아 channel 알림을 버린다. `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC`·`DISABLE_TELEMETRY`는 `0`이어도, `CLAUDE_CODE_DISABLE_FEATURE_FLAGS`·`DISABLE_GROWTHBOOK`·`DO_NOT_TRACK`은 참일 때 그렇다. 셸, 역할 mise 환경, Claude Code 설정 파일의 `env`에서 그 변수를 뺀 뒤 역할을 다시 연다. 그대로 쓰려면 역할에게 `orai inbox`를 실행하게 한다. Orai는 이 변수를 바꾸지 않는다 |
| Claude 알림 준비 안 됨 | channel 동의·MCP 연결·`channel_ready` 호출 여부를 `orai status`로 확인. 초기 연결 중 잠깐 `no MCP server configured`가 보일 수 있다. 알림 항목에 `같은 역할의 채널 N개 대기 (pid …)`가 있으면 같은 역할의 Claude 대화가 둘 이상 떠 있고 알림은 그중 하나로만 간다. 그 역할의 Claude를 모두 끈 뒤 `orai <역할>`로 한 번만 다시 연다 |
| `알렸지만 받지 않음 N건` | Orai가 알림을 보냈지만 역할이 아직 `orai inbox <ID>`로 받지 않았다. 알림이 대화에 보였는지는 Orai가 알 수 없다. 그 역할 터미널에서 진행 중인 턴이나 열린 대화상자를 확인하고 `orai inbox`를 실행한다. 10분이 지나면 `orai doctor`가 `role.<역할>`을 degraded로 알린다 |
| `마지막 턴 끊김 (…)`·`마지막 턴 실패 (…)` | 그 역할의 마지막 턴이 끊겼거나(괄호 안은 Claude hook 값 그대로: 누가·왜·어디서. Codex는 시각만) API 오류로 끝났고, 그 뒤 정상으로 끝난 턴이 없다. 사람이 끊었으면 의도한 것이다. 그 역할 터미널에서 이어서 할 일을 입력하거나 `orai inbox`로 남은 메시지를 받게 한다. Orai는 다시 깨우지 않는다. Claude Code 2.1.335 미만은 hook이 없어 표시되지 않고 `orai doctor`의 `tool.claude`가 degraded다. Codex는 Orai의 Interrupt·Stop hook을 신뢰해야 표시되고(`hook.codex`), 모델 요청이 오류로 끝난 턴은 hook이 없어 표시되지 않는다 |
| 역할이 턴을 끝내려다 `오라이: 열어 보고 답하지 않은 요청 N건`을 받고 이어 한다 | 정상이다. 받아서 연 요청에 아무 답도 하지 않으면 요청마다 한 번 알린다. 답이나 진행 상황을 보내면 된다. 다른 경로로 끝낸 요청은 `orai inbox --close <ID>`로 닫는다. 받지 않은 메시지, 상시 지시, 인계, 14일 넘은 요청은 알리지 않는다 |
| Codex 역할 화면에 `Hook failed` · `hook exited with code 1`, `orai status`에 세션이 `starting`으로 남음 | Orai 0.15.3 이하의 Codex 역할이 다른 실행이 띄운 공유 daemon에 붙어 옛 run nonce로 hook이 돈 것이다. Orai를 0.15.4 이상으로 올리고 역할을 다시 연다. 올리기 전이면 역할을 끝내고 `codex app-server daemon stop` 뒤 다시 연다(같은 daemon을 쓰는 다른 Codex 터미널 세션도 끊긴다) |
| Codex 역할 이어가기가 `Cannot confirm --add-dir in the current workspace before resuming.`로 끝난다 | Orai 0.15.1 이하와 Codex 0.178.0 이상의 조합이다. Orai를 0.15.2 이상으로 올린다(`orai upgrade`). 대화는 그대로 남아 있으므로 `--fresh`는 필요 없다 |
| Codex queue 오류 | `orai status`의 `last_error`를 확인한다. 실패하는 동안에도 메시지는 메일함에 남는다 |
| 프로젝트 이동·복사 경고 | `.orai/`를 검토한 뒤 `orai setup`으로 다시 연결하고, 역할은 `--fresh`로 시작 |
| shelf 서버가 꺼져 있음(`shelf.server` blocked) | `orai shelf recover` |
| QMD를 켰는데 shelf가 아직 만들어지지 않음 | QMD 설치 후 `orai shelf init` ([처음 준비](#처음-준비)) |
| 문서를 고쳤는데 검색에 안 나옴(`shelf.index` degraded, `orai search`의 `note`) | `orai shelf sync`. 역할 세션 중이면 `.orai/shelf/autosync.log`를 확인한다 |
| 코드 그래프가 없음(`codegraph` not-ready, `codegraph.worktrees` degraded) | `orai code init` |
| 지운 묶음이 계속 검색되거나 같은 문서가 두 번 나옴(`shelf.collections` degraded) | `orai.toml`의 `collections`를 확인하고 `orai shelf stop && orai shelf refresh` |
| 폴더 설명이 선언과 다름(`shelf.context` degraded) | `orai shelf recover` |
| 역할 밖 설정의 주소가 다름(`shelf.registration` degraded) | Next steps에 나온 파일의 주소·이름을 고치고, `orai.toml`에 `port`를 고정한다 |
| QMD `access denied` | 샌드박스 밖에서 다시 확인한다. 그 결과는 그 환경에만 적용된다 |
| QMD 다른 index 서버 | 그대로 두고 `integrations.shelf.port`를 바꾼다 |
| QMD 색인에 문서가 0개라 서버를 식별할 수 없음(`no indexed documents`) | 이 프로젝트의 서버면 문서를 넣고 `orai shelf stop && orai shelf refresh`. `stop`은 이 프로젝트의 서버만 멈춘다 |
| QMD를 끈 뒤 서버가 남음(`shelf.server` degraded) | `orai shelf stop` |
| OpenSpec이 준비되지 않았거나 스킬이 없음(`openspec` not-ready·degraded) | `orai setup` (`openspec init --tools claude,codex --scope global`을 실행한다). `skillsScope: project`인데 스킬이 없으면 doctor가 알리는 `openspec init --tools claude,codex --scope project`를 실행하고 커밋한다 |
| OpenSpec 1.x(`openspec` unsupported) | `mise use -g github:Fission-AI/OpenSpec` 후 `orai setup`. 1.x가 남긴 `.claude/commands/openspec/`, AGENTS.md의 OpenSpec 블록은 `openspec update`가 정리한다 |
| 없는 schema 이름이나 잘못된 schema(`openspec.schema` degraded) | `config.yaml`의 `schema:`를 doctor가 보인 이름으로 고친다. 프로젝트 schema는 `openspec schema validate`가 보인 곳을 고친다 |
| preset을 읽지 못하거나 동작이 겹침(`openspec.lifecycle` degraded) | doctor가 보인 조치를 따른다. Orai 동작이 겹치면 `orai setup` |
| preset의 Orai 동작이 낡음(`openspec.lifecycle` degraded) | "OpenSpec" 절의 YAML을 preset에 옮긴다. 저장소에서 연결한 preset이면 이어서 `openspec preset update` |
| preset을 쓰지 않는 change에 Orai 동작이 없음(`openspec.lifecycle` degraded) | 그 change의 `.openspec.yaml`에서 `schema:` 줄을 `preset: <이름>`으로 바꾼다. 곧 끝날 change면 그대로 끝내도 된다(완료 보고와 문서 확인은 직접 한다) |
| 스펙 검증 실패(`openspec.specs` degraded) | `openspec validate --specs`로 빠진 절(Purpose, 시나리오 등)을 확인해 스펙을 고친다 |

## 검증

```sh
mise run check           # gofmt + go vet + test
mise run test            # race 검사기, 빌드한 바이너리를 checkout 밖에서 실행하는 종단 테스트 포함
                         # (AMQ가 설치돼 있으면 메일함 양방향 호환 테스트도 실행)
mise run compat          # 호환성 검증: 실제 AMQ 최신판과 메일함 양방향 호환, 실제 Codex와 Claude Code에서 역할 세션의 계약
                         # (internal/mail이나 Codex·Claude Code에 넘기는 것을 바꾸면 PR 전에)
mise run vuln            # 알려진 취약점 검사 (govulncheck, Release 게시 전에 자동으로 돈다)
mise run dist 0.0.0-ci   # 릴리스 압축 3개와 SHA256SUMS (CI는 check와 이것을 실행)
```

테스트는 실제 역할 세션, 실제 프로젝트 메일함, `8181` 서버를 건드리지 않는다. fake provider와 fixture로 통과한 것을 실제 provider 동작으로 기록하지 않는다.

`mise run compat`의 Codex 검사(`cmd/orai/codex_test.go`, macOS)는 PATH의 실제 Codex TUI를 `orai <역할>`로 띄운다. 모델은 로컬 가짜 서버이고 `HOME`과 `CODEX_HOME`은 빈 임시 폴더라 로그인이 필요 없고, `~/.codex`와 실행 중인 Codex를 건드리지 않는다. Claude Code 검사(`cmd/orai/claude_test.go`)도 같은 방식이고 `CLAUDE_CONFIG_DIR`과 가짜 API 키를 쓴다. Claude Code가 시작할 때 부르는 `security`는 PATH 앞에 둔 대역이 받아 거절하므로 키체인에 닿지 않는다. 대역이 불리지 않으면 검사를 멈춘다.

| 보는 것 | 통과 조건 |
|---|---|
| 새 대화 | hook 신뢰 화면(Codex)이나 개발용 channel 확인 화면(Claude Code)을 넘기면 SessionStart hook이 대화를 기록한다. 모델이 실행한 명령이 이 역할·프로젝트·실행의 환경을 가진다 |
| 알림 | 보낸 메시지의 ID가 `codex queue`나 channel을 거쳐 모델 입력에 들어온다 |
| 알림을 끄는 변수 (Claude Code) | 다섯 변수마다 Claude Code가 channel을 버리고 `orai status`가 그 이름을 보인다 |
| `Esc`와 정상 종료 | Interrupt hook이 끊긴 턴을 기록하고 Stop hook이 지운다 |
| 답하지 않은 요청 | 메시지를 열기만 하고 턴을 끝내면 Stop hook의 알림이 모델에 한 번 들어오고, 다음 턴은 그대로 끝난다 |
| `/clear` | 새 대화로 기록이 바뀌고 실행과 신원은 그대로이며 알림이 새 대화로 간다 |
| 종료와 이어가기 | 실행이 끝나면 남는 프로세스가 없다. 다시 열면 같은 대화가 새 실행의 신원으로 이어진다 |

Codex나 Claude Code가 없으면 `NOT CHECKED`를 찍는다. Claude Code의 알림은 인터넷에서 기능 플래그를 받아야 켜지므로, 받지 못하면 알림만 `NOT CHECKED`다. 통과가 아니며 `mise run release`는 게시하지 않는다. 진짜 모델의 판단, 로그인, 공용 daemon을 쓰는 다른 Codex와 함께 도는 상황은 보지 않는다.

### 실제 파일럿 (계정·호스트 준비 후)

macOS에서는 실사용으로 확인했다([이력](history.md#2026-11-22-060-실사용-확인-macos)). provider나 Orai 버전을 바꿀 때, 그리고 아직 확인하지 않은 Linux에서 이 절차를 쓴다. 격리된 작은 파일럿 저장소에서 수행한다. Orai 저장소와 Pockets에서는 하지 않는다.

1. 빈 폴더에서 `mise use github:oXpace/orai`, `orai setup --role pm=codex --role staff=claude`, 첫 커밋, `orai setup`(worktree `.worktrees/staff`), `orai doctor`.
2. 두 터미널에서 `orai pm`, `orai staff`를 실행한다. Codex `/hooks` 신뢰와 Claude channel에 동의한다.
3. 요청과 회신을 주고받는다(`send` → 알림 → `inbox <ID>` → `reply`). 작업 중 알림, 유휴 알림, 수신자가 꺼져 있을 때의 적재, 재접속 후 알림을 각각 확인한다.
4. 역할을 종료한 뒤 다시 실행해 같은 UUID로 재개되고 메시지를 받는지 확인한다. 중복 실행이 거부되는지 확인한다.
   - 이 흐름이 기대는 전제가 있다. Claude `--resume <UUID>`의 SessionStart hook이 같은 `session_id`를 보내야 한다(다르면 재개할 때마다 캡처가 거부된다). Codex SessionStart payload에는 `cwd`와 `transcript_path`가 있어야 하고, `codex resume` 때도 hook이 실행돼야 한다(실행되지 않으면 Codex 알림이 준비 상태가 되지 않는다). 시작과 재개 때 한 번씩 hook 입력을 기록해 확인한다.
5. QMD를 쓸 프로젝트라면 `engine = "qmd"`를 적고 `orai shelf init` 후 `orai doctor --deep`으로 실제 검색을, `codegraph init` 후 smoke 심볼 조회를 확인한다.

결과는 [이력](history.md)의 검증 기록에 날짜, 버전, 통과·미검증 범위와 함께 남긴다.
