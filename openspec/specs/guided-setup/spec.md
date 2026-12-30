# guided-setup Specification

## Purpose

사람이 터미널에서 실행한 `orai setup`이 Orai 고정, 역할, 문서 검색 엔진, OpenSpec·CodeGraph 연동, 겹치는 외부 지침, 예전 버전의 흔적을 하나씩 묻고, 고른 것만 바꾼 뒤 그 실행을 기록해 되돌릴 수 있게 한다. 에이전트·CI·역할 세션처럼 묻지 않는 실행은 대화형 기능이 없던 때와 같게 동작한다.

## Requirements

### Requirement: 터미널에서만 묻는다
`orai setup`은 표준 입력과 표준 출력이 모두 대화형 터미널이고, `CI` 환경변수가 없고, 역할 세션 밖(`ORAI_ROLE`이 없음)이고, `--dry-run`과 `--no-interactive`가 없을 때만 질문해야 한다(SHALL). 그 밖에는 질문을 출력하지 않고 입력을 읽지 않으며, 모든 질문의 기본값으로 같은 흐름을 적용해야 한다(MUST). `--dry-run`은 바뀔 파일만 보인다. `--interactive`는 조건과 상관없이 질문하게 하되, 표준 입력이 터미널이 아니면 입력을 읽기 전에 종료 코드 2로 거부해야 한다(MUST).

#### Scenario: 에이전트가 실행한 setup
- **GIVEN** 표준 입력이 터미널이 아니다
- **WHEN** `orai setup`을 실행한다
- **THEN** 질문을 출력하지 않고 입력을 읽지 않으며, 대화형에서 모든 질문에 Enter를 누른 것과 같은 파일이 된다

#### Scenario: 역할 세션 안의 터미널
- **GIVEN** `ORAI_ROLE`이 있는 환경의 터미널
- **WHEN** `orai setup`을 실행한다
- **THEN** 질문하지 않는다

#### Scenario: 터미널 없이 강제
- **GIVEN** 표준 입력이 파이프다
- **WHEN** `orai setup --interactive`를 실행한다
- **THEN** 종료 코드 2로 끝나고 아무것도 바꾸지 않는다

### Requirement: 다 물은 뒤 한 번 확인하고 적용한다
대화형 setup은 모든 질문에 답을 받은 뒤 적용할 변경 전체(파일, 실행할 명령, 걷어낼 항목과 백업 위치)를 보여 주고, 진행·다시 고르기·취소 중 하나를 받아야 한다(SHALL). 진행을 고르기 전에는 아무것도 바꾸지 않아야 하고(MUST), 취소나 입력 끝(EOF)은 아무것도 바꾸지 않고 종료 코드 1로 끝나야 한다(MUST).

#### Scenario: 요약에서 취소
- **WHEN** 모든 질문에 답한 뒤 요약에서 취소를 고른다
- **THEN** 어떤 파일도 바뀌지 않고 실행된 명령도 없다

#### Scenario: 질문 중 입력이 끝난다
- **WHEN** 두 번째 질문에서 Ctrl-D를 누른다
- **THEN** 아무것도 바꾸지 않고 종료 코드 1로 끝난다

### Requirement: 기본값은 지금 상태 유지다
각 질문은 번호 붙은 선택지와 기본값을 보여 주고, 빈 입력(Enter)은 기본값으로 받아야 한다(SHALL). 기본값은 추천 변경이어야 한다(MUST): Orai를 `mise.toml`에 더함, 없는 연동 표를 더함, 프로젝트 안의 겹치는 지침을 걷어냄, 예전 흔적을 적용함. 역할 구성과 검색 엔진의 기본은 지금대로이고, 사용자 폴더의 항목은 다른 프로젝트에 영향이 있어 기본이 남기기다. 모든 질문과 요약에 Enter만 누른 결과는 비대화형 setup과 같아야 한다(MUST). 알 수 없는 입력에는 같은 질문을 다시 해야 한다(SHALL).

