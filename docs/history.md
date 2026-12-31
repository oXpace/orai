# 이력

이 문서는 Orai의 추출 원천, 배경, 이미 알려진 장애, 원천에서 바뀐 내용, 검증 기록을 소유한다. 현재 설계는 [아키텍처](architecture.md)가 정본이다.

## 추출 원천

- 저장소: `oXpace/pockets` (로컬 `/Users/jason/Developments/Pockets`, 읽기 전용 참고)
- 기준 커밋: `b91019eb7f168d955bc5dd28d7b6b0d62fdcec04` (PR #381 병합, 2026-09-25)
- 원문은 `git show b91019e:<경로>`로 읽었다. 당시 worktree 상태와 같다고 가정하지 않았다.
- 원천은 저장소 작성자 소유 코드다. Orai의 라이선스는 MIT다([배포 계획](release.md#결정된-항목-2026-09-25)).

## 배경 (Pockets 커밋)

| 커밋 | 날짜 | 내용 |
|---|---|---|
| `5005c8a` | 2026-07-25 | desk 런처가 역할 문서와 AMQ 환경을 Codex/Claude 실행에 연결했다. 이때 역할과 큐 설정은 프로젝트에 결합돼 있었다 |
| `07ae35a` | 2026-09-12 | Telegraphy에서 Orai로 전환. AMQ co-op, provider별 SessionStart hook, Codex queue, Claude 로컬 MCP channel, 정확한 세션 복구, QMD 문서 탐색을 도입했다 |
| `0397c6a` | 2026-09-19 | `qmd-setup`의 init/recover/refresh/check와 회귀 테스트. 설정·색인을 보존하면서 MCP 프로젝트 식별·검색·본문 조회를 검증했다 |
| `2a231ea` | 2026-09-20 (원 작성) | 시작·복구·압축에서 과도한 지침 재주입과 반복 알림을 줄였다 |
| `f55f266` | 2026-09-24 | inbox/send/reply를 CLI로 통합. 알림은 짧은 문구와 메시지 ID만 전달한다 |
| `e60ded6` | 2026-09-24 | 본문 없는 대화형 stdin에서 무한히 기다리던 문제를 차단했다 |
| `58abbc8` | 2026-09-25 | PM·STAFF 두 상주 역할과 PM 전용 verifier로 전환. 프로젝트 프리셋의 사례일 뿐이며 코어의 역할 제한이 아니다 |
| `72b4088` | 2026-09-25 | `setup.NOTICE`를 바꾸면서 `scripts/desk`를 갱신하지 않아 설치 dry-run이 실패한 회귀를 수정했다. 임시 fixture 테스트로는 배포된 파일 사이의 불일치를 잡지 못했다 |

기준 시점 Pockets에서 Orai 테스트 34건, 머지 판정 fixture 68건, push-code gate가 통과했다. 프로젝트 verifier의 실제 호출과 두 역할 라이브 파일럿은 검증 완료로 기록되지 않았다.

## 이미 알려진 장애

- **QMD 다운을 doctor가 놓침.** `localhost:8181` 연결이 거부되는 상태에서 `orai doctor`가 성공을 반환했다. doctor가 QMD를 아예 검사하지 않았기 때문이다. `qmd-setup recover` 후 MCP 프로젝트 식별, 벡터·키워드 검색, 본문 조회는 성공했다. 서버가 내려간 근본 원인은 확인되지 않았고, 자동 상시 복구 기능도 없었다.
  - Orai의 대응: doctor가 연결 거부, 접근 거부, 다른 index, handshake, 빈 색인, embedding, 검색 실패를 원인별로 보고한다. 설정된 연동이 blocked이면 종료 코드가 0이 아니다. 복구는 명시적 `orai wiki recover`로 한다. 근본 원인과 상시 supervisor는 미해결로 남긴다.
- **QMD daemon PID 공유.** Pockets는 `INDEX_PATH`만 바꿨고 index 이름은 기본값이었다. 그래서 모든 프로젝트의 daemon이 `~/.cache/qmd/mcp.pid`를 공유했다(QMD 2.8.3 소스로 확인). `qmd mcp stop`을 실행하면 다른 프로젝트 서버가 멈출 수 있는 구조였다.
  - Orai의 대응: `--index orai-<id>`로 PID·로그·설정 파일 이름을 분리한다.

## 변환 내역

0.1.0은 Python으로 옮겼고, 0.2.0에서 Go로 다시 옮겼다(아래 [Go 전환](#go-전환-020)). 표의 Orai 열은 현재(Go) 위치다.

| 원천 (`b91019e`) | Orai | 바꾼 점과 이유 |
|---|---|---|
| `scripts/orai` | `cmd/orai`, `internal/cli` | 설치 위치를 루트로 추정하지 않는다. `--project`, cwd 탐색, `orai <role>` 별칭, `orai msg`로 메시지 명령 묶음 |
| `scripts/lib/orai_runtime.py` | `internal/{config,project,state,runtime,providers}` | `ROOT=스크립트 위치` → 프로젝트 루트 해석. 고정 pm/staff → 설정의 역할 목록과 provider 분기. "PM은 trunk" → 역할별 선택적 `branch`. 고정 세션 `orai` → `session` 설정. 역할명 기반 channel 분기 → provider 기반. `.agents/orai.json` → `orai.toml`(schema 1, 상대경로, 알 수 없는 키 거부). 모델·effort 선택화. 호출 셸의 `AM_*`·`AMQ_GLOBAL_ROOT`·`ORAI_*` 차단. 역할 세션 안에서 중첩 실행 거부. `amq coop exec` 대신 provider를 직접 실행 |
| AMQ 호출(`amq env/list/drain/read/send/reply/init`) | `internal/mail` | AMQ schema 1과 같은 디스크 형식의 자체 메일함. 2초 폴링 대신 파일 변경 이벤트(kqueue/inotify) + 보조 주기 |
| `scripts/lib/orai_channel.py` | `internal/channel` (`orai _channel`) | 고정 역할 검사 → 이름 형식 검사. 메일함 변경 이벤트로 알림 |
| `scripts/tests/test_orai_*.py` | `internal/{runtime,providers,channel,cli,mail}/*_test.go` | 계약을 그대로 유지하고 역할명을 일반화(`lead`/`dev`/`reviewer-2`). 실제 AMQ와의 양방향 호환 테스트 추가 |
| `scripts/qmd-setup`, `scripts/test-qmd-setup.py` | `internal/shelf`, `orai shelf …` (0.3.0까지 `internal/wiki`, `orai wiki …`) | 8181·`docs`·한국어 질의 고정 → 프로젝트별 포트·컬렉션·smoke 설정. `--index` 격리. `stop` 추가. `--install`(전역 npm 설치) 제거. 검증 단계를 doctor 진단 항목과 공유 |
| `scripts/setup-orai.py`, `test_orai_setup.py` | `internal/{scaffold,setup}`, `orai setup` | 사전 충돌 검사, dry-run/apply, 원자적 쓰기, 백업, 멱등성을 참고했다. Telegraphy 마이그레이션은 가져오지 않았다. AGENTS/.gitignore는 관리 블록만 바꾼다 |
| `scripts/orai.md`, `.agents/skills/orai/**` | `docs/operations.md`, `internal/scaffold/templates/skill.md` | CLI 운영 문서와 에이전트용 메시지 액션을 분리했다. Pockets 고유 경로·Linear·TASKS 참조는 제거했다 |
| `.agents/orai.json`, `PM.md`, `STAFF.md` | `internal/scaffold/templates/{pm-staff.toml,pm.md,staff.md}` (`--preset pm-staff`) | 모델과 effort를 고정하지 않는 선택형 예제로 일반화했다 |

### 가져오지 않은 것

- 실제 `.orai` 상태·UUID·nonce·잠금, `.agent-mail` 큐·receipt·transcript, QMD/CodeGraph DB, 모델 파일, 개인 전역 설정·토큰, TASKS/Linear 데이터
- Pockets의 merge gate, 모바일 빌드, 제품 AC, JVM·iOS·Android 검증 체계
- Senior 역할과 `.codex/agents/verifier.toml`(Pockets의 모바일 검증에 특화됨). 필요하면 프로젝트 프리셋으로 다시 설계한다
- Pockets `pyproject.toml`(이름이 `pockets`인 초기 뼈대). Orai 패키지는 새로 정의했다(0.2.0부터 Go 모듈 `github.com/oXpace/orai`)
- 권장 구조의 `examples/pm-staff/`: 예제를 패키지 밖에 두면 `setup`이 배포하는 템플릿과 어긋날 수 있다. 그래서 바이너리에 내장한 템플릿과 `--preset pm-staff`로 단일화했다

## Go 전환 (0.2.0)

2026-09-25, 사용자 결정: 장기적으로 유리한 쪽, 특히 성능을 기준으로 Python에서 Go로 옮겼다. 같은 날 AMQ 의존도 자체 메일함으로 바꿨다.

- **이유**: 단일 실행 파일 배포(런타임 불필요), 빠른 시작, 파일 변경 이벤트 기반 알림, AMQ(Go, MIT)의 메일함 형식을 그대로 따를 수 있다는 점. Rust는 이 작업량에서 성능 차이가 드러나지 않고, 같은 생태계(AMQ, amq-squad, orca-cli)가 Go라 Go를 골랐다.
- **측정** (이 호스트, 중앙값): `--version` Python 70 ms → Go 6 ms, `status` 105 → 33 ms, `doctor` 336 → 207 ms(외부 도구 호출이 대부분). 알림 대기는 2초 폴링에서 이벤트 즉시 감지로 바뀌었다.
- **방식**: Python 테스트를 계약 명세로 삼아 Go 테스트로 옮겼다. 동작은 유지하고, 동등성을 확인한 뒤 Python 구현을 지웠다. 0.1.0 Release(Python)는 그대로 남겼다.
- **AMQ 대체**: Orai가 쓰던 AMQ 기능(메일함, 메시지 형식, 전송·답장·목록·수신·읽기, receipt)을 `internal/mail`로 구현했다. 실제 AMQ 0.80.1과 서로 보내고 받고 답장하는 교차 테스트를 둔다. 이 테스트가 AMQ가 요구하는 `dlq/` 폴더 누락을 잡아냈다. AMQ의 원격 중계, 깨우기, 실행기, swarm 등은 쓰지 않아 가져오지 않았다.
- **바뀐 점**: `orai setup`이 `.amqrc` 대신 메일함을 직접 만든다. Claude 채널은 `orai _channel`, hook은 설치된 `orai` 바이너리를 부른다. 설치 명령은 `mise use github:oXpace/orai@<버전>`이다.

## 사용성 개선 (0.3.0)

2026-10-03, 다른 환경에서 실제로 써 본 사용자가 세 가지를 지적했다: 초기 역할이 `pm-staff`로 고정돼 있다, wiki(QMD) 설정 안내가 부족하다, `doctor`가 친절하지 않다. 도구가 하나도 없는 PATH에서 `setup`과 `doctor`를 재현해 원인을 확인하고 고쳤다.

- **역할 선택**: `orai setup --role 이름=provider[:작업폴더]`를 추가했다. 새 프로젝트에서는 `orai.toml`을 그 역할로 만들고, 기존 프로젝트에서는 역할 표만 덧붙인다(백업 후). `pm-staff` 프리셋은 `--role pm=codex --role staff=claude`의 줄임이 됐고, 역할 없이 준비한 프로젝트에 나중에 적용해도 역할이 추가된다. 프리셋별 설정 템플릿 두 개를 하나(`config.toml`)로 합쳤다.
- **안내가 가리키는 곳**: 조치 문구가 `docs/compatibility.md`처럼 Orai 저장소에만 있는 문서를 가리키고 있었다. 설치 명령과 전체 URL로 바꿨다.
- **`doctor` 출력**: 기본 출력을 JSON에서 사람이 읽는 형식(구성요소별 한 줄, 상태, 번호 붙은 Next steps, Optional)으로 바꾸고 JSON은 `--json`으로 옮겼다. 종료 코드와 JSON 필드는 그대로다. `setup`의 요약도 같은 형식을 쓴다. 이유 문구에서 절대 경로를 프로젝트 기준 경로로 줄였고, 역할 worktree 조치는 첫 커밋 여부에 따라 달라진다. **호환성 영향**: `orai doctor`의 출력을 JSON으로 읽던 스크립트는 `--json`을 붙여야 한다.
- **조치 없는 문제**: 조치 문구가 비어 있는 문제 항목(예: npm으로 설치했지만 `node`가 PATH에 없어 실행되지 않는 CodeGraph)은 Next steps와 "N to fix" 개수에서 빠졌다. 이제 모든 문제 항목이 조치를 갖고, 개수도 문제 항목 수와 같다. 선언한 역할 지침 파일이 없으면 `doctor`가 알리고 `setup`이 틀을 만든다(역할 이름을 손으로 바꾼 경우).
- **저장소에 넣는 것과 넣지 않는 것**: `setup`이 `.agents/.gitignore`에 `/roles/`를 넣어 역할 지침을 컴퓨터마다 두도록 했다(사용자 요청). `AGENTS.md`의 Orai 블록은 Orai가 무엇인지와 역할·메시지 사용법, 커밋하지 않는 경로를 설명하도록 늘렸다. 이 과정에서 `TestThisRepositoryIsSetupCurrent`가 실패 대신 skip하고 있어 생성 파일 누락을 잡지 못하던 것을 발견해 실패하도록 고쳤다.
- **시작 프롬프트**: 한 문단에 규칙까지 섞여 있던 시작 프롬프트를 기본 사항만 담은 구조(프로젝트·역할·작업 폴더, 문서 세 개의 경로, 시작 순서)로 바꿨다(사용자 요청). 프롬프트에 있던 규칙(프로젝트 폴더의 지침이 기준, 세션 ID·메일 설정 변경 금지)은 `AGENTS.md`의 Orai 블록으로 옮겼다. 시작 단계 중 모든 역할에 공통인 것(문서 읽기, 메시지 확인, 턴 종료)은 프롬프트에 두고, provider마다 다른 것(Claude의 `channel_ready`)만 역할을 추가할 때 역할 지침의 "세션 시작" 절로 써 넣는다. 프롬프트는 그 절이 있으면 가리키고, Claude 지침에 `channel_ready`가 없으면 직접 적는다. 프롬프트에서 절대 경로는 프로젝트 폴더 한 줄뿐이고, 문서 경로는 그 폴더 기준 상대 경로로 적는다. 세션을 다시 열 때는 문서 목록 없이 단계와 지침 경로 한 줄만 보낸다.
- **중복 처리**: Codex 역할이 이미 읽은 메시지의 알림을 다시 받아 같은 일을 반복한다는 보고가 있었다. 알림은 Codex 대기열에 들어가면 회수할 수 없는데, `orai msg inbox <ID>`가 이미 받은 메시지의 본문을 아무 표시 없이 다시 돌려주고 있었다(전체 수신 뒤 ID 수신으로 재현). 세션을 열 때는 시작 단계의 전체 수신과 대기 메시지 알림이 겹쳐 매번 이 조건이 생긴다. 이제 이미 받은 메시지는 본문 없이 `already_received`와 받은 시각만 돌려주고, `--again`으로만 다시 읽는다. 스킬에도 같은 규칙을 적었다. AMQ 0.80.1~0.85.0에는 이와 관련한 수정이 없다.
- **wiki 안내**: `orai wiki --help`(인자 없는 `orai wiki` 포함)에 준비 순서, 모델 다운로드 크기, 문서 갱신 방법, 설정 키를 넣었다. 생성되는 `orai.toml`과 `docs/README.md`에도 같은 내용을 적었다. 색인이 없는 프로젝트의 `orai wiki check`는 "connection refused" 대신 무엇을 실행할지 말한다. 색인을 만든 뒤 `collections`에 추가한 폴더는 `refresh`가 색인에 추가한다(이전에는 `.orai/wiki`의 설정 파일을 직접 고쳐야 했다).
- **함께 고친 버그**: `orai setup --help`가 도움말을 보여주는 대신 setup을 실행했다. 파서가 `--help`를 기록만 하고 아무도 확인하지 않았다. 이제 모든 명령에 `--help`가 있고, 종단 테스트가 도움말이 파일을 만들지 않는지 확인한다.

## Pockets 이전 (2026-10-03)

Pockets를 저장소 안 Python 런처에서 Orai 0.3.0으로 옮겼다. 사용자 요청으로 Pockets 작업 트리에 직접 적용했고, 예전 문서와 스크립트 정리는 Pockets의 담당 역할이 따로 했다(oXpace/pockets#405).

막힌 지점과 조치는 다음과 같다. Pockets에만 있던 배치라서 Orai 코드에는 넣지 않았다.

| 막힌 지점 | 조치 |
|---|---|
| `mise.toml`의 `_.path = ["./scripts"]` 때문에 예전 `scripts/orai`가 설치한 바이너리보다 먼저 실행됐다 | `scripts/orai`를 지웠다 |
| `.agents/skills/orai/SKILL.md`가 Pockets가 쓴 파일이라 `setup`이 충돌로 멈췄다 | 예전 스킬을 다른 이름으로 옮긴 뒤 `setup`을 실행했다 |
| 설정이 `.agents/orai.json`에 있었다 | 같은 키로 `orai.toml`을 손으로 썼다. `--role`로 만들면 `guide` 경로와 model·effort가 빠진다 |
| 대화 상태가 `.orai/<역할>.json`에 있었다(지금은 `.orai/roles/<역할>.json`) | 파일을 새 위치로 복사했다. 형식이 같아 같은 대화로 재개된다 |

확인한 것: 메일함 파일 2,588개가 그대로였고 대기 메시지가 보였다. `orai doctor`에서 두 역할이 exact resume ready였고, `--dry-run`이 기존 대화 ID로 재개 명령을 만들었다. 문서 56개를 새로 색인했다. 실제 역할 세션을 띄워 대화가 이어지는지는 이 저장소에서 확인하지 않았다.

## 문서 검색 개명과 묶음 나누기 (0.4.0)

2026-10-03, Pockets에서 쓰면서 나온 요구를 반영했다.

- **이름**: `wiki`를 `shelf`로 바꿨다. QMD는 문서를 찾아 주는 색인일 뿐 정돈된 지식을 담는 곳이 아니어서, 문서가 묶음별로 놓여 있고 거기서 찾아본다는 뜻의 이름을 골랐다. 정돈된 지식(KB)은 사용자가 따로 둘 계획이다. 명령(`orai shelf …`), 설정(`[integrations.shelf]`), 진단 항목(`shelf.*`), 상태 폴더(`.orai/shelf/`), 패키지(`internal/shelf`)가 함께 바뀌었다.
- **MCP 서버 이름**: `wiki-<프로젝트>`에서 `shelf`로 바꿨다. 세션은 자기 프로젝트 서버에만 연결되므로 접미사가 필요 없었다. 접미사는 Pockets의 `qmd-pockets`에서 따라온 것이었다.
- **호환**: `orai.toml`의 schema를 2로 올렸다. schema 1의 `[integrations.wiki]`도 그대로 읽고 doctor가 고칠 두 줄을 알려 준다. `orai wiki …`는 새 이름을 안내한다. 0.3이 만든 `.orai/wiki/`는 첫 `setup` 또는 `shelf recover`가 서버를 멈추고 옮긴다.
- **묶음 나누기**: 묶음에 `{ path, pattern }`을 쓸 수 있다. QMD 2.8.3에서 `*.md`가 하위 폴더를 제외하는 것을 임시 색인으로 확인했다. QMD는 등록된 묶음의 패턴을 바꾸지 못하므로 `refresh`가 지우고 다시 등록한다. `orai.toml`에서 지운 묶음도 `refresh`가 색인에서 뺀다. 전에는 지운 묶음이 색인에 남아 계속 검색됐다.
- **역할 밖 등록 진단**: `shelf.registration`이 `.mcp.json`과 `.codex/config.toml`을 읽어 `shelf`의 주소가 이 프로젝트 서버와 맞는지, 포트가 `orai.toml`에 고정돼 있는지 본다. 파일을 고치지는 않는다.
- **확인하지 못한 것**: Claude Code에서 `--mcp-config`로 넘긴 서버와 같은 이름의 서버가 사용자·프로젝트·로컬 범위에 있을 때 어느 쪽이 쓰이는지는 공식 문서에 없다(보조 조사 결과). 실제로 확인하려면 사용자 전역 설정을 바꿔야 해서 하지 않았다. 대신 `orai doctor --deep`이 `claude mcp get shelf`로 다른 주소의 같은 이름을 찾아 알린다.

## 폴더 설명과 provider별 전달 범위 (0.5.0)

2026-10-05, Pockets에서 `docs` 묶음 하나에 `qmd context add`로 경로별 설명을 넣어 본 뒤 나온 제안을 검토했다. 제안은 클라이언트 전달 확인, 선언형 설정, 복구·진단, 에이전트 안내, 효과 검증의 다섯 가지였다.

- **전달 확인**: 설명은 MCP 응답의 구조화된 부분에만 실린다. Claude Code는 이를 모델에 넘기고, Codex는 글 부분만 넘긴다. Codex는 `get`의 본문도 넘기지 않았다([호환성](compatibility.md#shelf-결과가-모델에-전달되는-범위)). Pockets는 STAFF 역할이 Claude, PM 역할이 Codex다. 이 결과대로라면 STAFF는 설명을 검색 결과로 보고 PM은 보지 못한다(두 역할의 실제 세션에서 확인한 것은 아니다).
- **선언형 설정**: `[integrations.shelf.context]`를 더했다. 키는 묶음이 아니라 프로젝트 폴더 경로다. 설명은 폴더에 대한 글이므로 묶음을 어떻게 나누든 같은 선언이 성립해야 하고, `orai.toml`에 있으면 결과로 설명을 받지 못하는 provider도 읽을 수 있다.
- **적용 시점**: 실제 QMD 2.8.3에서 서버가 떠 있는 동안 `context add`를 실행하니 다음 검색부터 설명이 붙었다. 그래서 묶음과 달리 `recover`도 적용한다. 묶음을 다시 등록하면 그 묶음의 설명이 사라지므로 묶음을 맞춘 뒤에 적용한다.
- **선언하지 않은 프로젝트**: 설명은 사람이 쓴 글이고 색인 설정에만 있으므로, 표가 없는 프로젝트의 설명은 건드리지 않는다. 표가 생기면 그때부터 색인을 표에 맞추고, 지우는 설명은 본문을 먼저 출력한다.
- **읽는 방법**: 엔진의 상태 도구는 설명을 알려 주지 않는다. `qmd context list`의 출력을 읽는다(0.15초). 이 출력이 줄 단위라 설명은 한 줄로 제한했다. YAML 설정 파일을 직접 읽으려면 파서 의존성이 필요해 택하지 않았다.
- **지침**: Orai 블록의 shelf 항목을 "적게 받고 넓힌다, 원문을 읽고 판단한다, 설명은 용도와 범위를 구분하는 데만 쓴다, 본문이나 설명이 오지 않으면 파일과 `orai.toml`을 읽는다"로 바꿨다. 역할 세션을 전제하지 않는 문장으로 썼다.
- **하지 않은 것**: 효과 측정(올바른 문서 선택, 불필요한 읽기 감소)은 하지 않았다. QMD 2.8.3 소스에서 임베딩(`formatDocForEmbedding`)과 재순위(`chunksToRerank`)에 들어가는 것은 문서 조각의 글뿐이고 설명은 들어가지 않는다. 그래서 설명은 순위를 바꾸지 않고, 측정 대상은 결과 해석이다. Codex에 본문과 설명을 전달하려면 Orai가 검색 결과를 글로 내주는 명령이나 중계 서버가 필요한데, 범위가 커서 이번에는 넣지 않았다.

## 공유 설정과 로컬 설정 (0.5.0)

2026-10-05, Pockets에서 역할의 모델을 바꿀 때마다 `orai.toml`에 Git 변경이 생긴다는 보고를 받아 설정을 나눴다.

- **검토한 안**: (A) `orai.local.toml`을 `orai.toml` 위에 전부 겹친다, (B) 같은 파일이되 역할 표만 허용한다, (C) 파일 없이 실행 옵션으로 모델을 준다, (D) 환경변수. 처음 권한 것은 B였다. 사용자는 A를 골랐다. 포트처럼 역할 밖의 항목도 컴퓨터끼리 겹칠 수 있어서다.
- **한 가지 예외**: `schema`, `name`, `session`은 로컬 파일에서 정할 수 없다. 프로젝트 ID와 색인 이름, 메일함 경로가 여기서 나와, 한 컴퓨터에서만 바뀌면 자기 색인과 메일함을 조용히 잃는다.
- **지우기는 넣지 않았다**: TOML에는 "없음"을 뜻하는 값이 없다. `false`를 삭제 표식으로 쓰는 안을 생각했지만, 스키마에 없는 약속을 만드는 일이라 넣지 않았다. 대신 비역할 작업자가 겪던 불편(시작한 적 없는 역할이 degraded로 나옴)은 진단에서 풀었다.
- **검증 순서**: 공유 파일을 혼자서 먼저 검증하고, 겹친 결과를 같은 검증기로 다시 본다. 검증기를 하나만 두려고 `Parse`를 풀어 쓴 값(`validate`)을 받게 나눴다. 두 번째 검증의 오류는 로컬 파일의 것으로 보고한다.
- **커밋되는 생성물**: `.gitignore` 블록은 공유 설정으로만 계산한다. 로컬 역할의 작업 폴더는 `.git/info/exclude`에 넣는다. 넣지 않으면 `git add -A`가 그 폴더를 저장소 안의 저장소로 잡는다.
- **진단 변화**: 이 컴퓨터에서 시작한 적이 없고 작업 폴더도 없는 역할은 not-configured(선택)로 낮췄다. 역할을 막 선언한 사람에게도 `git worktree add`가 Next steps가 아니라 Optional에 나온다. 명령은 그대로 보이지만 번호가 붙지 않는다.
- **지침 블록**: 누구나 쓰는 것(진단, 문서 검색, 코드 구조)을 앞에, 역할 세션에서만 해당하는 것(역할, 메시지)을 뒤에 두었다. 역할 추가 명령 같은 상세는 블록에서 빼고 도움말에 두었다.
- **확인하지 못한 것**: 저장된 대화를 다른 모델로 재개할 때 provider가 새 모델을 따르는지. Orai는 실행할 때마다 모델을 넘긴다.

## 문서 갱신에 서버 재시작을 요구하던 문제 (0.5.1)

2026-10-08, 사용자가 찾은 버그다. 문서를 고친 뒤의 안내가 `orai shelf stop && orai shelf refresh`뿐이어서, 문서를 고칠 때마다 MCP 서버를 다시 시작해야 했고 연결된 세션의 shelf 연결이 끊겼다. `refresh`가 실행 중인 서버를 거부한 것은 묶음을 지우고 다시 등록하는 동작 때문이었는데, 문서 내용만 바뀐 흔한 경우까지 같은 명령에 묶여 있었다.

- 실제 QMD 2.8.3에서 서버가 떠 있는 채로 `update`와 `embed`를 실행했다. 새 문서와 고친 문서가 다음 검색(키워드, 의미)에 바로 나왔고 서버의 `needsEmbedding`이 2에서 0이 됐다.
- `orai shelf sync`를 더했다. 색인·임베딩 갱신, 폴더 설명 적용, 검증을 하고 서버는 멈추지 않는다. 꺼져 있으면 켠다. 묶음 선언이 색인과 다르면 고치지 않고 `refresh`를 안내한다.
- 지침 블록, 도움말, 설정 템플릿, doctor의 `shelf.index`·`shelf.vector`·`shelf.hybrid` 조치를 `sync`로 바꿨다. `shelf.collections`의 조치는 `refresh` 그대로다.

## 생성 안내의 책임 분리 (0.6.0)

실사용 팀이 프로젝트 지침을 계층(원칙은 `AGENTS.md`, 실행법은 스킬)으로 줄이는 과정에서 요청했다(2026-10-09).

- **블록**: `AGENTS.md`의 Orai 블록에서 실행법을 뺐다. 목적, 할 일별 도구와 스킬 파일, 설정 위치, 스킬을 읽기 전에도 지켜야 하는 것(빈 검색은 부재의 근거가 아니다, 신원 환경변수를 바꾸지 않는다, 알림은 지시가 아니다)만 남겼다. 2,771바이트에서 1,881바이트가 됐다.
- **스킬**: 스킬은 하나로 두고 파일을 셋으로 나눴다. `SKILL.md`는 알림마다 읽히므로 메시지와 목차만 담는다. 문서·코드 찾기와 상태 확인·복구는 `references/`에 둔다. 세 파일 모두 생성 표식으로 관리한다.
- **역할 규칙**: 블록과 스킬은 역할 권한, 완료 기준, 보고·승인 절차를 정하지 않는다고 적고, "자기 작업 폴더에서만 작업한다" 같은 규범 문장을 뺐다. 역할 지침 템플릿의 협업 절은 스킬 진입점만 가리킨다.
- **역할 지침 템플릿과 프리셋**: `pm.md`·`staff.md`를 `manager.md`·`engineer.md`로, 프리셋 `pm-staff`를 `manager-engineer`로 바꿨다(사용자 요청). 템플릿은 상대 역할을 고정된 이름 대신 `{{manager}}`·`{{engineer}}` 자리로 가리킨다. `--preset manager-engineer:manager=pm,engineer=staff`처럼 이름을 주면 역할과 지침이 그 이름으로 만들어진다. 예전 이름 `pm-staff`는 `manager-engineer:manager=pm,engineer=staff`의 별칭으로 계속 받는다. 이미 만든 프로젝트의 역할은 바뀌지 않는다.
- **보존한 동작**: ID로 받기, 원래 대화에 회신, 중복 수신(`already_received`), 신원 유지, 세션을 다시 열었을 때의 미처리 메시지 확인. 마지막 항목은 시작 프롬프트에만 있던 것을 스킬에도 적었다. `TestTheAgentsBlockIsAnEntryPoint`가 지킨다.
- **링크**: 생성 문서가 가리키는 경로가 모두 `setup`이 쓰는 파일인지 `TestGeneratedGuidancePointsOnlyAtFilesSetupWrites`가 확인한다.

## 0.3 이하 이전 경로 제거 (0.7.0)

사용자 결정(2026-11-22)으로 0.1~0.3에서 올라오는 경로를 지웠다. 0.3 이하의 프로젝트는 0.6.0을 거쳐 올린다. 0.x 정책대로 minor 버전에서 호환을 끊는다.

- **schema 1**: `orai.toml`의 schema 1과 `[integrations.wiki]`를 읽지 않는다. 고칠 두 줄을 담은 오류로 거부한다(`TestSchemaOneIsRefusedWithTheEdit`, `TestProjectFromZeroThreeIsToldWhatToEdit`). doctor의 "schema 1을 쓰고 있다" degraded 항목도 함께 없어졌다.
- **`.orai/wiki` 색인 이전**: `recover`·`stop`·`setup`이 0.3 색인을 옮기던 경로와 doctor·`check`의 안내를 지웠다.
- **예전 명령 이름 안내**: `orai inbox|send|reply|qmd|wiki|init`이 새 이름을 알려 주던 표를 지웠다. 예약어 목록에는 남겨 역할 이름이 될 수 없다.
- **`pypi:` 고정**: setup의 고정 검사가 0.1.0의 `pypi:oXpace/orai`를 Orai 고정으로 보지 않는다.
- **남긴 것**: 0.6.0에서 생긴 `--preset pm-staff` 별칭, 이전 문구의 관리 블록 표식을 접두어로 찾아 교체하는 동작, 같은 포트를 다른 이름으로 등록한 MCP 설정 진단은 0.3 이전용이 아니라서 그대로 둔다.
- **문서**: 운영 안내의 0.1~0.4 마이그레이션 절을 "0.3 이하에서 올릴 때" 한 절로 줄이고 0.6.0 태그의 안내를 가리키게 했다.

## AMQ 0.85.0 이후 수정 반영 (0.7.0)

2026-11-22, 사용자 요청: AMQ가 0.85.0부터 0.160.0까지 고친 설계·성능·버그 가운데 Orai 메일함에 해당하는 것을 반영했다. 근거는 AMQ 릴리스 노트(0.117~0.160 구간과 0.124.0·0.128.0·0.132.0·0.133.0·0.135.0·0.137.0·0.139.0의 상세)다. 0.86~0.116 구간은 읽지 못했다. 디스크 형식은 바꾸지 않았고, 실제 AMQ와의 교차 테스트는 사용자 판단으로 다시 돌리지 않았다.

- **깨진 메시지가 역할을 멈추던 문제**: `inbox/new`에 파싱할 수 없는 `.md` 파일이 하나라도 있으면 목록이 오류로 끝나, 그 역할의 수신과 Codex·Claude 알림이 모두 멈췄다(임시 테스트로 재현). 이제 목록은 그 파일을 건너뛰고, drain이나 ID read가 원본 그대로 `dlq/new/`로 옮기며 결과의 `dead_lettered`에 적는다. AMQ가 같은 경우에 쓰는 폴더다. AMQ가 dlq 파일에 자기 형식의 부가 정보를 기대하는지는 확인하지 않았다.
- **receipt 실패 시 메시지 유실**: `cur/`로 옮긴 뒤 receipt 쓰기가 실패하면 drain이 오류로 끝나 본문을 돌려주지 않았고, 다음 drain은 그 메시지를 `new/`에서 찾지 못했다. 이제 본문을 돌려주며 `receipt_error`를 붙이고, 다음 ID read가 receipt를 쓴다(AMQ 0.133.0의 수정과 같은 방향).
- **디렉터리 fsync**: 파일만 fsync하고 `link`·`rename`이 만든 디렉터리 항목은 flush하지 않았다. 배달, `cur/` 이동, dlq 이동, 그리고 모든 상태 파일 쓰기(`state.WriteReplace`)가 이제 디렉터리도 fsync한다(AMQ 0.137.0, 0.139.0).
- **알림 경로의 파싱**: notifier와 채널이 2초마다, 그리고 변경마다 `inbox/new`의 모든 메시지를 읽고 파싱했다. 필요한 것은 ID뿐이라 이제 파일 이름만 읽는다. 첫 번째 문제가 알림을 막던 경로도 이것으로 끊긴다.
- **todo 답장**: AMQ 0.124.0부터 todo에 대한 답장은 status다. Orai는 todo를 그대로 이었다. 이제 status(우선순위 low)를 붙인다.

## 통합 검색과 코드 그래프 운영 (0.7.0)

사용자 요청(2026-11-22)이다. 실사용에서 shelf를 잘 쓰지 않게 된다는 보고가 출발점이었다. 원인은 세 가지로 봤다. 검색이 MCP로만 돼서 Codex는 경로·제목만 받았다(0.5.0 확인, 아래 호환성 절). 역할 세션 밖에서는 MCP를 따로 등록해야 했다. 문서를 고칠 때마다 `sync`·`recover`·`refresh` 중에 골라야 했다. 0.5.0 기록이 "Codex에 본문과 설명을 전달하려면 검색 결과를 글로 내주는 명령이 필요하다"며 미뤄 둔 일이다. 사용자는 문서·메일 통합 검색, 자동 sync, 코드 검색까지 넣는 안을 골랐고, CodeGraph는 엔진을 다시 만들지 않고 운영만 맡기로 했다.

- **에이전트 명령**: `orai search`, `orai read`, `orai inbox`, `orai send`, `orai reply`. 출력이 글이라 provider와 무관하게 결과가 모델에 간다. `orai inbox|send|reply`는 0.3에서 `orai msg …`로 옮기며 막았던 이름인데, 같은 함수를 부르는 짧은 입구로 되살렸다. `orai msg …`는 그대로 동작하고 출력이 같은지 테스트한다(`TestShortMessageCommandsMatchMsg`). `search`, `read`, `code`를 예약어에 더했다. 본문을 수신자나 ID 뒤의 인자로도 받는다.
- **검색 계약**: 검색과 읽기는 상태를 바꾸지 않는다. 받지 않은 메시지는 개수만 보이고, `orai read`도 거부하고 `orai inbox <ID>`를 안내한다. 소스가 실패하거나 대체 검색을 쓰면 상태 줄에 이유와 고칠 명령을 적고 종료 코드 1이다.
- **메일 검색**: 역할별 메일함을 공유 색인에 넣지 않으려고 색인 없이 키워드로 찾는다. 한국어 조사 때문에 세 음절 이상 한글 낱말은 마지막 음절을 뗀 형태도 맞춘다. 낱말 두 개 이하의 질문은 모든 낱말, 그보다 긴 질문은 절반 이상이 맞아야 결과로 낸다.
- **문서 대체 검색**: shelf 서버가 답하지 못하면 선언한 묶음의 파일을 같은 키워드 매칭으로 훑는다. 검색 결과의 `file`·`line`·`snippet`·`context` 필드는 QMD 2.8.3 소스(`dist/mcp/server.js`의 `query` 도구)에서 확인했다.
- **색인 낡음 표시**: `init`·`refresh`·`sync`가 `qmd embed` 뒤에 `.orai/shelf/synced-at`을 쓴다. 검색은 이보다 새 문서를 알린다. DB 파일의 수정 시각은 검색도 바꿀 수 있어(캐시) 기준으로 쓰지 않았다. 표식이 없는 예전 색인만 DB 시각으로 대신한다.
- **세션 중 문서 자동 sync**: 런처가 묶음 폴더를 fsnotify로 보고 3초 debounce 뒤 `sync`를 실행한다. 출력은 `.orai/shelf/autosync.log`로 보낸다. 이를 위해 `qmd` 실행의 표준 출력을 호출자가 준 writer로 보내게 바꿨다(이전에는 항상 터미널). 잠금이 잡혀 있으면 다시 시도하고, 표식이 변경 시각보다 새로우면 건너뛴다.
- **CodeGraph 운영**: checkout마다 그래프를 둔다. 역할 worktree의 코드가 프로젝트 폴더와 다를 수 있어서다. `orai code init|sync|check`, setup 단계, 역할별 MCP 주입(`codegraph serve --mcp --path <작업 폴더>`, 그래프가 있을 때만)을 더했다. CodeGraph 1.6.0의 README에 따르면 MCP 서버가 파일 감시로 스스로 갱신하므로 코드 쪽 자동 sync는 따로 만들지 않았다. 0.4 때 "전역 등록과 겹칠 수 있어 주입하지 않는다"던 결정을 바꿨다. 같은 이름의 전역 등록과의 우선순위는 확인하지 않았다.
- **지침**: `AGENTS.md` 블록과 스킬을 다섯 명령 중심으로 바꿨다. `references/search.md`는 검색 결과를 자세히 읽는 참조로 남겼다. Kickoff 프롬프트의 메시지 확인 단계도 `orai inbox`로 바꿨다.
- **하지 않은 것**: 엔진 재구현(다중 언어 파서가 의존성을 늘린다), 메일의 의미 검색, 검색 중 자동 sync.

## 키워드 검색 개선 (wikimap 검토, 0.7.0)

사용자 요청(2026-11-22)이다. 사용자가 QMD 대안으로 [wikimap](https://github.com/dhha22/wikimap)을 찾아왔다. 커밋 `9991f60`(1.5.1, MIT, Python 단일 파일, 표준 라이브러리만 사용)의 소스를 읽고 비교했다. 받아 온 코드를 실행하는 것은 작업 환경이 막아서 실행해 보지는 않았다.

- **엔진으로 쓰지 않은 이유**: 벡터 검색이 들어 있지 않다(임베딩은 호출자가 넣는다). MCP 서버가 없다. 색인이 `<루트>/.wikimap`으로 고정이라 `.orai/shelf/`로 옮길 수 없다. 루트를 하나만 받아 묶음 개념이 없고, 기본으로 루트에 `MAP.md`를 쓴다. 답 메모와 문서 연결을 저장하는 층은 "shelf는 지식을 소유하지 않는다"는 경계와 겹친다. 그리고 Python 런타임이 새 의존성이 된다.
- **가져온 것**: 사용자는 랭킹 방식만 Go로 옮기는 안을 골랐다. 절 단위 결과와 줄 번호, IDF, 제목·경로·절 제목 가중치, 한글 낱말 꼬리 자르기(문법표 없이 끝 음절 한두 개), 섞인 낱말의 라틴 문자 부분(`hook이` → `hook`), 여러 표현의 순위 역수 합치기, 약한 결과 신호다. 코드는 옮기지 않았다. 가중치와 판정 기준은 Orai의 것이다(`internal/lexical/docs.go`).
- **바뀐 동작**: 대체 검색은 문서 전체가 아니라 절을 순위 매기므로 결과 줄과 제목(`문서 제목 › 절 제목`)이 달라진다. 메일 검색도 같은 낱말 형태(`Terms`)를 쓰므로, 한글 낱말 꼬리를 두 음절까지 자른 형태와 라틴 문자 부분이 맞는다. `orai search --also`를 더했다.
- **하지 않은 것**: wikimap의 답 메모·연결 층, 색인 파일(매번 파일을 읽는다), HTML·PDF 색인.

## 스펙과 테스트 주도 기본 환경 (0.7.0)

사용자가 Orai를 설치하면 역할 세션이 스펙 주도와 테스트 주도 흐름을 이해하는 환경이 기본으로 갖춰지기를 요청했고, 쓰고 있던 OpenSpec(Fission-AI/OpenSpec)의 도입을 검토하게 했다(2026-11-22). 스펙 형식을 Orai가 새로 만들지 않고 OpenSpec을 shelf·CodeGraph와 같은 선택 연동으로 붙이기로 했다(사용자 결정: 기본 포함, 미설치 시 안내).

- **연동**: `[integrations.openspec]`(새 `orai.toml` 기본). `setup`이 `openspec init`을 프로젝트 범위로 한 번 실행한다. OpenSpec 2.x는 스킬을 `.agents/skills/`에 한 본 두고 `.claude/skills/`에 링크하므로 Orai 스킬과 같은 배치다. OpenSpec의 기본 범위가 전역이라 프로젝트 범위를 명시한다.
- **테스트 우선**: OpenSpec 문서에는 TDD 안내가 없다. `setup`이 `openspec/config.yaml`을 처음 한 번 테스트 우선 규칙으로 만들고, OpenSpec이 이를 모든 워크플로 지시에 넣는다. OpenSpec 스킬은 `openspec update`가 다시 쓰므로 고치지 않는다.
- **안내**: Orai 스킬에 `references/workflow.md`(스펙 확인, 실패 테스트 먼저, 검증 범위를 나눈 보고, 역할 사이 인계)를 더하고 AGENTS 블록에 한 줄로 가리킨다. manager·engineer·role 템플릿이 이 흐름을 따른다. 이 저장소 AGENTS.md의 "fixture 통과, 실제 동작, 미검증 구분" 원칙을 소비 프로젝트로 옮긴 것이다.
- **진단**: `openspec`(설치, 버전 2.0 이상, 프로젝트 스킬), `openspec.specs`(`--deep`에서 `validate --specs`). 테스트를 실행하거나 흐름 준수를 판정하지 않는다.
- **텔레메트리**: 역할 세션과 Orai의 실행에 `OPENSPEC_TELEMETRY=0`. `telemetry = true`로 켠다.
- **하지 않은 것**: 흐름을 강제하는 hook(테스트 없는 수정 차단, 테스트 통과 전 종료 금지). 업무 규칙의 강제는 프로젝트 소유이고, provider마다 hook 능력이 다르다.

## 내장 검색을 표준으로, QMD는 선택형 (0.7.0)

사용자 결정(2026-11-22)이다. "qmd 관리가 어려운 부분들이 많으니까 그건 앞으로 플러그인 기능으로 놓고" wikimap 방식을 표준 탐색으로 두자고 했고, 외부 wikimap 대신 이미 Go로 옮긴 `internal/lexical`을 쓰기로 했다.

- **표준**: 내장 키워드 검색. `setup`은 QMD를 실행하거나 설치를 요구하지 않고, 검색은 종료 코드 0이다.
- **선택**: `engine = "qmd"`일 때 의미 검색, 서버, MCP, 자동 sync. QMD는 별도 플러그인 형식을 만들지 않고 기존 `engine` 키로 켠다.
- **이어 쓰기**: `engine`이 없어도 이 컴퓨터에 색인이 있으면 QMD를 계속 쓴다. 0.6.0까지 `engine`을 적을 필요가 없었기 때문이다. `engine = "builtin"`으로 끈다.
- **한계**: 내장 검색에는 의미 검색이 없다. `engine`을 적지 않은 프로젝트는 컴퓨터마다 색인 유무에 따라 엔진이 다를 수 있다.

## 스킬 하나로 통합 (0.7.0)

사용자 요청(2026-11-22)이다. OpenSpec 스킬을 흡수해 스킬을 `orai` 하나로 두고, 오사용을 막는 절차를 넣었다.

- **원천**: OpenSpec 2.1.1(MIT, Copyright (c) 2025 FISSION AI INC)의 스킬과 spec-driven 스키마를 줄여 `references/workflow.md`에 옮겼다. 고지는 `references/openspec-license.txt`다.
- **init**: `--tools none`. 스킬을 만들지 않고, 준비 여부는 `openspec/changes`로 본다.
- **재현한 함정**: 같은 요구를 고친 change 둘을 차례로 보관하면 나중 것이 앞 것을 되돌리고 `validate --strict`는 통과한다(보관 전 diff로만 보인다). `--yes`는 열린 task도 통과시키므로 첫 실행에는 붙이지 않는다.
- **남는 것**: 이미 설치된 프로젝트·전역 `openspec-*` 스킬은 지우지 않으므로 세션에 함께 보일 수 있다.

## 작업 목록은 규칙으로 (0.7.0)

사용자 결정(2026-11-22)이다. 작업 배정·임대·의존성을 저장하는 기능(`add-role-task-board`) 대신 OpenSpec change와 메일 규칙으로 정리했다.

- **규칙**: thread `change/<이름>`, 본문 첫 줄의 change와 task 번호, change 사이의 `x-after`. 강제하지 않는다.
- **메일 검색의 한계**: 이름을 하이픈 단위로 나눠 맞추므로 비슷한 change가 함께 나온다. thread로 가린다.
- **하지 않은 것**: 임대, 다른 역할 메일함 읽기. 읽기 전용 현황 명령은 0.8(`add-work-status-view`)이다.

## Codex hook 신뢰는 실행 파일과 프로젝트에 묶인다 (0.7.0)

2026-11-22, Codex 0.171.0의 `app-server` `hooks/list`를 격리한 `CODEX_HOME`에서 실행해 확인했다.

- `-c`로 넘긴 SessionStart hook의 신뢰는 키 `/<session-flags>/config.toml:session_start:0:0` 하나에 저장된다.
- 같은 명령은 `trusted`였고, Orai 버전 경로만 바꾸거나 프로젝트 경로만 바꿔도 `modified`였다. 그래서 업그레이드와 프로젝트 전환 때마다 재승인이 필요하다.
- 명령을 고정 문자열로 바꾸면 재승인은 줄지만 신뢰가 실행 파일을 묶지 못한다. 0.7.0에서는 바꾸지 않고 안내만 한다. TUI의 승인 화면은 [실행 안내 검증](#2026-11-22-실행-안내와-상태-항목표-macos)에서 확인했다. 업그레이드·프로젝트 전환 뒤의 재승인 흐름은 확인하지 않았다.

## 기획, 설계, 검증의 기록 위치 (0.7.0)

사용자 규칙(2026-11-22)이다. 스펙은 기획, change는 설계·기술 결정과 구현 단계, GitHub 이슈는 검증·재검증·테스트 보강·버그를 담는다. `verify-real-hosts`와 `close-test-gaps`는 change에서 빼 이슈로 옮긴다. 보관된 change와 이전 기록의 언급은 당시 그대로 둔다.

## 세션 안 clear 따라가기 (0.7.0)

사용자 요청(2026-11-22)이다. 역할 세션에서 `/clear`하면 provider의 세션 ID가 바뀌는데 Orai가 따라가지 못해 매번 종료하고 `--fresh`로 다시 열어야 했다.

- **원인**: SessionStart matcher에 `clear`가 없어 hook이 실행되지 않았고, `_capture`는 기록과 다른 ID를 모두 거부했다.
- **바꾼 것**: 같은 실행의 `source=clear`만 신원 교체로 받는다(`follow-session-clear`). clear 뒤에는 지침과 inbox를 안내한다.
- **바꾸지 않은 것**: Codex `/new`(사용자 결정). `source=startup`으로 와서 clear와 같은 규칙으로 받을 수 없다.

## 실행 안내와 상태 항목표 (0.7.0)

사용자 요청(2026-11-22)이다. `orai <역할>`이 문제가 없어도, Claude 역할이어도 Codex hook 신뢰를 설명하는 문장을 냈다.

- **바꾼 것**: 실행할 때 세 줄, 끝날 때 이어가는 명령, 실제로 생긴 문제의 경고 한 줄. 상태는 `orai status <역할>` 항목표로 본다(`improve-launch-output`).
- **경고가 종료 뒤인 이유**: Codex와 Claude Code `tui: fullscreen`은 대체 화면을 써서 시작 출력을 가린다.
- **하지 않은 것**: 검색 엔진 표시(사용자 결정), 인자 없는 `orai status`의 형식 변경, `hooks/list`로 하는 신뢰 사전 검사.

## 자동 sync의 파일 핸들 (0.8.0)

이슈 #36. 해결: #42, #43, #46. 감시 추가 경로가 사라져 해당 없음: #45. 미룸: #44, #47. 0.7.1 실사용(macOS, Gradle 저장소, QMD)에서 역할 호스트 두 개가 파일 핸들 약 17만·12만 개를 쥐어 시스템 파일 표(`kern.maxfiles`)의 83%를 채웠고, Gradle 시험이 `Too many open files in system`으로 실패했다.

- **원인**: 자동 sync가 묶음 폴더 아래 모든 폴더를 fsnotify로 감시했다. macOS kqueue 백엔드는 감시 폴더 안의 파일마다 핸들을 연다. 루트 문서만 고르는 묶음(`path = "."`)이면 `build/`, `node_modules`까지 저장소 전체가 대상이 됐다. 누수는 아니다: 합성 재현에서 파일 500개 트리 감시에 핸들 520개, 원자적 저장·폴더 생성/삭제를 반복해도 늘지 않았다. 새로 생긴 빌드 폴더가 범위 규칙 없이 더해져 장시간 세션에서 커졌다.
- **바꾼 것**: 감시 대신 3초마다 문서 목록과 수정 시각을 비교한다. 대상은 묶음 패턴, QMD 색인 여부, git 무시 규칙(사용자 결정, 2026-12-01)을 모두 통과한 문서다. git 목록은 `git ls-files --cached --others --exclude-standard`로 얻는다(Pockets 트리 45만 항목에서 57ms). 지운 문서도 목록 변화로 알아챈다.
- **QMD와의 차이**: QMD 2.8.3은 `.gitignore`를 보지 않는다(`excludeDirs`만). 그래서 git이 무시하는 문서는 QMD 색인에는 들어가도 자동 sync는 하지 않는다. 그런 문서는 `orai shelf sync`로 반영한다.
- **유사 도구**: VS Code(Parcel), watchman, chokidar 4는 macOS에서 FSEvents 재귀 감시를 쓰고 제외는 명시 목록(`files.watcherExclude`, `ignore_dirs`, `ignored`)으로 받는다. `.gitignore`를 자동으로 읽지 않는다. chokidar는 핸들이 모자라면 폴링(`fs.watchFile`)으로 바꾸라고 안내한다. Orai는 cgo 없이 FSEvents를 쓸 수 없어 폴링을 택했고, 무시 규칙은 사용자 결정대로 git에 맡겼다.
- **한계**: 묶음 안의 중첩 저장소·서브모듈 문서와, 묶음 폴더 전체가 git 무시 대상인 경우의 문서는 자동 sync가 보지 않는다. git 목록이 한 번 성공한 묶음에서 git이 실패하면 그 회차를 건너뛰고 로그에 남긴다.
- **하지 않은 것**: 역할마다 따로 확인하는 것(#44, 이제 핸들 비용이 없어 확인 비용만 역할 수만큼 든다), doctor의 핸들 진단과 자동 sync만 끄는 설정(#47). 메일함 감시도 kqueue를 쓰지만 핸들은 읽지 않은 메시지 수만큼이고 읽으면 풀린다(300통에 310개, drain 뒤 10개).

## 작업을 다음 단계로 잇는 문구 (0.11.0)

사용자 요청(2026-12-08)이다. 역할이 수락만 하거나 계획을 쓰고 아무에게도 보내지 않아 흐름이 끊기는 원인을 문구에서 고쳤다(change `carry-work-to-next-step`, 분석 `.agents/notes/handoff-stall-analysis.md`).

- **원천**: OpenSpec 2.3.0(MIT, Copyright (c) 2025 FISSION AI INC)의 npm 패키지 `dist/core/templates/workflows/`의 apply-change.js, propose.js, continue-change.js, verify-change.js, router.js, archive-change.js와 `dist/core/lifecycle.js`의 `describeHandling`. apply의 반복("loop until done or blocked"), 멈춤 조건 5개, Guardrails, 출력 틀, propose의 계획 경계와 handoff, verify의 "건너뛴 확인은 통과가 아니다", lifecycle 처리 규칙을 번역해 `references/workflow.md`에 옮겼다. 원문이 사용자에게 묻고 기다리는 곳은 역할 세션에서 Orai 메시지로 바꿨고, 바꾼 표는 change의 design D1에 있다.
- **쓰지 않은 것**: continue의 "산출물 하나 만들고 멈춤"은 역할 세션에서 쓰지 않는다고 적었다.
- **lifecycle 모양**: 설치본 OpenSpec 2.4.0으로 임시 폴더에서 `instructions apply --json`과 `instructions archive --json`의 `lifecycle.before`·`completed`·`handling`, apply가 `all_done`일 때도 같은 필드가 실리는 것을 확인했다. 2.3.0 자체로는 실행하지 않았다.

## 열린 요청 확장 (0.11.0)

계획서 A 묶음 1·2·7·8·9·14(change `track-requests-per-recipient`, `follow-up-open-requests`, `announce-owed-requests`). 원천은 AMQ v0.230.0(upstream 클론)이다.

- **수신자 단위 판정과 닫는 label**: `internal/thread/obligation.go`의 `OwnerCloses`·`closingLabels`(todo `done`·`merged`·`closed`·`wontfix`, 검토 요청 `done`·`merged`·`closed`, 질문 `done`·`closed`).
- **부분 배달**: `internal/cli/outgoing.go`의 `printIndeterminateDelivery`(`delivery{delivered, pending, failed, error}`). Orai는 보낸 쪽 사본을 남긴다는 점이 다르다.
- **정리 표식**: `docs/cli.md`의 `thread settle`과 `obligation.go`의 `settleThrough`(label `settled-through`, 쌍·thread·anchor까지).
- **follow-up**: `internal/followup/followup.go`(타이머 schema 1, 고정 notice ID, 알림 머리말). AMQ의 잠금 대신 no-replace 배달로 중복을 막는다.
- **세션 문맥**: 0.210.0의 SessionStart "Requests still owed an answer" 줄과 메일함 오류 표시.
- AMQ 바이너리와의 상호 운용(같은 메일함에 AMQ가 쓴 타이머·표식·label)은 소스 대조와 직접 만든 fixture로만 확인했다.

## 진단 묶음 (0.11.0)

계획서 B 묶음 3·4·5·15(change `trace-message-delivery`, `diagnose-codex-hook-trust`, `flag-stale-role-guides`, `notify-user-mailbox`). 원천은 AMQ v0.230.0(upstream 클론)이다.

- **trace**: `docs/trace.md`(`amq/trace/v1`, 단계별 `evidence`·`no_evidence`·`error`, `ledger_absent`·`ledger_present_no_record`·`record_present`, 못 찾으면 종료 코드 3). Orai는 `route`·`--follow`를 옮기지 않았다(메일함이 프로젝트 하나).
- **hook 신뢰**: `internal/cli/coop_exec_codex_hooks.go`와 `internal/codexlaunch/startup.go`의 `HooksListClear`(app-server stdio probe, 5초). Orai는 모든 hook이 아니라 Orai hook 명령과 같은 항목만 본다. 2026-12-12 이 Mac의 Codex 0.177.3에서 `hooks/list`가 Orai hook을 `trusted`로 답하는 것을 확인했다(`source: sessionFlags`, 임시 파일럿 프로젝트의 `orai doctor`도 healthy).
- **데스크톱 알림**: `internal/desktopnotice/desktopnotice.go`(osascript, notify-send, 2초, 제어 문자·U+2028·U+2029 제거, 240자).
- **지침 사본**: AMQ doctor의 낡은 hook 명령 표시(0.210.0)와 git ahead/behind 관행. 비교는 공통 조상 기준.

## 하네스 골격 (0.13.0)

목표: 기능이 바뀌어도 설치·업데이트·지침·문서가 낡지 않게 한다. 계획과 결정은 프로젝트 라이브러리의 `0.13.0-plan.md`(2026-12-13 사용자 결정)를 따랐다.

맥 실험(2026-12-13, mise 2026.12.6, 격리 HOME):
- `mise use github:oXpace/orai`는 `latest`를 적고, 24시간 숨김 기간에는 이전 Release를 고른다. `mise upgrade --minimum-release-age 0s`로 바로 받는다. `mise outdated`는 숨김 중인 버전을 보이지 않는다. → 버전을 고정하지 않고 `orai upgrade`(`--now`)로 올린다.
- `github:Fission-AI/OpenSpec` 2.4.0은 attestation 태그 불일치로 설치에 실패하고 2.4.1은 통과한다. attestation 검증은 끄지 않고 `npm:@fission-ai/openspec`을 대체 출처로 둔다. `codegraph`(aqua)는 정상, `npm:@tobilu/qmd[node=24]`는 전역 Node를 바꿔도 실행된다.
- 역할 환경: main checkout에서 `mise trust` 한 번이면 linked worktree가 신뢰를 잇고, `.miserc.local.toml`의 `env`가 역할 환경을 고르며, `hook-env`가 cd를 따라간다. `MISE_YES=1`은 신뢰를 자동 승인하므로 Orai가 부르는 mise에서는 뺀다.
- `openspec init --scope global`은 `~/.claude/skills`·`~/.agents/skills`에만 깔고 다시 실행해도 안전하다. Claude `CLAUDE_ENV_FILE`의 `mise hook-env`는 `-p`에서도 적용되고, Codex 0.177.4는 셸 명령에 부모 환경을 넘긴다.

구현 중 확인:
- mise 2026.12.6은 task마다 프로세스 그룹을 따로 만든다. mise의 그룹에만 신호를 보내면 TERM을 무시하는 task 자식이 남아 job 자리를 쥔다. 그래서 mise 아래 모든 프로세스의 그룹에 보내고, Orai가 없는 job은 자리 파일을 쥔 프로세스(`lsof`)의 그룹을 끝낸다.
- #114의 원천 스크립트 `tools/build_queue.py`는 Pockets 저장소 어느 커밋에도 없다(`git log --all -S build_queue`, 2026-12-13). 레인·취소·요약은 이슈 본문을 기준으로 했다.
- `docs.stale`을 이 저장소에 처음 켰을 때 `docs/compatibility.md`가 "Orai는 프로젝트 `mise.toml`에 고정"이라는 낡은 문장을 잡았다.
- 역할 지침 결정 A(2026-12-13 사용자): Orai는 역할 지침 파일에 쓰지 않는다. 그래서 계획의 R6(역할 worktree 쪽 지침 사본 진단)은 하지 않았다. 역할 세션은 프로젝트 폴더의 지침을 읽으므로 worktree 사본은 진단 대상이 아니다.

## job detach (0.13.1)

#143(Pockets, 0.12.0): mise task가 nohup으로 띄워 재사용하는 Android 에뮬레이터(qemu)가 fd 3으로 물려받은 `.orai/jobs/run.lock`을 쥐어 다음 job이 기다렸다. 프로젝트는 에뮬레이터를 띄울 때만 fd 3을 닫아 피했다. 결정(2026-12-13 사용자): `orai job detach` 명령. 일반 자식의 직렬화는 유지하고, fd 번호 대신 `ORAI_JOB_SLOT`의 dev/inode로 찾는다.

- Go `os/exec`는 close-on-exec가 아닌 상속 fd를 자식에 그대로 넘기므로, detach는 일치하는 fd를 모두 close-on-exec로 바꾼 뒤 띄운다.
- detach한 프로세스는 `Setsid`로 새 세션(=그룹)이고 detach가 끝나면 init에 넘어가 mise 아래 그룹 목록에서 빠진다. 그래도 취소·제한 시간은 `detached.json`의 pid 그룹을 건너뛴다.
- 자리를 쥔 프로세스는 `lsof -t`와 `ps -o comm=`로 찾고, 자리 파일을 열고 기다리는 다른 job의 Orai(job ID의 pid)는 뺀다.

#140: `TestSettleSupersededBy`가 CI에서 가끔 실패했다. 같은 밀리초에 보낸 메시지 ID가 임의 16진수로 정렬돼 보낸 순서와 달랐다. `NewID`가 프로세스 안에서 단조 증가하게 했다(같거나 이른 밀리초는 마지막+1ms). 후속 알림 ID는 기한 시각을 찍으므로 `IDAt`을 쓴다.

#157: 858b66f(0.13.0)에서 `Record.StartedAt`의 JSON 태그가 `onStartat`으로 바뀌어 `job.json`과 `--json`의 시작 시각 이름이 어긋났다. `started_at`으로 되돌리고, 0.13.0 기록이 시작 시각을 잃지 않게 읽을 때 `onStartat`도 받는다.

## 0.13.2 핫픽스

- `orai job cancel`이 Orai가 없는 job의 자리를 정리할 때 `holders`가 `lsof -t`로 찾은 모든 프로세스의 그룹에 TERM/KILL을 보냈다. 기다리는 `orai job run`도 자리 파일을 열어 두므로 그 Orai와 그룹(에이전트 셸 포함)이 끝나 `interrupted`가 됐다(컨테이너 실험으로 재현). `HeldBy`와 같은 기준으로 자기 자신과 진행 중인 job의 Orai, 그 그룹을 뺀다. 같은 프로세스의 goroutine으로는 `os.Getpid()`로 빠져 재현되지 않으므로 테스트는 기다리는 job을 테스트 바이너리의 별도 프로세스·그룹으로 띄운다.
- Codex 0.175.0이 `-c`/`--config`를 deprecated로 만들었다. Orai는 0.12.0부터 쓰지 않지만 doctor가 `codex --help`에서 `--config`를 요구해, 도움말에서 숨겨지면 멀쩡한 Codex를 오판할 수 있었다. 요구 목록에서 뺐다.
- `TestRunningRolesHearOnceWhenRulesChange`는 root에서 0500 폴더에도 쓸 수 있어 배달 실패를 만들지 못했다. root면 그 부분만 건너뛴다.
- 스킬: job(`detach --log`, detach한 프로세스는 `job show`의 pid로 끝냄, `waiting:` 줄), 진단 복구 표(`role.<역할>.env`, `orai.version`, 오래 잡힌 자리), 역할 흐름을 결정 A(2026-12-13)대로 "예시 흐름"으로, `rules-changed`를 받으면 다시 읽기.

## 알림 묶음 (2026-12-15)

사용자 보고(2026-12-15): todo 진행 회신이 잦아 역할이 새 todo를 놓친다. 원인: 알림은 `IDs:` 한 줄에 도착 순서로 ID만 싣고 1초만 모은다. Claude 채널은 바쁠 때 온 알림을 다음 턴에 묶어 넘기고 Codex queue는 스레드가 쉴 때만 턴을 시작해, 턴 끝에 요청과 상태 회신 ID가 섞인 한 줄이 온다. 결정(사용자 선택지 C): 알림 묶음 정리. Stop hook이나 todo를 깨우지 않게 바꾸는 일은 하지 않는다. change `group-notices-by-kind`.

- 근거는 AMQ v0.273.0(`c8b87b3`, upstream 클론): `buildNotificationText`는 개수와 보낸 사람별 개수를 싣는다. wake의 `hold_normal`·`hold_low`는 우선순위별로 첫 알림을 미루고 뒤에 온 메시지가 기한을 당긴다(기본 0, 문서 예시 5분·30분). debounce 기본 250ms. Orai는 보낸 사람 대신 kind로 묶고, 상태·답만 있을 때 10초 모은다. 10초는 Orai의 값이다.
- kind는 passive 판정이 이미 읽던 머리말 4KB에서 함께 얻는다(`mail.Root.Head`). 본문은 읽지 않는다.
- 대기는 notifier 상태의 시각으로 하고 확인 패스를 막지 않는다. `Fresh` 안에서 잠들면 채널 소유 확인·user 알림·다시 알림·종료가 그동안 멈추고, passive만 남아도 매 패스가 막히기 때문이다.
- 검증: fake·fixture 계약 테스트(문구, 요청 우선 순서, 상태만일 때 대기와 요청이 오면 바로 알림, 깨진 머리말은 기타로 바로 알림, 머리말만 읽음, Claude 채널 대기). 실제 Codex·Claude 역할 세션에서의 동작과 에이전트가 요청을 덜 놓치는지는 미검증이다.

## 0.14.0 (2026-12-15)

- job cancel 경쟁(B): `Cancel`이 Orai 없는 job의 자리를 정리한 뒤, 기다리던 job이 그 사이 자리를 잡으면 `LockHeld`가 참으로 남아 `cancelled`인데 막힘으로 보고했다. 막힘 판정을 lsof로 찾은 자리 쥔 프로세스 기준으로 하고, Orai와 그 그룹은 뺀다. lsof를 못 쓰면 예전대로 잠금만 본다.
- 비밀값 경고(D): `orai send`·`reply`가 본문에서 private key, `sk-`, GitHub·Slack 토큰, AWS 키 ID, `*_TOKEN=` 같은 대입을 찾으면 stderr에 종류와 줄을 알린다. 본문은 그대로 보낸다. change `warn-secrets-in-messages`.
- 끊긴 Claude 턴(C): Claude 역할에 Interrupt·StopFailure·Stop hook을 넣어 `<역할>.turn.json`에 기록하고 `orai status`에 `마지막 턴 끊김`·`실패`를 보인다. 다음 턴이 끝나면(Stop) 지운다. 서브에이전트와 다른 세션의 이벤트는 무시한다. change `show-cut-claude-turns`.
  - 맥 실험(Claude Code 2.1.347, 스크래치 폴더): Esc → `{"hook_event_name":"Interrupt","source":"user","reason":"stop","via":"terminal"}`, SDK `control_request interrupt` → `via:"client"`. 끊긴 턴에는 Stop이 오지 않는다. 연결할 수 없는 `ANTHROPIC_BASE_URL` → StopFailure `error:"server_error"`. `--settings`의 모르는 hook 이름은 경고하고 무시하며 SessionStart는 그대로 돈다. Interrupt는 2.1.335 changelog에 있고 공식 hook 문서에는 필드가 없다.
  - Stop hook이 exit 2로 끝나면 Claude가 턴을 끝내지 못한다(빌드한 바이너리로 재현). SessionStart가 아닌 turn hook은 설정이 깨져도 항상 0으로 끝낸다.
- doctor(G): Claude가 2.1.335보다 낮으면 degraded와 `claude update`. Codex가 healthy가 아니면 `codex doctor` 안내를 붙인다.
- mise skills(F 실험, mise 2026.12.6, `MISE_EXPERIMENTAL=1`): Orai가 먼저 쓴 폴더는 mise가 "링크가 아니다"며 건너뛴다. mise가 먼저 링크하면 예전 setup이 링크를 따라 공유 캐시(`~/.local/share/mise/skills`)를 덮어썼다. setup은 링크된 스킬 폴더에 쓰지 않고 안내만 하며, doctor는 내용이 다르면 degraded로 알린다. change `respect-linked-skill`. Orai 스킬을 mise로 배포하는 일은 하지 않았다.

## 0.15.0 (개발 중, 2026-12-17)

- `orai status`의 `미결`(#170): 세션 문구의 `owedCount`를 종류별로 나눈 `openRequests` 하나로 센다. `inbox --open`과 같은 판정이다. doctor처럼 캐시 없이 부르면 세지 않는다. change `show-open-requests-in-status`.
- job 자원(#171 1단계, #172 2번): 레인 자리와 요구 자원을 `jobs/admit.lock` 안에서 모두 아니면 모두 잡는다. 자원 값은 `ORAI_RESOURCE_<이름>`(Buck2 local resources, Jenkins lock `variable`). 대기 사유 코드는 Slurm reason code와 GitLab "Waiting for resource"를 참고했다. 양보는 Slurm backfill의 예약을 실행 시간 예측 없이 옮긴 것이다. 자리를 모두 잡은 직후 취소·대기 제한을 다시 본다. change `reserve-job-resources`.
- 메모리 예산·압력(#171 2·3단계): 예상량 예약(Bazel `--local_resources=memory`와 같은 방식)과 OS 압력(macOS sysctl, Linux PSI). 실행 중인 job은 끝내지 않는다. change `budget-job-memory`.
- 결과 모으기(#172 3번): 0.14.0까지는 자리를 놓은 뒤 요약이 돌아 다음 job이 같은 경로의 XML을 덮어쓸 수 있었다. 자리를 쥔 채 복사한다.
- 남은 자손(#172 1번): 핸들을 닫은 자식(Python `close_fds=True`)은 자리를 쥐지 않아 다음 job이 옆에서 시작한다. 이 동작은 유지하고 기록·경고만 한다. macOS의 `ps`는 다른 프로세스의 환경을 보여 주지 않아(`ps -E` 실측) `ORAI_JOB_ID`로 자손을 찾을 수 없다. 실행 중 1초마다 본 자손으로 판단한다.
- 맥 실험(Apple Silicon 32GiB, macOS 27.2, 스크래치 폴더): 한 프로세스가 flock 파일 셋을 LOCK_NB로 잡았다 놓기를 2000번 반복해도 실패 없음. 자식이 물려받은 자원 자리는 `lsof`에 보이고 부모가 닫아도 자식이 끝날 때까지 잡을 수 없다. `kern.memorystatus_vm_pressure_level`은 메모리를 채우는 프로세스 둘로 1 → 2(약 3초, 여유 30%) → 4(약 10초, 여유 18%), 끝내자 1초 안에 1.
- #82(Claude 채널이 둘 생겨 알림이 엉뚱한 대화로 감)는 0.10~0.12의 채널 잠금·nonce 확인으로 원인을 고쳤고, 세 역할 실확인은 #169로 옮겨 닫았다.

## 0.21.0: 답이 빠지지 않게 (2026-12-31)

- 턴 끝 알림(#228): 역할이 열어 보고 아무 답도 하지 않은 요청을 Stop hook이 요청마다 한 번 알리고 턴을 잇는다. 2026-12-15의 "Stop hook으로 깨우지 않는다"는 결정을 사용자가 바꿨다(2026-12-31). 그때는 알림 속 요청과 회신이 섞이는 문제라 묶음으로 풀었지만, 이미 연 요청은 알림이 더 가지 않아 답이 빠진 것을 아무도 모른다. #228의 여러 요청에 한꺼번에 답하기는 넣지 않았다. change `remind-unanswered-at-turn-end`.
  - 맥 실험(가짜 모델, Codex 0.180.0과 Claude Code 2.1.358): `{"decision":"block","reason":…}`의 reason이 모델에 들어가고, 이어진 턴의 Stop은 `stop_hook_active: true`로 온다.
- 답한 요청의 상태: 진행 상황이나 되묻기로만 답한 요청을 `답 없음`과 구별해 보이고, `orai reply` 뒤에도 `남은 일`을 붙인다. change `show-replied-requests`.
- 실제 Claude Code 계약 검사와 막힌 알림: `mise run compat`이 Claude Code도 띄운다. 기능 플래그를 끄는 변수 다섯 가운데 하나가 켜져 있으면 Claude Code가 channel 알림을 버리므로 시작 화면·status·doctor가 알린다. change `check-real-claude`.

## 0.20.1: 안내와 결정의 구멍 (2026-12-30)

AMQ 0.280.0~0.320.0의 릴리스 노트를 보고 같은 종류의 문제를 Orai에서 재현해 고쳤다. change `fix-setup-and-message-guidance`.

- 설정 덮어쓰기(#234): 대화형 setup은 질문 전에 읽은 내용으로 `orai.toml`을 썼다. 이제 쓰기 전에 두 설정 파일을 비교하고, 다르면 멈춘다.
- 안내 명령(#235): `--project A`로 실행해도 안내한 명령에는 A가 없었다. 명령을 만드는 곳을 `project.Next`로 모았다. `user`의 `닫기:` 줄, 받은편지함 안내, 검색 결과의 `orai read`에 `--as user`가 없던 것도 함께 고쳤다.
- 두 번째 결정(#236): 자기 `decision`·`answer`가 그 요청을 직접 가리킬 때만 막는다. AMQ가 넓게 막았다가 되돌린 것(#3061, #3068)을 따랐다.
- 알림(#237): `user` 데스크톱 알림이 답할 요청의 종류와 수를 보인다.

## 0.20.0: 믿을 수 있는 신호 (2026-12-30)

- 틀린 대응표: `docs.stale`은 맞는 파일이 없는 패턴과 없는 문서를 건너뛰고 정상이라고 답했다. 이제 이름을 대고 not-checked로 보인다. merge 커밋은 코드 변경으로도 문서 확인으로도 세지 않는다. 확인만 한 문서는 커밋 trailer `Docs-Checked`로 기록한다. change `trust-doc-owners`.
- 실제 Codex 계약 검사: 0.15.2와 0.15.4는 Codex의 바뀐 동작 때문에 낸 수정이었고 fake provider 테스트는 둘 다 잡지 못했다. `mise run compat`이 pseudo terminal에서 실제 Codex TUI를 띄운다. 0.15.1과 0.15.3의 인자로 되돌리면 실패한다. change `check-real-codex`.
- 절 단위 비교: 큰 문서는 아무 절이나 고쳐도 최신으로 보였다. 이 저장소의 표를 절로 바꾸자 가려져 있던 절 12곳이 나왔고, 그중 여섯에 틀리거나 빠진 내용이 있었다. change `own-doc-sections`.
- 끝낼 때 보이기: `orai review`와 `orai todo done`이 이번 작업에서 확인하지 않은 문서를 한 줄로 보인다. 보내기를 막지 않는다. change `show-docs-to-check`.
- 비교하는 checkout: `docs.stale`은 역할 worktree에서도 main checkout을 봐서 그 역할의 변경을 놓쳤다. 계획에 없던 변경이며 유지한다. 이제 doctor를 부른 worktree를 비교한다.
- 릴리스 전 `compat`이 한 번 실패했다. Codex가 hook 검토 메뉴를 그린 직후의 키를 흘려, 테스트의 Enter가 `Trust all` 대신 `Review hooks`를 골랐다(8회 중 1회 재현). 제품 문제가 아니라 테스트 문제다. 선택이 화면에 보인 뒤 Enter를 보내게 고치고 14회 연속 통과했다.

## 0.19.0: 프로젝트가 정한 OpenSpec 설정 (2026-12-29)

- 스킬 삭제: 전역 `openspec init --scope global`은 프로젝트에 있는 모든 도구의 OpenSpec 스킬과 `skillsScope`를 지운다(실제 2.4.2·2.5.0). 0.13.0부터 setup이 전역 스킬이 없을 때 이것을 실행했다. 프로젝트 스킬을 바꾸지 않는 명령은 `init --tools none`뿐이다. change `keep-project-openspec-setup`.
- 큰 파일 분할(#204): `scaffold.go`, `cli/work.go`, `config.go`를 같은 패키지 안에서 책임별로 나눴다. 이것으로 #204를 닫았다.
- OpenSpec 진단: 같은 lifecycle 동작이 프로젝트와 preset에 있으면 OpenSpec은 종료 코드 0으로 끝나면서 그 preset의 change에 동작을 주지 않는다. `openspec doctor`는 없는 schema, 읽지 못하는 preset, 겹친 동작에서 모두 정상이다. preset은 2.4.0부터 있다. change `diagnose-openspec-workflow`.
- 작성 규칙과 역할 안내(#214): change `guide-openspec-writing`. 넣지 않은 것은 전용 스키마·preset, 이슈 자동 대조, 과제 자동 체크·이슈 자동 종료다.

## 0.18.0: 끝을 알 수 있는 역할과 job (2026-12-29)

- 큰 파일 분할(#204): `job.go`, `runtime.go`, `cli.go`를 같은 패키지 안에서 책임별로 나눴다. `scaffold.go`, `config.go`, `cli/work.go`는 남겼다.
- `orai job wait`(#212): 다른 세션이 시작한 job을 기다리고 그 결과와 종료 코드를 받는다. 기본 상한 60분, 넘으면 124(사용자 결정). change `add-job-wait`.
- job 테스트의 간헐 실패(#206): 테스트를 여덟 묶음으로 동시에 돌려 맥에서 재현했다. 취소가 자리의 ID를 읽은 뒤 `lsof`로 쥔 프로세스를 찾는 사이 다음 job이 자리를 잡으면, 다음 job의 task를 취소한 job의 것으로 보았다. 찾은 뒤 ID를 다시 읽는다. 바쁜 컴퓨터에서 넘던 테스트의 시간 단언도 늘렸다. 고친 뒤 같은 부하로 1,260회(63개 × 20) 실패 없음. Linux에서는 반복하지 않았다.
- Codex 역할의 끊긴 턴: Codex 0.180.0은 `Esc`에 `Interrupt`, 정상 종료에 `Stop` hook을 돌린다. 모델 요청 오류(HTTP 400)에는 아무 hook도 돌리지 않아 알 수 없다. change `show-cut-codex-turns`.
- 역할별 git 이름: 이름에만 역할을 붙이고 email은 둔다(사용자 결정). `user.signingkey` 없이 항상 GPG로 서명하면 git이 커미터 이름으로 키를 찾으므로 그때는 작성자 이름만 바꾼다. change `name-roles-in-git`.
- 테스트 보강(#203): `backup`, `roleenv`, `desktop`의 실패 경로를 채웠다. 그러다 찾아 고친 것: `orai setup --restore`가 중간에 실패하면 그때까지 되돌린 것의 기록이 남지 않아 다시 살릴 수 없었고, setup이 실패한 단계를 되돌리면 파일 권한이 0600이 됐다.
- 알려진 취약점(#204): `mise run vuln`(govulncheck)을 Release 게시 전 검사에 넣었다. CI에는 넣지 않는다. 변경과 무관하게 PR이 막힐 수 있다.

**Codex 공용 daemon 실험** (2026-12-27, Codex 0.180.0, 클라우드 Linux, 격리 `CODEX_HOME`, 가짜 모델, 스크래치 프로젝트). 자세한 표는 [실험 결과](../.agents/notes/codex-daemon-spike-results.md)에 있다.

| | 공용 daemon + 대화 ID | 역할별 서버 + `--remote` | `--no-daemon` (지금) |
|---|---|---|---|
| hook이 받는 환경 | daemon을 띄운 실행의 값 | 그 역할의 값 | 그 역할의 값 |
| `/clear` 뒤 역할의 mise 환경 | 사라짐 | 맞음 | 맞음 |
| TUI가 끝난 뒤 | daemon이 남음 | 서버가 남아 Orai가 끝내야 함 | 남지 않음 (0.179.0) |
| 휴대폰·데스크톱 연결 | 미확인 | 미확인 | 없음 |

- 결정(사용자, 2026-12-28): 0.18.0은 `--no-daemon`을 유지한다. 원격 제어 실험은 따로 한다. 역할별 서버에 휴대폰이나 데스크톱이 붙으면 다음 버전에서 역할별 서버를 구현하고, 붙지 않으면 `--no-daemon`을 정식 구조로 확정한다.
- 보지 않은 것: 서브에이전트, 실제 계정, 원격 제어, 맥에서의 역할별 서버.

## 0.17.0: 안정성과 멈춘 일로 돌아가기 (2026-12-27)

- 런타임 결함 6건(#196~#201): 제한 시간이 있는 외부 명령을 `internal/proc.Run`으로 모으고, `.codex/config.toml`과 `.git/info/exclude`를 잠금 아래에서 원자적으로 바꾼다. 결과 모으기는 시작 직전 상태와 비교하고, `ps`·`lsof` 실패를 "없음"과 구분한다. `upgrade --tools`는 알려진 설치 이름만 올린다. `signal.Stop`은 함수 끝에 뒀다. 앞당기면 정리 중에 온 종료 신호가 `stopped`를 기록하기 전에 Orai를 끝낸다. change `fix-runtime-safety-and-tools`.
- 닫힌 todo와 알림 미준비(#188, #182): `orai todo list`가 정리·대체·닫음을 `orai inbox --open`과 같이 닫힌 것으로 본다. hook이 신원을 거부한 까닭을 남겨 status·doctor·보내는 명령이 보인다. change `fix-closed-todo-list-and-delivery-diagnosis`.
- 메모리 압력(#185): 48GiB 맥에서 경고 단계가 오래 이어져 예산 안의 단독 빌드가 세 번 `wait_timeout`으로 끝났다. 경고에서는 `memory`를 예약한 다른 job이 있을 때만 기다리고, 위험에서는 혼자여도 기다린다. change `improve-job-memory-pressure-handling`.
- 검토 대상(#190~#192): HEAD 말고 다른 커밋과 저장소 밖의 산출물도 검토받는다. change `expand-review-targets-and-skill-flow`.
- 멈춘 일로 돌아가기(#193): 새 명령이나 상태(`todo pause`)를 두지 않고 `orai handoff --work`를 쓴다(사용자 결정). 회신 직후와 `orai board`가 남은 일을 보인다. change `resume-paused-todo-flow`.
- 다루지 않은 것: Codex 공용 daemon 지원, 거대 파일 분할(#204), 나머지 테스트 보강(#203), `go test -race ./internal/job` 간헐 실패(#206), `job wait`(#212).

## 0.16.0: 현황은 board로 (2026-12-23)

사용자 결정(2026-12-23)이다. `orai board`를 새로 만들고 `orai status`에서 `미결`과 `작업`을 뺐다(`add-work-board`).

- **2026-12-03 결정을 바꾼 이유**: 그때는 명령을 늘리지 않고 status에 더하기로 했다(`add-work-status-view`). 볼 것이 change 하나였기 때문이다. 그 뒤 미결 요청, 시한, job 대기, 끊긴 턴이 생겼고, 역할마다 되풀이되는 표로는 누가 누구를 기다리는지 보일 수 없다. 역할의 미결 수는 그 역할의 inbox와도 겹쳤다.
- **모태와 비교**: AMQ의 `amq-board`도 상태 명령과 따로 있다. 다만 스냅샷 저장소, 동기화, 서비스, 로컬 정정을 둔다. Orai는 부를 때마다 원천을 읽고 저장하지 않는다.
- **경계를 바꾼 것**: 0.7.0·0.8.0에서는 다른 역할의 메일함을 읽지 않기로 했다. board는 머리말과 판정한 상태만 읽어 보인다. 받음 처리, 제목, 본문은 그대로 막는다.
- **결정 요청**: 지금까지 열린 요청에 들지 않아 답을 기다리는 결정이 어디에도 보이지 않았다. 질문·todo·검토 요청과 같이 센다.
- **하지 않은 것**: 매 턴 현황을 넣는 hook(사용자 결정), 저장 상태, 다른 역할 요청의 제목·본문 표시.

## 0.15.4 핫픽스 (2026-12-19)

- Codex 역할의 `Hook failed`: Pockets에서 0.15.3으로 `orai pm`을 재개하자 첫 턴에 Codex가 "Hook failed · hook exited with code 1"을 보였다. Codex 로그(`~/.codex/logs_2.sqlite`)에는 18:38:22 첫 턴 시작에 hook 한 번(`hook/started`·`hook/completed`)이 있고, Pockets의 SessionStart hook은 Orai 것뿐이다. pm 상태는 `starting`·`captured_at: null`로 남았다. TUI가 붙은 공유 daemon(pid 13965, 17:22:53 시작)은 0.15.1 `orai pm`(`--add-dir` 오류로 끝난 실행)이 띄운 것으로, 그 실행의 `ORAI_RUN_NONCE`를 들고 있었고 상태의 nonce와 달랐다(`ps -E`로 확인). hook은 daemon 안에서 그 환경으로 돌아 `stale launch hook; refusing identity capture`로 끝났다. 같은 입력을 다른 nonce로 넣어 재현했다. `pm.hook.json`은 12-13(0.12.0) 뒤로 갱신되지 않았다.
- 변환: Codex 역할을 `--no-daemon`으로 실행한다. doctor `tool.codex`가 `--no-daemon`을 요구한다. change `run-codex-roles-without-daemon`.
- 실험(Codex 0.179.0, 격리 `CODEX_HOME`, mock 모델, 스크래치 프로젝트): `codex --no-daemon`과 `codex resume <ID> --no-daemon` 모두 SessionStart hook이 TUI의 자식으로 그 실행의 환경변수를 받아 돌았다(`startup`, `resume`). 실행 중 `codex queue --thread <ID> --message`는 두 경우 모두 다음 모델 요청에 들어갔다. 끝난 뒤 남은 codex 프로세스는 없었다. 재개에 `--add-dir`를 붙이면 `--no-daemon`에서도 0.15.2의 오류가 그대로 났다. 같은 `CODEX_HOME`에 공용 daemon이 떠 있을 때도 `--no-daemon` TUI의 스레드로 보낸 `codex queue`는 그 TUI의 다음 모델 요청에 들어갔다(요청의 `prompt_cache_key`가 그 스레드). 공용 daemon에서는 두 번째 프로젝트의 hook과 셸 명령이 daemon을 띄운 실행의 환경을 받았고, 셸 명령의 `CODEX_THREAD_ID`·`CODEX_SESSION_ID`만 그 대화 것이었다. hook 입력에는 이전 대화 ID(`/clear`)와 시작 프롬프트가 없다.
- 데스크톱: ChatGPT 앱의 Codex는 자기 app-server(stdio)를 띄워 쓰고, 12-14 이후 Codex 로그에서 공용 daemon 소켓에 붙은 클라이언트는 `codex-tui`뿐이었다. 공용 daemon을 써도 데스크톱이 역할 대화를 실시간으로 보지 못한다(#115의 목적은 이 연결이었지만 확인한 기록이 없다).
- 공용 daemon 지원은 다음 버전에서 다룬다(결과는 [0.18.0 절](#0180-끝을-알-수-있는-역할과-job-2026-12-29). 0.16.0은 `orai board`만 담기로 했다. 사용자 결정, 2026-12-24): 신원·환경을 env 대신 대화 ID(`CODEX_SESSION_ID`, hook 입력의 `session_id`)나 소켓 이벤트로 정하고, 원격 제어로 데스크톱과 잇는다. 근거(Codex 소스 조사): daemon은 클라이언트별로 환경을 나누지 않고, 소켓은 JSON-RPC로 스레드 이벤트를 내며, 원격 제어(`codex remote-control`, `--remote`)로 다른 클라이언트가 붙을 수 있다. 중간안은 역할마다 `codex app-server --listen`을 띄우고 TUI를 `--remote`로 붙이는 것이다.

## 0.15.3 핫픽스 (2026-12-19)

- CodeGraph 재색인: 0.15.2로 올린 Pockets에서 setup(`orai upgrade`)은 그래프가 있으면 "already indexed"로 넘어가고, 이어진 진단이 `.worktrees/staff`의 재색인 권고와 함께 mise 설치 경로가 붙은 `codegraph index <폴더>`를 사람에게 안내했다. `orai upgrade --help`의 "다음 setup이 재색인한다"와 어긋났다.
- 변환: setup과 `orai code init`이 `status --json`의 `reindexRecommended`가 참이거나 `index.state`가 complete가 아닌 checkout을 그 실행 파일의 `index --quiet <폴더>`로 다시 짓는다(CodeGraph 1.6.7: 쓰기 잠금을 잡고 실행 중인 daemon·MCP 서버가 비켜나길 기다림, upstream `src/bin/codegraph.ts` rebuildIndex). doctor는 읽기만 하고 `orai code init`을 안내하며 실행 파일 경로는 detail에 둔다. guide.* 다음 단계 문구를 줄였다. change `rebuild-codegraph-graphs`.

## 0.15.2 핫픽스 (2026-12-19)

- Codex 역할 재개 실패: Codex 0.178.0(openai/codex 7903aa4ee, PR #67511 "Preserve saved workspace roots when resuming threads in the TUI")부터 `codex resume`은 스레드에 저장된 작업 폴더를 되살리고, 넘긴 `--add-dir`는 저장된 로컬 작업 폴더에 있다고 확인될 때만 받는다(`codex-rs/tui/src/app/startup.rs`의 `SessionSelection::Resume`). 디스크에서 다시 연 스레드는 `thread/read`가 `environments: None`을 돌려주므로 확인할 수 없어, Orai가 재개에도 붙이던 `--add-dir <프로젝트 폴더>` 때문에 `Cannot confirm --add-dir in the current workspace before resuming.`로 재개 전에 끝났다(Pockets `orai pm`, Codex 0.179.0). 새 대화는 영향이 없었다.
- 변환: `CodexArgs`는 재개 때 `--add-dir`를 넣지 않는다. 새 대화에 넘긴 프로젝트 폴더는 Codex가 스레드에 저장했다가 재개 때 되살린다. doctor `tool.codex`는 0.178.0 미만을 degraded로 알린다. change `resume-codex-without-add-dir`.
- 같은 업데이트에서 함께 본 것: Codex 0.178.0·0.179.0 릴리스 노트 전체와, Orai가 쓰는 재개·권한·thread ID·worktree 신뢰에 닿는 PR(#67507, #67508, #67511, #66994, #68222, #68291, #68292)의 설명을 읽었다. 재개의 `--add-dir`(#67511) 말고 Orai 인자·`queue --thread --message`·`.codex/config.toml`의 hook·`model_reasoning_effort`·`mcp_servers`를 바꿔야 할 것은 찾지 못했다. Orai는 역할 작업 폴더에서 `--cd` 없이 실행하므로 저장된 폴더 확인(#67508)에 걸리지 않는다. 0.179.0은 deprecated `-c`를 실행마다 경고하지만(#68347) Orai는 0.12.0부터 쓰지 않는다. TUI가 다시 연결할 때 권한을 확인하지 못하면 입력을 붙잡는 변경(#67507)이 `codex queue` 알림에 영향을 주는지는 미확인이다. 메일함 `.agent-mail/`은 Codex가 보호하는 작업 폴더 메타데이터가 아니다. Claude Code 2.1.351→2.1.353은 변경 로그(클라우드에서 확인)와 맥의 2.1.353 `--help`에서 Orai가 쓰는 플래그와 Interrupt·StopFailure hook에 바뀐 점이 없었다.

## 0.15.1 핫픽스 (2026-12-18)

- 본문 자리 `-`(#179): `readBody`는 위치 인자를 그대로 본문으로 썼고 `workBody`도 같았다. heredoc을 `-`와 함께 넘기면 글자 `-`가 본문이 되고 성공으로 끝났다(0.14.0에서 4건). 이제 `-`는 표준 입력이다(`todo --batch -`와 같은 관례). 표준 입력이 터미널이거나 `--body`·`--file`과 겹치면 거부한다.
- 인자 없는 `orai inbox`(#180): 20건을 본문과 함께 읽음 처리해, 긴 보고 뒤의 짧은 승인 회신을 확인 전에 놓쳤다. 이제 `--headers`와 같은 목록만 보이고 읽음 처리는 `orai inbox <ID>`로 연 것만 한다. 예전 일괄 받기는 `--all`. 스킬은 알림 ID를 `요청` 줄부터 한 건씩 열게 바꿨다. change `list-inbox-and-read-dash-body`.

## 검증 기록

### 2026-12-31, 0.21.0 (macOS)

| 범위 | 종류 | 결과 |
|---|---|---|
| lint, 전체 `go test -race` | fake·fixture | 통과 |
| 메일함 호환 | 실제 AMQ 0.296.0 | 통과 |
| 역할 세션의 계약: 새 대화, 알림, `Esc`, `/clear`, 턴 끝 알림, 이어가기, 남은 프로세스 | 실제 Codex 0.180.0과 Claude Code 2.1.358, 빈 설정 폴더, 가짜 모델 | 통과 |
| 알림을 끄는 변수 다섯 | 실제 Claude Code 2.1.358 | 모두 channel을 끔 |
| 알려진 취약점 | govulncheck | 없음 |

### 2026-12-30, 0.20.1 (macOS)

| 범위 | 종류 | 결과 |
|---|---|---|
| lint, 전체 `go test -race` | fake·fixture | 통과 |
| 메일함 호환 | 실제 AMQ 0.296.0 | 통과 |
| 역할 세션의 계약 | 실제 Codex 0.180.0, 빈 `CODEX_HOME`, 가짜 모델 | 통과 |

### 2026-12-30, 0.20.0 (macOS)

| 범위 | 종류 | 결과 |
|---|---|---|
| lint, 전체 `go test -race` | fake·fixture, 임시 저장소의 실제 git | 통과 |
| 메일함 호환 | 실제 AMQ 0.296.0과 0.306.2 | 통과 |
| 역할 세션의 계약: 새 대화, 알림, `Esc`, `/clear`, 이어가기, 남은 프로세스 | 실제 Codex 0.180.0, 빈 `CODEX_HOME`, 가짜 모델 | 통과 |
| 절 단위 비교 | 이 저장소의 표, 따로 짠 스크립트와 대조 | 같은 절 12곳 |
| 비교 시간 | 이 저장소, 커밋 2만 개의 합성 저장소 | 약 1초, 4.7초 |

미검증: 실제 역할 세션이 `문서 확인` 줄과 `Docs-Checked` 안내를 따르는지, 로그인한 실제 모델, 다른 Codex가 띄운 공용 daemon이 있을 때의 알림(#178), Linux의 실제 Codex, Claude Code의 같은 계약, 다른 프로젝트의 실제 표.

### 2026-12-29, 0.19.0 (macOS)

| 범위 | 종류 | 결과 |
|---|---|---|
| lint, 전체 `go test -race` | fake·fixture | 통과 |
| `mise run compat` | 실제 AMQ 최신판 | 통과 |
| `mise run vuln` | macOS와 `GOOS=linux` | 걸린 취약점 없음 |
| 프로젝트 스킬과 설정 보존 | 격리한 HOME, 임시 프로젝트, 빌드한 바이너리, 실제 OpenSpec 2.4.2·2.5.0 | 스킬과 `skillsScope`가 남고 두 번째 setup은 파일을 바꾸지 않는다 |
| preset으로 옮긴 뒤 setup, `openspec.lifecycle`·`openspec.schema` | 위와 같음 | change가 두 동작을 받는다. 겹침·읽지 못함·낡음·없는 schema·깨진 schema를 알리고, 보인 조치로 풀린다 |
| 새 작성 규칙 | 위와 같음 | `openspec instructions`가 싣는다 |

미검증: 실제 역할 세션이 새 안내와 preset의 동작을 따르는지, git에서 연결한 preset의 `openspec preset update`(#178), Linux에서 빌드한 바이너리.

### 2026-12-29, 0.18.0 (macOS)

| 범위 | 종류 | 결과 |
|---|---|---|
| lint, 전체 `go test -race` | fake·fixture | 통과 |
| `mise run compat` | 실제 AMQ 최신판 | 통과 |
| `mise run vuln` | macOS와 `GOOS=linux` | 걸린 취약점 없음 |
| `orai job wait` | 임시 프로젝트, 빌드한 바이너리, 실제 mise | 상한에 닿으면 124이고 job은 계속 돈다. 통과한 job은 0, 실패한 job은 1 |
| Codex 끊긴 턴 hook, 셸 명령의 git 이름 | 격리 `CODEX_HOME`, 가짜 모델, 실제 Codex 0.180.0 | `Esc`에 `Interrupt`, 정상 종료에 `Stop`. `GIT_AUTHOR_NAME`·`GIT_COMMITTER_NAME`이 셸 명령에 전달된다 |
| GPG 서명 때의 커미터 이름 | 실제 git, 가짜 gpg | `user.signingkey`가 없으면 git이 커미터 이름과 email로 키를 찾는다 |
| 중간에 실패한 `orai setup --restore` | 임시 프로젝트, 빌드한 바이너리 | 새 실행의 시각을 알리고, 그 시각으로 되돌리면 파일이 돌아온다 |

미검증: 실제 Codex·Claude 역할 세션의 `job wait`·끊긴 턴 표시·커밋 이름, GitHub 웹에 보이는 이름, 실제 GPG 키 서명(#178), 원격 제어, Linux에서 빌드한 바이너리.

### 2026-12-27, 0.17.0 (macOS)

| 범위 | 종류 | 결과 |
|---|---|---|
| lint, 전체 `go test -race` | fake·fixture | 통과 |
| `mise run compat` | 실제 AMQ 최신판 | 통과 |
| 빌드한 바이너리의 `orai doctor` | 임시 프로젝트, 실제 Codex 0.180.0·Claude Code 2.1.358 | `tool.*`·`account.*` healthy |
| `orai review` | 임시 프로젝트 | 커밋하지 않은 변경이 있어도 `--commit`은 그 커밋으로, `--target`은 `target:`·`rev:`로 나간다. 없는 커밋과 change가 없는 커밋은 종료 코드 2 |
| `[jobs] collect` | 임시 프로젝트, 실제 mise | task가 쓴 파일만 모이고 전에 있던 파일은 빠진다 |
| `mise run release` | 임시 저장소, 가짜 `gh` | 조건이 하나라도 어긋나면 게시하지 않는다 |

미검증: 실제 Codex·Claude 역할 세션(#178), 실제 경고·위험 단계의 맥, Linux에서 빌드한 바이너리.

### 2026-12-24, 0.16.0 (macOS)

| 범위 | 종류 | 결과 |
|---|---|---|
| `mise run check` | fake·fixture | `TestInteroperatesWithRealAMQ`만 실패, 나머지 통과. 설치된 `amq`가 에이전트 세션 안의 쓰기를 거부했다(`owner-proof writes require an unpinned owner terminal outside an agent session`). 0.15.4의 trunk에서도 같았다. 같은 코드의 PR #187 CI는 macOS(실제 AMQ)와 Ubuntu 모두 통과했다 |
| board의 묶음, 멈춘 까닭, 닫기, 여러 수신자, 읽지 못한 것 | fake·fixture(`board_test.go`, `decision_test.go`) | 통과 |
| 빌드한 `orai board` | 임시 프로젝트·임시 HOME, 실제 OpenSpec과 mise, 시작하지 않은 역할 셋 | 내 차례·멈춘 것·변경·job이 나오고, 실행 앞뒤로 메일함과 `.orai`(실행 중이던 job 기록 제외)의 파일이 같으며, 글과 JSON에 메시지 본문이 없다. 시한은 알림 앞뒤 모두 `시한 지남`, 결정 요청은 `orai reply` 뒤 닫힘 |

미검증: 실제 Codex·Claude 역할 세션에서 일시정지·끊긴 턴·받지 않은 알림 판정, 에이전트가 현황을 물었을 때 board를 먼저 보는지, Linux에서 빌드한 바이너리.

### 2026-12-19, 0.15.4 (macOS)

| 범위 | 종류 | 결과 |
|---|---|---|
| `mise run check` | fake·fixture | 통과 |
| 실행 인자 | `TestCodexRolesRunWithoutTheSharedDaemon` 등 | 새 대화·재개 모두 `--no-daemon` |
| daemon 없는 TUI | 실제 Codex 0.179.0, mock 모델 | hook 환경, `queue` 전달, 종료 뒤 프로세스 없음(위 절) |

미검증: 실제 로그인 계정과 실제 역할 세션에서 `--no-daemon` 역할의 신원 기록·`/clear` 따라가기·알림, worktree 역할(#178).

### 2026-12-19, 0.15.3 (macOS)

| 범위 | 종류 | 결과 |
|---|---|---|
| `mise run check` | fake·fixture | 통과 |
| setup·`orai code init` 재색인 | `TestSetupRebuildsTheGraphCodegraphAsksFor` 외 4건(가짜 codegraph) | 권고·미완성 폴더에 `index --quiet <폴더>` 한 번, 이어진 진단 깨끗, 두 번째 setup은 "already indexed", 값 없는 status는 건드리지 않음, 실패는 "rebuild failed:"와 출력 꼬리 |
| doctor 안내 | `TestCodegraphReindexRecommendedPointsAtCodeInit`, `TestDoctorNamesARoleWorktreeThatNeedsAReindex` | 다음 단계 `orai code init`, 문장에 실행 파일 경로 없음, detail에 있음 |
| 실제 도구 | 빌드한 orai, 이 저장소, CodeGraph 1.6.7 | 재색인 권고 상태(1.6.0으로 지은 색인)에서 doctor가 `orai code init`을 안내, `orai code init`이 약 2초에 다시 지어 `builtWithVersion` 1.6.7·권고 해제. 이 checkout에 연결된 codegraph MCP 서버가 그 뒤에도 새 심볼을 답함 |

미검증: 역할 세션이 실행 중인 worktree에서 setup(`orai upgrade`)이 다시 짓는 것과 그 세션 서버의 동작, Pockets처럼 큰 저장소의 소요 시간(#178).

### 2026-12-19, 0.15.2 (macOS)

| 범위 | 종류 | 결과 |
|---|---|---|
| `mise run check` | fake·fixture | 통과 |
| 재개 인자 | `TestCodexAddsTheProjectFolderOnlyToANewConversation`, `TestCodexArgsCarryNoDeprecatedOverrides` | 새 대화에만 `--add-dir`, 재개에는 없음 |
| doctor 최소 버전 | `TestOldCodexIsDegraded`(가짜 codex) | 0.177.4 degraded·업그레이드 안내, 0.178.0·0.179.0 healthy |
| 실제 도구 | 빌드한 orai, 스크래치 프로젝트 | Codex 0.179.0·Claude Code 2.1.353에서 `tool.codex`·`tool.claude` healthy |

미검증: Codex 0.178.0 이상에서 실제 Codex 역할의 재개 성공과 재개한 세션이 프로젝트 폴더(메일함·상태)에 쓰는지(worktree 역할 포함), 0.178.0 전에 만든 대화를 재개할 때 저장된 작업 폴더가 되살아나는지(#178). 재개 실패는 Codex 소스로 판단했고 맥에서 재현하지 않았다.

### 2026-12-18, 0.15.1 (macOS)

| 범위 | 종류 | 결과 |
|---|---|---|
| `mise run check` | fake·fixture | 통과(macOS, CI macos-15·ubuntu-24.04) |
| 인자 없는 inbox 계약 | `TestBareInboxListsWithoutReceiving` | 수정 전 첫 목록이 두 건을 받아 실패, 수정 후 반복 목록에 둘 다 남고 보고만 열면 회신만 남음. `--all`은 예전처럼 받음 |
| 본문 `-` | `TestDashBodyReadsStdin` | 수정 전 send가 글자 `-`를 보내 실패, 수정 후 send·todo·reply·reply --thread·todo block·done·review approve·handoff 통과, 터미널·겹침 거부 |
| 스펙 | `openspec validate --all` | 통과 |

미검증: 실제 역할 세션에서 heredoc `-` 본문과 목록 뒤 개별 열람(#178).

### 2026-12-17, 0.15.0 개발본 (macOS)

PR 173~175. change 셋은 릴리스 준비에서 보관했다.

| 범위 | 종류 | 결과 |
|---|---|---|
| `mise run check` | fake·fixture | 통과(macOS, CI macos-15·ubuntu-24.04) |
| `go test -race ./internal/job` | fake mise, 반복(-count 2~3) | 통과 |
| 자원 대기·값·설치 진행 | 실제 mise 2026.12.6, 빌드한 orai, 스크래치 프로젝트 | jvm 실행 중 ui는 `resource gradle (job …, pid … sleep)`로 대기, install은 `emulator-5554`로 바로 실행, ui는 jvm 뒤 실행 |
| 예산·결과 모으기·남은 자손 | 같은 환경 | 8GiB 둘·예산 12GiB에서 둘째가 `budget`으로 대기 뒤 실행, 첫 job 요약 `<fail/>`·둘째 `<pass/>`, Python `close_fds=True` 자식 경고 뒤 다음 job 바로 시작 |
| 메모리 압력 | macOS sysctl 실측, Linux PSI 가짜 입력 | 위 0.15.0 절의 값. Linux 실측 없음 |
| 스펙 | `openspec validate --all` | 통과 |

미검증: Linux의 실제 PSI 값과 압력 보류, 실제 Android·Gradle·Xcode 프로젝트에서의 자원 예약과 결과 모으기, 실제 역할 세션의 `미결` 표시, 1초보다 짧게 살았다 그룹을 떠난 자식의 감지.

### 2026-12-15, 0.14.0 (macOS)

PR 163~167. change `group-notices-by-kind`는 PR 163에서, 나머지 셋은 릴리스 준비에서 보관했다.

| 범위 | 종류 | 결과 |
|---|---|---|
| `mise run check` | fake·fixture | 통과(macOS, CI macos-15·ubuntu-24.04) |
| 취소 경쟁 | `TestCancelSeesTheWaiterTakeTheSlotBeforeItsID` | 수정 전 `cancelled`·`LockHeld:true`로 실패, 수정 후 통과 |
| 취소(실제 mise 2026.12.6) | 스크래치 프로젝트, SIGKILL한 job의 자리와 기다리는 job | `cancel` 2.27초·exit 0, 기다리던 job `passed` |
| hook 입력 | 실제 Claude Code 2.1.347(pty·SDK) | 위 0.14.0 절의 값 |
| 끊긴 턴 표시·turn hook exit 0 | fake 입력, 빌드한 바이너리 | 통과 |
| worktree 자동 생성, `setup --uninstall`·`--restore`, doctor | 스크래치 프로젝트(lead=codex, dev·design=claude), 빌드한 orai | 역할 worktree·브랜치 생성, 복원 뒤 `git status` 깨끗·파일 같음, codex·claude·계정·설치·역할 환경·지침 healthy |
| AMQ 교차 | 실제 amq 0.259.0 | Orai의 settle 표식(label `settled-through`, context `superseded_by`·`settlement_reason`, `deviation`)을 읽음. AMQ에 대조할 판정 기능은 없다 |
| 스펙 | `openspec validate --all` | 통과(`doc-ownership` Purpose 자리표시 경고는 이전부터) |

미검증: 실제 역할 세션의 알림 묶음과 10초 모음, 실제 `orai <역할>`에서 Esc 뒤 표시와 다음 턴의 지움, 서브에이전트 중단, 대화형에서의 모르는 hook 경고, 실제 Release로의 `orai upgrade`.

### 2026-12-14, 0.13.2 (macOS)

PR 160.

| 범위 | 종류 | 결과 |
|---|---|---|
| `mise run check` | fake mise, 테스트 바이너리를 기다리는 `orai job run`으로 다시 실행(별도 프로세스 그룹) | 통과(macOS, CI macos-15·ubuntu-24.04) |
| 취소와 기다리는 job | `TestCancelOfAnAbandonedSlotSparesTheWaiter` | 수정 전 기다리던 job `interrupted`로 실패, 수정 후 `passed`(KillGrace보다 긴 task) |
| doctor `tool.codex` | macOS 실제 Codex 0.177.4, 빌드한 orai, 임시 프로젝트(codex 역할) | healthy |
| 스펙 | `openspec validate --all` | 통과 |

미검증: 실제 프로젝트 레인에서의 취소, `lsof`가 없는 환경(그 경우 테스트가 버그 경로를 거치지 않는다), 역할 세션의 새 스킬 안내.

### 2026-12-14, 0.13.1 (macOS)

PR 154(#140), PR 155(#143), PR 158(#157). change `detach-long-lived-job-children`은 릴리스 준비에서 보관했다.

| 범위 | 종류 | 결과 |
|---|---|---|
| `mise run check`(gofmt, go vet, `go test -race`, 종단 테스트) | fake mise, 테스트 바이너리를 task 안에서 `orai job detach`로 다시 실행(실제 fd 상속 경로) | 통과(macOS, CI macos-15·ubuntu-24.04) |
| #140 | `go test -race -count=200 -run 'TestSettleSupersededBy|TestOpenWhyShowsDirectEvidenceOnly' ./internal/cli` | 200회 실패 0 |
| detach | 실제 mise 2026.12.6, 빌드한 `dist/orai`, 임시 프로젝트 | `orai job detach -- sleep 300` 뒤 다음 job 즉시 진입, `job show`가 pid·생존 표시. `sleep 300 &`는 자리를 쥐고 대기 메시지가 `pid … (sleep)`과 detach·cancel 안내를 보임. `orai job cancel`로 정리 |
| #157 | 새 기록의 `started_at` 이름, 0.13.0 형식(`onStartat`) 기록 읽기 테스트 | 통과 |
| 스펙 | `openspec validate --strict` | 통과 후 보관 |

미검증: Pockets 기기 레인의 실제 Android 에뮬레이터 재사용.

### 2026-12-13, 0.11.0 (macOS)

0.11.0 범위(계획서 `.agents/notes/0.11.0-plan.md`의 A·B·D 묶음)를 PR 116(작업 흐름 문구), PR 117(열린 요청 확장), PR 120(진단 묶음)으로 이 Mac에서 구현했다. change마다 계약 테스트를 먼저 두었고, change 8개는 릴리스 준비에서 `openspec archive`로 보관했다. 원천과 변환은 위의 "작업을 다음 단계로 잇는 문구", "열린 요청 확장", "진단 묶음" 절에 있다.

| 범위 | 종류 | 결과 |
|---|---|---|
| `mise run check`(gofmt, go vet, `go test -race`, 빌드한 바이너리의 종단 테스트) | fake provider·notifier·Codex probe·데스크톱 알림, 임시 메일함·git 저장소 | 통과(macOS, CI macos-15·ubuntu-24.04) |
| 스펙 | `openspec validate --all --strict`(2.4.0) | 통과 후 보관 |
| Codex hook 신뢰 | 실제 Codex 0.177.3 `app-server`의 `hooks/list` | Orai hook을 `trusted`(`source: sessionFlags`)로 답함. 임시 프로젝트에서 빌드한 `orai doctor`의 `hook.codex` healthy |
| 지침 비교, `orai trace` | 임시 프로젝트, 빌드한 바이너리 | 뒤처진 지침은 `guide.<역할>` degraded와 status `지침` 줄, 같은 지침은 healthy. trace 단계 출력과 못 찾은 ID의 종료 코드 3 |
| 데스크톱 알림 명령 | 실제 `osascript -e 'display notification …'` | 종료 코드 0. 화면 표시는 보지 않음 |
| OpenSpec lifecycle 필드 | 설치본 OpenSpec 2.4.0의 `instructions apply|archive --json` | `lifecycle.before`·`completed`·`handling` 확인(2.3.0 자체는 실행 안 함) |

2026-12-13 trunk `0cd7b82`(CI 통과)에서 Release `0.11.0`을 게시했고 바이너리 세 개가 첨부됐다. 빈 폴더에서 격리한 mise로 `mise use --pin github:oXpace/orai@0.11.0` → `orai 0.11.0` → `orai setup --no-tools`를 확인했다.

미검증(이슈 #119): 실제 역할 세션이 남기는 알린 기록과 데스크톱 알림의 화면 표시·macOS 알림 허용, Linux `notify-send`, Codex의 untrusted·modified 응답(AMQ 소스 기준), 실제 `amq`가 쓴 닫는 label·`settled-through` 표식·follow-up 타이머와의 교차, 실제 역할 세션이 새 작업 흐름대로 턴을 끝내는지, #82의 원인.

### 2026-11-30, `orai job`과 `orai todo`·`orai review` (macOS, 0.8.0 개발 중)

브랜치 `claude/project-thread-8r17bm`의 빌드를 격리한 HOME과 임시 프로젝트에서 실행했다.

| 범위 | 종류 | 결과 |
|---|---|---|
| `mise run check` (job 18개, work 5개, CLI 테스트 포함) | 가짜 mise·임시 메일함 | 통과 |
| `job run`: 통과, 실패(종료 코드 7 기록), 파일 생성 task의 `changed`, 패턴·없는 이름(2), job 안의 job, 두 job의 대기, `--timeout 2s`, `--wait-timeout 2s`, SIGINT, 자식이 자리를 잡은 채 남는 task, 의존 task | 실제 mise 2026.11.14 | 설계대로 동작 |
| `todo`·`review` 형식, 회신 제한, `todo list` | 임시 메일함 | 통과 |

미검증: 실제 역할 세션(Codex·Claude 샌드박스) 안의 `.orai` 쓰기와 도구 제한 시간, Linux, mise 2026.9.0, 실제 역할 사이의 `todo`·`review` 흐름. 이슈 후보다.

### 2026-11-22, QMD 경계 상태 (macOS)

`2322fcd` 위의 브랜치 빌드와 실제 QMD 2.8.3을 격리한 HOME과 임시 프로젝트에서 실행했다.

| 범위 | 종류 | 결과 |
|---|---|---|
| `mise run check`, 4개 타깃 빌드 | fake·fixture | 통과. `amq`는 PATH에서 뺐다 |
| QMD를 끈 뒤 남은 서버 | 실제 QMD | doctor degraded와 `orai shelf stop`, 멈춘 뒤 healthy |
| 색인 문서 0개 | 실제 QMD | "다른 index"라고 하지 않고 거부, 안내한 `stop && refresh`로 복구 |
| `build/`에만 문서가 있는 묶음 | 실제 QMD | `init` 통과, 검색이 찾지 않은 문서 수를 `note:`로 알림 |

미검증: Linux의 실제 QMD, 다른 QMD 버전의 제외 목록.

### 2026-12-09, 0.10.1 배포

trunk `485b835`(PR 110, CI macOS·Ubuntu 통과)에서 Release `0.10.1`을 게시했고, `release` 워크플로가 바이너리 세 개(darwin_arm64, linux_amd64, linux_arm64)를 첨부했다. Linux 컨테이너에서 linux_amd64 압축을 받아 `orai --version` → `orai 0.10.1`, 빈 git 폴더에서 `orai setup --no-tools`를 확인했다. `mise use github:oXpace/orai@0.10.1`은 이 컨테이너에서 mise 설치처가 막혀 확인하지 못했다.

### 2026-12-09, 0.10.1 (Linux 컨테이너)

0.10.0을 올린 날 실사용에서 올라온 열린 요청 판정·정리 문제(#97, #98, #104, #106, #109), 일시정지 역할(#99), status 작업 줄(#108)과 보낼 때 크기 검사를 change `fix-open-requests-0-10-1`로 고쳤다. 사용자 맥을 쓸 수 없어 이번만 클라우드 컨테이너(Linux, Go 1.27)에서 구현했다. 판정은 AMQ `thread open`의 수신자별 의무, 정리 조건은 `thread settle --older-than`, 크기 검사는 AMQ 0.222.0을 근거로 삼았다(upstream 소스, 실행 안 함).

| 범위 | 종류 | 결과 |
|---|---|---|
| `go vet`, `gofmt`, `go test -race ./...` (판정, 수신자별 닫힘, `--close` 여러 ID·조건·`--dry-run`·`--sent`, `--open` 필터, 많을 때 안내, 일시정지 status·JSON·doctor, 작업 요약·`--changes`, 크기 검사) | fake provider·openspec, 임시 메일함 | 통과. A·B의 새 계약 테스트는 0.10.0 코드에서 실패함을 먼저 확인 |
| 멈춘 프로세스 판정 | 실제 `sleep`에 SIGSTOP, Linux `ps -o stat=` | `T`로 판정 |
| 스펙 | `openspec validate --strict`(2.2.0) | 통과 후 보관 |

미검증: macOS(CI가 돈다), 실제 역할 메일함의 지난 요청 일괄 정리 건수, 실제 Ctrl+Z로 멈춘 역할 세션의 표시, AMQ가 쓴 닫는 label.

### 2026-12-03, 0.10.0 (macOS)

0.10.0 범위 11개(PR 87~93)를 worktree `claude/project-thread-f1fmn1`에서 구현했다. 스펙 delta마다 계약 테스트를 먼저 두었다.

| 범위 | 종류 | 결과 |
|---|---|---|
| `mise run check` (CodeGraph 재색인·텔레메트리, 하위 폴더 clear, 지침 공유, status 작업 항목, 고정 hook, 채널 잠금·대기·이어받기·등록된 실행, 알린 기록, passive, `inbox --open`, `todo --batch`, 백업 기록·되돌리기, 대화형 setup, 버전 흔적) | fake provider·채널·notifier·openspec·codegraph, 가짜 HOME·mise·서버 정지 | 통과 |
| `notify: passive` 양방향 | 실제 amq 0.209.0 | Orai가 쓴 passive를 `amq read`가, amq가 쓴 passive를 Orai가 읽음 |
| 대화형 setup | 맥의 `script` pty, 임시 프로젝트·임시 HOME | 질문·요약·진행, 프로젝트 OpenSpec 스킬을 백업으로 옮김, 실행 기록 |
| PATH의 `orai`가 mise shim인 경우 | 이 맥의 `~/.local/share/mise/shims/orai` → `mise` 확인 | 경로 대신 `orai version`으로 비교하도록 고침 |

2026-12-07 trunk `99a55b8`(CI 통과)에서 Release `0.10.0`을 게시했고 바이너리 세 개가 첨부됐다. 빈 폴더에서 격리한 mise로 `mise use github:oXpace/orai@0.10.0` → `orai 0.10.0` → `orai setup --no-tools` → `orai setup --backups`(실행 기록 1건)를 확인했다. 실검증 항목은 이슈 #95.

미검증: 실제 Claude 대화 둘의 채널 대기·이어받기와 `channel_ready` 결과 문구, Codex가 고정 hook 명령을 한 번만 신뢰하는지, 실제 `mise use --pin`, 실제 사용자 폴더의 지침 정리, 실제 QMD 서버가 떠 있는 상태의 흔적 정리, Linux. #82의 원인(두 번째 Claude가 생긴 경로)은 판정하지 않았다.

### 2026-12-02, 0.9.1 배포

역할 세션이나 그 서브에이전트가 작업 폴더 밖으로 옮긴 뒤 compact하면 SessionStart hook이 `session cwd does not match the role worktree`로 실패하고 역할 문맥을 잃던 결함(#73, PR 74)과, 서브에이전트 안에서 실행된 Orai hook이 역할 신원을 다루던 문제(PR 76)를 고쳤다. 기록된 ID와 같은 ID의 hook은 cwd를 보지 않고 기록된 transcript를 바꾸지 않으며, `agent_id`가 있는 hook은 무시한다. 실제 Claude transcript에서 compact 뒤에도 세션 ID가 같고 cwd만 바뀌는 것을 근거로 삼았다. trunk `7a72b89`(CI 통과)에서 Release `0.9.1`을 게시했고 바이너리 세 개가 첨부됐다. 빈 폴더에서 격리한 mise로 `mise use github:oXpace/orai@0.9.1` → `orai 0.9.1` → `orai setup --no-tools`를 확인했다. 실제 서브에이전트의 hook 입력과 로그인한 세션의 `cd` 뒤 compact는 확인하지 않았다(#73).

### 2026-12-01, 0.9.0 배포

바뀐 역할 이름 안내(#58), 여러 받는 사람과 여러 ID(#37), 묶음 패턴의 부정·제외(#48), 리더 줄(`leader`), 자동 sync 하나만·끄기(#44, #47), 하위 worktree의 `projectPath` 안내(#57)를 PR 64~69로 머지하고, PR 70·71에서 change 6개 보관과 문서·도움말을 맞췄다. trunk `24418f0`(CI 통과)에서 Release `0.9.0`을 게시했다(auto mode가 `gh release create`를 거부해 사용자의 직접 지시로 실행). 바이너리 세 개가 첨부됐고, 빈 폴더에서 격리한 mise로 `mise use github:oXpace/orai@0.9.0` → `orai 0.9.0` → `orai setup --preset manager-engineer --no-tools`(`leader = "user"`, 매니저 지침 블록의 리더 줄)를 확인했다. 패턴 기대값은 실제 QMD 2.8.3, `projectPath`는 실제 CodeGraph 1.6.2로 확인했다. 실제 역할 세션 안의 흐름은 확인하지 않았다.

### 2026-12-01, 0.8.1 배포

worktree 코드 그래프 복사가 원본 서버의 `writer.pid`·`daemon.pid`까지 옮겨 복사본이 auto-sync 없이 읽기 전용으로 뜨던 결함(#56, PR 59)과, 자리를 막 잡은 job이 작업 트리 해시를 계산하는 동안 기다리던 쪽이 직전 job의 끝난 기록을 버려진 자리로 보고 포기하던 경쟁(PR 61, trunk CI에서 드러남)을 고쳤다. trunk `aaa55e2`(CI 통과)에서 Release `0.8.1`을 게시했고 바이너리 세 개가 첨부됐다. 빈 폴더에서 격리한 mise로 `mise use github:oXpace/orai@0.8.1` → `orai 0.8.1` → `orai setup --no-tools`를 확인했다. 실제 CodeGraph 1.6.2에서 서버가 떠 있는 메인 checkout의 색인을 빌드한 바이너리로 복사한 뒤 복사본 서버가 새 함수를 찾는 것을 확인했다. 실제 역할 세션 안의 하위 worktree는 확인하지 않았다(#57, #60).

### 2026-12-01, 0.8.0 배포

`orai job`, `orai todo`·`orai review`, 메시지 흐름 정리(#35), worktree 코드 그래프 복사, 지침 알림, `orai role rename|remove`(PR 49·51·52·54)와 QMD 자동 sync의 파일 핸들 수정(PR 50)을 머지하고, trunk `6e46c6d`(CI 통과)에서 Release `0.8.0`을 게시했다. release 워크플로가 바이너리 세 개를 첨부했다. 빈 폴더에서 격리한 mise로 `mise use github:oXpace/orai@0.8.0` → `orai 0.8.0` → `orai setup --no-tools`를 확인했다. Linux는 프리뷰이고 실제 역할 세션 안의 새 흐름은 확인하지 않았다.

### 2026-11-29, 0.7.1 배포

0.7.0을 Pockets에 올린 출력에서 나온 정리(내부 명령 숨김, 표시와 색, OpenSpec·엔진 안내, 빈 흔적의 정보 처리)를 PR 33으로 머지하고, trunk `2e9e9e3`(CI 통과)에서 Release `0.7.1`을 게시했다. 바이너리 세 개가 첨부됐고, 빈 폴더에서 격리한 mise로 `mise use github:oXpace/orai@0.7.1` → `orai 0.7.1` → `orai setup --no-tools`(새 `orai.toml`에 `engine = "builtin"`)를 확인했다. Pockets의 실제 출력과 Linux 바이너리 실행은 확인하지 않았다.

### 2026-11-29, 0.7.0 배포

trunk `a402c3f`(CI 통과)에서 Release `0.7.0`을 게시했다. release 워크플로가 `orai_0.7.0_darwin_arm64.tar.gz`, `linux_amd64`, `linux_arm64` 세 개를 첨부했다(Intel Mac 빌드는 없다). 빈 폴더에서 격리한 mise 2026.11.14로 `mise use github:oXpace/orai@0.7.0` → `orai --version`(`orai 0.7.0`) → `orai setup --no-tools`를 실행해 확인했다. Linux 바이너리는 실행해 보지 않았다.

### 2026-11-29, 메시지 명령의 글 기본 출력

실제 역할 세션에서 에이전트가 `orai inbox`의 JSON을 Python으로 풀어 본문만 읽었다. 사용자 요청으로 `inbox`·`send`·`reply`·`status`의 기본 출력을 글로 바꾸고 JSON은 `--json`에 두었다(change `print-text-by-default`). GitHub CLI(`--json`), OpenSpec CLI(`--json`), kubectl(`-o json`)이 같은 방식이다. 검증은 fake·fixture 테스트(글 출력, `--json`의 이전 JSON, 한도 안내, 역할 하나의 `status --json`)다. 실제 세션에서 에이전트가 글 출력을 그대로 읽는지는 미검증이다.

### 2026-11-29, 기본 역할 흐름의 실제 세션 (macOS)

`73385c1` 개발본과 실제 Codex CLI 0.172.0(매니저, 프로젝트 폴더)·Claude Code 2.1.332(엔지니어, worktree)로 임시 Go 프로젝트에서 실행했다. 리더는 사용자 메일함이다. OpenSpec 2.2.0.

| 범위 | 종류 | 결과 |
|---|---|---|
| 리더 → 매니저 todo, 매니저 `상태: 수락`(status), 엔지니어에게 task별 todo | 실제 provider | 33초 안에 안내대로 오갔다 |
| 확인할 사항의 `decision` | 실제 provider | 매니저가 `decision/<주제>` thread로 선택지·추천·근거를 보냈고, 리더 회신을 엔지니어에게 전달했다 |
| 기술·테스트 설계와 실패 테스트의 `review_request`, `review_response` | 실제 provider | 엔지니어가 design과 실패 테스트를 커밋해 요청했고, 매니저가 실패를 재현한 뒤 승인했다 |
| 구현, 완료 회신, 검수 | 실제 provider | 시나리오별 테스트 표와 검증 종류를 나눈 보고. 매니저가 다시 실행해 검수했다 |
| 병합·보관 | 실제 provider | 이 컴퓨터의 Codex 설정(`workspace-write`)에서는 `.git`에 쓰지 못해 매니저가 `상태: 막힘`으로 리더에게 병합 명령을 넘겼다. 안내에 매니저의 병합·보관 단계를 더했고(`name-who-merges`, `merge-by-manager`), 쓰기 권한은 사용자가 역할 환경에서 연다 |
| 0.6.0에서 올리기: `guidance` → `setup` → healthy | 실제 바이너리, 격리 HOME | 낡은 8개 파일을 지목했고, 역할 지침은 블록 밖이 그대로이며 백업이 남았다 |
| 역할 이름 바꾸기 뒤 `roles.leftover` | 실제 바이너리, 격리 HOME | 받지 않은 1건과 폴더, 지침을 알리고 지우지 않았다 |

관찰: 신뢰 화면에서 멈춘 첫 시작은 신원을 남기지 못해 다음 실행에 `--fresh`가 필요했다(진단이 안내한다). 미검증: Linux, 서브에이전트를 실제로 나눠 쓰는 큰 change, Claude 매니저·Codex 엔지니어 조합.

### 2026-11-29, 묶음 패턴과 자동 sync (macOS)

`6db3ae9` 위의 작업 트리 빌드를 격리한 HOME과 임시 프로젝트에서 실행했다.

| 범위 | 종류 | 결과 |
|---|---|---|
| 쉼표·중괄호 패턴, 건너뛰는 경로의 자동 sync | fake·fixture | 수정 전 코드에서 새 테스트 두 개가 실패하고, 수정 뒤 `go test -race ./...` 통과 |
| `{guides,adr}/**/*.md,*.txt` 묶음 | 실제 QMD 2.8.3 | `init`이 3개 문서를 색인했고, QMD와 내장 검색이 같은 3개 문서를 찾았다 |

미검증: 확장 glob 문법(`!(…)`, `@(…)`)은 지원하지 않으며 비교하지 않았다.

### 2026-11-22, 실행 안내와 상태 항목표 (macOS)

| 구분 | 확인한 것 |
|---|---|
| fake·fixture | `mise run check` 통과(race, `amq`는 PATH에서 제외). 빌드한 바이너리와 가짜 provider로 새 대화·재개·clear·hook 미실행·transcript 없음·`--quiet`·`NO_COLOR`. 72e09c5 빌드와 `orai status` JSON, `--dry-run` stdout이 같다 |
| 실제 Codex 0.171.0 TUI (격리 설정, 응답 없는 mock 모델) | 승인 화면의 세 선택지. 신뢰 없이 계속한 뒤 Ctrl+C로 끝내면 종료 코드 0과 `! 이어갈 수 없음 → orai pm --fresh 후 hook 승인`. 신뢰하면 같은 세션에서 캡처되고 `이어가기`가 나온다 |
| 실제 Claude Code 2.1.330 `tui: fullscreen` (격리 설정, 미로그인: `authentication_failed`) | SessionStart 캡처. Ctrl+C로 끝낸 뒤 종료 줄이 provider의 종료 출력 아래에 남는다 |
| 미검증 | 로그인한 역할 세션, hook 없이 재개한 실제 Codex의 경고, 실행 중 실제 알림 준비 표시, 터미널 앱별 색 |

### 2026-11-22, clear 따라가기 (macOS)

브랜치 빌드와 실제 CLI(Claude Code 2.1.330, Codex 0.171.0)를 임시 HOME, 설정, 프로젝트에서 실행했다. Claude는 로그인하지 않았고 Codex의 모델은 로컬 모의 서버다.

| 범위 | 종류 | 결과 |
|---|---|---|
| gofmt, go vet, `go test -race ./...` | fake·fixture | 통과. `amq`는 PATH에서 빼 교차 호환 테스트는 건너뛰었다 |
| Claude `/clear`, `/new`, `/reset`, 입력 없이 종료, 재실행 | 실제 CLI·바이너리 | 바로 새 ID로 교체, history 보존, 새 ID로 재개 |
| Codex `/clear`, 첫 입력, 종료, 재실행 | 실제 CLI·바이너리, 모의 모델 | 첫 입력 때 새 ID로 교체, history 보존, 새 ID로 재개 |
| clear 뒤 안내 문맥 | 실제 CLI | Claude transcript와 Codex 모델 요청에 들어감 |
| clear 뒤 Codex 알림 | 실제 `codex queue` | 새 대화에 ID만 전달, 본문 없음 |
| Claude `/branch`·세션 안 `/resume`, Codex `/new`·`/fork` | 실제 CLI의 hook 입력 | clear가 아닌 source이거나 hook이 없다 |
| 독립 리뷰 | 코드 읽기 | 차단 결함 없음. hook 순서와 transcript 생성 시점의 전제를 design에 적었다 |
| 로그인한 역할 세션, Claude channel 알림, Codex 세션 안 `/resume`, Linux | | 미검증 |

### 2026-11-22, 0.7.0 수정 뒤 재검증 (macOS)

아래 실검증 기록의 알려진 문제 1(`0ce1c00`)과 2(`5da556f`)를 고치고, 내장 검색을 표준으로 바꾼 뒤 브랜치 빌드로 확인했다. 격리 방법은 아래 기록과 같다.

| 범위 | 종류 | 결과 |
|---|---|---|
| gofmt, go vet, `go test -race ./...` | fake·fixture | 통과. `amq`는 PATH에서 뺐다 |
| 빈 `specs` 묶음의 QMD init, 첫 스펙 자동 sync | 실제 QMD, fake provider | 통과 |
| 잘못된 스펙의 `doctor --deep` | 실제 OpenSpec | degraded와 스펙 이름 |
| 새 프로젝트(QMD가 PATH에 있음) | 실제 바이너리 | setup·doctor healthy, 색인·서버·MCP `shelf` 없음, 고친 문서가 바로 검색, 종료 코드 0 |
| 0.6.0으로 만든 QMD 프로젝트를 올림 | 실제 QMD | 의미 검색과 MCP 유지. 그 프로젝트의 새 clone과 색인 없는 0.6.0 프로젝트는 내장 검색 |
| `engine`으로 켜고 끄기 | 실제 QMD | init·검색 통과, 끈 뒤 내장 검색과 `shelf stop` 통과 |
| 이 저장소 smoke, 내장 검색 | 실제 문서 5개 | 낱말과 질문 모두 기대 문서가 5위 안, 질문은 `docs/architecture.md:95`가 1위 |
| 속도 | 합성 문서 | 200개 0.03초, 2,000개 0.10초(최대 RSS 60 MB). 품질은 재지 않았다 |
| 통합 스킬: 새 프로젝트 setup부터 보관까지 | 실제 OpenSpec 2.1.1 | 스킬은 `orai` 하나, `openspec-*` 0개. 스킬의 명령대로 change를 만들고 검증했고, 보관은 `archive_confirmation_required` 뒤 `--yes`로 끝났다. 순차 보관이 앞 change를 되돌리는 동작과 열린 task의 `archive_tasks_incomplete`를 재현했다 |
| 0.6.0 프로젝트에 남아 있는 `openspec-*` 스킬 | 실제 바이너리 | setup 뒤 그대로 |

미검증: Codex·Claude 세션이 OpenSpec 요청에 Orai 스킬을 고르는지.

AMQ 교차 호환은 `0750b87`의 CI(macOS)가 AMQ 0.160.0을 설치하고 통과했다. 이 브랜치로는 실행하지 않았다.

### 2026-11-22, 0.7.0 개발본 실검증 (macOS)

macOS 27.2.1 arm64, `0750b87`. HOME·XDG·provider 설정을 격리한 임시 프로젝트에서 실제 QMD 2.8.3, CodeGraph 1.6.2, OpenSpec 2.1.1을 썼다. 역할 세션은 실제 런처에 fake provider를 붙였다. 모델은 호출하지 않았다.

| 범위 | 종류 | 결과 |
|---|---|---|
| gofmt, go vet, `go test -race ./...` (Go 1.27.1) | fake·fixture | 통과. `amq`를 PATH에서 빼고 실행해 교차 호환 테스트는 돌지 않았다 |
| 0.6.0으로 만든 프로젝트를 올림 | 실제 바이너리 | `orai.toml`, 블록 밖 규칙, 역할 지침, 기다리던 메시지가 그대로였다. 다시 실행하면 변경 없음. 0.6.0은 `[integrations.openspec]`이 있는 설정을 종료 코드 2로 거부했다 |
| 예약어가 된 `search`·`read`·`code`·`openspec` 역할 | 실제 바이너리 | 0.6.0으로 만든 설정을 개발본이 거부했다 |
| todo 답장, 깨진 메시지 | 실제 바이너리 | 답장 kind `status`, 깨진 파일은 `dlq/new`로 이동 |
| 새 프로젝트의 `orai setup` | 실제 QMD | **실패**. 아래 알려진 문제 1 |
| `orai search`, `--also`, 서버가 꺼졌을 때 | 실제 QMD | 통과(모든 묶음에 문서가 있을 때). 상태 줄, 낡음 note, 대체 검색의 종료 코드 1 |
| 세션 중 자동 sync, 시작 때 따라잡기 | 실제 QMD, fake provider | 통과(모든 묶음에 문서가 있을 때). 편집 3초 뒤 sync, 꺼진 서버 시작, 새 문장 검색됨. 빈 묶음이 있으면 실패 |
| worktree별 코드 그래프와 MCP | 실제 CodeGraph, 직접 MCP 호출 | 통과. worktree에만 있는 심볼이 그 그래프에서만 나왔다 |
| 같은 이름의 전역 `codegraph`와 우선순위 | 실제 CLI, 격리 설정 | Codex 0.171.0은 유효 설정이 주입한 쪽이었고(`mcp get`, 서버는 띄우지 않음), Claude Code 2.1.325는 주입한 서버만 띄웠다(`-p`, 로그인 없이) |
| OpenSpec init, 규칙 주입, change 검증과 archive | 실제 OpenSpec, CLI | 통과. 다시 setup해도 `config.yaml` 그대로 |
| `openspec.specs` (실패한 스펙) | 실제 OpenSpec | **실패**. 아래 알려진 문제 2 |

알려진 문제(이 기록 시점에 고치지 않음, 위 재검증에서 수정):

1. QMD의 MCP `status`는 문서가 없는 묶음을 목록에서 뺀다. Orai는 이를 다른 index의 서버로 보므로, 기본 묶음 `specs`가 비어 있는 새 프로젝트에서 `setup`·`init`·`recover`·`sync`·자동 sync가 실패하고 `search`는 키워드 검색으로 떨어진다. 첫 스펙을 넣어도 `sync`는 거부하며 `orai shelf stop && orai shelf refresh`를 해야 풀린다.
2. OpenSpec 2.1.1의 `validate --specs --json`은 실패한 스펙이 있으면 종료 코드 1이다(아래 Linux 기록의 "종료 코드 0"과 다르다). Orai는 JSON을 읽기 전에 멈춰 `degraded`와 스펙 이름 대신 `blocked`를 보고한다.

스펙과 구현의 불일치(`fix-openspec-validation-report`에서 정정): `openspec-integration`의 "표가 없는 기존 프로젝트"는 doctor에 `openspec` 항목이 없다고 적었지만 구현과 테스트는 `not-configured`로 보고한다.

미검증: 실제 Codex·Claude 역할 세션(TUI)에서의 새 명령·MCP·workflow와 모델이 받는 검색 출력, Intel Mac, Linux의 실제 provider.

### 2026-11-22, OpenSpec 연동 개발본 (Linux x64 컨테이너)

- `go test -race ./...`, `gofmt`, `go vet` 통과. OpenSpec 단계·진단은 가짜 `openspec`(셸 스크립트)으로 테스트한다.
- 실제 OpenSpec 2.1.1(npm)로 확인: 격리한 HOME에서 개발본 `orai setup --role lead=codex --role dev=claude`가 `openspec/config.yaml`(시작 규칙)과 `openspec/specs/.gitkeep`을 만든 뒤 `openspec init`을 실행했고, `.agents/skills/openspec-*` 여섯 개와 `.claude/skills/` 링크가 생겼다. Orai 스킬과 `config.yaml`은 그대로였다. `orai doctor --deep`은 `openspec` healthy(2.1.1, telemetry false), `openspec.specs` healthy(0개)였다. `openspec instructions specs|tasks|apply --json`에 시작 규칙의 `rules`, `operationGuidance`, `context`가 실렸다. `validate`는 실패한 항목이 있어도 종료 코드 0이었다. `init`이 HOME에 남긴 것은 `~/.local/share/openspec/projects.json`뿐이었다.
- 미검증: macOS에서의 OpenSpec, QMD가 빈 `openspec/specs` 묶음을 등록하는 동작, 실제 역할 세션이 workflow.md와 OpenSpec 스킬을 따라 propose→apply→archive를 수행하는지.

### 2026-11-22, 통합 검색 (Linux, 클라우드 컨테이너)

| 범위 | 결과 |
|---|---|
| `gofmt`, `go vet`, `go test -race ./...` (Go 1.27.1) | 통과 |
| fake·fixture: 키워드 매칭, 메일 검색·보기(받지 않은 메시지 숨김), shelf 엔진 결과 변환(fake MCP 클라이언트), 서버 다운·미구축 대체 검색, 색인 낡음, 자동 sync(실제 fsnotify, fake sync), CodeGraph 결과 변환·역할별 MCP 항목, `orai inbox`↔`orai msg inbox` 동등성 | 통과 |
| 실제 CodeGraph 1.6.0 (linux-x64, 이 저장소 사본) | `codegraph init`, `query --json`, `status --json`, `explore` 출력 형식 확인. `orai search ValidateSaved --in code`가 `internal/runtime/runtime.go:277-295`를 반환 |
| 이 저장소 사본에서 `orai search`(shelf 미구축) | 키워드 대체 검색이 smoke 질문으로 `docs/architecture.md:94`를 첫 결과로 반환, 상태 줄에 `orai shelf init` 안내, 종료 코드 1 |
| 미검증 | 실제 QMD 서버를 거친 `orai search`(필드 이름은 소스로만 확인), 역할 세션 중 자동 sync의 실제 `qmd update`·`embed`, 역할 세션에서 `codegraph` MCP 연결과 같은 이름 전역 등록과의 우선순위, Codex·Claude가 `orai search` 출력을 그대로 받는지, macOS |

### 2026-11-22, 키워드 검색 개선 (Linux, 클라우드 컨테이너)

| 범위 | 결과 |
|---|---|
| fake·fixture: 절 나누기(front matter, 코드 블록 안 `#`), 낱말 형태, IDF 우선, 제목 가중치, 표현 합치기, 약한 결과와 없는 낱말, 짧은 질문의 모든 낱말 조건, `--also` CLI·엔진 질의 | 통과 |
| 이 저장소 `docs/`에서 이전 바이너리와 비교(shelf 미구축) | smoke 질문의 첫 결과가 `docs/history.md:266`에서 `docs/architecture.md:94`(정답)로 바뀜. "문서를 고쳤는데 검색에 안 나옴"은 두 바이너리 모두 복구 표 줄(`docs/operations.md`)을 첫 결과로 냄. "릴리스 버전 정책"은 `docs/release.md`의 버전 정책 절이 첫 결과가 됨 |
| 미검증 | 큰 묶음(수백 문서)에서의 품질과 속도, 실제 QMD 서버에 여러 표현을 보내는 질의 |

### 2026-11-22, 0.6.0 실사용 확인 (macOS)

사용자 보고로 기록한다(이 저장소의 자동 검증이나 별도 파일럿 기록이 아니다).

- 사용자가 0.6.0을 실제 업무 프로젝트에서 Codex·Claude 역할로 쓰고 있고, 다른 Mac에서도 동작을 확인했다. 그래서 [운영 안내](operations.md#실제-파일럿-계정호스트-준비-후)의 실제 파일럿 범위(요청·회신과 알림, 종료 후 같은 대화로 재개, 중복 실행 거부, SessionStart hook 전제)를 macOS에서 확인된 것으로 본다.
- 항목별 provider·도구 버전과 날짜별 관찰은 남기지 않았다. 버전을 바꾸면 같은 절차로 다시 확인한다.
- 미검증: Linux에서의 실제 provider 실행.

### 2026-10-09, 0.6.0 (macOS 27.0 arm64)

- `mise run check` 통과.
- 임시 프로젝트를 0.5.1(`1371c67`) 바이너리의 `setup --preset pm-staff`로 만들고, `AGENTS.md` 블록 밖에 프로젝트 규칙을, 역할 지침에 한 줄을 더한 뒤 개발본으로 `setup`을 실행했다. 블록과 `SKILL.md`가 갱신되고 참조 문서 둘이 생겼다. 블록은 하나였고, 블록 밖 규칙과 역할 지침은 그대로였다. 다시 실행하면 "Files already current."였다. `orai msg send pm --as user`와 `orai status`(pending 1)가 동작했다.
- 빈 폴더에서 `setup --preset manager-engineer`가 `manager`·`engineer` 역할과 지침을 만들었다. `--preset manager-engineer:manager=pm,engineer=staff`는 `pm`·`staff` 역할을 만들었고 두 지침이 서로를 그 이름으로 가리켰다.
- 미검증: 실제 역할 세션이 새 블록과 스킬을 따르는지, shelf 안내를 참조 문서로 옮긴 뒤의 준수 정도.

### 2026-10-08, 0.5.1 (macOS 27.0 arm64)

| 범위 | 결과 |
|---|---|
| 단위·통합·종단 테스트 (`mise run check`, race 검사기) | 통과 |
| 임시 프로젝트, 실제 QMD 2.8.3, 서버 실행 중 `qmd update`·`qmd embed` | 새 문서와 고친 문서가 다음 검색(lex, vec)에 나왔다. 서버의 `needsEmbedding` 2 → 0 |
| 같은 프로젝트의 `orai shelf sync` | 문서 하나를 더하고 하나를 지운 뒤 실행했다. 서버 PID가 그대로였고 검증이 통과했다. 서버를 끈 상태에서 실행하면 서버를 켰다. 더한 문서는 검색되고 지운 문서는 검색되지 않는 것은 서버를 한 번 다시 켠 뒤에 확인했다 |
| 이 저장소 | `orai shelf sync` 통과 (서버 18800 유지) |
| 미검증 | 검색이 진행 중인 순간에 `sync`를 실행했을 때의 동작, 문서가 많은 색인에서 `sync`에 걸리는 시간, Linux의 실제 QMD |

### 2026-10-05, 0.5.0 (macOS 27.0 arm64)

| 범위 | 결과 |
|---|---|
| 단위·통합·종단 테스트 (`mise run check`, race 검사기) | 통과 |
| 임시 프로젝트, 실제 QMD 2.8.3으로 폴더 설명 | 서버가 떠 있는 채로 `qmd context add`한 설명이 다음 검색의 `structuredContent.results[].context`에 붙었다. `orai.toml`에 `"."`, `docs/adr`, `docs/product`를 선언하자 doctor가 `shelf.context` degraded와 차이를 알렸고, `orai shelf recover`가 서버를 멈추지 않고 넣고 고치고 선언에 없는 것을 지웠다. 묶음을 `core`·`adr`·`product`로 나눠 `refresh`하니 각 묶음 루트에 바깥 설명과 자기 설명이 함께 들어갔다. `.orai/shelf`를 지우고 `init`하니 설명이 복원됐다 |
| 이 저장소 | `docs`에 설명을 선언하고 `orai shelf recover`로 적용했다(서버 18800 유지). `shelf.context` healthy |
| 임시 프로젝트의 로컬 설정 | `orai.local.toml`에 역할 모델, shelf 포트, 폴더 설명을 적었다. `orai shelf recover`가 로컬 포트(18647)에서 서버를 시작하고 로컬 설명을 적용했다. `orai doctor`의 `project`가 로컬 파일이 정한 키 세 개를 나열했고, `orai status`와 `orai dev --dry-run`에 로컬 모델이 나왔다. 파일을 지우자 `project`가 원래 문구로 돌아왔다 |
| provider 전달 범위 | Claude Code 2.1.289(`claude -p`, `--strict-mcp-config`)는 `context`를 포함한 구조화된 결과와 `get` 본문을 봤다. Codex CLI 0.160.0(`codex exec`)은 검색에서 글만 봤고 `get`·`multi_get`에서는 아무것도 보지 못했다(세 번). `--json` 이벤트에는 본문이 있었다 |
| CI (f2fa50e) | macOS 15, Ubuntu 24.04 통과. Release 0.5.0에 바이너리 4개 첨부 |
| 설치와 0.4.0에서 올리기 (배포 후) | 빈 폴더에서 `mise use github:oXpace/orai@0.4.0` → `orai setup --role lead=codex --role dev=claude --no-tools` → 커밋 → `mise use github:oXpace/orai@0.5.0` → `orai setup --no-tools`. `AGENTS.md`와 `.gitignore`의 Orai 블록만 바뀌었고 `orai.toml`은 그대로였다. 작업 폴더를 만들지 않은 `role.dev`가 Optional로 나왔다. `orai.local.toml`에 `lead`의 모델을 적자 `project`가 그 키를 나열했고 `orai status`에 로컬 모델이 나왔으며, 파일은 `git status`에 잡히지 않았다 |
| 미검증 | 역할 세션(TUI)에서의 전달 범위, 설명이 문서 선택과 읽기 횟수에 주는 효과, 저장된 대화를 다른 모델로 재개할 때의 provider 동작, Linux의 실제 QMD |

### 2026-10-03, 0.4.0 (macOS 27.0 arm64)

| 범위 | 결과 |
|---|---|
| 단위·통합·종단 테스트 (`mise run check`, race 검사기) | 통과 |
| 이 저장소에서 0.3 색인 이전 | `.orai/wiki` 상태에서 doctor가 `orai shelf recover`를 안내했고, recover가 폴더를 옮긴 뒤 서버(18800)를 다시 시작했다. `orai doctor --deep`의 vector·lex+vec·본문 조회 healthy |
| 임시 프로젝트, 실제 QMD 2.8.3으로 묶음 나누기 | `docs` 하나로 색인한 뒤 `core = { path = "docs", pattern = "*.md" }`와 `adr = "docs/adr"`로 바꿨다. `recover`는 차이를 알리고 멈췄고, `stop && refresh`가 두 묶음을 등록하고 `docs`를 색인에서 뺐다. `docs/adr`의 smoke 문서가 `adr` 묶음에서 검색됐다 |
| 임시 프로젝트의 `shelf.registration` | `.codex/config.toml`의 포트가 다를 때 degraded와 고칠 값이 나왔고, 맞추면 healthy |
| CI (223c650) | macOS 15, Ubuntu 24.04 통과. Release 0.4.0에 바이너리 4개 첨부 |
| 설치와 0.3.0에서 올리기 (배포 후) | 빈 폴더에서 `mise use github:oXpace/orai@0.3.0` → `orai setup --role lead=codex --role dev=claude`(색인과 서버 생성) → `mise use github:oXpace/orai@0.4.0`. `orai doctor`가 schema 수정과 `orai shelf recover`를 안내했고, `orai setup`이 서버를 멈추고 `.orai/wiki`를 `.orai/shelf`로 옮긴 뒤 다시 시작했다. `orai.toml` 두 줄을 고치자 healthy. Claude 역할의 실행 계획에 MCP 서버가 `orai`와 `shelf`로 들어갔다 |
| `mise ls-remote github:oXpace/orai` (배포 후) | 0.2.0만 나오고 "2 newer github:oXpace/orai releases hidden by minimum_release_age" 경고가 나왔다. 0.3.0 때 원인을 모르던 버전 목록 지연이 이것이다. 설정값은 없었다(mise 2026.10.0의 기본 동작) |
| 미검증 | 실제 역할 세션에서 `shelf` 도구 호출, Claude Code의 같은 이름 서버 우선순위, Linux의 실제 QMD |

### 2026-10-03, 0.3.0 개발본 (macOS 27.0 arm64)

| 범위 | 결과 |
|---|---|
| `mise run check` (gofmt, go vet, race 검사기를 켠 전체 테스트, 종단 테스트) | 통과. Linux는 CI에서만 확인한다 |
| 메일함 양방향 호환 | 통과, AMQ 0.85.0 (0.80.1 이후 디스크 형식 변경 없음을 릴리스 노트와 변경 파일 목록으로도 확인) |
| 도구 진단 | 통과: Codex 0.160.0, Claude Code 2.1.288의 capability와 로그인 |
| wiki | 통과: QMD 2.8.3으로 이 저장소 문서 색인, `orai doctor --deep`의 vector·lex+vec·본문 조회 |
| 코드 그래프 | 통과: CodeGraph 1.6.0 색인과 smoke 심볼 조회 |
| 빈 폴더 흐름 | 통과: 도구가 없는 PATH와 도구가 모두 있는 PATH에서 `setup --role` → 커밋 → `git worktree add` → `doctor` healthy |
| 기존 저장소에 추가, 복제본에서 `setup` | 통과: 기존 `AGENTS.md`·`.gitignore` 보존, 브랜치·커밋 불변, 복제본에는 로컬 상태만 생성 |
| 시작 프롬프트 | `orai <역할> --dry-run` 출력으로만 확인. **실제 Codex·Claude 세션에서는 미검증** |
| 설치 (배포 후) | 통과: 빈 폴더에서 `mise use github:oXpace/orai@0.3.0` → `orai --version` 0.3.0 → `orai setup --role lead=codex --role dev=claude` → 커밋 → `git worktree add` → `orai doctor` healthy. Release에 4개 플랫폼 바이너리 첨부, CI(macOS·Linux) 통과 |
| `mise use --pin` (버전 생략) | 배포 직후에는 0.2.0을 골랐다. mise 버전 목록에 0.3.0이 아직 없었고 원인은 미확인. 번호를 명시하면 설치된다 |

| 이미 받은 메시지의 재수신 표시 | 통과: 전체 수신 뒤 `orai msg inbox <ID>`가 본문 없이 `already_received`를 돌려준다(CLI와 테스트). 실제 Codex 세션에서 중복 처리가 사라지는지는 미검증 |

### 2026-09-25, 0.2.0 (Go, macOS 27.0 arm64)

| 범위 | 결과 |
|---|---|
| `mise run check` (gofmt, go vet, race 검사기를 켠 전체 테스트, 빌드한 바이너리의 종단 테스트) | 통과. 최상위 테스트 157개(하위 포함 375개), 3회 반복 모두 통과 |
| CI (macOS 15 + 실제 AMQ, Ubuntu 24.04, 4개 타깃 크로스 빌드) | 통과 |
| 메일함 AMQ 0.80.1 양방향 호환 | 통과 (Orai → `amq drain`·`reply`, `amq send` → Orai 수신·답장) |
| 이 저장소에서 Go 바이너리로 `orai doctor --deep` | 기존 wiki 서버(포트 18800)를 같은 프로젝트로 인식. vector·lex+vec·본문 조회 healthy, CodeGraph 심볼 조회 healthy |
| Release `0.2.0` → 빈 폴더에서 `mise use github:oXpace/orai@0.2.0` | 2.9초 만에 설치, `orai 0.2.0` |
| 이어서 `orai setup --preset pm-staff` | trunk 저장소, 파일, 메일함, wiki(문서 1개, 전용 포트), CodeGraph 색인 완료. 첫 커밋과 `git worktree add .worktrees/staff` 후 `orai doctor` healthy |
| 설치된 바이너리로 메시지 흐름 | Desktop `msg send` → staff worktree에서 역할 신원으로 `msg inbox` 수신. `amq send` → Orai 수신. staff worktree에서 `orai staff --dry-run`이 main 프로젝트와 메일함을 해석 |

### 2026-09-25, 0.1.0 (Python, macOS 27.0 arm64)

| 범위 | 결과 |
|---|---|
| `mise run check` (ruff, pytest 174건, wheel 설치 테스트 5건) | 통과. Python 3.14.7과 3.11.16 모두 |
| 실제 AMQ 0.80.1 임시 큐 통합 (send → peek → inbox → reply → thread, 파일·stdin 본문, ID 직접 수신) | 통과 |
| 호스트 도구 capability와 로그인 (`orai doctor`) | AMQ 0.80.1, Codex 0.157.0, Claude Code 2.1.282 healthy, 두 계정 로그인 확인 |
| 이 저장소 문서의 실제 QMD 2.8.3 (`orai wiki init`, `orai doctor --deep`) | 통과. index `orai-orai-f9afb187da`, 포트 18800, 문서 5개(24 chunks, embed 18초). vector-only 검색이 smoke 문서(`docs/architecture.md`)를 1위로 반환. lex+vec 검색과 본문 조회 통과. 기존 8181 서버(PID 3296)와 `~/.cache/qmd/mcp.pid`는 변경 없음 |
| QMD 장애 재현 (`orai wiki stop` 후 `orai doctor`) | `wiki.server` blocked(connection refused), 전체 degraded, exit 1. `orai wiki recover` 후 다시 healthy |
| 실제 CodeGraph 1.5.0 (`codegraph init`, `orai doctor --deep`) | 통과. 29개 파일, 616 노드, 1,628 엣지. smoke 심볼 `validate_saved`가 `src/orai/runtime.py`에서 조회됨. `init`은 `.codegraph/`만 만들었고 지침 파일은 바꾸지 않음 |

임베딩 모델 기록: `hf:Qwen/Qwen3-Embedding-0.6B-GGUF/Qwen3-Embedding-0.6B-Q8_0.gguf`, 파일 639,150,592 bytes, sha256 `06507c7b42688469c4e7298b0a1e16deff06caf291cf0a5b278c308249c3e439`(2026-09-12 다운로드, HF revision은 기록되지 않음). 검색 후 서버 RSS는 약 1.0 GB였다. 문서 5개에 대한 smoke 질의 1건의 결과이므로 한국어 recall 품질을 보장하지 않는다.

발견하고 고친 문제:
- QMD 2.8.3의 검색 결과 `file`은 `docs/<경로>` 형식이다(`qmd://` 접두사 없음). smoke 문서를 찾고도 불일치로 판정했기에 두 형식을 정규화하도록 고쳤다. 기존 테스트는 기대값을 같은 함수에서 만들어 이 문제를 놓쳤으므로 리터럴 회귀 테스트를 추가했다.
- `Path.mkdir(parents=True, mode=0o700)`은 마지막 디렉터리에만 mode를 적용해 `.orai/`가 0755로 만들어졌다. 모든 상위 디렉터리를 0700으로 만들도록 고쳤다.
- Git 밖 프로젝트는 AMQ가 전역 `~/.amqrc`를 쓸 수 있어 프로젝트 사이에 mailbox가 섞일 수 있었다. 역할이 있는 프로젝트는 루트의 `.amqrc`를 필수로 하고, `orai init`이 `amq coop init`으로 만들도록 했다.

독립 코드 검토(같은 날)에서 확인되어 고친 결함. 각 항목에 회귀 테스트를 추가했다.
- 모노레포 안의 하위 프로젝트(`mono/sub/orai.toml`)가 상위 `mono`로 해석됐다. 이제 linked worktree일 때만 main checkout의 같은 상대 위치로 옮긴다.
- 저장소 하위 디렉터리에 있는 프로젝트가 `worktree = "."` 역할을 실행하지 못했다. worktree 최상위 검사를 별도 worktree에만 적용한다.
- `init --apply`가 실행하기 전에 모든 항목을 "Applied"로 출력했다. 이제 성공한 항목만 출력한다.
- git이 없으면 `doctor`가 보고서 대신 예외로 끝났다.
- provider 실행이 시작되지 못하면 상태가 `starting`으로 남아 다음 재개가 막혔다. 이제 이전 상태를 되돌린다.
- doctor가 실행에 필요한 Claude(`--name`, `--effort`, `--add-dir`)와 Codex(`--add-dir`, `--config`) 플래그를 검사하지 않았다.

명령 구조 정리(같은 날, 사용자 요청):
- 기본 브랜치를 `trunk`로 했다. `setup`이 새로 만드는 저장소도 `trunk`를 쓴다(`--branch`로 변경 가능).
- 메시지 명령을 `orai msg inbox|send|reply`로 내렸다.
- QMD를 `wiki`로 감쌌다: `orai wiki …`, `[integrations.wiki]`(`engine = "qmd"`), MCP 서버 `wiki-<slug>`, 진단 항목 `wiki.*`, 상태 `.orai/wiki/`.
- `orai init`을 `orai setup`으로 합쳤다. 빈 폴더에서 저장소, 파일, AMQ 루트, docs 시작 페이지, wiki, 코드 그래프, 진단까지 한 번에 처리한다.
- 옛 명령(`orai inbox`, `orai qmd`, `orai init`)은 새 명령을 안내하고 종료 코드 2로 끝난다. 이름이 바뀌기 전의 관리 블록 표식도 새 표식으로 교체된다.
- 기본 doctor가 의미 검색을 실행하지 않아 항상 degraded가 되던 문제를 고쳤다. 해당 항목은 `not-checked`(검증 아님, 문제도 아님)로 표시한다.
- 검증: 임시 Git 원천에서 `uvx --from git+file://…@trunk orai setup`을 실행했다. 빈 폴더가 trunk 저장소가 됐고, 파일 생성, wiki 색인·서버(포트 18267, 문서 1개), CodeGraph 색인을 거쳐 진단이 healthy였다. `mise use pypi:…`는 로컬 원천을 지원하지 않아 GitHub 게시 후 검증한다.

공개 배포(같은 날): MIT(© oXpace)로 `github.com/oXpace/orai`를 공개하고 Release `0.1.0`을 만들었다. CI는 macOS 15·Ubuntu 24.04 × Python 3.11·3.14.7 네 조합 모두 통과했다(macOS에서는 실제 AMQ를 설치해 통합 테스트까지 실행). 빈 폴더에서 `mise use pypi:oXpace/orai@0.1.0`으로 설치했다. mise는 `uv tool install`로 GitHub Release 태그 소스를 설치해 `mise.toml`에 고정했다. 이어서 `orai setup --preset pm-staff`로 trunk 저장소, 파일, AMQ 루트, wiki(문서 1개, 전용 포트), CodeGraph 색인까지 완료했다. 남은 진단은 첫 실행 때 만들어지는 mailbox와 staff worktree 생성뿐이었고, staff worktree의 안내 문구를 `git worktree add`로 고쳤다.

### 미검증

- macOS의 Codex↔Claude 실제 흐름은 [2026-11-22 실사용 확인](#2026-11-22-060-실사용-확인-macos)으로 옮겼다.
- Linux에서의 실제 provider 실행, QMD CPU fallback, 재부팅 후 자동 복구(현재는 수동 `recover`).
