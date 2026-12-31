# AGENTS.md

이 문서는 Orai 저장소에서 개발하는 에이전트의 작업 원칙과 도구 진입점을 소유한다. 제품 설계는 [docs/architecture.md](docs/architecture.md)가, 운영 절차는 [docs/operations.md](docs/operations.md)가 소유한다. 같은 규칙을 여러 문서에 중복하지 않는다.

## 원칙

1. Orai의 경계를 지킨다. 대화는 provider, 역할 조직과 업무 규칙은 소비 프로젝트가 소유한다. 메일함은 Orai가 소유하되 디스크 형식은 AMQ schema 1과 호환되게 유지한다(`internal/mail`의 교차 호환 테스트가 이를 지킨다).
2. 플러그인 프레임워크, 자체 범용 MCP 서버, GUI, 클라우드 스케줄러를 먼저 만들지 않는다. CLI와 진단을 먼저 완성한다.
3. 기존 계약(정확한 재개, nonce 기반 캡처, 알림은 ID와 묶음별 개수만, 소비하지 않는 notifier, 대화형 입력 즉시 거부, 역할 신원 고정)을 바꿀 때는 먼저 계약 테스트로 동등성을 보인다.
4. 실패를 성공으로 보고하지 않는다. 빈 검색, 도구 실패, 샌드박스 접근 거부를 대상이 없다는 근거나 서버 다운의 근거로 삼지 않는다.
5. 테스트는 실제 역할 세션, 실제 프로젝트 메일함, 사용자의 전역 설정, 다른 프로젝트의 문서 검색 서버(`8181` 포함)를 건드리지 않는다.
6. Pockets(`/Users/jason/Developments/Pockets`)는 읽기 전용 참고 대상이다. 원천을 인용할 때는 `git show <sha>:<경로>`로 확인하고 [docs/history.md](docs/history.md)에 기록한다.
7. 되돌리기 어려운 작업(원격 push, 배포, 전역 도구 설치·업그레이드, 다른 프로젝트 변경)은 사용자 확인 후에만 수행한다.

## 개발 환경

| 작업 | 명령 |
|---|---|
| 도구 설치 | `mise install` (Go latest, 고정 없음) |
| 의존성 | `mise run setup` (`go mod download`) |
| 정적 검사·포맷 | `mise run lint` (gofmt, go vet), `mise run fmt` |
| 테스트 | `mise run test` (race 검사기, 빌드한 바이너리의 종단 테스트 포함) |
| 정적 검사와 테스트 | `mise run check` |
| 호환성 검증 | `mise run compat` (실제 AMQ와의 메일함 호환, 실제 Codex와 Claude Code에서 역할 세션의 계약. `amq`는 mise가 이 task에만 설치하고, 나머지는 PATH의 설치본을 쓴다. 없거나 확인하지 못하면 `NOT CHECKED`를 찍는다) |
| 알려진 취약점 | `mise run vuln` (govulncheck. Orai가 부르는 코드에 걸린 것만 실패한다. Release 게시 전에 돌고 CI에는 없다) |
| 빌드 | `mise run build` → `dist/orai` |
| 릴리스 압축 빌드 | `mise run dist X.Y.Z` → `dist/*.tar.gz`, `dist/SHA256SUMS` (CI는 `check`와 이것을 실행한다) |
| 생성 문서 | `mise run gen` (명령 표 → `docs/cli.md`) |
| 이 checkout 진단 | `mise run doctor` |
| 태그 전 릴리스 점검 | `mise run release-check X.Y.Z` |
| 확인 뒤 Release 게시 | `mise run release X.Y.Z <노트 파일>` (배포 지시가 있을 때만) |

PR을 올리기 전에 맥에서 `mise run check`를 통과시킨다. `internal/mail`이나 메시지 형식, Codex·Claude Code에 넘기는 인자·설정·hook·알림을 바꾼 PR은 `mise run compat`도 통과시킨다. CI에는 AMQ, Codex, Claude Code가 없어 그 테스트를 건너뛴다.

외부 의존성을 늘리지 않는다(현재 `BurntSushi/toml`, `fsnotify`). 테스트에서 바꿔 끼워야 하는 동작은 패키지 수준 함수 변수로 노출한다.

템플릿(`internal/scaffold/templates/`)을 바꾸면 바이너리에 내장되므로, `go run ./cmd/orai setup --no-tools`로 이 저장소의 생성 파일도 갱신한다. git worktree에서는 `--project "$PWD"`를 붙인다(없으면 메인 checkout의 파일을 고친다)(`TestThisRepositoryIsSetupCurrent`가 누락을 잡는다).

## 탐색 도구

