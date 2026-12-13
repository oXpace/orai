## ADDED Requirements

### Requirement: 열린 요청의 회신 근거를 보인다
`orai inbox --open --why`와 `orai inbox --close … --dry-run --why`는 요청마다 그 요청을 refs로 직접 가리키는 메시지를 근거로, 같은 스레드에서 요청 뒤에 오간 다른 메시지를 참고로 구분해 ID, 보낸 쪽, kind, 시각, label과 함께 보여야 한다(SHALL). 같은 스레드에 있다는 것만으로 근거로 보이지 않아야 하고(MUST), 본문을 보이거나 메시지를 받거나 요청을 닫지 않아야 한다(MUST). `--json`은 요청마다 `evidence`와 `related`를 싣는다.

#### Scenario: 직접 회신과 참고 후속
- **GIVEN** 같은 스레드로 받은 todo 둘 가운데 첫 todo에만 수락 회신을 보냈다
- **WHEN** `orai inbox --open --why`를 실행한다
- **THEN** 첫 todo의 근거에 그 수락 회신이 있고, 둘째 todo의 근거는 비어 있으며 그 회신은 참고로만 보인다

#### Scenario: 읽기 전용
- **WHEN** `orai inbox --open --why --json`을 실행한다
- **THEN** 받지 않은 메시지, 열린 요청, 처리 표시가 그대로다

### Requirement: 요청자는 요청을 새 요청으로 대체한다
`orai inbox --settle <옛-ID> --superseded-by <새-ID> --reason <이유>`는 내가 보낸 열린 요청을 내가 보낸 더 새 요청으로 대체해야 한다(SHALL). 옛 요청의 열린 수신자에게 kind `decision`, label `settled-through`, `notify: passive`, refs에 옛 요청, context에 `superseded_by`(새 ID)와 `settlement_reason`(이유)을 단 표식을 보내고, 양쪽 `--open`에서 옛 요청을 닫아야 한다(SHALL). 새 요청이 내가 보낸 요청이 아니거나 옛 요청보다 먼저이거나, 이유가 비었거나, 같은 스레드·수신자에 옛 요청보다 먼저 보낸 열린 요청이 있으면 아무것도 보내지 않고 거부해야 한다(MUST). `--dry-run`은 보낼 표식만 보인다. `orai trace`는 그 표식의 후속 요청과 이유를 보인다.

#### Scenario: 요청 대체
- **GIVEN** lead가 dev에게 todo A를 보낸 뒤 다른 스레드로 todo B를 보냈다
- **WHEN** lead가 `orai inbox --settle A --superseded-by B --reason '범위 변경'`을 실행한다
- **THEN** A는 lead의 `--open --sent`와 dev의 `--open`에서 빠지고 B는 남으며, `orai trace A`는 B와 "범위 변경"을 보인다

#### Scenario: 함께 닫힐 요청이 있다
- **GIVEN** lead가 같은 스레드로 dev에게 todo A0, A를 차례로 보냈다
- **WHEN** lead가 `orai inbox --settle A --superseded-by B --reason x`를 실행한다
- **THEN** 아무것도 보내지 않고 A0가 함께 닫힌다는 이유로 거부된다

### Requirement: 받은 쪽은 요청대로 하지 않는 이유를 남긴다
`orai reply <ID> --deviation <이유>`는 받은 요청을 보낸 쪽에게 kind `status`, label `deviation`, 이유를 제목과 본문으로 한 회신을 보내야 하고(SHALL), 그 회신으로 요청을 닫지 않아야 한다(MUST).

#### Scenario: 이탈 이유
- **GIVEN** dev가 받은 todo
- **WHEN** dev가 `orai reply <그 ID> --deviation '기존 API 유지'`를 실행한다
- **THEN** lead가 label `deviation`인 status 회신을 받고, 그 todo는 양쪽 `--open`에 남으며 `--why`의 근거에 이유가 보인다
