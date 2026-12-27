## MODIFIED Requirements

### Requirement: todo 목록은 자기 메일함만 본다
`orai todo list`는 자기 메일함의 받은 todo와 보낸 todo 가운데 `orai todo`가 쓰는 첫 줄 형식의 것을 마지막 상태와 함께 보여 줘야 하고, 닫힌 것은 `--all`일 때만 보여 줘야 한다(SHALL). 완료·반려된 것, 요청자가 정리하거나 대체한 것, 이 컴퓨터에서 `--close`로 표시한 것이 닫힌 것이다. `--all`은 이를 상태(`대체됨 → <새 ID>`, `정리됨`, `닫음`)로 구분하되 답으로 끝난 것은 그 상태를 유지한다. 다른 역할의 메일함을 읽거나 메시지를 받음 처리하지 않아야 한다(MUST).

#### Scenario: 보낸 todo의 상태
- **GIVEN** 보낸 todo에 받는 쪽이 `상태: 수락`으로 회신했다
- **WHEN** 보낸 쪽이 `orai todo list`를 실행한다
- **THEN** 그 todo의 상태는 수락이고, 회신은 받지 않은 메시지로 남는다

#### Scenario: 대체한 todo
- **GIVEN** 요청자가 todo A를 `orai inbox --settle A --superseded-by B`로 대체했다
- **WHEN** 요청자와 받은 쪽이 각각 `orai todo list`와 `orai todo list --all`을 실행한다
- **THEN** 기본 목록에는 A가 없고, `--all`에는 A가 `대체됨 → B`로 나온다

#### Scenario: 이 컴퓨터에서 닫은 todo
- **GIVEN** 보낸 쪽이 답이 없는 todo를 `orai inbox --close --sent <ID>`로 닫았다
- **WHEN** 보낸 쪽이 `orai todo list --all`을 실행한다
- **THEN** 그 todo의 상태는 `닫음`이고, 기본 목록에는 나오지 않는다

#### Scenario: 두 역할 중 하나만 정리했다
- **GIVEN** 두 역할에 보낸 todo를 한 역할에 대해서만 정리했고 다른 역할은 답하지 않았다
- **WHEN** 보낸 쪽이 `orai todo list`를 실행한다
- **THEN** 그 todo가 역할마다의 상태와 함께 나온다
