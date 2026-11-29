## MODIFIED Requirements

### Requirement: 이미 받은 메시지는 다시 처리하게 하지 않는다
이미 받은 메시지를 ID로 다시 받으면 본문 없이 머리말과 `already received`, 받은 시각만 출력해야 한다(SHALL). `--json`이면 `"already_received": true`로 낸다. `--again`을 주면 본문을 다시 보여 준다.

#### Scenario: 알림이 늦게 도착했다
- **GIVEN** 전체 수신으로 이미 받은 메시지 A
- **WHEN** `orai msg inbox A`를 실행한다
- **THEN** 출력에 `already received`가 있고 본문이 없다

## ADDED Requirements

### Requirement: 메시지 명령의 기본 출력은 글이다
`orai inbox`, `send`, `reply`는 기본으로 글을 출력해야 한다(SHALL). 메시지는 `orai read`와 같은 머리말 줄과 본문으로, 보내기와 회신은 ID·받는 쪽·thread·kind를 담은 한 줄로 낸다. `--json`이면 이전과 같은 JSON을 내야 한다(MUST).

#### Scenario: 텍스트가 기본이다
- **WHEN** `orai inbox <ID>`를 실행한다
- **THEN** `== message <ID>`, `from:`, `kind:` 줄과 본문이 그대로 나온다

#### Scenario: --json은 전체 기록이다
- **WHEN** `orai send <역할> '본문' --json`을 실행한다
- **THEN** JSON 객체가 나온다

#### Scenario: 한도만큼 받았다
- **GIVEN** 받지 않은 메시지가 한도보다 많다
- **WHEN** `orai inbox --limit 1`을 실행한다
- **THEN** 더 있을 수 있으니 다시 받으라는 줄이 나온다
