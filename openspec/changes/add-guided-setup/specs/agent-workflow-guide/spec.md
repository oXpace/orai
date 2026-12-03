## MODIFIED Requirements

### Requirement: 겹치는 외부 지침을 알린다
`orai doctor`와 `orai setup`의 진단은 프로젝트와 사용자 폴더에서 Orai의 안내와 겹치는 다른 도구의 지침(CodeGraph 지시 블록, CodeGraph를 부르는 UserPromptSubmit 훅, OpenSpec·AMQ 스킬)을 찾아 위치와 지우는 방법을 알려야 한다(SHALL). 그 파일은 대화형 `orai setup`에서 사용자가 항목별로 고르고 진행을 확인했을 때만, 백업한 뒤 바꿔야 한다(MUST). doctor와 비대화형 setup은 바꾸지 않는다. doctor의 안내는 터미널에서 `orai setup`을 실행하면 정리할 수 있다고 알려야 한다(SHALL).

#### Scenario: 전역 CodeGraph 블록
- **GIVEN** `~/.claude/CLAUDE.md`에 `<!-- CODEGRAPH_START -->` 블록이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `guidance.overlap`이 그 파일과 지우는 방법, 대화형 `orai setup`을 알리고 파일은 그대로다

#### Scenario: 비대화형 setup
- **GIVEN** `~/.claude/skills/openspec-propose`가 있다
- **WHEN** 터미널이 아닌 곳에서 `orai setup`을 실행한다
- **THEN** 그 폴더는 그대로다
