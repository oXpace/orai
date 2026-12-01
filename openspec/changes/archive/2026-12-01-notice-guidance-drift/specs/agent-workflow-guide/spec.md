## ADDED Requirements

### Requirement: 겹치는 외부 지침을 알린다
`orai doctor`와 `orai setup`의 진단은 프로젝트와 사용자 폴더에서 Orai의 안내와 겹치는 다른 도구의 지침(CodeGraph 지시 블록, CodeGraph를 부르는 UserPromptSubmit 훅, OpenSpec·AMQ 스킬)을 찾아 위치와 지우는 방법을 알려야 한다(SHALL). 그 파일을 바꾸지 않아야 한다(MUST).

#### Scenario: 전역 CodeGraph 블록
- **GIVEN** `~/.claude/CLAUDE.md`에 `<!-- CODEGRAPH_START -->` 블록이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `guidance.overlap`이 그 파일과 지우는 방법을 알리고 파일은 그대로다