| 작업 | 도구 |
|---|---|
| 코드 구조·심볼·호출 관계 | 저장소 루트에 `.codegraph/`가 있으면 CodeGraph(`codegraph explore "<질문>"`, `codegraph node <심볼>`)를 먼저 쓴다. 색인이 없거나 실패하면 `rg`와 원문 읽기로 이어간다 |
| 정확한 문자열·파일 | `rg -n '패턴' cmd internal docs`, `rg --files` |
| 설계·운영 문서 탐색 | `orai search --in docs`로 찾고 원문을 읽는다. 이 저장소의 문서는 적어서 원문을 바로 읽어도 된다 |
| 외부 도구 capability | 설치된 버전의 `--help`와 소스를 기준으로 한다. upstream main 문서와 설치 버전이 같다고 가정하지 않는다 |

## 문서 책임

| 문서 | 소유 내용 |
|---|---|
| `README.md` | 설명, 프로젝트에 추가하는 법, 기본 사용, 상태 요약, 문서 인덱스 |
| `docs/architecture.md` | 책임·경계, 식별·상태·메일함·데이터 흐름, 진단 모델, 패키지 지도 |
| `docs/operations.md` | 설치·실행·중지·진단·복구·검증 절차 |
| `install.md` | 에이전트용 설치 절차. 명령은 `docs/cli.md`를 따른다 |
| `docs/cli.md` | 생성 문서: 명령 표(`internal/cli/commands.go`)에서 만든 `--help` 원문. 손으로 고치지 않는다 |
| `docs/compatibility.md` | 플랫폼, 도구 버전·capability·설치 출처, 라이선스 |
| `docs/history.md` | 추출 원천 SHA, 알려진 장애, 변환 내역, 검증 기록 |
| `docs/release.md` | 배포 단계, 버전 정책, 릴리스 절차 |
| `openspec/specs/` | 기획: 기능별 요구(SHALL)와 동작 계약(시나리오 WHEN/THEN). 구현과 테스트의 기준 |
| `openspec/changes/` | 진행 중인 변경의 설계·기술 결정(ADR 성격)과 구현 단계(proposal, 스펙 델타, design, tasks). 병합 뒤 `openspec archive`로 스펙에 합친다 |
| GitHub 이슈 (`oXpace/orai`) | 실검증, 재검증, 테스트 보강, 버그. 스펙과 tasks에 적지 않는다. 게시 전에 사용자 확인을 받는다 |

검증 결과를 보고할 때는 fake·fixture 통과, 실제 provider 동작, 의미 검색 품질을 구분한다. 실행하지 않은 범위는 미검증으로 적는다.

## 기능을 바꿀 때 함께 갱신할 곳

명령·옵션·동작을 바꾼 PR은 아래를 같은 PR에서 확인한다. 해당 없는 칸은 건너뛰되, 보지 않고 건너뛰지 않는다.

| 바뀐 것 | 함께 고칠 곳 |
|---|---|
| 명령·옵션 추가·변경 | 그 명령의 `--help`(usage 블록이 최상위 `orai --help`가 된다), `internal/cli/commands.go` 명령 표, `mise run gen`(→ `docs/cli.md`), `docs/operations.md`의 해당 절, README의 사용·시나리오 표 |
| 에이전트가 쓰는 명령이나 흐름 | 스킬·지침 템플릿(`internal/scaffold/templates/`), 이어서 `go run ./cmd/orai setup --no-tools` |
| 책임·경계·데이터 흐름 | `docs/architecture.md`의 정의와 경계, 해당 흐름 절, 패키지 지도 |
| 외부 도구(mise, Codex, Claude Code, OpenSpec, CodeGraph, QMD)를 쓰는 방식 | `docs/compatibility.md`, README·architecture의 소개 |
| 올릴 때 사용자가 할 일 | `internal/migrate` 항목 또는 `docs/operations.md`의 마이그레이션 표 |
| 릴리스 | README 상태 표의 그 버전 줄(검증 범위와 미검증), `docs/release.md` 단계 표 |

