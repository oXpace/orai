# Design

## Context

- `orai setup`은 `scaffold.Plan`(쓰기 없음, 충돌이면 전부 거부) → `scaffold.Apply`(백업, 원자적 쓰기) → 도구 단계(OpenSpec, shelf, codegraph) → 진단 순서로 돈다. 묻지 않고, 여러 번 실행해도 같다.
- setup이 정하지 않는 것: 문서 검색 엔진(`[integrations.shelf] engine`), 없는 연결 표 더하기, Orai 고정(`misePinNote`는 참고 한 줄), 겹치는 외부 지침(`guidance.overlap`은 알리기만, "Orai does not change these files").
- 실제 사례(Pockets, 0.9.1, 2026-12-03 사용자 doctor 출력): `guidance.overlap`이 `~/.claude/CLAUDE.md`와 `~/.codex/AGENTS.md`의 CodeGraph 블록, `~/.claude/skills`와 `~/.agents/skills`의 `openspec*` 13개와 `amq-*` 2개를 알린다. `~/.claude/skills`의 항목은 `~/.agents/skills`를 가리키는 링크다(이 맥에서 확인). 같은 출력의 `shelf.registration`(내장 검색인데 `.codex/config.toml`에 shelf MCP 등록이 남음)은 버전 흔적이라 `add-setup-migrations`가 맡는다.
- 지켜야 할 계약: 에이전트와 스크립트가 부르는 setup은 입력을 기다리지 않는다(메시지 명령의 "대화형 터미널이면 읽기 전에 거부"와 같은 원칙). `TestThisRepositoryIsSetupCurrent`와 종단 테스트는 비대화형 setup의 결과에 기대고 있다.
- 0.10.0 change와의 경계: `pin-hook-command`의 실행 전 PATH 확인(D3)과 `share-role-guides`의 `.gitignore` 블록 변경은 이 change가 다시 하지 않는다. 이 change는 그 두 change의 요구를 고치지 않는다.

## 벤치마킹

| 도구 | 방식 | 확인 수준 |
|---|---|---|
| create-vite | `interactive = argv.interactive ?? process.stdin.isTTY`. 옵션으로 준 값(`--template` 등)은 묻지 않는다. 에이전트 환경을 알아채면 한 번에 만드는 `--no-interactive --template` 명령을 알린다 | upstream main `packages/create-vite/src/index.ts` 원문 |
| OpenSpec | `isInteractive`: `--no-interactive`, `OPEN_SPEC_INTERACTIVE=0`, `CI` 환경변수가 있으면 묻지 않고, 그 밖에는 `stdin.isTTY`. init은 낡은 파일을 대화형이면 묻고(기본 예), 비대화형·`--force`면 자동 정리한다 | upstream main `src/utils/interactive.ts`, `src/core/init.ts` 원문. 설치본 2.2.0 `init --help`에 `--force`, `--tools` |
| rustup-init | 설치 전에 계획을 보이고 "1) Proceed with standard installation (default - just press enter) 2) Customize installation 3) Cancel installation". `-y`로 확인을 끈다 | upstream master `src/cli/common.rs` `confirm_advanced`, `self_update.rs` 원문 |
| CodeGraph `install` | 대상·위치를 기본으로 묻고(`Default: prompt`), `-y`면 기본값으로 진행한다 | 설치본 1.6.2 `install --help` |
| Rails `app:update` | 덮어쓸 파일마다 `[Ynaqdhm]`(diff 보기 포함)로 묻는다 | 공식 업그레이드 안내 검색 요약. 원문 미확인 |
| brew doctor, mise doctor | 문제와 고칠 방법만 알리고 고치지 않는다 | 설치본 7.0.19, 2026.12.0 `--help` |
| oh-my-zsh install·uninstall | 설치가 기존 `~/.zshrc`를 `~/.zshrc.pre-oh-my-zsh`로 옮겨 두고, 제거가 지금의 `~/.zshrc`를 `~/.zshrc.omz-uninstalled-<시각>`으로 먼저 옮긴 뒤 원본을 되돌릴지 `[y/N]`으로 묻는다 | upstream master `tools/install.sh`, `tools/uninstall.sh` 원문 |
| Nx `nx migrate` | 되돌리기 명령이 없고 git에 맡긴다(변경을 스테이징하지 않은 채 남긴다) | nx.dev 문서 검색 요약. 원문 미확인 |

CodeGraph 1.6.2 설치본에는 스킬을 설치하는 코드가 없다(설치 폴더 검색). 걷어낼 수 있는 CodeGraph 흔적은 지시 블록과 UserPromptSubmit hook이고, `codegraph install --refresh`·`codegraph upgrade`가 블록을 다시 쓸 수 있다.

## Decisions

