## ADDED Requirements

### Requirement: 알렸지만 받지 않은 메시지와 대기 채널을 보인다
`orai status`는 실행 중인 역할의 알림 항목에 알렸지만 받지 않은 메시지 수와 가장 오래된 알림의 경과 시간, 같은 역할의 대기 채널을 보여야 한다(SHALL). 대기 채널이 살아 있으면 알림을 `준비됨`으로 표시하지 않고 JSON의 `delivery_ready`도 false여야 한다(MUST). `--json`은 기존 필드의 이름을 바꾸지 않고 이 값들을 필드로 더한다. `orai doctor`는 알린 지 10분이 지나도록 받지 않은 메시지가 있거나 대기 채널이 살아 있는 역할을 degraded로 보고하고 다음 조치를 적어야 한다(SHALL).

#### Scenario: 알렸지만 받지 않았다
- **GIVEN** 실행 중인 역할에 12분 전에 알린, 받지 않은 메시지 2개가 있다
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 알림 항목에 `알렸지만 받지 않음 2건`과 가장 오래된 것이 12분 전이라는 표시가 있다

#### Scenario: 같은 역할의 채널이 둘이다
- **GIVEN** 알림을 맡은 채널과 살아 있는 대기 채널이 있는 Claude 역할
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 알림 항목에 대기 채널 수와 pid가 나오고 `준비됨`으로 표시하지 않으며, `--json`의 `delivery_ready`는 false다

#### Scenario: doctor의 오래된 알림
- **GIVEN** 알린 지 10분이 지난, 받지 않은 메시지가 있는 실행 중인 역할
- **WHEN** `orai doctor`를 실행한다
- **THEN** `role.<역할>`이 degraded이고 다음 조치에 그 역할 터미널의 진행 중인 턴·대화상자 확인과 `orai inbox`가 있다

#### Scenario: status JSON의 호환
- **WHEN** `orai status --json`을 실행한다
- **THEN** 기존 필드의 이름은 그대로이고, 대기 채널이 없으면 기존 필드의 값도 이전과 같으며, 알림 기록과 대기 채널 필드가 더해진다
