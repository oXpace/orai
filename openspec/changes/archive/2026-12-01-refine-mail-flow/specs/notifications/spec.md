## ADDED Requirements

### Requirement: 잇달아 온 메시지는 한 번에 알린다
notifier는 새 메시지를 찾으면 잠시(1초) 기다린 뒤 그사이 도착한 메시지까지 한 알림에 담아야 한다(SHALL). 알림은 여전히 메시지 ID만 담는다.

#### Scenario: 거의 동시에 온 세 메시지
- **GIVEN** 준비된 역할에게 메시지 세 개가 0.5초 안에 도착한다
- **WHEN** notifier가 알린다
- **THEN** 세 ID가 담긴 알림 하나가 간다

## MODIFIED Requirements

### Requirement: 알림은 메시지 ID만 담는다
알림 문구는 `오라이: 새 메시지` 줄과 `IDs: <짧은 id,…>` 줄로 고정해야 한다(SHALL). 짧은 ID는 메시지 ID 끝의 무작위 16진수 8자리이고, 그렇게 끝나지 않는 ID는 전체를 싣는다. 채널 이름을 앞에 붙여 보여 주는 Claude 채널에서는 첫 줄을 `새 메시지`로 줄인다(Claude가 `orai:`를 붙인다). 메시지 본문, 보낸 사람, 제목을 담지 않는다(MUST).

#### Scenario: 메시지 하나가 도착한다
- **GIVEN** 알림이 준비된 Codex 역할 세션
- **WHEN** 그 역할에게 메시지가 배달된다
- **THEN** 세션이 받는 알림은 `오라이: 새 메시지\nIDs: <그 ID의 끝 8자리>`이고 본문이 없다

#### Scenario: Claude 채널의 알림
- **GIVEN** 알림이 준비된 Claude 역할 세션
- **WHEN** 그 역할에게 메시지가 배달된다
- **THEN** 채널 알림의 내용은 `새 메시지\nIDs: <그 ID의 끝 8자리>`다