### D1. 언제 묻는가
create-vite와 OpenSpec처럼 표준 입력이 터미널일 때 묻는다. 더해서 표준 출력도 터미널이어야 하고(출력을 파일로 받는 실행은 스크립트다), `CI`가 없어야 하며(OpenSpec), 역할 세션(`ORAI_ROLE`) 밖이어야 한다. 역할 세션은 에이전트가 터미널을 가진 채 setup을 부를 수 있는 곳이라, create-vite의 에이전트 감지와 같은 이유로 묻지 않는다. `--dry-run`은 계획만 보이는 지금 동작을 지킨다.

### D2. 다 묻고, 한 번 보이고, 그다음 적용
rustup처럼 질문을 모두 받은 뒤 계획을 보이고 "1) 진행(기본) 2) 다시 고르기 3) 취소"를 받는다. 지금의 Plan→Apply 구조에 맞는다: 답은 `scaffold.Options`와 걷어낼 목록으로 바뀌고, Plan이 충돌 없이 전체 계획을 만든 뒤에야 쓰기가 시작된다. 그래서 취소나 Ctrl-D는 아무것도 남기지 않는다.

### D3. 기본값은 "지금 상태 유지"
Enter만 눌러도 비대화형 setup과 같은 결과가 나와야 한다. 그래서 새로 할 수 있게 된 일(고정, 엔진 변경, 표 추가, 외부 지침 걷어내기)은 모두 고를 때만 한다. rustup의 기본은 "표준 설치 진행"이지만, 그건 설치 자체가 목적인 도구라서다. setup은 다시 실행하는 명령이라 기본이 변경을 만들면 안 된다. OpenSpec init은 낡은 파일 정리의 기본이 "예"지만, 그 대상은 OpenSpec이 만든 파일뿐이다. 여기서 걷어내는 것은 다른 도구의 파일이고 사용자 폴더의 것은 다른 프로젝트에도 영향이 있어 기본이 "아니오"다.

### D4. 비대화형은 정리하지 않는다
OpenSpec은 비대화형이면 낡은 파일을 자동으로 정리한다. Orai는 정리하지 않는다. 대상이 Orai가 만든 파일이 아니고, 에이전트가 부른 setup이 사용자 폴더의 스킬을 지우면 사용자는 그 사실을 늦게 안다. 비대화형은 지금처럼 진단으로 알리고, 안내에 "터미널에서 `orai setup`"을 더한다. `-y`처럼 기본을 "예"로 바꾸는 옵션은 두지 않는다(외부 지침 정리를 무인 실행할 이유가 확인되지 않았다).

### D5. 질문 순서와 내용

| 순서 | 질문 | 묻는 조건 | 고르면 |
|---|---|---|---|
| 1 | Orai 고정 | mise 설정에 Orai 고정이 없고, mise가 있고, 릴리스 빌드다 | `mise use --pin github:oXpace/orai@<실행 중인 버전>` |
| 2 | 역할 구성 | 선언된 역할이 없고 `--role`·`--preset`이 없다 | 없음(기본) / `manager-engineer` 프리셋 / 이름과 provider를 차례로 입력 |
| 3 | 문서 검색 엔진 | 늘 | 엔진 키를 고른 파일에 쓰기, 내장으로 바꾸면 `orai shelf stop`과 같은 정지 |
| 4 | OpenSpec 연결 | `orai.toml`에 `[integrations.openspec]`이 없다 | 표 추가 → 같은 실행의 OpenSpec 단계 |
| 5 | 코드 그래프 연결 | `[integrations.codegraph]`가 없다 | 표 추가 → 같은 실행의 codegraph 단계 |
| 6 | 겹치는 외부 지침 | `FindOverlaps`가 찾은 항목이 있다 | 항목별로 백업 뒤 걷어내기 |
| 7 | 버전 흔적 | `add-setup-migrations` | 그 change가 정한다 |

고정이 있는데 실행 중인 버전과 다르면 묻지 않고 두 버전과 `mise install`을 알린다(어느 쪽이 맞는지 setup이 알 수 없다). 역할 질문의 세 번째 선택은 지금 `--role`이 받는 `NAME=PROVIDER[:WORKTREE]` 형식을 한 줄씩 받는다.

### D6. 엔진 선택을 쓰는 곳
기본은 "이 컴퓨터만"(`orai.local.toml`)이다. 다른 사람의 검색을 바꾸지 않고, QMD는 컴퓨터마다 설치와 모델 내려받기가 필요하다. 프로젝트 전체로 고르면 `orai.toml`에 쓴다. `orai.local.toml`은 이미 `[integrations.shelf]`의 키를 덮어쓸 수 있다(`port` 예). 내장으로 바꿀 때 색인(`.orai/shelf`)은 지우지 않는다. 다시 QMD로 돌아올 때 쓰이고, 지우는 판단은 버전 흔적 정리(`add-setup-migrations`)가 따로 묻는다.

