## ADDED Requirements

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