#### Scenario: Enter만 누른다
- **GIVEN** 같은 프로젝트의 두 복사본
- **WHEN** 하나는 대화형에서 모든 질문에 Enter를, 다른 하나는 비대화형 `orai setup`을 실행한다
- **THEN** 두 복사본의 파일이 같고, 둘 다 Orai를 `mise.toml`에 더했다

#### Scenario: 잘못된 답
- **WHEN** 선택지가 1~3인 질문에 `7`을 입력한다
- **THEN** 같은 질문이 다시 나온다

### Requirement: 옵션으로 준 답은 묻지 않는다
`--role`, `--preset`으로 답이 정해진 질문(역할 구성)은 묻지 않고 그 값을 써야 한다(SHALL).

#### Scenario: 역할을 옵션으로 준다
- **GIVEN** 역할이 선언되지 않은 프로젝트
- **WHEN** 터미널에서 `orai setup --role dev=claude`를 실행한다
- **THEN** 역할 구성 질문이 나오지 않고 요약에 `dev`가 나온다

### Requirement: Orai 고정을 묻는다
프로젝트의 mise 설정에 Orai가 없으면 대화형 setup은 `mise.toml`에 latest로 더할지 물어야 한다(SHALL). 고르면 `mise use github:oXpace/orai`(번호 없음)를 실행하고, mise가 없으면 묻지 않고 설치 안내를 남겨야 한다(MUST). mise 파일이 Orai를 정확한 번호로 고정했으면 묻지 않고 `orai upgrade`가 그 프로젝트를 올리지 않는다는 것과 푸는 명령을 알려야 한다(SHALL). 개발 빌드(버전에 `dev`가 든 것)와 Orai 소스 checkout에서는 묻지 않는다.

#### Scenario: 고정이 없다
- **GIVEN** `mise.toml`에 Orai가 없고 mise가 설치돼 있다
- **WHEN** 대화형 setup에서 더하기를 고르고 진행한다
- **THEN** `mise use github:oXpace/orai`가 한 번 실행된다

#### Scenario: 고정을 고르지 않는다
- **WHEN** 그 질문에 Enter를 누른다
- **THEN** `mise`를 실행하지 않고 안내 참고가 남는다

### Requirement: 문서 검색 엔진을 묻는다
대화형 setup은 지금 쓰이는 엔진(내장 검색 또는 QMD)을 보여 주고 바꿀지 물어야 한다(SHALL). 바꾸면 이 컴퓨터만(`orai.local.toml`)인지 프로젝트 전체(`orai.toml`)인지 묻고, 고른 파일의 `[integrations.shelf]`에 `engine`을 써야 한다(SHALL). QMD로 바꾸면 기존 shelf 단계가 색인과 서버를 준비하고, QMD가 없으면 설치 안내를 남겨야 한다(SHALL). 내장 검색으로 바꾸면 이 프로젝트의 QMD 서버를 멈춰야 하고(SHALL), 색인(`.orai/shelf`)은 남겨 둬야 한다(MUST).

#### Scenario: QMD에서 내장 검색으로
- **GIVEN** `engine = "qmd"`이고 QMD 서버가 떠 있다
- **WHEN** 대화형 setup에서 내장 검색, 이 컴퓨터만을 고르고 진행한다
- **THEN** `orai.local.toml`에 `engine = "builtin"`이 있고, 서버가 멈췄고, `.orai/shelf`는 남아 있고, `orai.toml`의 바이트는 같다

#### Scenario: 엔진을 그대로 둔다
- **WHEN** 엔진 질문에 Enter를 누른다
- **THEN** 두 설정 파일 모두 바뀌지 않는다

### Requirement: OpenSpec과 코드 그래프 연결을 묻는다
`orai.toml`에 `[integrations.openspec]` 또는 `[integrations.codegraph]`가 없으면 대화형 setup은 그 표를 더할지 물어야 한다(SHALL). 더하면 `orai.toml` 끝에 빈 표를 더하고 기존 줄은 바꾸지 않아야 한다(MUST). 있는 표를 지우자고 묻지 않는다.

