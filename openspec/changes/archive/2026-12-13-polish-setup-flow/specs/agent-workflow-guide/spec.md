## MODIFIED Requirements

### Requirement: 겹치는 외부 지침을 알린다
`orai doctor`와 `orai setup`의 진단은 프로젝트와 사용자 폴더에서 Orai의 안내와 겹치는 다른 도구의 지침(CodeGraph 지시 블록, CodeGraph를 부르는 UserPromptSubmit 훅, AMQ 스킬)을 찾아 위치와 지우는 방법을 알려야 한다(SHALL). OpenSpec 스킬은 OpenSpec의 것이므로 겹침으로 알리지 않아야 한다(MUST NOT). 프로젝트 안의 항목은 `orai setup`이 백업한 뒤 걷어내고(대화형에서는 항목마다 묻는다), 사용자 폴더의 항목은 대화형에서 사용자가 고르거나 `orai setup --apply ... --user-scope`로 이름 붙였을 때만 바꿔야 한다(MUST). doctor는 바꾸지 않는다.

#### Scenario: 전역 CodeGraph 블록
- **GIVEN** `~/.claude/CLAUDE.md`에 `<!-- CODEGRAPH_START -->` 블록이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `guidance.overlap`이 그 파일과 지우는 방법, `orai setup`을 알리고 파일은 그대로다

#### Scenario: OpenSpec 스킬
- **GIVEN** `~/.claude/skills/openspec-propose`가 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `guidance.overlap`에 그 폴더가 없다

#### Scenario: 비대화형 setup
- **GIVEN** `~/.claude/skills/amq-cli`가 있다
- **WHEN** 터미널이 아닌 곳에서 `--apply` 없이 `orai setup`을 실행한다
- **THEN** 그 폴더는 그대로다