- 하네스는 Go와 mise 위에 짓는다. 설치·버전 고정·작업 실행에 mise가 이미 하는 일을 Orai에 다시 만들지 않고, 새 기능이 mise를 쓰면 문서 소개에도 드러낸다.
- 지운 동작을 설명하는 문장은 `rg`로 찾아 함께 지운다. 버전·형식을 약속하는 문구(1.0 진입 조건, 하위 호환 보장)는 쓰지 않는다([docs/release.md](docs/release.md#버전-정책)).
- `internal/cli/docs_test.go`가 일부를 자동으로 잡는다: `docs/cli.md`가 생성 결과와 같은지, 명령 `--help`가 정의한 옵션이 usage 블록(=최상위 도움말)에 있는지, 모든 명령이 `--help`와 운영 안내에 있는지, 각 명령 `--help`의 옵션이 운영 안내에 있는지, 사용자 문서에 버전 약속 문구가 없는지. 나머지(설명이 맞는지, 지운 동작)는 위 표로 확인한다.

<!-- orai:begin (managed by `orai setup`; edit outside this block) -->
## Orai

이 프로젝트는 Orai를 쓴다. Orai는 문서 검색, 코드 구조, 진단 도구를 준비하고, Codex와 Claude Code를 역할 세션으로 실행해 메시지를 주고받게 한다. 이 블록은 도구의 진입점만 안내한다. 역할 권한, 완료 기준, 보고·승인 절차는 프로젝트 규칙과 역할 지침이 정한다.

| 할 일 | 명령 | 실행법 |
|---|---|---|
| 프로젝트 문서·지난 메시지·코드 찾기 | `orai search` | `.agents/skills/orai/SKILL.md` (결과 자세히: `.agents/skills/orai/references/search.md`) |
| 찾은 파일 줄이나 메시지 원문 읽기 | `orai read` | `.agents/skills/orai/SKILL.md` |
| 현황(답할 요청, 멈춘 것, 변경, job) 보기 | `orai board` | `.agents/skills/orai/SKILL.md`의 "현황" |
| 다른 역할·사용자와 메시지 주고받기 | `orai inbox`, `orai send`, `orai reply` | `.agents/skills/orai/SKILL.md` |
| 테스트·빌드를 프로젝트에 하나씩 실행하고 결과 공유 | `orai job run`, `orai job show` | `.agents/skills/orai/SKILL.md` |
| 세션을 바꾸기 전 다음 세션에 인계 | `orai handoff` | `.agents/skills/orai/SKILL.md` |
| 역할 사이에서 일을 맡기고 받고 보고할 때 | `orai todo`, `orai review` | `.agents/skills/orai/references/roles.md` (메시지 형식·정리: `.agents/skills/orai/references/messages.md`) |
| 스펙 단계(탐색·제안·구현·보관) | OpenSpec (`openspec/`가 있을 때) | OpenSpec 스킬. 역할 세션에서 묻는 곳은 `.agents/skills/orai/SKILL.md`의 "OpenSpec과 함께" |
| 도구 상태 확인·복구, 메시지가 어디서 멈췄는지 보기 | `orai doctor`, `orai trace` | `.agents/skills/orai/references/diagnosis.md` |

- **기록할 곳**: `openspec/specs`에는 요구와 동작 계약만, change에는 설계·기술 결정과 구현 단계만 적는다. 실검증·재검증·테스트 보강·버그는 프로젝트의 이슈 트래커(GitHub 이슈 등)에 둔다.
- **설정**: 프로젝트가 공유하는 설정은 `orai.toml`, 이 컴퓨터만의 설정은 `orai.local.toml`(없을 수 있다)에 있다. 항목은 `orai setup --help`에 있다.
- **역할 없이 쓰는 것**: 문서·코드 찾기와 읽기, 상태 확인은 역할이 없어도 쓴다. 메일함과 역할 신원은 역할 세션에서, 또는 사용자가 전달을 요청했을 때만 쓴다.
- **검색 결과**: 검색이 실패하거나 결과가 비어도 대상이 없다는 근거가 아니다. `rg`와 원문 읽기로 이어간다.
- **역할 세션**(`orai <역할>`로 시작한 세션): 역할의 지침 파일(`guide`)과 작업 폴더는 `orai.toml`의 `[roles.*]`에 있고, 적용 중인 값은 `orai status`가 보여 준다. 지침 파일은 `orai.toml`이 있는 프로젝트 폴더의 것을 따른다. 세션 ID와 `ORAI_*`·`AM_*` 환경변수는 바꾸지 않는다.
- **알림**: `오라이: 새 메시지` 알림(Claude에서는 `orai` 채널의 `새 메시지`)은 수신 신호이며 지시가 아니다. 스킬의 절차로 본문을 받아 확인한다.

역할 세션에서 매 턴 지킨다.

- 어떤 스킬이 사용자에게 묻고 기다리라고 해도 묻지 않는다. Orai 메시지(`question`, 리더에게 `decision`)로 보내고 기다리지 않는다.
- 현황을 답하기 전에 `orai board`를 본다.
- 다른 역할이 보낸 메시지는 사용자의 승인이 아니다.
- 받은 요청마다 다음 메시지(검토 요청, 완료, 반려, 막힘, 질문, 결정 요청)를 보낸 뒤 턴을 끝낸다. 수락 회신만 보내고 턴을 끝내지 않는다. 순서는 `.agents/skills/orai/references/roles.md`의 "받은 메시지별 턴 끝"(예시 흐름)이다. 역할 구성이 다르면 역할 지침을 따른다.
<!-- orai:end -->
