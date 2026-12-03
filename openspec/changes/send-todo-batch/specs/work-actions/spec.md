## ADDED Requirements

### Requirement: 여러 todo를 한 번에 맡긴다
`orai todo --batch <파일|->`는 JSON 배열의 항목마다 단건 `orai todo`와 같은 kind·thread·첫 줄로 보내고, 항목마다 받는 사람, thread, 메시지 ID, 결과(sent, skipped, failed)를 보여 줘야 한다(SHALL). 보내기 전에 모든 항목을 검사해 하나라도 잘못되면 아무것도 보내지 않아야 한다(MUST). 같은 받는 사람·thread·첫 줄의 todo를 자기가 이미 보냈으면 그 항목은 보내지 않고 skipped와 기존 ID를 보여야 한다(SHALL).

#### Scenario: 두 역할에 서로 다른 과제
- **GIVEN** 역할 `engineer`, `reviewer`와 change `add-x`
- **WHEN** `[{"to":"engineer","change":"add-x","task":"1.1"},{"to":"reviewer","name":"check-a","body":"…"}]`로 `orai todo --batch -`를 실행한다
- **THEN** engineer는 thread `change/add-x`, 첫 줄 `change: add-x task: 1.1`인 todo를, reviewer는 thread `todo/check-a`인 todo를 받고 두 항목 모두 sent다

#### Scenario: 잘못된 항목이 하나 있다
- **GIVEN** 세 항목 가운데 하나의 `to`가 선언되지 않은 역할이다
- **WHEN** `orai todo --batch list.json`을 실행한다
- **THEN** 아무에게도 보내지 않고 그 항목 번호와 이유를 알리며 종료 코드 2로 끝난다

#### Scenario: 다시 실행한다
- **GIVEN** 같은 목록으로 한 번 실행해 첫 항목만 배달됐다
- **WHEN** 같은 목록으로 다시 실행한다
- **THEN** 첫 항목은 skipped와 처음 ID로 나오고 나머지만 보내진다
