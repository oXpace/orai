## ADDED Requirements

### Requirement: 깨울 필요 없는 메시지는 혼자 알리지 않는다
notifier는 머리말에 `notify: passive`가 있는 메시지만 새로 온 동안에는 알림을 보내지 않아야 하고(MUST), 다른 메시지를 알릴 때 아직 받지 않은 passive 메시지의 ID를 같은 알림에 실어야 한다(SHALL). `notify`가 없거나 다른 값이면 지금처럼 알린다.

#### Scenario: 수락 회신만 왔다
- **GIVEN** 알림이 준비된 역할
- **WHEN** `notify: passive`인 메시지 하나가 배달된다
- **THEN** 알림이 가지 않고 메시지는 `inbox/new`에 남는다

#### Scenario: 뒤이어 깨우는 메시지가 왔다
- **GIVEN** 받지 않은 passive 메시지 P가 있다
- **WHEN** `notify`가 없는 메시지 W가 배달된다
- **THEN** 알림 하나의 `IDs:`에 W와 P가 함께 있다
