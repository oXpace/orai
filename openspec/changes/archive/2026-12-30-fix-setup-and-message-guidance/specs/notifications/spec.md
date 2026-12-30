## MODIFIED Requirements

### Requirement: user 메일함 도착을 데스크톱에 알린다
실행 중인 역할 notifier는 `user` 메일함에 새 메시지가 오면 데스크톱 알림을 띄워야 한다(SHALL): macOS는 `osascript`, Linux는 `notify-send`가 있을 때만. 알림은 "user에게 새 메시지 N건 (보낸 역할)"만 담고, 그 가운데 답할 요청이 있으면 종류와 수를 건수 뒤에 붙여야 한다(MUST). 요청 판정은 `orai inbox --open`과 같다. 본문, 제목, ID를 담지 않아야 한다(MUST NOT). 알림 프로세스는 2초 안에 끝나지 않으면 멈추고, 제어 문자는 지운다. passive 메시지는 혼자 알리지 않는다.

#### Scenario: user에게 새 메시지
- **GIVEN** 역할 lead와 dev가 각각 user에게 메시지를 보냈고 역할 notifier가 실행 중이다
- **WHEN** notifier가 다음 패스를 돈다
- **THEN** 데스크톱 알림 하나가 "user에게 새 메시지 2건 (dev, lead)"를 보인다

#### Scenario: 깨우지 않는 메시지
- **GIVEN** user에게 온 새 메시지가 passive 하나뿐이다
- **THEN** 알림을 띄우지 않는다

#### Scenario: 답할 요청이 섞여 있다
- **GIVEN** dev가 user에게 결정 요청을, lead가 status를 보냈다
- **WHEN** notifier가 다음 패스를 돈다
- **THEN** 알림이 "user에게 새 메시지 2건 (결정 1) (dev, lead)"를 보인다
