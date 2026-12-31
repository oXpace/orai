# 호환성

이 문서는 지원 플랫폼, 의존 도구의 버전과 capability, 설치 출처를 소유한다. 표의 "확인" 값은 적힌 날짜에 해당 호스트에서 관찰한 사실이다. 이후 버전에서도 동작한다는 보장이 아니다. 버전을 바꿀 때는 `orai doctor`와 [운영 안내](operations.md)의 검증을 다시 수행하고 이 표를 갱신한다.

## 플랫폼

| 대상 | 범위 |
|---|---|
| macOS arm64 (Apple Silicon) | 1순위. 개발·검증 환경. 코어 테스트와 실제 provider 실행 대상 |
| Linux x64/arm64 | 2순위. 코어 테스트(CI) 대상. 실제 Codex/Claude 실행은 미검증 |
| Windows | 예정. 지금은 지원하지 않음 (`flock`, POSIX 신호, 파일 권한, `link(2)` 배달에 의존) |
| macOS x64 (Intel) | 0.7.0부터 지원하지 않음. 릴리스 바이너리를 만들지 않는다 |

Orai는 Go 단일 실행 파일이다. 릴리스는 darwin/arm64, linux/amd64, linux/arm64로 빌드하며(`CGO_ENABLED=0`), 실행에 별도 런타임이 필요 없다. 외부 Go 의존성은 `github.com/BurntSushi/toml`(설정 파싱)과 `github.com/fsnotify/fsnotify`(메일함 변경 감시) 두 개다.

## 개발 도구 (mise 관리)

| 도구 | 버전 | 출처 |
|---|---|---|
| mise | 2026.10.0에서 확인 (`min_version` 2026.9.0). 역할 환경은 2026.12.6에서 `.miserc.local.toml`의 `env`, `MISE_ENV`가 그보다 위, `mise env --json`, `hook-env -s bash`, main checkout 신뢰가 linked worktree로 이어짐, `MISE_PARANOID`·신뢰 없음은 오류, `MISE_YES`는 신뢰를 자동 승인함을 확인. `orai job`은 2026.11.14에서 `tasks ls --local --json`, `run --timeout`(SIGTERM 뒤 5초에 SIGKILL), task 종료 코드 전달, 실행 자리 fd 상속을 확인. 2026.12.6에서 task마다 프로세스 그룹을 따로 만드는 것(`orai job cancel`이 그 그룹들까지 끝낸다)을 확인. 2026.12.6에서 task의 `orai job detach`로 띄운 프로세스가 실행 자리를 쥐지 않고 그냥 띄운 자식은 쥐는 것을 확인. `[skills]`·`mise skills sync`(experimental, `MISE_EXPERIMENTAL=1` 필요)는 2026.12.6에서 Orai가 만든 진짜 `.agents/skills/orai` 폴더를 건너뛰고, 빈 자리에는 공유 캐시로 가는 링크를 건다(Orai는 그 링크 안에 쓰지 않는다). Orai 스킬을 mise로 배포하는 것은 0.14.0에서 쓰지 않는다 | 사용자 설치 |
| Go | 1.27.1에서 확인(`mise.toml`은 latest, 언어 버전은 `go.mod`) | `core:go` |
| Orai (소비 프로젝트) | 고정하지 않음(`latest`). `orai upgrade`가 `mise upgrade`로 올리고 mise의 24시간 숨김 기간을 따른다(`--now`는 바로). 새 Release 확인은 GitHub API(`api.github.com`, 3초 제한)를 하루 한 번 부른다 | `github:oXpace/orai` (mise github backend, GitHub Release의 바이너리, attestation·SHA256SUMS) |

Go 의존성의 정본은 `go.mod`와 `go.sum`이다. mise는 Go 버전과 task만 관리한다. 0.1.0은 Python 패키지(`pypi:oXpace/orai`)였고 0.2.0부터 Go 바이너리다.

## 외부 도구 (mise 전역 설치, Codex·Claude Code는 사용자 설치)

