## ADDED Requirements

### Requirement: 부른 쪽의 checkout을 비교한다
프로젝트의 역할 worktree에서 실행하면 `docs.stale`은 그 worktree의 `orai.toml`, 문서, 이력, 커밋하지 않은 변경을 비교하고 폴더를 적어야 한다(SHALL). 그 밖에는 프로젝트 폴더를 비교한다.

#### Scenario: 역할이 자기 worktree에서 확인한다
- **GIVEN** 역할이 자기 worktree의 브랜치에서 `src/a.go`를 바꿔 커밋했고 main checkout에는 그 커밋이 없다
- **WHEN** 그 worktree에서 `orai doctor`를 실행한다
- **THEN** `src/**`의 문서를 알린다. main checkout에서 실행하면 알리지 않는다
