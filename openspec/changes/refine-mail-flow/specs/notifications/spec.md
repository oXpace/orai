## ADDED Requirements

### Requirement: 잇달아 온 메시지는 한 번에 알린다
notifier는 새 메시지를 찾으면 잠시(1초) 기다린 뒤 그사이 도착한 메시지까지 한 알림에 담아야 한다(SHALL). 알림은 여전히 메시지 ID만 담는다.

#### Scenario: 거의 동시에 온 세 메시지
- **GIVEN** 준비된 역할에게 메시지 세 개가 0.5초 안에 도착한다
- **WHEN** notifier가 알린다
- **THEN** 세 ID가 담긴 알림 하나가 간다
