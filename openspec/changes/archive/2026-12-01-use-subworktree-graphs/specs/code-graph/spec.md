## ADDED Requirements

### Requirement: 하위 worktree의 색인을 쓰는 법을 알린다
`orai code init`이 현재 폴더가 속한 worktree(역할 worktree도 프로젝트 폴더도 아닌 것)를 맡았으면, codegraph 도구 호출에 그 worktree의 절대경로를 `projectPath`로 넘기라고 알려야 한다(SHALL). 스킬도 같은 규칙을 안내해야 한다(SHALL).

#### Scenario: 하위 세션 worktree의 질의 안내
- **GIVEN** 하위 세션이 만든 worktree에 색인이 없다
- **WHEN** 그 worktree에서 `orai code init`을 실행한다
- **THEN** 출력에 그 worktree의 절대경로와 `projectPath`가 나온다
