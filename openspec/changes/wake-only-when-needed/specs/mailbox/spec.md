## MODIFIED Requirements

### Requirement: 알림은 메시지를 파싱하지 않는다
대기 메시지 확인(알림 경로)은 `inbox/new`의 파일 이름에서 ID를 얻고, 파일에서는 머리말의 `notify` 값만 읽어야 하며 본문을 읽지 않아야 한다(SHALL). 머리말을 읽지 못한 파일은 깨우는 메시지로 본다.

#### Scenario: 깨진 파일이 있어도 알림 ID가 나온다
- **GIVEN** `inbox/new`에 내용이 깨진 `<id>.md`
- **WHEN** 대기 메시지를 확인한다
- **THEN** 그 ID가 깨우는 메시지로 목록에 있다

#### Scenario: passive 머리말
- **GIVEN** `inbox/new`에 머리말이 `notify: passive`인 `<id>.md`
- **WHEN** 대기 메시지를 확인한다
- **THEN** 그 ID가 passive로 목록에 있고 본문은 읽지 않는다
