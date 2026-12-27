## ADDED Requirements

### Requirement: 멈춘 일을 남기고 돌아온다
안내는 하던 todo를 멈추고 다른 요청을 먼저 처리할 때 `orai handoff --work <이름>`의 첫 줄에 다음 행동을, 본문에 todo ID를 남기고, 회신 뒤 `남은 일`에서 그 일로 돌아가며, 끝나면 인계를 닫게 해야 한다(SHALL).

#### Scenario: 멈춘 일 안내
- **WHEN** 생성된 `references/roles.md`를 읽는다
- **THEN** `orai handoff --work`로 다음 행동을 남기고 `--close`로 끝내는 지침이 있다
