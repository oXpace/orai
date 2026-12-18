## MODIFIED Requirements

### Requirement: 알린 기록을 남긴다
Claude 채널과 Codex notifier는 아직 받지 않은 메시지 가운데 알린 ID와 처음 알린 시각, 마지막으로 알린 시각을 상태 파일에 남겨야 한다(SHALL). 받아서 `inbox/new`에서 사라진 ID는 기록에서 지워야 한다(MUST). 기록은 Orai가 알림을 보냈다는 사실만 뜻하며, 이를 위해 메일함을 옮기거나 receipt를 쓰지 않는다.

#### Scenario: 알린 뒤 받지 않았다
- **GIVEN** 준비된 역할
- **WHEN** 메시지 M이 배달되어 알림이 가고 역할이 받지 않는다
- **THEN** 상태 파일의 알림 기록에 M의 ID와 알린 시각이 있고 M은 `inbox/new`에 있다

#### Scenario: 받은 뒤
- **GIVEN** 알림 기록에 M이 있다
- **WHEN** 역할이 `orai inbox <M의 ID>`로 M을 받는다
- **THEN** 다음 기록 갱신 때 M이 알림 기록에서 빠진다