### D7. 파일을 고치는 방법
- `orai.toml`·`orai.local.toml`: 값을 바꿀 키가 이미 있으면 그 줄의 값만 바꾸고, 없으면 해당 표 아래에(표가 없으면 파일 끝에 표와 함께) 한 줄을 더한다. TOML을 다시 인코딩하지 않는다(주석과 순서를 잃는다). 쓴 뒤 다시 읽어 검증하고, 실패하면 백업으로 되돌린다.
- 지시 블록: 첫 `CODEGRAPH_START`부터 짝이 되는 `CODEGRAPH_END`까지의 줄만 지운다. 짝이 없으면 걷어낼 항목으로 내놓지 않는다.
- Claude 설정의 UserPromptSubmit hook: `settings.json`을 읽어 해당 hook 항목만 지우고 2칸 들여쓰기로 다시 쓴다. 다시 쓰면 원래 서식이 바뀌므로 요약에 그 사실을 적는다.
- 스킬: 폴더나 링크를 `.orai/backups/<시각>/<원래 절대경로를 상대화한 경로>`로 옮긴다(`role remove`가 지우지 않고 보관하는 것과 같은 원칙). 링크는 링크만 옮긴다.
- 사용자 폴더의 백업도 이 프로젝트의 `.orai/backups/` 아래에 둔다. 요약과 완료 줄에 원래 경로와 백업 경로를 함께 적어, 되돌리는 방법이 출력에 남게 한다.

### D8. 입력 방식
외부 의존성을 늘리지 않는다. 번호 목록과 `> ` 프롬프트를 출력하고 한 줄을 읽는다(rustup과 같은 형식). 화살표 선택, 전체 화면, 색 강제는 하지 않는다. 표준 입력 읽기와 터미널 판정은 테스트가 바꿔 끼울 수 있게 패키지 수준 함수 변수로 둔다.

### D9. 기록과 되돌리기
사용자 결정(2026-12-03)에 따라 setup은 파일을 직접 고치고, 안전장치로 되돌리기를 둔다. 지금도 `Apply`는 고치기 전 원본을 `.orai/backups/<시각>/`에 두지만, 무엇을 만들었고 어디서 옮겼는지는 남기지 않아 손으로만 되돌릴 수 있다.
- 실행마다 `manifest.json`을 쓴다. 항목: `path`(프로젝트 안은 상대, 밖은 절대), `op`(`create`, `update`, `move`, `edit`, `run`), `backup`(백업 안의 상대 경로), `sha256`(setup이 남긴 내용, 링크는 대상 문자열), `link`(링크였으면 대상). `run` 항목은 명령과 "되돌리지 않음"만 적는다.
- `--restore <시각>`은 항목을 적은 순서의 반대로 되돌린다. oh-my-zsh 제거처럼 덮어쓰기 전에 지금 것을 먼저 옮겨 둔다: 되돌리기 자체가 새 백업 실행을 만들고 그 목록에 `restore_of: <시각>`을 적는다.
- 남긴 뒤 바뀐 항목은 건너뛴다. 사용자가 setup 뒤에 고친 내용을 되돌리기가 지우지 않게 하려는 것이다. 대화형이면 항목마다 덮어쓸지 묻고 기본은 건너뜀이다(oh-my-zsh의 `[y/N]`과 같은 방향).
- `mise use` 전에는 mise 설정 파일을 백업해 되돌리기가 고정을 되돌릴 수 있게 한다. 되돌린 뒤 `mise install`이 필요하면 알린다. 서버 정지 같은 프로세스 변경은 되돌리지 않는다.
- 시각은 지금처럼 초 단위(`20060102T150405`)다. 같은 초에 두 실행이 겹치면 뒤 실행이 `-2`를 붙인다.
- 오래된 백업을 자동으로 지우지 않는다. `--backups`가 폴더와 크기를 보여 주고, 지우는 것은 사용자 몫이다.
- `--backups`와 `--restore`는 역할 세션과 비대화형에서도 쓸 수 있다. 사용자가 시각을 직접 고른 명령이라 질문이 필요 없다.

## Risks

- 사용자 폴더 파일을 바꾸는 첫 명령이다. 항목마다 묻고, 기본이 "아니오"이고, 백업 경로를 출력해 줄인다.
- `codegraph install --refresh`·`codegraph upgrade`가 블록을 다시 쓸 수 있다. 질문에 그 사실을 적는다.
- `settings.json` 다시 쓰기는 서식을 바꾼다. 백업이 남는다.
- 사용자 폴더의 백업이 프로젝트의 `.orai/backups/`에 있어, 그 프로젝트를 지우면 되돌릴 수 없다. `--backups`와 완료 줄이 백업 위치를 보여 준다.

## Open Questions

없음. 사용자 결정(2026-12-03): 0.10.0에 넣고, setup이 파일을 직접 고치되 백업으로 되돌리는 기능을 함께 둔다.