#### Scenario: 표가 없는 기존 프로젝트
- **GIVEN** `[integrations.openspec]`이 없는 `orai.toml`
- **WHEN** 대화형 setup에서 OpenSpec 연결을 고르고 진행한다
- **THEN** `orai.toml` 끝에 `[integrations.openspec]`이 더해지고 그 위의 줄은 바이트 단위로 같으며, 같은 실행의 OpenSpec 단계가 돈다

### Requirement: 겹치는 외부 지침을 하나씩 묻는다
대화형 setup은 doctor의 `guidance.overlap`이 찾은 항목을 프로젝트 것과 사용자 폴더 것으로 나눠, 항목마다 걷어낼지 물어야 한다(SHALL). 프로젝트 항목의 기본은 걷어냄, 사용자 폴더 항목의 기본은 남김이고, 사용자 폴더 항목은 다른 프로젝트에도 영향이 있음을 질문에 적어야 한다(MUST). 걷어낼 때는 원본을 `.orai/backups/<시각>/`에 먼저 두고, 스킬은 폴더째 옮기고, 지시 블록은 표식 사이만, hook은 그 항목만 지워야 한다(MUST). 스킬이 심볼릭 링크면 링크만 옮기고 가리키는 폴더는 그 폴더의 항목으로 따로 물어야 한다(MUST). 표식 없는 내용과 다른 hook은 바꾸지 않는다.

#### Scenario: 프로젝트의 OpenSpec 스킬
- **GIVEN** 프로젝트에 `.claude/skills/amq-cli`가 있다
- **WHEN** 대화형 setup에서 그 질문에 Enter를 누르고 진행한다
- **THEN** 그 폴더는 `.orai/backups/<시각>/` 아래에 있고 원래 자리에 없다

#### Scenario: 사용자 폴더의 CodeGraph 블록
- **GIVEN** `~/.claude/CLAUDE.md`에 CodeGraph 표식 블록과 그 밖의 손글씨 내용이 있다
- **WHEN** 대화형 setup에서 그 항목을 걷어내고 진행한다
- **THEN** 표식 사이의 줄만 사라지고 나머지 바이트는 같으며, 원본이 백업에 있다

#### Scenario: 다른 폴더를 가리키는 스킬 링크
- **GIVEN** `~/.claude/skills/amq-coop`이 `~/.agents/skills/amq-coop`을 가리키는 링크다
- **WHEN** 대화형 setup에서 `~/.claude/skills`의 항목만 걷어내고 `~/.agents/skills`의 항목은 남긴다
- **THEN** 링크는 백업으로 옮겨지고 `~/.agents/skills/amq-coop`은 그대로다

#### Scenario: 기본은 남긴다
- **WHEN** 사용자 폴더 항목의 질문마다 Enter를 누른다
- **THEN** 사용자 폴더의 파일은 바뀌지 않는다

### Requirement: setup은 바꾼 것을 되돌릴 수 있게 기록한다
`orai setup`(대화형과 비대화형 모두)은 무언가를 바꾼 실행마다 `.orai/backups/<시각>/manifest.json`에 바꾼 항목을 적어야 한다(SHALL). 항목마다 원래 경로, 한 일(만듦, 고침, 옮김, 명령 실행), 원본의 백업 경로(있으면), setup이 남긴 내용의 해시가 있어야 한다(MUST). `mise use`를 실행하기 전에는 프로젝트의 mise 설정 파일을 백업해야 한다(MUST).

#### Scenario: 파일을 고친 실행
- **GIVEN** 생성 표식이 있는 스킬이 예전 버전이다
- **WHEN** `orai setup`을 실행한다
- **THEN** 그 실행의 `manifest.json`에 스킬 경로, 고침, 원본 백업 경로, 새 내용의 해시가 있다

#### Scenario: 바꾼 것이 없는 실행
- **WHEN** 이미 최신인 프로젝트에서 `orai setup`을 실행한다
- **THEN** 새 백업 폴더가 생기지 않는다

### Requirement: 백업 목록을 보여 준다
`orai setup --backups`는 아무것도 바꾸지 않고, 백업 실행을 최근 것부터 시각, 항목 수, 바뀐 경로 요약, 되돌릴 수 있는지와 함께 보여야 한다(SHALL). `manifest.json`이 없는 예전 백업은 되돌릴 수 없다고 표시하고 폴더 경로를 보여야 한다(SHALL).

