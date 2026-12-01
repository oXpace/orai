## ADDED Requirements

### Requirement: 재개 문맥은 받지 않은 메시지 수를 알린다
SessionStart hook이 다시 넣는 역할 문맥은 받지 않은 메시지가 있으면 그 수와 `orai inbox`를 알려야 한다(SHALL). 메시지를 받지 않아야 한다(MUST).

#### Scenario: 받지 않은 메시지가 있는 재개
- **GIVEN** 역할의 받은편지함에 받지 않은 메시지가 두 개 있다
- **WHEN** 재개 문맥을 만든다
- **THEN** 문맥에 `받지 않은 메시지 2건`과 `orai inbox`가 있고 두 메시지는 그대로 남는다
