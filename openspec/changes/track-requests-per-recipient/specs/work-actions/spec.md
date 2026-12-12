## MODIFIED Requirements

### Requirement: todo로 change의 작업을 맡긴다
`orai todo <역할> <change>[:<task>]`는 kind `todo`, thread `change/<change>`, 본문 첫 줄 `change: <change> task: <task>`로 보내야 한다(SHALL). 호출한 worktree에 그 change가 없으면 보내지 않아야 한다(MUST). `--name <짧은 이름>`이면 thread `todo/<짧은 이름>`, 첫 줄 `todo: <짧은 이름>`이다. 받는 사람 자리에 쉼표로 여럿(`a,b`)을 주면 같은 형식의 메시지 하나를 모두에게 보내고, 하나라도 선언되지 않은 받는 사람이면 아무에게도 보내지 않아야 한다(MUST).

#### Scenario: change의 task 맡기기
- **WHEN** `orai todo engineer add-x:1.2 --body "시나리오: ..."`를 실행한다
- **THEN** engineer가 받은 메시지는 kind `todo`, thread `change/add-x`, 첫 줄 `change: add-x task: 1.2`다

#### Scenario: 없는 change
- **WHEN** 호출한 worktree에 `openspec/changes/add-y`가 없을 때 `orai todo engineer add-y`를 실행한다
- **THEN** 아무 메시지도 보내지 않고 0이 아닌 코드로 끝난다

#### Scenario: 두 역할에 같은 todo
- **WHEN** `orai todo engineer,reviewer add-x:1.2`를 실행한다
- **THEN** 두 메일함에 같은 ID의 todo가 하나씩 들어가고, `to`에 둘이 있으며 thread와 첫 줄은 한 수신자일 때와 같다

### Requirement: 여러 todo를 한 번에 맡긴다
`orai todo --batch <파일|->`는 JSON 배열의 항목마다 단건 `orai todo`와 같은 kind·thread·첫 줄로 보내고, 항목마다 받는 사람, thread, 메시지 ID, 결과(sent, skipped, failed, partial)를 보여 줘야 한다(SHALL). 항목의 `to`는 쉼표로 여럿을 받는다. 보내기 전에 모든 항목을 검사해 하나라도 잘못되면 아무것도 보내지 않아야 한다(MUST). 같은 thread·첫 줄의 todo를 그 받는 사람이 자기에게서 이미 받았으면 그 받는 사람에게는 보내지 않고, 항목의 받는 사람이 모두 받았으면 skipped와 기존 ID를 보여야 한다(SHALL). 일부 받는 사람에게만 배달된 항목은 partial로 보이고, 다시 실행하면 배달되지 않은 받는 사람에게만 보낸다.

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

#### Scenario: 여러 수신자 항목이 일부만 배달됐다
- **GIVEN** `{"to":"engineer,reviewer","change":"add-x"}` 항목이 engineer에게만 배달되고 reviewer에게는 실패했다
- **WHEN** 같은 목록으로 다시 실행한다
- **THEN** 첫 실행은 그 항목을 partial로 보이고 종료 코드 1로 끝나며, 다시 실행하면 reviewer에게만 보내고 engineer는 두 번 받지 않는다
