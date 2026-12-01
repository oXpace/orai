## ADDED Requirements

### Requirement: 빈 제목 답장은 원본 첫 줄로 제목을 단다
답장은 원본 제목이 비어 있으면 원본 본문의 첫 줄(60자까지)에 `Re: `를 붙인 제목을 가져야 한다(SHALL). 첫 줄도 비어 있으면 `Re: (no subject)`다.

#### Scenario: 제목 없는 todo에 답한다
- **GIVEN** 제목이 없고 본문 첫 줄이 `change: add-x task: 1.2`인 받은 메시지
- **WHEN** 그 메시지에 reply한다
- **THEN** 답장의 제목은 `Re: change: add-x task: 1.2`다

### Requirement: 자기에게 보낸 메시지는 받은 것으로 둔다
보내는 사람이 받는 사람에 들어 있으면 Orai는 그 사람의 사본을 배달한 즉시 받은 메시지로 옮겨야 한다(SHALL). 그 메시지는 대기 목록과 알림에 나오지 않아야 한다(MUST).

#### Scenario: 자기에게 남긴 todo
- **WHEN** 역할 `dev`가 `orai todo dev --name wait-device '기기가 비면 시작'`을 실행한다
- **THEN** `dev`의 대기 메시지는 늘지 않고, `orai todo list`에 그 todo가 한 번 나온다
