## MODIFIED Requirements

### Requirement: 새 worktree는 가장 적게 다른 색인을 복사해 맞춘다
`orai code init`과 `orai setup`은 색인이 없는 checkout에, 같은 저장소의 worktree 가운데 색인이 있고 대상과 다른 파일(HEAD 사이 바뀐 파일과 그 worktree의 커밋하지 않은 파일) 수가 가장 적은 것의 색인을 복사한 뒤 `codegraph sync`로 맞춰야 한다(SHALL). 복사는 `codegraph.db`와 `codegraph.db-wal`만 옮겨야 하고, 원본을 쓰는 서버의 파일(`writer.pid`, `daemon.pid`, 소켓, 로그)과 `-shm`은 옮기지 않아야 한다(MUST). 같으면 메인 checkout을 고르고, 후보가 없거나 복사본이 열리지 않으면 처음부터 만들어야 한다(MUST). 상위 폴더를 거슬러 색인을 찾지 않는다. `orai code init`은 현재 폴더가 속한 같은 저장소의 worktree도 맡는다.

#### Scenario: 하위 worktree의 색인
- **GIVEN** 메인 checkout(trunk)과 staff worktree(trunk보다 5파일 앞선 커밋)에 색인이 있고, staff 커밋에서 새 worktree를 만들었다
- **WHEN** 새 worktree에서 `orai code init`을 실행한다
- **THEN** staff의 색인이 복사되고 sync된다

#### Scenario: 복사한 색인이 열리지 않으면 새로 만든다
- **GIVEN** 복사한 색인을 `codegraph status`가 열지 못한다
- **WHEN** `orai code init`이 끝난다
- **THEN** 그 checkout의 색인은 `codegraph init`으로 새로 만든 것이다

#### Scenario: 복사본은 원본 서버의 잠금 파일을 싣지 않는다
- **GIVEN** 원본 색인 폴더에 살아 있는 서버의 `writer.pid`, `daemon.pid`, `daemon.log`, `codegraph.db-shm`이 있다
- **WHEN** 새 worktree에서 `orai code init`이 색인을 복사한다
- **THEN** 새 worktree의 색인 폴더에는 `codegraph.db`와 `codegraph.db-wal`만 복사되고 그 파일들은 없다