#### Scenario: 예전 백업이 섞여 있다
- **GIVEN** 0.9로 만든 백업 폴더 하나와 목록이 있는 백업 폴더 하나
- **WHEN** `orai setup --backups`를 실행한다
- **THEN** 두 줄이 나오고, 예전 것은 되돌릴 수 없다는 표시와 폴더 경로가 있다

### Requirement: 백업으로 되돌린다
`orai setup --restore <시각>`은 그 실행의 항목을 거꾸로 되돌려야 한다(SHALL): 고친 파일은 원본으로, 옮긴 것은 원래 자리로 되돌리고, 만든 파일은 지운다. 되돌리기 전에 지금 상태를 새 백업 실행으로 남겨, 되돌리기도 다시 되돌릴 수 있어야 한다(MUST). setup이 남긴 뒤 내용이 바뀐 항목(해시가 다름)이나 원래 자리에 다른 것이 생긴 항목은 건너뛰고 알려야 하며(MUST), 대화형이면 그 항목마다 덮어쓸지 물을 수 있다(MAY, 기본 건너뜀). 실행한 명령(서버 정지 등)은 되돌리지 않고 그 사실을 알려야 한다(SHALL). 건너뛴 항목이 있으면 종료 코드는 1이다. `--dry-run`과 함께면 계획만 보인다.

#### Scenario: 외부 지침 정리를 되돌린다
- **GIVEN** 대화형 setup이 `~/.claude/skills/openspec` 링크를 백업으로 옮겼다
- **WHEN** `orai setup --restore <그 시각>`을 실행한다
- **THEN** 링크가 원래 자리에 같은 대상을 가리키며 돌아오고, 되돌리기 직전 상태가 새 백업 실행으로 남는다

#### Scenario: 그 뒤에 고친 파일
- **GIVEN** setup이 `orai.local.toml`에 `engine`을 쓴 뒤 사용자가 그 파일을 고쳤다
- **WHEN** 비대화형으로 `orai setup --restore <그 시각>`을 실행한다
- **THEN** 그 파일은 그대로이고 건너뛴 이유가 나오며 종료 코드는 1이다

#### Scenario: 없는 시각
- **WHEN** 없는 시각으로 `orai setup --restore`를 실행한다
- **THEN** 종료 코드 2로 끝나고 `orai setup --backups`를 안내한다

### Requirement: setup은 역할 worktree를 만든다
`orai setup`은 대화형·비대화형 모두 자기 작업 폴더가 없는 역할마다 git worktree를 브랜치 `orai/<역할>`로 추가해야 한다(SHALL): 로컬 브랜치가 있으면 그것, 없고 `origin/orai/<역할>`이 있으면 그것을 추적하는 새 브랜치, 둘 다 없으면 HEAD에서 새 브랜치. 첫 커밋 전이면 만들지 않고 알려야 한다(MUST). 추가한 worktree는 백업 실행에 남고, `orai setup --restore`는 변경과 추적 안 된 파일이 없을 때만 지우며 브랜치는 남긴다(SHALL).

#### Scenario: 역할 worktree를 만든다
- **GIVEN** 첫 커밋이 있는 저장소에 `[roles.dev] worktree = ".worktrees/dev"`가 있고 폴더는 없다
- **WHEN** `orai setup`을 실행한다
- **THEN** `.worktrees/dev`가 브랜치 `orai/dev`의 worktree로 생긴다

#### Scenario: 첫 커밋 전
- **GIVEN** 커밋이 없는 새 프로젝트
- **WHEN** `orai setup --role lead=codex --role dev=claude`를 실행한다
- **THEN** worktree는 생기지 않고, 첫 커밋 뒤 `orai setup`이 만든다는 안내가 나온다

#### Scenario: 되돌리기
- **GIVEN** setup이 깨끗한 worktree를 추가했다
- **WHEN** 그 실행을 `orai setup --restore`로 되돌린다
- **THEN** worktree는 사라지고 브랜치 `orai/dev`는 남는다

