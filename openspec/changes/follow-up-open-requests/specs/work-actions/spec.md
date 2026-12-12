## ADDED Requirements

### Requirement: 맡긴 요청에 시한을 건다
`orai todo`와 `orai review`의 `--follow-up <기간>`은 받는 사람이 하나인 요청에 시한 타이머를 보낸 쪽 메일함의 `follow-ups/<요청-ID>.json`(AMQ와 같은 schema 1)에 남겨야 한다(SHALL). 받는 사람이 둘 이상이면 거부한다. 시한이 지났을 때 그 요청이 아직 열려 있으면 보낸 쪽 메일함에 kind `status`, label `follow-up`, refs에 요청 ID를 단 알림 메시지를 한 번 넣어 깨우고 타이머를 지워야 한다(MUST). 닫혔으면 알리지 않고 타이머만 지운다. 역할 세션의 알림기와 `orai inbox`가 시한 지난 타이머를 처리하고, 같은 타이머의 알림은 여러 번 생기지 않는다.

#### Scenario: 시한까지 닫히지 않았다
- **GIVEN** `orai todo engineer add-x --follow-up 1h`로 보낸 todo가 1시간 뒤에도 수락만 받았다
- **WHEN** 시한이 지난 뒤 보낸 쪽 알림기가 메일함을 본다
- **THEN** 보낸 쪽에 label `follow-up`인 알림 메시지 하나가 새 메시지로 들어오고 타이머는 사라진다

#### Scenario: 시한 전에 닫혔다
- **GIVEN** `--follow-up 1h`로 보낸 todo에 30분 뒤 `상태: 완료`가 왔다
- **WHEN** 시한이 지난 뒤 처리한다
- **THEN** 알림 메시지는 생기지 않고 타이머는 사라진다

#### Scenario: 여러 받는 사람
- **WHEN** `orai todo engineer,reviewer add-x --follow-up 1h`를 실행한다
- **THEN** 보내지 않고 종료 코드 2로 끝난다
