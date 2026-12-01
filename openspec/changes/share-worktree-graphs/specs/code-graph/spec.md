## ADDED Requirements

### Requirement: 색인은 데이터베이스가 있어야 있다
Orai는 checkout의 `.codegraph/codegraph.db`가 있을 때만 그 checkout에 코드 그래프가 있다고 판단해야 한다(SHALL). `.codegraph` 폴더만 있는 것은 색인이 아니다.

#### Scenario: 커밋된 .gitignore만 있는 폴더
- **GIVEN** 새 worktree에 커밋된 `.codegraph/.gitignore`만 있다
- **WHEN** Orai가 그 worktree의 색인 여부를 판단한다
- **THEN** 색인이 없다고 판단한다

### Requirement: 새 worktree는 가장 적게 다른 색인을 복사해 맞춘다
`orai code init`과 `orai setup`은 색인이 없는 checkout에, 같은 저장소의 worktree 가운데 색인이 있고 대상과 다른 파일(HEAD 사이 바뀐 파일과 그 worktree의 커밋하지 않은 파일) 수가 가장 적은 것의 색인을 복사한 뒤 `codegraph sync`로 맞춰야 한다(SHALL). 같으면 메인 checkout을 고르고, 후보가 없거나 복사본이 열리지 않으면 처음부터 만들어야 한다(MUST). 상위 폴더를 거슬러 색인을 찾지 않는다. `orai code init`은 현재 폴더가 속한 같은 저장소의 worktree도 맡는다.

#### Scenario: 하위 worktree의 색인
- **GIVEN** 메인 checkout(trunk)과 staff worktree(trunk보다 5파일 앞선 커밋)에 색인이 있고, staff 커밋에서 새 worktree를 만들었다
- **WHEN** 새 worktree에서 `orai code init`을 실행한다
- **THEN** staff의 색인이 복사되고 sync된다

#### Scenario: 복사한 색인이 열리지 않으면 새로 만든다
- **GIVEN** 복사한 색인을 `codegraph status`가 열지 못한다
- **WHEN** `orai code init`이 끝난다
- **THEN** 그 checkout의 색인은 `codegraph init`으로 새로 만든 것이다
