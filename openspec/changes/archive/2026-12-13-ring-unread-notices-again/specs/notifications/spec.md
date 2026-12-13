## MODIFIED Requirements

### Requirement: 같은 연결에서 같은 ID를 다시 알리지 않는다
한 연결 동안 이미 알린 ID는 다시 알리지 않아야 한다(SHALL). 단, 알린 뒤 3분이 지나도 받지 않은 ID는 같은 연결에서 한 번만 다시 알려야 하고(SHALL), 그 뒤에는 다시 알리지 않는다. 다시 알린 것은 알린 기록에 `re_ring: true`로 남긴다. 전달이 실패한 ID는 다음 확인 주기에 다시 시도하고, 재연결하면 아직 `inbox/new`에 남은 ID를 다시 알린다.

#### Scenario: 두 번째 메시지
- **GIVEN** ID A를 이미 알렸다
- **WHEN** ID B가 도착한다
- **THEN** 다음 알림은 B만 담는다

#### Scenario: 전달 실패
- **GIVEN** 알림 전달이 한 번 실패했다
- **WHEN** 다음 확인 주기가 온다
- **THEN** 같은 ID를 다시 전달하고 메시지는 메일함에 그대로다

#### Scenario: 받지 않은 알림
- **GIVEN** ID A를 알렸고 3분이 지나도록 A가 `inbox/new`에 남아 있다
- **WHEN** 다음 확인 주기가 온다
- **THEN** A를 한 번 더 알리고 기록에 `re_ring: true`인 줄이 남으며, 그 뒤 확인 주기에는 A를 더 알리지 않는다

#### Scenario: 그 사이에 받았다
- **GIVEN** ID A를 알렸고 3분 안에 A를 받았다
- **WHEN** 3분이 지난다
- **THEN** A를 다시 알리지 않는다
