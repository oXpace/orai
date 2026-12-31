# Orai

[![release](https://img.shields.io/github/v/release/oXpace/orai)](https://github.com/oXpace/orai/releases/latest)
[![ci](https://github.com/oXpace/orai/actions/workflows/ci.yml/badge.svg?branch=trunk)](https://github.com/oXpace/orai/actions/workflows/ci.yml)
[![license](https://img.shields.io/github/license/oXpace/orai)](LICENSE)

Orai는 Codex와 Claude Code 같은 코딩 에이전트 CLI를 **역할 세션**으로 실행하고, 역할끼리 메시지로 협업하게 하는 프로젝트 하네스다. 하네스는 **Go와 mise** 위에 짓는다. Orai는 런타임 의존이 없는 Go 단일 실행 파일이고, 설치와 올리기, 테스트·빌드 같은 작업은 [mise](https://mise.jdx.dev)에 맡긴다. 버전은 고정하지 않는다. 프로젝트의 `mise.toml`에 `latest`를 적으므로 같은 저장소를 받은 사람은 `mise install` 한 번으로 쓰고, `orai upgrade`로 최신을 따라간다.

- **정확한 재개**: 역할마다 캡처한 대화 UUID로만 재개한다. "가장 최근 대화"를 추측하지 않는다.
- **프로젝트 메일함**: 역할 사이의 메시지를 프로젝트 안의 메일함으로 주고받는다. 디스크 형식이 [AMQ](https://github.com/avivsinai/agent-message-queue)와 같아 `amq`로도 읽을 수 있지만, AMQ 설치는 필요 없다.
- **알림만 전달**: 새 메시지를 파일 변경 이벤트로 즉시 감지해 ID를 요청·기타·상태·답으로 나눠 Codex queue나 Claude 로컬 MCP channel로 알린다(본문 없이). 메시지를 대신 소비하지 않는다.
- **에이전트용 명령**: `orai search`(문서·내 메일함·코드를 한 번에 찾아 글로 출력), `orai read`(찾은 파일 줄이나 메시지 원문), `orai inbox`·`send`·`reply`(메시지), `orai todo`·`review`(작업 맡기기와 검토), `orai handoff`(다음 세션에 인계). 출력이 글이라 어느 provider든 모델이 결과를 그대로 본다.
- **작업은 mise task로**: `orai job run <task>`가 프로젝트의 mise task를 모든 worktree를 통틀어 하나씩(레인을 두면 레인마다) 실행하고, 결과와 그때의 코드 상태를 job ID로 남겨 역할끼리 나눈다.
- **문서 검색(shelf)과 코드 그래프**: 프로젝트 문서 폴더를 내장 키워드 검색으로 찾는다. 설치, 서버, 색인이 없고 고친 문서가 바로 검색된다. 의미 검색이 필요한 프로젝트는 QMD를 선택해 켤 수 있다. 코드 그래프(엔진 CodeGraph)는 프로젝트별로 격리해 설정·진단·복구하며, 역할의 작업 폴더에서 MCP 서버 `codegraph`로 연결돼 스스로 따라간다.
- **스펙과 테스트 우선**: 새 프로젝트는 [OpenSpec](https://github.com/Fission-AI/OpenSpec)을 스펙 계층으로 쓴다. `setup`이 OpenSpec을 준비하고 OpenSpec 스킬을 사용자 폴더에 한 번 깔며 테스트 우선 시작 규칙을 넣는다. 스펙 단계는 OpenSpec 스킬이, 역할 사이 인계·보고와 역할 세션에서 묻기를 메시지로 바꾸는 법은 Orai 스킬이 안내한다.
- **한 번에 준비**: 빈 폴더에서 `orai setup` 한 번으로 저장소, 설정, 에이전트 지침, 메일함, shelf, 코드 그래프까지 준비한다.
- **역할은 프로젝트가 정한다**: 이름·개수·provider를 `orai setup --role lead=codex --role dev=claude`처럼 고르고, 나중에도 같은 명령으로 추가한다.
- **기본 역할 흐름**: `--preset manager-engineer`는 리더(기본은 사용자), 매니저, 엔지니어의 흐름을 지침으로 넣는다. 리더가 스펙을 정하고, 매니저가 `todo`로 배정하고, 엔지니어가 설계·테스트를 `review_request`로 검토받아 구현하고, 매니저가 검수한다. 정하기 어려운 것은 리더에게 `decision`으로 올린다.
- **지침을 최신으로**: 버전을 올린 뒤 `orai doctor`가 낡은 지침(`guidance`)을 알리고, `orai setup`이 스킬과 AGENTS.md의 Orai 블록만 갱신한다. 역할 지침은 프로젝트가 쓰고 Orai는 고치지 않는다.
- **문서를 기능에 맞게**: `orai.toml`의 `[docs.owners]`에 경로와 그것을 설명하는 문서(또는 `문서#절`)를 적으면, 경로가 바뀌고 그 문서나 절이 그대로일 때 `orai doctor`가 문서를 알린다. `orai review`와 `orai todo done`은 이번 작업에서 확인하지 않은 문서를 한 줄로 보인다. 읽어 보니 고칠 것이 없으면 커밋 메시지에 `Docs-Checked: <문서>`를 남긴다. OpenSpec change를 보관하기 전에도 확인한다.
- **진단**: `orai doctor`가 구성요소별 상태와, 남은 조치를 실행할 명령으로 순서대로 보여준다(`--json`은 기계용). 지운 역할이 남긴 메일함과 받지 않은 메시지도 알린다.
- **플랫폼**: macOS(Apple Silicon)가 우선이고 그다음 Linux다. Windows는 예정이고 Intel Mac은 지원하지 않는다.

대화는 각 provider가, 역할 조직과 업무 규칙은 각 프로젝트가 소유한다. Orai는 이 책임들을 다시 구현하지 않는다.

### AMQ와의 관계

Orai는 [AMQ](https://github.com/avivsinai/agent-message-queue)를 실행하지 않으며 설치할 필요도 없다. 메일함의 디스크 형식(AMQ schema 1)만 같게 유지한다. 그래서 AMQ로 쌓인 메일함을 그대로 이어 쓸 수 있고, AMQ를 설치했다면 `amq`로 같은 메일함을 읽고 보낼 수 있다. 이 호환성은 테스트에서 실제 `amq`와 메시지를 주고받아 확인한다.

## 프로젝트에 추가하기

Orai는 프로젝트마다 설치하고 최신을 따라간다. 준비물은 [mise](https://mise.jdx.dev)와 Git이다. 아래 명령은 최신 릴리스를 받고 프로젝트의 `mise.toml`에 `latest`를 적는다. 특정 버전에 묶으려면 `mise use github:oXpace/orai@X.Y.Z`처럼 `v` 없이 번호를 붙인다. mise는 막 나온 릴리스를 24시간 숨긴다. 바로 받으려면 설치한 뒤 `orai upgrade --now`를 실행한다.

**새 프로젝트**

```sh
mkdir my-app && cd my-app
mise use github:oXpace/orai          # 이 프로젝트에 Orai 설치 (mise.toml에 latest로 기록)
orai setup --role lead=codex --role dev=claude
```

**이미 있는 프로젝트**

```sh
cd my-app                            # 저장소 루트
mise use github:oXpace/orai
orai setup --dry-run --role lead=codex --role dev=claude   # 바뀔 내용만 먼저 확인
orai setup --role lead=codex --role dev=claude
```

기존 파일은 덮어쓰지 않는다. Orai가 생성한 스킬 파일과 AGENTS.md 안의 Orai 블록만 최신으로 바꾸고 원본을 `.orai/backups/`에 남긴다. Git 저장소와 커밋은 건드리지 않는다. 충돌이 하나라도 있으면 아무것도 바꾸지 않고 목록을 보여준다. 터미널에서 실행하면 Orai 고정, 역할, 검색 엔진, 겹치는 외부 지침 정리, 예전 버전이 남긴 흔적 정리를 하나씩 묻는다(기본은 추천 변경이고 사용자 폴더의 항목만 그대로 둔다. 진행 전에 요약을 확인한다). 바꾼 실행은 `orai setup --backups`로 보고 `orai setup --restore <시각>`으로 되돌린다.

**setup이 프로젝트에 넣는 것** (새 프로젝트와 기존 프로젝트 모두)

| 파일 | 내용 | 커밋 |
|---|---|---|
| `orai.toml` | 프로젝트가 공유하는 설정: 역할과 shelf·코드 그래프. 없을 때만 만들고, 있으면 `--role`로 요청한 역할만 덧붙인다 | 한다 |
| `orai.local.toml` | 이 컴퓨터만의 설정(역할의 모델, 포트, 나만 쓰는 역할). 직접 만들 때만 있고 `orai.toml` 위에 키 단위로 겹친다 | 안 한다 |
| `AGENTS.md` | Orai 블록: 목적, 할 일별 도구와 스킬 진입점, 설정 위치. `orai:begin`~`orai:end` 사이만 관리하고 나머지는 그대로 둔다 | 한다 |
| `CLAUDE.md` | 없을 때만 `@AGENTS.md` 한 줄로 만든다 | 한다 |
| `.agents/skills/orai/`, `.claude/skills/orai` | Orai 명령의 실행법을 담은 스킬(`SKILL.md`: 찾기·읽기와 메시지, `references/`: 검색 결과 자세히 읽기, 스펙과 테스트로 일하기, 상태 확인·복구)과 Claude Code용 링크 | 한다 |
| `openspec/config.yaml` | `[integrations.openspec]`이 있고 파일이 없을 때 만드는 OpenSpec 설정. 테스트 우선 시작 규칙이 들어 있고 이후 프로젝트가 고쳐 쓴다. `# orai:begin` 블록(lifecycle 동작 `orai-report`·`orai-docs`)만 `setup`이 관리하고, 연결한 preset이 그 동작을 주면 걷어낸다 | 한다 |
| `openspec/` | OpenSpec이 설치돼 있을 때 `setup`이 실행하는 `openspec init --tools claude,codex --scope global`의 결과(스펙과 변경 폴더). OpenSpec 스킬은 프로젝트가 아니라 `~/.claude/skills`·`~/.agents/skills`에 깔린다. 프로젝트에 이미 커밋해 둔 OpenSpec 스킬은 그대로 쓴다 | 한다 |
| `.gitignore` | Orai 블록: `/.orai/`, `/orai.local.toml`, `/.agent-mail/`, `/.codegraph/`, 역할 작업 폴더 | 한다 |
| `.agents/.gitignore` | 0.9 이전 버전이 역할 지침을 빼려고 쓴 블록. 있으면 빈 블록으로 줄인다 | 한다 |
| `.agents/roles/<역할>.md` | 역할 지침(선택). `--preset`이 예시를 한 번 만들고, 그 뒤로는 프로젝트가 쓴다. Orai는 고치지 않는다(이전 버전이 넣은 Orai 블록은 `setup`이 백업한 뒤 걷어낸다). 역할 이름·다른 역할·리더는 세션 시작 문구가 알린다 | 한다 |
| `.orai/`, `.agent-mail/` | 로컬 상태(세션, QMD를 켰을 때의 색인, 백업)와 메일함 | 안 한다 |
| `docs/README.md` | shelf에 등록한 폴더가 없을 때만 만드는 시작 페이지 | 한다 |

setup이 바꾼 파일의 원본은 실행마다 `.orai/backups/<시각>/`에 바뀐 항목 목록(`manifest.json`)과 함께 남고, `orai setup --restore <시각>`이 그 실행을 되돌린다.

**setup이 끝난 뒤**

`setup`은 마지막에 남은 조치를 실행할 명령으로 보여준다(`orai doctor`로 다시 볼 수 있다). 보통 다음이 남는다.

```sh
git add -A && git commit -m "Set up Orai"   # 위 표에서 "한다"인 파일과 mise.toml이 커밋된다
orai setup                                  # 첫 커밋 뒤: 역할 작업 폴더를 worktree(브랜치 orai/<역할>)로 만든다
orai doctor                                 # Status: healthy 확인
```

OpenSpec·CodeGraph(QMD는 켠 프로젝트에서만)가 없으면 `setup`이 mise로 설치한다(`mise use -g`, 최신을 따라간다). Codex CLI와 Claude Code는 직접 설치한다. 역할마다 다른 환경 변수·도구·task는 mise 환경 파일 `mise.<역할>.toml`에 둔다(`mise set --env <역할> KEY=VALUE`). 역할 worktree의 셸, `orai job`, 역할 세션(Claude Bash 도구, Codex 셸 명령)이 같은 값을 받는다([운영 안내](docs/operations.md#역할-mise-환경)). shelf, 코드 그래프, OpenSpec은 선택 기능이라, 쓰지 않으려면 `orai.toml`에서 해당 `[integrations.*]` 표를 지운다.

**같은 저장소를 받은 사람**은 `mise install` 뒤 `orai setup`을 한 번 실행한다. 버전은 `mise.toml`에, 역할과 설정은 `orai.toml`에 이미 있으므로 그 컴퓨터의 로컬 상태(메일함, 코드 그래프)만 만들어진다. 역할 작업 폴더(worktree, 브랜치 `orai/<역할>`)도 이때 `setup`이 만든다. 역할을 쓰지 않아도 문서 검색과 진단은 그대로 쓴다. 모델이나 포트처럼 컴퓨터마다 달라야 하는 값은 `orai.local.toml`에 적는다([운영 안내](docs/operations.md#공유-설정과-로컬-설정)).

## 사용

```sh
# 역할 실행 (역할마다 터미널 하나)
orai lead          # = orai run lead, 기본은 정확한 재개
orai dev --fresh   # 새 대화

# 찾기와 읽기 (역할 없이도 쓴다)
orai search '낡은 hook이 세션 신원을 덮는 문제'   # 문서·메일·코드 결과를 소스별로
orai read docs/architecture.md:94-96

# 메시지 (역할 세션 밖에서는 --as user)
orai send dev --as user --kind todo '요청 내용'
orai todo dev add-export:1.2 '시나리오 2'       # 작업 맡기기 (형식은 Orai가 쓴다)
orai review lead add-export                     # 커밋한 HEAD로 검토 요청

# 테스트·빌드 (프로젝트의 모든 worktree를 통틀어 하나씩, 결과는 job ID로 공유)
orai job run check
orai job show <job-ID>

orai board         # 답할 요청, 멈춘 것, change 진행, job
orai code sync     # 세션 밖에서 코드를 고친 뒤 바로 찾을 때
orai status && orai doctor
```

- 역할 이름과 개수는 자유다. `--role 이름=codex|claude`를 필요한 만큼 붙인다. 역할 없이 시작했다가 나중에 `orai setup --role reviewer=claude`로 추가해도 된다. `--preset manager-engineer`는 `--role manager=codex --role engineer=claude`에 예시 흐름 지침을 더한 것이고, `--preset manager-engineer:manager=pm,engineer=staff`처럼 역할 이름을 바꿔 쓸 수 있다. 리더는 기본으로 사용자 메일함(`user`)이고 `:leader=<역할>`로 다른 역할을 지정한다(그 역할은 따로 선언한다). 리더는 `orai.toml`의 `leader`에 적히고, 바꾸면 `orai setup`이 모든 역할 지침에 반영한다.
- `setup`은 여러 번 실행해도 안전하다.
- `orai search`는 소스마다 상태 줄을 먼저 찍는다. 문서는 내장 키워드 검색으로 찾는다. QMD를 켠 프로젝트에서 서버가 답하지 못하면 키워드 결과와 이유, 고칠 명령을 함께 보여 주고 종료 코드 1로 끝난다. 검색은 메시지를 받거나 색인을 바꾸지 않는다.
- shelf는 `orai.toml`의 `[integrations.shelf]`에 등록한 폴더를 검색한다. `adr = "docs/adr"`처럼 묶음을 나눠 등록할 수 있고, 폴더마다 한 줄 설명(`context`)을 달아 검색 결과에 붙일 수 있다. 의미 검색은 `engine`을 `"qmd"`로 바꾸고 `orai shelf init`으로 켠다. 이때만 역할 세션에 `shelf`라는 MCP 서버가 연결된다. Desktop처럼 역할 세션 밖에서 쓰는 방법은 [운영 안내](docs/operations.md#역할-세션-밖에서-쓰기)에 있다.
- 코드 그래프는 `orai code init`이 프로젝트 폴더와 역할 worktree마다 만든다(`orai setup`도 한다). 역할 세션에는 그 역할의 작업 폴더에 그래프가 있을 때만 `codegraph` MCP 서버가 연결된다.
- `orai job run <task>`는 현재 폴더의 mise task 하나를 끝날 때까지 실행하고, 결과와 그때의 코드(HEAD와 작업 내용 해시)를 `.orai/jobs/`에 남긴다. 다른 job이 돌고 있으면 기다린다. 실행 제한은 기본 60분이다.
- 모든 명령과 옵션은 [docs/cli.md](docs/cli.md)(`orai --help`와 명령별 `--help` 원문, 생성 문서)에 있다. 검색은 `orai search --help`, shelf 설정은 `orai shelf --help`, 진단 표시와 종료 코드는 `orai doctor --help`에 정리돼 있다.

자세한 절차는 [운영 안내](docs/operations.md)에, 필요한 외부 도구와 확인된 버전은 [호환성](docs/compatibility.md)에 정리돼 있다.

## 시나리오별 사용법

**세 역할로 기능 하나 만들기** (`--preset manager-engineer`, 리더는 사용자)

```sh
orai setup --preset manager-engineer           # manager(codex), engineer(claude), 흐름이 담긴 지침
orai manager                                   # 터미널 1
orai engineer                                  # 터미널 2
orai todo manager add-login --as user           # 리더가 change를 넘긴다 (형식은 Orai가 쓴다)
orai board                                     # 답할 결정, 멈춘 일, change 진행, job
orai inbox --as user                           # 검수 결과, decision 요청 목록 → orai inbox <ID> --as user로 연다
orai reply <ID> --as user '결정: 선택지 B로 간다'
```

리더(또는 리더가 맡긴 세션)는 OpenSpec change에 흐름·기능·확인할 사항을 적어 커밋한다. 그 뒤 흐름은 역할 지침과 스킬의 `references/roles.md`가 안내한다. 역할은 `orai todo reject|block|done`으로 답하고(수락 `accept`는 선택)(`상태:` 줄이 붙는다), `orai review`로 커밋을 검토받고, 테스트와 빌드는 `orai job run`으로 하나씩 돌려 job ID로 결과를 나눈다.

| 하고 싶은 것 | 방법 |
|---|---|
| 문서·지난 메시지·코드에서 근거 찾기 | `orai search '<질문>'` → 결과의 `open:` 줄대로 `orai read` |
| 역할 없이 한 역할에 일 맡기기 | `orai todo <역할> --name <이름> --as user '완료 조건'` |
| 테스트·빌드를 겹치지 않게 돌리고 결과 나누기 | `orai job run <mise task>`, 받은 쪽은 `orai job show <job-ID>` |
| 이미 띄운 job이 끝나기를 기다리기 | `orai job wait <job-ID>` (상한 60분, 넘으면 종료 코드 124) |
| 지금 누가 무엇을 기다리고 무엇이 멈췄는지 | `orai board` (답할 요청, 멈춘 것, change 진행, job) |
| 내가 받고 보낸 todo의 상태 | `orai todo list` |
| 다른 커밋이나 이슈·디자인·빌드를 검토받기 | `orai review <역할> <change> --commit <커밋>`, `orai review <역할> --name <이름> --target <URL이나 경로>` |
| 새 메시지가 없어도 답할 요청이 남았는지 | `orai inbox --open` (보낸 쪽은 `--open --sent`) |
| 다른 경로로 끝낸 지난 요청 한 번에 닫기 | `orai inbox --close --before 14d --dry-run` 후 `--dry-run` 없이 |
| 하루 계획을 여러 역할에 한 번에 맡기기 | `orai todo --batch plan.json` |
| 같은 일을 여러 역할에 맡기고 누가 끝냈는지 보기 | `orai todo engineer,reviewer <change>` → `orai inbox --open --sent` |
| 오래 머문 요청 찾기, 시한 걸기 | `orai inbox --open --stale 3d`, `orai todo <역할> <change> --follow-up 1d` |
| 내가 보낸 지난 요청을 양쪽 목록에서 정리 | `orai inbox --settle --before 14d --dry-run` 후 `--dry-run` 없이 |
| 메시지가 어디서 멈췄는지 | `orai trace <ID>` |
| 열린 요청이 어느 회신 때문에 열려 있는지 | `orai inbox --open --why` |
| 보낸 요청을 새 요청으로 바꾸기 | `orai inbox --settle <옛-ID> --superseded-by <새-ID> --reason '…'` |
| 세션을 바꾸기 전 다음 세션에 남기기 | `orai handoff --work <이름> --file <인계>`, 새 세션은 `orai handoff --show` |
| 하던 일을 멈추고 다른 요청을 먼저 처리하기 | `orai handoff --work <이름> '다음 행동: …'`, 회신 뒤 나오는 `남은 일`이나 `orai board`에서 돌아간다 |
| doctor가 알린 정리를 묻지 않고 적용 | `orai setup --apply <ID>[,…]` (`--dry-run`으로 먼저 보기) |
| task에 인자 넘기기 | `orai job run test -- --device pixel` |
| 빌드와 기기 테스트를 따로 돌리기(레인), 잘못 띄운 job 끝내기 | `orai.toml`의 `[jobs.lanes.*]`(`orai job --help`), `orai job cancel <job-ID>` |
| 레인이 다른 task가 같은 Gradle·기기를 쓸 때 | `[jobs.resources.<이름>]`과 `[jobs.tasks.<task>] requires`(`orai job --help`), 기다리는 이유는 `orai job show <ID>`의 `waiting:` |
| 무거운 job이 함께 돌아 메모리가 모자랄 때 | `[jobs.tasks.<task>] memory`와 `orai.local.toml`의 `[jobs.budget]` |
| 다음 job이 덮어쓰기 전에 JUnit XML 남기기 | `[jobs] collect = ["build/test-results/**/*.xml"]`, 요약 task는 `$ORAI_JOB_FILES`를 읽는다 |
| 요청한 코드로만 돌리기 | `orai job run test --require-same-source` |
| job 뒤에도 에뮬레이터·서버를 남겨 재사용하기 | task에서 `orai job detach -- <명령>` (그냥 띄우면 다음 job이 기다린다) |
| 역할마다 진행 중인 change와 task 진행률 | `orai board --changes` |
| 역할을 더하기 | `orai setup --role reviewer=claude` |
| 역할 이름 바꾸기·지우기 | `orai.toml`의 표를 고친 뒤 `orai role rename <옛> <새>`(메일함·대화·지침을 옮긴다) 또는 `orai role remove <이름>`(`.orai/archive`에 보관) |
| 하위 세션이 만든 worktree에서 코드 찾기 | 그 안에서 `orai code init` (가장 가까운 그래프를 복사해 맞춘다). codegraph 도구에는 그 worktree를 `projectPath`로 넘긴다 |
| 한 결과를 여러 역할에게 | `orai send manager,engineer --thread <thread> '…'` |
| 새 메시지 확인 | `orai inbox`(목록, 읽음 처리 안 함) → `orai inbox <ID>`로 한 건씩 연다. 한꺼번에 받기: `--all` |
| 긴 본문을 heredoc으로 보내기 | `orai send <역할> - <<'EOF'` … `EOF` (`todo`·`reply`·`review`·`handoff`도 본문 자리 `-`) |
| QMD 자동 sync만 끄기 | `[integrations.shelf]`에 `autosync = false` (이 컴퓨터만이면 `orai.local.toml`) |
| 의미 검색 켜기 | `[integrations.shelf]`의 `engine`을 `"qmd"`로, `orai shelf init` |
| 문제 확인 | `orai doctor`의 "Next steps"를 순서대로 실행한다 |
| setup이 바꾼 것 되돌리기 | `orai setup --backups` → `orai setup --restore <시각>` |
| Orai 걷어내기 | `orai setup --uninstall` (`--purge`면 메일함과 로컬 상태까지, `--restore`로 되돌림) |

## 버전 올리기

```sh
orai upgrade                         # mise upgrade → 새 orai로 setup(스킬·AGENTS.md·.gitignore 블록 갱신) → 진단
orai upgrade --now                   # mise가 24시간 숨기는 막 나온 Release를 바로
orai upgrade --tools                 # OpenSpec·CodeGraph·QMD도 최신으로
```

버전은 고정하지 않는다. `mise.toml`에는 `latest`가 있고, `orai doctor`가 새 Release를 알린다(하루 한 번 확인, `ORAI_NO_UPDATE_CHECK`로 끔).

저장된 대화와 메일함은 그대로 남고, 역할 세션은 다시 열면 된다. 버전마다 따로 해야 할 일은 [운영 안내의 마이그레이션](docs/operations.md#버전-올리기와-마이그레이션)에, 바뀐 내용은 [릴리스 노트](https://github.com/oXpace/orai/releases)에 있다.

## 상태

pre-alpha다. 최신 버전은 위 배지와 [Releases](https://github.com/oXpace/orai/releases)에서 확인한다.

| 범위 | 상태 |
|---|---|
| 단위·통합 테스트(race 검사기), 빌드한 바이너리를 checkout 밖에서 실행하는 종단 테스트 | 통과 (`mise run check`, CI는 위 배지) |
| 메일함의 실제 AMQ 양방향 호환 (Orai ↔ `amq` 전송·수신·답장) | 통과 |
| 호스트 도구(Codex, Claude Code) capability·로그인 진단 | 통과 (`orai doctor`) |
| 내장 문서 검색 (이 저장소 smoke, 문서 2,000개 0.10초), 새 프로젝트와 0.6.0에서 올리기 | macOS에서 확인. 2,000개는 합성 문서라 속도만 쟀다 |
| QMD를 켰을 때 이 저장소 문서의 실제 색인·의미 검색, 서버 다운 감지와 `recover` | 통과 (`orai doctor --deep`) |
| 실제 CodeGraph 색인·심볼 조회 | 통과 |
| `orai search`·`orai read` (키워드 대체 검색, 메일, 실제 CodeGraph 1.6.0 심볼 검색) | Linux에서 확인 |
| 실제 QMD 2.8.3을 거친 `orai search`(`--also` 포함), 세션 중 자동 sync, checkout별 `codegraph` MCP(1.6.2) | macOS에서 확인, 역할 세션은 fake provider. 실제 provider 역할 세션은 **미검증** |
| 0.12.0까지의 OpenSpec 연동(실제 2.1.1): 스킬 없는 init, 통합 스킬의 제안·보관 명령, 시작 규칙 주입, 스펙 검증 진단 | macOS에서 통과. Linux 컨테이너는 스킬 통합 전의 init과 규칙 주입까지만 확인했다. 역할 세션의 propose→apply→archive는 **미검증** |
| 역할 지침 블록 갱신, `guidance`·`roles.leftover` 진단, 기본 역할 흐름 안내 | fake·fixture 테스트 통과. 실제 역할 세션이 흐름대로 움직이는지는 **미검증** |
| `orai job` (실제 mise 2026.11.14: 실패 코드, changed, 대기, 제한 시간, 중단, 남은 자식), `orai todo`·`orai review`, `orai role rename·remove`, worktree 그래프 복사(실제 CodeGraph 1.6.2) | macOS에서 확인(fake·fixture와 실제 도구). 실제 역할 세션 안의 흐름은 **미검증** |
| 바뀐 이름 안내, 여러 받는 사람·여러 ID, 패턴의 부정·제외(QMD 2.8.3이 고른 결과와 대조), 리더 줄, 자동 sync 넘겨받기·끄기, 하위 worktree의 `projectPath`(실제 CodeGraph 1.6.2) | macOS에서 확인(fake·fixture와 실제 도구). 실제 역할 세션 안의 흐름은 **미검증** |
| 0.21.0: 열어 보고 답하지 않은 요청을 턴 끝에 한 번 알림, 진행 상황만 답한 요청의 상태(`답함, 결정 대기` 등), `orai reply` 뒤의 `남은 일`, Claude Code가 새 메시지 알림을 버리는 환경 표시, 실제 Claude Code 계약 검사 | fake·fixture 테스트 통과. `mise run compat`이 실제 Codex 0.180.0과 Claude Code 2.1.358(둘 다 가짜 모델), 실제 AMQ 0.296.0으로 통과(macOS). 로그인한 실제 모델이 턴 끝 알림을 보고 알맞게 답하는지, 실제 역할 세션의 알림 경고, 외부 provider나 조직 정책으로 알림이 꺼지는 경우는 **미검증**(#178) |
| 0.20.1: 질문 중에 바뀐 설정 파일을 덮어쓰지 않는 대화형 setup, 다른 폴더에서도 그대로 붙여 넣는 안내 명령(`--project`, `--as user`), 결정 요청의 두 번째 답 거부, 답할 요청의 종류를 보이는 `user` 데스크톱 알림 | fake·fixture 테스트 통과. `mise run compat`이 실제 Codex 0.180.0(가짜 모델)과 실제 AMQ 0.296.0으로 통과(macOS). 실제 역할 세션이 거부된 결정을 안내대로 바꾸는지, 실제 알림 센터의 문구는 **미검증**(#178) |
| 0.20.0: 틀린 `[docs.owners]` 표를 이름 대는 `docs.stale`, 절 단위 비교(`문서#제목`)와 `[docs] ignore`, 확인 기록 `Docs-Checked`, `orai review`·`orai todo done`의 `문서 확인` 줄, 부른 worktree를 비교하는 `docs.stale` | fake·fixture 테스트 통과(임시 git 저장소에서 실제 git). `mise run compat`이 실제 Codex 0.180.0에서 가짜 모델로 새 대화·이어가기·`/clear`·`Esc`·알림을 확인(macOS). 실제 역할 세션이 `문서 확인` 줄을 보고 문서를 고치거나 기록하는지, 로그인한 실제 모델, 공용 daemon이 떠 있을 때의 알림은 **미검증**(#178) |
| 0.19.0: `orai setup`이 프로젝트의 OpenSpec 스킬과 설정을 지우지 않음, preset과 겹친 lifecycle 동작 정리, `openspec.schema`·`openspec.lifecycle` 진단, board의 `과제 없음`, 새 프로젝트의 작성 규칙, 맡은 과제만 체크하는 역할 안내 | fake·fixture 테스트 통과. 격리한 HOME과 임시 프로젝트에서 빌드한 바이너리와 실제 OpenSpec 2.4.2·2.5.0으로 보존·진단·규칙 전달을 확인(macOS). 실제 역할 세션이 새 안내와 preset의 동작을 따르는지, git에서 연결한 preset의 갱신은 **미검증**(#178) |
| 0.18.0: `orai job wait`, Codex 역할의 끊긴 턴 표시, 역할별 git 이름과 이슈·PR 서명 안내, `orai job cancel`이 다음 job의 task를 끝낼 수 있던 것과 `orai setup --restore` 실패 기록·파일 권한 수정 | fake·fixture 테스트 통과. 격리 `CODEX_HOME`과 가짜 모델로 실제 Codex 0.180.0의 `Interrupt`·`Stop` hook과 셸 명령의 git 이름을 확인. 임시 프로젝트에서 빌드한 바이너리로 `setup --restore`를 확인(macOS). 실제 역할 세션, GitHub 웹 표시, 실제 GPG 키 서명은 **미검증**(#178) |
| 0.17.0: `orai review --commit`·`--target`, 회신 뒤 `남은 일`과 board의 열린 인계, 닫힌 todo를 뺀 `orai todo list`, 알림을 받지 못하는 역할의 까닭(status·doctor·보내는 명령), 메모리 압력 경고 중 단독 job 시작, 외부 명령 제한 시간·Codex 설정 쓰기·결과 모으기·`upgrade --tools` 수정 | fake·fixture 테스트 통과. 임시 프로젝트에서 빌드한 바이너리로 검토 대상 지정, board, 결과 모으기, 실제 Codex 0.180.0·Claude Code 2.1.358의 doctor를 확인(macOS). 실제 역할 세션과 실제 메모리 압력 상태는 **미검증**(#178) |
| 0.16.0: `orai board`(내 차례, 멈춘 것과 이유, 기다리는 요청, change 진행, job을 읽기만 하는 현황), `orai status`에서 `미결`·`작업` 제거, 결정 요청을 답할 때까지 열린 요청으로 셈, 알림 뒤에도 남는 `시한 지남`, 스킬·AGENTS 블록의 현황 안내 | fake·fixture 테스트 통과. 임시 프로젝트에서 빌드한 바이너리와 실제 OpenSpec·mise로 board 출력과 메일함이 그대로인 것을 확인(macOS). 실제 Codex·Claude 역할 세션의 멈춤 판정(일시정지, 끊긴 턴, 받지 않은 알림)과 에이전트가 board를 먼저 보는지는 **미검증** |
| 0.15.4: Codex 역할을 공유 daemon 없이 실행(`--no-daemon`). 다른 실행이 띄운 daemon의 옛 환경으로 hook이 돌아 `Hook failed`가 나던 것 | fake·fixture 테스트 통과, 실제 Codex 0.179.0을 mock 모델로 hook 환경·`queue` 전달 확인. 실제 역할 세션은 미검증(#178) |
| 0.15.3: CodeGraph가 다시 지으라고 하는 그래프를 setup(`orai upgrade`)과 `orai code init`이 `codegraph index --quiet`로 다시 짓고, doctor는 실행 파일 경로 대신 `orai code init`을 안내, guide.* 다음 단계 축약 | fake·fixture 테스트 통과. 실제 CodeGraph 재색인은 이 저장소에서만 확인했고, 역할 세션 서버가 떠 있는 worktree는 미검증(#178) |
| 0.15.2: Codex 0.178.0 이상에서 Codex 역할 이어가기가 `Cannot confirm --add-dir`로 끝나던 것(재개에는 `--add-dir`를 넘기지 않음), doctor의 Codex 최소 버전 0.178.0 | fake·fixture 테스트 통과, 실제 Codex 0.179.0으로 doctor 확인. 실제 Codex 역할의 재개와 재개한 세션의 프로젝트 폴더 쓰기는 미검증(#178) |
| 0.15.1: 인자 없는 `orai inbox`는 목록만 보이고 읽음 처리하지 않음(한 건씩 `orai inbox <ID>`, 일괄 받기는 `--all`, #180), 본문 자리 `-`를 표준 입력으로 읽기(#179) | fake·fixture 테스트 통과(macOS·Ubuntu CI). 실제 역할 세션의 heredoc `-` 본문과 목록 뒤 개별 열람은 미검증(#178) |
| 0.15.0: `orai status`의 `미결`(받은 요청 중 닫히지 않은 검수·질문·작업 수, #170), job 자원 예약(`[jobs.resources]`·`requires`, 모두 아니면 대기, `ORAI_RESOURCE_*` 값, 오래 기다린 job에 양보)과 대기 사유(`waiting_reason`·`waiting_on`), 메모리 예산·압력(`[jobs.budget]`, macOS sysctl·Linux PSI), 자리를 놓기 전 결과 파일 모으기(`[jobs] collect`)와 요약 환경, 남은 자손 경고, 깨진 job 기록 표시(#171, #172) | fake·fixture 테스트 통과(macOS·Ubuntu CI). 실제 mise 2026.12.6로 자원 대기·값 전달, 예산 대기, XML 덮어쓰기 뒤 앞 job 요약 유지, Python `close_fds=True` 자식 경고를 확인. macOS 메모리 압력 값 1→2→4 실측. Linux PSI, 실제 Android·Gradle 프로젝트, 실제 역할 세션의 `미결` 표시는 **미검증** |
| 0.14.0: 알림을 kind 묶음으로 나누고 상태·답만이면 10초 모으기, `orai job cancel`이 기다리던 job이 자리를 잡은 것을 막힘으로 오판하던 경쟁, 메시지 본문의 비밀값 경고(보내기는 그대로), 끊긴·실패한 Claude 턴을 `orai status`에 표시(Interrupt·StopFailure hook), doctor의 Claude 최소 버전과 `codex doctor` 안내, mise skills가 링크한 스킬 폴더를 덮어쓰지 않기 | fake·fixture 테스트 통과(macOS·Ubuntu CI). macOS 실제 Claude Code 2.1.347로 Esc·SDK 중단·API 실패 때의 hook 입력, 실제 mise 2026.12.6로 job 취소·`skills` 링크, 스크래치 프로젝트에서 worktree 자동 생성·`setup --uninstall`·복원·doctor를 확인. 실제 역할 세션의 알림 묶음·끊긴 턴 표시는 **미검증** |
| 0.13.2: Orai가 없는 job을 취소할 때 그 자리를 기다리던 job까지 끝내던 버그, doctor가 Codex `--config`(0.175.0 deprecated)를 요구하던 것, 스킬의 job·진단 안내와 "예시 흐름" 문구 | fake·fixture 테스트 통과(macOS·Ubuntu CI). 별도 프로세스 그룹의 기다리는 job으로 수정 전 `interrupted` 재현·수정 후 `passed`, macOS 실제 Codex 0.177.4로 `tool.codex` healthy를 확인. 실제 프로젝트 레인의 취소, 역할 세션의 새 스킬 안내는 **미검증** |
| 0.13.1: `orai job detach`(job 뒤에도 살 프로세스를 실행 자리 없이 띄움), 자리를 쥔 프로세스의 pid·명령 표시(#143), 같은 밀리초에 보낸 메시지 ID의 순서(#140), job 기록의 시작 시각 이름 `started_at` 복구(#157) | fake·fixture 테스트 통과(macOS·Ubuntu CI). macOS에서 실제 mise 2026.12.6로 detach한 프로세스 뒤 다음 job 즉시 진입, 그냥 띄운 자식의 자리 유지와 표시, cancel 정리를 확인. Pockets 기기 레인의 실제 Android 에뮬레이터는 **미검증** |
| 0.13.0: 버전 고정 없이 최신 따라가기와 `orai upgrade`(`--now`, 새 Release 알림), 외부 도구를 `mise use -g`로 설치(`npm -g` 감지), 역할 worktree·브랜치 자동 생성과 역할 mise 환경(`mise.<역할>.toml`), 역할 지침에 쓰지 않음, 스킬 재작성과 OpenSpec 스킬 전역 설치·lifecycle 동작, 대화형 기본값=바꾼다·비대화형 같은 결과, `setup --uninstall`, `docs.stale`, job 레인·취소·요약·대기 중 소스 비교, 생성 CLI 문서 | fake·fixture 테스트 통과(macOS·Ubuntu CI). macOS에서 실제 mise 2026.12.6로 `latest`·숨김 기간·`upgrade`, worktree 신뢰·`.miserc.local.toml`·`hook-env`, OpenSpec 2.4.1·CodeGraph·QMD 설치, Claude `CLAUDE_ENV_FILE`, Codex 셸 환경, job 레인·취소(TERM 무시 자식, Orai 강제 종료)를 확인. 실제 역할 세션 안의 mise 환경·새 스킬 동작, 실제 Release로의 `orai upgrade`, 다른 프로젝트(Pockets)의 지침 블록 걷어내기는 **미검증** |
| 0.12.0: Codex 역할을 `-c` 없이 `.codex/config.toml`로 실행(hook 이름), 받지 않은 알림 한 번 더 울리기, 규칙 변경 알림, `setup --apply`, `orai handoff`, 짧은 세션 문구와 `$orai` 스킬의 "세션 시작", 답할 요청 ID·시한, 고정 지시 보존, `--why`·`--superseded-by`·`--deviation`, inbox `닫기:` 줄, `job run -- args`, trace가 찾아본 메일함, OpenSpec 스킬을 겹침에서 제외 | fake·fixture 테스트 통과. macOS 격리 `CODEX_HOME`에서 실제 Codex 0.177.4로 `.codex/config.toml`의 hook·MCP·추론 강도·`codex queue` 알림(공유 데몬·linked worktree 포함)과 `hooks/list`의 이름·신뢰를 확인. 실제 역할 세션의 새 문구·인계·다시 울림·규칙 변경 알림, Desktop 상태 표시, 실제 `amq`와의 대체 표식 교차는 **미검증** |
| 0.11.0: 여러 수신자 todo와 수신자별 판정·부분 배달 결과, AMQ 닫는 label, 열린 요청의 머문 시간·`--stale`·`--settle`·`--follow-up`, 세션 문맥의 답할 요청 수, 다음 단계로 잇는 작업 흐름, `orai trace`, doctor의 `hook.codex`·`guide.<역할>`, user 메일함 데스크톱 알림 | fake·fixture 테스트 통과(macOS·Ubuntu CI). macOS에서 실제 Codex 0.177.3의 `hooks/list`가 Orai hook을 trusted로 답하는 것, 임시 프로젝트에서 빌드한 `orai doctor`·`status`·`trace`를 확인. 실제 역할 세션의 알린 기록·데스크톱 알림 표시, untrusted·modified 응답, 실제 `amq`와의 label·표식·타이머 교차, Linux `notify-send`는 **미검증**(#119) |
| 0.10.1: 열린 요청 판정(형식 없는 todo의 상태 줄, 진행 상태 표시, 수신자별 닫힘), `inbox --close` 일괄·조건 정리, 일시정지 역할 표시, status 작업 요약, 보낼 때 크기 검사 | fake·fixture 테스트 통과(Linux 컨테이너, CI). 실제 SIGSTOP 프로세스 판정은 Linux에서 확인. 실제 역할 메일함의 지난 요청 정리, 실제 Ctrl+Z 역할의 표시, macOS 실행은 **미검증** |
| 0.10.0: 대화형 setup·백업 되돌리기·버전 흔적, 역할마다 알림 채널 하나·알린 기록, passive 수락 회신, `inbox --open`, `todo --batch`, status 작업 항목, 고정 hook 명령 | fake·fixture 테스트 통과. 대화형 setup은 맥의 실제 pty·임시 HOME에서 한 번 확인, passive는 실제 amq 0.209.0과 교차 확인. 실제 Claude 두 대화의 채널 대기·이어받기, Codex hook 신뢰가 한 번만 묻는지, 실제 `mise use --pin`은 **미검증** |
| Codex↔Claude 실제 요청·회신, 종료 후 동일 대화 복구 | macOS에서 확인 (실제 업무에 사용 중, 여러 Mac) |
| Linux | 프리뷰. 코어 테스트는 CI(Ubuntu)에서 돈다 |

확인한 도구 버전은 [호환성](docs/compatibility.md)에, 날짜별 검증 기록은 [이력](docs/history.md#검증-기록)에 있다.

## 문서

| 문서 | 내용 |
|---|---|
| [docs/architecture.md](docs/architecture.md) | 책임 경계, 식별·상태 모델, 세션·알림·연동 흐름, 진단 모델 |
| [install.md](install.md) | 에이전트에게 설치를 맡길 때의 절차(목표, 완료 조건, 멈출 곳, 확인받을 곳) |
| [docs/cli.md](docs/cli.md) | 모든 명령의 `--help` 원문(명령 표에서 생성) |
| [docs/operations.md](docs/operations.md) | 설치, 버전 올리기와 마이그레이션, 초기화, 실행·중지, 진단, shelf·OpenSpec·CodeGraph 운영, 복구, 검증 |
| [docs/compatibility.md](docs/compatibility.md) | 지원 플랫폼, 도구 버전·capability·설치 출처, 라이선스 |
| [docs/history.md](docs/history.md) | Pockets 추출 원천, 알려진 장애, 변환 내역, 검증 기록 |
| [docs/release.md](docs/release.md) | 배포 단계, 버전 정책, 릴리스 점검 |
| [AGENTS.md](AGENTS.md) | 이 저장소에서 일하는 에이전트를 위한 개발 지침 |

## 참고한 저장소

| 저장소 | 관계 |
|---|---|
| [avivsinai/agent-message-queue](https://github.com/avivsinai/agent-message-queue) | AMQ. 메일함 디스크 형식(schema 1)을 맞추고 교차 호환을 테스트한다 |
| [Fission-AI/OpenSpec](https://github.com/Fission-AI/OpenSpec) | 스펙 계층과 단계 스킬, lifecycle 확장점 |
| [colbymchenry/codegraph](https://github.com/colbymchenry/codegraph) | 코드 그래프 엔진. `orai code`와 `codegraph` MCP |
| [tobi/qmd](https://github.com/tobi/qmd) | 선택형 의미 검색 엔진(`engine = "qmd"`) |
| [dhha22/wikimap](https://github.com/dhha22/wikimap) | 내장 키워드 검색의 랭킹 방식(절 단위 결과, IDF, 제목 가중치, 한글 꼬리 자르기)을 Go로 옮겨 왔다(MIT) |
| [openai/codex](https://github.com/openai/codex) | 역할 세션 provider(Codex CLI) |
| [anthropics/claude-code](https://github.com/anthropics/claude-code) | 역할 세션 provider(Claude Code) |
| [jdx/mise](https://github.com/jdx/mise) | 설치·올리기와 개발 작업 |
| [BurntSushi/toml](https://github.com/BurntSushi/toml), [fsnotify/fsnotify](https://github.com/fsnotify/fsnotify) | Go 의존성(설정 파싱, 메일함 변경 감시) |

## 라이선스

[MIT](LICENSE) © 2026 oXpace

Orai는 Codex CLI, Claude Code, QMD, CodeGraph, OpenSpec을 번들하거나 재배포하지 않는다. 사용자가 설치한 실행 파일을 별도 프로세스로 호출할 뿐이다. wikimap(MIT)에서는 랭킹 방식만 Go로 다시 구현했다. 각 도구의 라이선스와 약관(Claude Code는 Anthropic 상용 약관)은 사용자에게 그대로 적용된다.