### Requirement: setup은 역할 mise 환경을 고른다
`orai setup`은 자기 worktree를 가진 역할마다 그 worktree에 `.miserc.local.toml`을 두어 mise 환경 `<역할>`을 고르게 해야 한다(SHALL). 파일에 사용자가 둔 다른 환경은 앞에 남기고 다른 역할 이름은 빼며 역할을 마지막에 둔다. 프로젝트 폴더를 쓰는 역할에는 두지 않는다(MUST). 프로젝트에 mise 설정이 있으면 없는 `mise.<역할>.toml`을 틀로 만든다. `.gitignore`의 Orai 블록에 `/.miserc.local.toml`을 둔다.

#### Scenario: 선택 파일
- **GIVEN** `mise.toml`이 있는 프로젝트의 역할 dev(`.worktrees/dev`)와 lead(`.`)
- **WHEN** `orai setup`을 실행한다
- **THEN** `.worktrees/dev/.miserc.local.toml`이 `env = ["dev"]`이고, 프로젝트 폴더에는 그 파일이 없으며, `mise.dev.toml`과 `mise.lead.toml`이 생긴다

### Requirement: setup은 자기가 넣은 것을 걷어낸다
`orai setup --uninstall`은 setup이 넣은 것(Orai 스킬과 Claude 링크, 관리 파일들의 Orai 블록, AGENTS.md만 가져오는 CLAUDE.md, 역할 worktree의 선택 파일)을 한 백업 실행으로 걷어내야 하고(SHALL), `orai setup --restore`로 되돌릴 수 있어야 한다(MUST). `orai.toml`, 역할 지침, 역할 worktree, 전역 mise 설정은 바꾸지 않아야 한다(MUST NOT). `--purge`는 메일함과 로컬 상태도 같은 실행으로 옮긴다. 실행 중인 역할이 있으면 아무것도 바꾸지 않고 거부한다.

#### Scenario: 걷어내고 되돌린다
- **GIVEN** `--preset manager-engineer`로 준비한 프로젝트와 사용자가 쓴 AGENTS.md 본문
- **WHEN** `orai setup --uninstall --purge` 뒤 그 실행을 `--restore`한다
- **THEN** 걷어낸 뒤에는 스킬·메일함·Orai 블록이 없고 AGENTS.md 본문·`orai.toml`·역할 지침은 그대로이며, 되돌린 뒤 스킬이 돌아온다

### Requirement: 묻는 동안 바뀐 설정 파일을 덮어쓰지 않는다
대화형 setup은 진행을 고른 뒤 어떤 파일도 쓰기 전에 `orai.toml`과 `orai.local.toml`이 질문을 시작할 때 읽은 내용과 같은지 확인해야 한다(SHALL). 고치거나 지우거나 새로 만들어 다르면 바뀐 파일 이름과 다시 실행하라는 안내를 내고, 아무것도 바꾸지 않은 채 종료 코드 1로 끝나야 한다(MUST). 다시 고르기는 파일을 새로 읽는다.

#### Scenario: 질문 중에 orai.toml을 고친다
- **GIVEN** 대화형 setup이 질문을 보이고 있다
- **WHEN** 다른 편집기에서 `orai.toml`을 고친 뒤 setup에서 진행을 고른다
- **THEN** 고친 내용이 그대로 남고, 백업과 다른 파일도 생기지 않으며, 종료 코드는 1이다

#### Scenario: 질문 중에 orai.local.toml이 생긴다
- **GIVEN** `orai.local.toml` 없이 대화형 setup을 시작했다
- **WHEN** 질문 중에 그 파일이 생긴 뒤 진행을 고른다
- **THEN** 그 파일을 덮어쓰지 않고 멈춘다

#### Scenario: 다시 고른다
- **GIVEN** 질문 중에 `orai.toml`이 바뀌었다
- **WHEN** 요약에서 다시 고르기를 고르고 답한 뒤 진행을 고른다
- **THEN** 바뀐 내용을 바탕으로 적용한다