`orai setup`의 도구 단계가 켠 연동의 도구 중 PATH에 없는 것을 mise 전역 설정에 더해 설치한다(`mise use -g`, 버전 없음 = latest). 두 모드가 같고, 더한 것을 출력에 적는다. 이미 PATH에 있는 도구는 어디서 왔든 그대로 둔다. Codex와 Claude Code는 설치하지 않는다.

| 도구 | 설치 | 필요한 경우 |
|---|---|---|
| Codex CLI | 사용자가 설치, 이후 `codex login` | provider가 `codex`인 역할이 있을 때 |
| Claude Code | 사용자가 설치, 이후 `claude auth login` | provider가 `claude`인 역할이 있을 때 |
| QMD | `mise use -g 'npm:@tobilu/qmd[node=24]'` (실행 Node를 24로 고정해 프로젝트 Node와 무관) | `engine = "qmd"`로 의미 검색을 켤 때 (선택) |
| CodeGraph | `mise use -g codegraph` (registry의 aqua, 자체 런타임 번들) | `[integrations.codegraph]`를 쓸 때 (선택) |
| OpenSpec | `mise use -g github:Fission-AI/OpenSpec` (독립 바이너리, Node 불필요. 실패하면 `npm:@fission-ai/openspec`) | `[integrations.openspec]`를 쓸 때 (선택, 새 프로젝트 기본). 2.0 이상 |

