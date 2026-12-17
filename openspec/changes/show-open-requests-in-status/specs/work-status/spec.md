## ADDED Requirements

### Requirement: 역할 상태에 받은 요청 중 닫히지 않은 수를 보인다
`orai status`와 `orai status <역할>`은 역할이 받은 요청 중 닫히지 않은 수를 `미결` 항목에 `검수 N · 질문 N · 작업 N`으로 보이고(0인 종류는 빼고 모두 0이면 `-`), 요청자가 건 시한이 지난 수가 있으면 `(시한 지남 N)`을 붙여야 한다(SHALL). `--json`은 `open_requests`(`review_request`, `question`, `todo`, `late`)를 실어야 한다(SHALL). 집계는 그 역할의 `orai inbox --open`과 같아야 하고 보낸 요청은 넣지 않는다(SHALL). 조회는 메시지를 받거나 판정 상태를 바꾸지 않고 본문을 보이지 않아야 한다(MUST NOT). 세지 못하면 `확인 못 함`과 이유, JSON의 `open_requests_error`로 0과 구별해야 한다(MUST).

#### Scenario: 받은 요청과 보낸 요청
- **GIVEN** lead가 dev에게서 검수 요청 하나, 질문 하나, todo 둘을 받아 읽었고 dev에게 질문 하나를 보냈다
- **WHEN** `orai status lead`를 실행한다
- **THEN** `미결` 항목은 `검수 1 · 질문 1 · 작업 2`이고 lead의 `orai inbox --open`도 네 건이며, `--json`의 `open_requests`는 `{"review_request":1,"question":1,"todo":2,"late":0}`이다

#### Scenario: 판정 전과 재검수
- **GIVEN** lead가 읽은 검수 요청
- **WHEN** lead가 `orai review changes`로 판정한 뒤 dev가 그 판정을 refs로 재검수를 요청한다
- **THEN** 판정 직후 `미결`에서 검수가 빠지고, 재검수 요청이 오면 다시 `검수 1`이다

#### Scenario: 조회는 상태를 바꾸지 않는다
- **GIVEN** 받지 않은 메시지와 열린 요청이 있는 lead
- **WHEN** `orai status`와 `orai status lead --json`을 실행한다
- **THEN** 받지 않은 메시지와 열린 요청은 그대로이고 출력에 메시지 본문이 없다

#### Scenario: 세지 못한다
- **GIVEN** lead의 닫기 표시 파일이 깨졌다
- **WHEN** `orai status lead`를 실행한다
- **THEN** `미결` 항목이 `확인 못 함`과 이유를 보이고, `--json`에는 `open_requests` 없이 `open_requests_error`가 있다
