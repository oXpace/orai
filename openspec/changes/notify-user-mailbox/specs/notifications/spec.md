## ADDED Requirements

### Requirement: user 메일함 도착을 데스크톱에 알린다
실행 중인 역할 notifier는 `user` 메일함에 새 메시지가 오면 데스크톱 알림을 띄워야 한다(SHALL): macOS는 `osascript`, Linux는 `notify-send`가 있을 때만. 알림은 "user에게 새 메시지 N건 (보낸 역할)"만 담고 본문과 ID 목록을 담지 않아야 한다(MUST). 알림 프로세스는 2초 안에 끝나지 않으면 멈추고, 제어 문자는 지운다. passive 메시지는 혼자 알리지 않는다.

#### Scenario: user에게 새 메시지
- **GIVEN** 역할 lead와 dev가 각각 user에게 메시지를 보냈고 역할 notifier가 실행 중이다
- **WHEN** notifier가 다음 패스를 돈다
- **THEN** 데스크톱 알림 하나가 "user에게 새 메시지 2건 (dev, lead)"를 보인다

#### Scenario: 깨우지 않는 메시지
- **GIVEN** user에게 온 새 메시지가 passive 하나뿐이다
- **THEN** 알림을 띄우지 않는다

### Requirement: user 알림은 메시지마다 한 번이다
여러 역할 notifier가 실행 중이어도 같은 메시지로 데스크톱 알림을 두 번 띄우지 않아야 한다(MUST). 알림을 띄우지 못하면 1분 뒤 다시 시도하고(그 사이 어느 notifier도 띄우지 않는다), 알림을 띄우던 역할이 끝나면 다른 역할이 이어받는다. 띄운 알림은 `user`의 알린 기록에 남는다.

#### Scenario: Claude 채널과 Codex notifier가 함께 돈다
- **GIVEN** Claude 역할과 Codex 역할이 함께 실행 중이다
- **WHEN** user에게 메시지가 오고 두 notifier가 패스를 돈다
- **THEN** 알림은 한 번이고, user의 알린 기록에 provider `claude/desktop` 또는 `codex/desktop`으로 남는다

#### Scenario: 알림이 실패했다
- **GIVEN** 알림 프로세스가 2초 안에 끝나지 않았다
- **WHEN** 1분 안의 다음 패스와 1분이 지난 뒤의 패스
- **THEN** 1분 안에는 어느 notifier도 다시 띄우지 않고, 1분이 지나면 같은 메시지로 다시 알린다