2026-11-22 macOS 27.2.1 arm64 호스트에서 확인했다. 2026-11-29에 Codex CLI 0.172.0(매니저)과 Claude Code 2.1.332(엔지니어), OpenSpec 2.2.0으로 로그인한 실제 역할 세션의 기본 흐름을 확인했다([이력](history.md#2026-11-29-기본-역할-흐름의-실제-세션-macos)). `/clear`의 세션 ID 교체는 Codex 0.171.0(모의 모델)과 Claude Code 2.1.330(미로그인)으로 확인했다([이력](history.md#2026-11-22-clear-따라가기-macos)).

| 도구 | 확인 버전 | 설치 출처(확인) | Orai가 쓰는 capability | doctor 검사 |
|---|---|---|---|---|
| Codex CLI | 0.180.0 (최소 0.178.0. Stop hook의 `decision: block`이 턴을 한 번 잇는 것도 0.180.0에서 확인. 0.12.0의 설정 파일 방식은 0.177.4에서 확인) | Homebrew cask `codex` | `resume <UUID>`, `queue --thread --message`, 프로젝트 `.codex/config.toml`의 `[[hooks.SessionStart]]`(`statusMessage`로 이름, linked worktree는 main checkout 파일의 hook을 읽음. 0.177.4에서 확인. `clear`는 다음 입력 때 전달. 신뢰 키는 그 파일 경로와 hook 위치, hash에 명령이 들어가므로 고정 명령 `command -v orai … exec orai _capture`를 쓴다), `[[hooks.Interrupt]]`·`[[hooks.Stop]]`(끊긴 턴. `Interrupt` hook은 최소 버전보다 앞선 0.170.0 소스에도 있다. 0.180.0에서 확인), `model_reasoning_effort`, `[mcp_servers.*]`, `--model`, `--no-daemon`(공유 daemon의 환경으로 hook·명령이 돌지 않게, 0.179.0에서 hook 환경·`queue` 전달 확인), `--add-dir`(새 대화만. 0.178.0부터 재개는 스레드에 저장된 작업 폴더를 되살리고, 넘긴 `--add-dir`를 확인하지 못하면 재개 전에 멈춘다. openai/codex 7903aa4ee 소스 기준), 부모 환경을 셸 명령에 넘김(0.177.4 `exec`에서 KEY·TOKEN 이름 포함 확인: 역할 mise 환경). deprecated인 `-c`/`--config`(0.175.0)는 0.12.0부터 쓰지 않고 0.13.2부터 doctor도 요구하지 않는다, `app-server`의 `initialize`·`hooks/list {cwds}`(항목의 `eventName`·`command`·`trustStatus`, 0.180.0에서 trusted·untrusted 응답 확인. modified는 AMQ 소스 기준이며 미확인). 새 대화·이어가기·`/clear`·`Esc`·`queue` 알림과 그때의 환경은 `mise run compat`이 실제 Codex로 본다(0.180.0, macOS arm64) | 도움말 + `codex login status`. 0.178.0 미만이면 degraded(재개한 worktree 역할이 프로젝트 폴더에 쓰지 못할 수 있음). 설치됐지만 검사를 통과하지 못하면 조치에 `codex doctor`를 붙인다. 실행한 Codex 역할이 있으면 `hooks/list`로 hook 신뢰(`hook.codex`) |
| Claude Code | 2.1.325 (끊긴 턴 hook은 2.1.335부터, 2.1.347 macOS에서 확인. 2.1.353의 도움말·변경 로그에서 쓰는 플래그와 hook이 그대로인 것을 확인. 2.1.358은 가짜 모델로 새 대화·이어가기·`/clear`·Esc·channel 알림·Stop hook의 `decision: block` 확인) | 네이티브 설치 (`~/.local/share/claude/versions`) | `--session-id`, `--resume`, `--settings`, `--mcp-config`, `--dangerously-load-development-channels server:orai`, `--name`, `--effort`, SessionStart hook의 `$CLAUDE_ENV_FILE`(Bash 명령마다 읽힘, 2026-12-13 `-p`로 mise hook-env 값 확인), `Interrupt` hook(`source`·`reason`·`via`, 공식 문서에 필드 설명 없음. 2026-12-15에 Esc와 SDK 중단으로 값 확인)·`StopFailure`(`error`)·`Stop`. `--settings`의 모르는 hook 이름은 경고 후 무시되고 나머지 hook은 돈다(2.1.347) | 도움말 + `claude auth status` (channel 플래그는 도움말에 없어 실행 시 확인). 2.1.335 미만이면 degraded(끊긴 턴 표시 없음). `--deep`은 `claude mcp get shelf`의 출력(`URL:` 줄)으로 같은 이름의 다른 서버를 찾는다 |
| QMD | 2.8.3 | npm `@tobilu/qmd` (mise `npm:` 설치, Node 26.13.1로 확인) | `--index`, `QMD_CONFIG_DIR`/`INDEX_PATH`, `collection show`, `update`, `embed`, `mcp --http --daemon --host --port`, `mcp stop`, `update`(`node_modules`·`.git`·`.cache`·`vendor`·`dist`·`build` 폴더, 점으로 시작하는 이름, 공백뿐인 파일은 색인하지 않는다), 묶음 패턴은 `splitGlobMask` 뒤 fast-glob 3.3.3·picomatch 4.0.5로 읽는다(`!(…)` 조각과 `!` 제외 항목, 2026-12-01 확인), MCP `status`(문서가 없는 묶음은 목록에서 빠진다)/`query`(`searches` lex+vec, 결과의 `file`·`line`·`snippet`·`context`)/`get`, `context list`/`add`/`rm` | 포트·MCP·식별·색인·폴더 설명, `--deep`에서 검색. `orai search`도 같은 `query`를 쓴다 |
| CodeGraph | 1.6.2 | 번들 설치 `~/.codegraph/versions/v1.6.2` (npm 설치 아님) | `status --json`(`pendingChanges`, `index.reindexRecommended`: 1.6.6·1.6.7은 올린 뒤 재색인을 권한다), 환경변수 `CODEGRAPH_TELEMETRY=0`(사용 보고 끄기, 그 프로세스가 띄운 daemon까지), `query --json --limit --path`(`node.name`·`kind`·`filePath`·`startLine`·`endLine`·`signature`·`docstring`), `init <경로>`, `sync <경로>`, `index --quiet <경로>`(status가 재색인을 권하거나 색인이 끝나지 않았을 때 setup·`orai code init`이 다시 짓는다. 쓰기 잠금을 잡고 실행 중인 서버가 비켜나길 기다린다. 1.6.7 `--help`로 확인), `serve --mcp --path`(역할 세션 주입). 새 worktree는 이웃의 `.codegraph/codegraph.db`와 `-wal`만 복사한 뒤 `sync`로 맞춘다(1.6.2: 색인에 절대경로가 없고 sync가 파일 내용으로 비교함을 2026-12-01 확인. `writer.pid`는 경로 없이 pid만 적어, 복사하면 원본 서버를 쓰기 잠금 보유자로 보고 읽기 전용으로 뜬다). 도구 호출의 `projectPath`로 서버 하나가 다른 worktree의 색인에 답한다(2026-12-01 확인, 하위 세션 안내에 쓴다). `install`은 쓰지 않는다 | `status --json`, 역할 worktree 그래프 유무, `--deep`에서 심볼 조회. 2026-11-22 Linux에서 1.6.0 출력 형식 확인 |
| OpenSpec | 2.4.2, 2.5.0 (macOS arm64에서 확인. Linux x64 컨테이너는 규칙 주입까지만, 보관은 미확인) | npm `@fission-ai/openspec` | `--version`, `init --tools claude,codex --scope global --no-animation --no-copilot-cloud`(스킬을 `~/.claude/skills`·`~/.agents/skills`에만, 준비된 프로젝트에서 다시 실행해도 `config.yaml` 유지: 2.4.1 macOS 확인. 프로젝트에 OpenSpec 스킬이 있으면 지운다: 2.4.2·2.5.0 확인), `init --tools none`(프로젝트 스킬은 그대로, `openspec/changes`만: 2.4.2·2.5.0 macOS 확인), `config.yaml`의 `lifecycle`(`actions`·`triggers`, 최상위 키 하나: `lifecycle actions --json`으로 2.4.1 확인. `presets` 항목은 2.4.0부터 있고, 동작이 겹쳐도 종료 코드 0, preset을 읽지 못하면 1과 `status`: 2.4.2·2.5.0 macOS 확인), `schema which <이름> --json`·`schema validate --json`(실험 기능. 없는 이름과 잘못된 schema는 JSON과 종료 코드 1: 2.4.2·2.5.0 macOS 확인), `archive --json`의 `archive_tasks_incomplete`·`archive_confirmation_required`, `show --type change --diff`, `validate --specs --json --no-interactive`(실패한 스펙이 있으면 JSON을 출력하고 종료 코드 1), `config.yaml`의 `context`·`rules`·`operations` 주입(`instructions --json`으로 확인), `instructions apply|archive --json`의 `lifecycle`(2.3.0부터, 없으면 건너뜀. 2.4.0에서 모양 확인), `OPENSPEC_TELEMETRY` | 버전(2.0 미만은 unsupported), `openspec/changes` 존재, `schema` 이름, 연결한 preset의 lifecycle 동작, `--deep`에서 스펙과 프로젝트 schema 검증 |
| Git | 2.98.0 | Homebrew | `worktree list --porcelain`, `rev-parse --show-toplevel`, `config --get`, `GIT_AUTHOR_NAME`·`GIT_COMMITTER_NAME`(역할별 이름) | 없음 |

### shelf 결과가 모델에 전달되는 범위

QMD의 MCP 응답은 검색 결과를 둘로 나눠 싣는다. 글(`content[].text`)에는 문서 ID·점수·경로·제목만 있고, 구조화된 부분(`structuredContent.results[]`)에 `context`·줄 번호·발췌가 있다. `get`은 본문을 리소스(`type: "resource"`)로 돌려준다. 이 가운데 무엇을 모델에 넘기는지는 provider가 정한다. 2026-10-05에 임시 프로젝트의 서버를 `claude -p`와 `codex exec`에 연결해, 모델이 받은 내용을 그대로 적게 하는 방식으로 확인했다.

| provider | 검색(`query`) | 본문(`get`, `multi_get`) |
|---|---|---|
| Claude Code 2.1.289 | 구조화된 결과 전체를 본다: 경로, 제목, 점수, `context`, 줄 번호, 발췌 | 본문을 본다 |
| Codex CLI 0.160.0 | 글만 본다: 문서 ID, 점수, 경로, 제목. `context`와 발췌는 보지 못한다 | 아무것도 보지 못한다(세 번 실행해 같았다). `codex exec --json`의 이벤트에는 서버가 보낸 본문과 구조화된 결과가 모두 들어 있으므로, 서버가 아니라 Codex가 모델에 넘기는 단계에서 빠진다 |

Orai는 서버와 provider 사이에 끼지 않으므로 MCP로는 이 차이를 메우지 못한다. 그래서 에이전트 지침은 `orai search`와 `orai read`를 쓰게 한다. 셸 출력은 provider가 모델에 그대로 넘기므로 발췌, 폴더 설명, 본문이 Codex에도 간다(이것을 실제 provider로 확인하지는 않았다). MCP `shelf`는 계속 연결되며 Claude Code에서는 그대로 써도 된다. 역할 세션(TUI)에서 같은지는 확인하지 않았다.

과거 기록(Pockets 문서): AMQ 0.77.3, Codex 0.154.0, Claude Code 2.1.268. 현재 지원 버전과 같다고 가정하지 않는다.

### 데스크톱 알림

`user` 메일함 알림은 macOS의 `osascript`(`display notification`)와 Linux의 `notify-send`(PATH에 있을 때만)를 쓴다. 둘 다 없거나 다른 플랫폼이면 알림을 띄우지 않는다. 2026-12-12 기준 실제 알림 표시는 자동 테스트하지 않았다(함수를 바꿔 끼운 테스트만).

### 메모리 압력 (job)

`[jobs.budget] pause_on_memory_pressure`는 macOS에서 `sysctl kern.memorystatus_vm_pressure_level`(1 정상, 2 경고, 4 위험; `DISPATCH_MEMORYPRESSURE_*` 값), Linux에서 `/proc/pressure/memory`(PSI, `some avg10` 10% 이상을 경고, 40% 이상을 위험으로 본다)를 읽는다. 외부 도구는 쓰지 않는다. 경고에서는 `memory`를 예약한 다른 job이 실행 중일 때, 위험에서는 언제나 새 job을 미룬다. 2026-12-17 Apple Silicon Mac(32GiB)에서 메모리를 채우는 프로세스 둘을 띄우자 값이 1 → 2 → 4로 오르고, 끝내자 1초 안에 1로 돌아왔다. Linux 값은 가짜 입력으로만 시험했다(**미검증**). 읽지 못하는 환경에서는 고정 예산만 쓴다.

### AMQ (선택, 필요 없음)

0.2.0부터 Orai는 메일함을 직접 관리하므로 AMQ가 필요 없다. 디스크 형식은 AMQ schema 1과 같다. 그래서 AMQ를 설치했다면 `amq`로 같은 메일함을 읽고 쓸 수 있고, 역할 세션에는 이를 위한 `AM_ROOT`·`AM_ME`·`AM_SESSION`이 설정된다. 호환성은 AMQ 0.160.0(2026-11-22 CI macOS, `0750b87`)과 0.85.0(Homebrew `avivsinai/tap/amq`, 이전에는 0.80.1)의 양방향 테스트로 확인했다(Orai → `amq drain`·`amq reply`, `amq send` → Orai 수신·답장). 머리말의 선택 필드 `notify: passive`(AMQ 0.172.0부터)는 Orai 0.10.0이 같은 뜻으로 읽고 쓴다(2026-12-03 실제 amq 0.209.0과 양방향 확인). 0.11.0의 닫는 label(`done`·`merged`·`closed`·`wontfix`), 정리 표식(label `settled-through`), follow-up 타이머(`follow-ups/<ID>.json` schema 1), `orai trace`의 단계·상태 이름은 AMQ v0.230.0 소스에 맞췄고, 실제 `amq`와 같은 메일함에서 교차 확인하지는 않았다. 2026-12-30에 AMQ 0.296.0과 0.306.2(그날 mise의 24시간 숨김 기간이 허용한 최신)로, 0.20.1에서 0.296.0으로 메일함 양방향 테스트를 통과했다. AMQ가 이 형식을 바꾸면 이 호환성은 깨질 수 있다.

### 설치 방식 선택 근거

- **`npm install -g`를 쓰지 않는다**: 그때 활성인 Node 버전 안에 깔려 Node를 바꾸면 사라지고, 남은 사본이 mise 것을 가린다(2026-12-13 실험). doctor `install.path`가 그런 사본과 mise 것보다 앞선 다른 사본을 알리고 지우는 명령을 보인다.
- **전역 설치**: 데이터(`openspec/`, `.codegraph/`, QMD 색인)가 프로젝트에 있으므로 도구는 컴퓨터에 한 벌이면 된다(2026-12-13 결정).
- **OpenSpec**: 2.4.0 Release의 attestation은 npm 태그에 묶여 mise가 검증에 실패한다. 2.4.1은 통과한다(mise 2026.12.6). 24시간 대기 중에는 이전 버전이 골라질 수 있어 실패하면 npm backend로 받는다. attestation 검증은 끄지 않는다.
- **Codex / Claude**: 사용자가 고른 방식으로 설치한다(2026-12-13 결정). doctor는 없거나 로그인이 안 된 것만 알린다.
- **CodeGraph 이름 주의**: upstream은 `colbymchenry/codegraph`이고 npm 이름은 `@colbymchenry/codegraph`다. 이름이 같은 다른 도구를 설치하지 않는다.
- **QMD**: npm 패키지이며 네이티브 빌드 스크립트(`node-llama-cpp` 등)를 실행한다. mise `npm:` backend는 Node 버전 밖에 깔리고, `[node=24]`가 실행 Node를 고정한다(전역 Node를 22로 바꿔도 실행됨을 확인).

## 라이선스

Orai는 [MIT](../LICENSE)(© 2026 oXpace)다. 외부 도구는 번들하지 않고 사용자가 설치한 실행 파일을 별도 프로세스로 호출한다. 바이너리에 포함되는 Go 의존성은 MIT·BSD 계열이다. 어느 쪽도 Orai의 라이선스를 제약하지 않는다(2026-09-25 각 저장소의 라이선스 확인).

| 대상 | 라이선스 | 비고 |
|---|---|---|
| AMQ | MIT | 메일함 디스크 형식만 호환. 코드나 실행 파일을 포함하지 않음 |
| QMD (내부 node-llama-cpp MIT) | MIT | 외부 실행 파일 (shelf 엔진) |
| CodeGraph | MIT | 외부 실행 파일 |
| OpenSpec | MIT | 외부 실행 파일. 0.13.0부터 Orai 스킬에 옮겨 온 문구가 없다. 스킬은 `openspec init`이 사용자 폴더에 직접 깐다 |
| Codex CLI | Apache-2.0 | 외부 실행 파일 |
| Claude Code | 상용 약관 (Anthropic Commercial Terms, 오픈소스 아님) | 사용자가 설치·로그인한 것을 실행만 한다. 번들·재배포하지 않는다 |
| Qwen3-Embedding-0.6B (shelf 기본 모델) | Apache-2.0 | QMD가 사용자 캐시에 받는다. Orai는 배포하지 않는다 |
| BurntSushi/toml / fsnotify, golang.org/x/sys | MIT / BSD-3-Clause | 바이너리에 포함되는 Go 의존성 |
| mise, Go | MIT / BSD-3-Clause | 개발 도구 |
| Pockets 추출 원천 | 작성자(Ox) 소유, 외부 기여 없음 | MIT로 공개. 가져온 파일의 커밋 작성자는 모두 `Ox`이며 AI 공동 작성 표기만 있음 |
