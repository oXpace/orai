## ADDED Requirements

### Requirement: 과제 없는 change는 끝난 것으로 세지 않는다
OpenSpec이 셀 과제를 찾지 못한 change를 `변경` 묶음은 `과제 없음`으로 보여야 하고(SHALL), `보관 전`으로 보이거나 세지 않아야 한다(MUST NOT).

#### Scenario: 과제가 없는 change
- **GIVEN** 체크 목록이 없는 change `draft`
- **WHEN** `orai board`를 실행한다
- **THEN** `draft`가 `과제 없음`으로 있고 `보관 전`이 아니다
