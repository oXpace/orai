## ADDED Requirements

### Requirement: 닫히지 않은 요청을 다시 찾는다
`orai inbox --open`은 자기 메일함에서 받은 요청(kind question, todo, review_request) 가운데 닫히지 않은 것을, `--open --sent`는 자기가 보낸 요청 가운데 닫히지 않은 것을 보여 줘야 한다(SHALL). 메시지를 받음 처리하거나 본문을 보여 주거나 다른 역할의 메일함을 읽지 않아야 한다(MUST). 요청은 기대한 kind의 답장(question에는 answer, review_request에는 판정 줄이나 review_response, 형식 있는 todo에는 `상태: 완료`·`상태: 반려` 회신)이나 받은 쪽의 처리 표시로만 닫힌다. 진행 상황 회신(`상태: 수락`, `상태: 막힘`)으로는 닫히지 않는다. 형식 없는 todo에 status 답장이 있으면 닫지 않고 상태를 확인하지 못했다고 표시한다.

#### Scenario: 읽은 질문 뒤에 참고 메시지가 왔다
- **GIVEN** 받은 question 하나를 `orai inbox`로 읽었고, 같은 thread의 참고 메시지도 받았으며, 질문에는 답하지 않았다
- **WHEN** `orai inbox`를 실행한 뒤 `orai inbox --open`을 실행한다
- **THEN** `orai inbox`는 새 메시지가 없다고 하고, `--open`은 그 질문 1건을 보이며 메시지의 수신 상태는 바뀌지 않는다

#### Scenario: 질문에 답했다
- **GIVEN** 받은 question에 `orai reply`로 답했다
- **WHEN** `orai inbox --open`을 실행한다
- **THEN** 그 질문은 목록에 없다

#### Scenario: 자유 형식 todo를 보냈다
- **GIVEN** `orai send engineer --kind todo --thread task/a '…'`로 보냈고, engineer가 자유 형식 status로 답했다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo가 `답 있음, 상태 미확인`으로 나온다

#### Scenario: 수락만 받은 todo
- **GIVEN** 보낸 형식 있는 todo에 `상태: 수락` 회신만 왔다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo가 목록에 있다

### Requirement: 답 없이 처리한 요청을 목록에서 뺀다
`orai inbox --close <ID>`는 자기가 받은 요청을 닫힌 것으로 이 컴퓨터의 로컬 상태에 기록해야 하고, 아무에게도 메시지를 보내지 않아야 한다(MUST). 받은 요청이 아닌 ID는 거부한다. 같은 ID를 다시 닫아도 기록은 하나다.

#### Scenario: 처리 표시
- **GIVEN** 받은 question에 답하지 않고 다른 경로로 처리했다
- **WHEN** `orai inbox --close <그 ID>`를 실행한 뒤 `orai inbox --open`을 실행한다
- **THEN** 그 질문은 목록에 없고 메일함에 새 메시지가 생기지 않았다

## MODIFIED Requirements

### Requirement: 받은 편지 목록은 답하지 않은 요청을 알린다
`orai inbox`와 `orai inbox --headers`의 글 출력은 자기가 받고 아직 닫히지 않은 요청(`orai inbox --open`과 같은 판정)이 있으면 kind별 수와 `orai inbox --open` 안내를 끝에 알려야 한다(SHALL). 형식과 상관없이 kind로 센다. 자기 메일함만 읽는다.

#### Scenario: 답하지 않은 요청
- **GIVEN** 받은 todo 두 개 가운데 하나에만 `상태: 완료` 줄로 답했다
- **WHEN** `orai inbox`를 실행한다
- **THEN** 출력 끝에 닫히지 않은 todo 1건과 `orai inbox --open`이 나온다

#### Scenario: 자유 형식 질문
- **GIVEN** `orai send`로 받은, 답하지 않은 question 하나
- **WHEN** `orai inbox`를 실행한다
- **THEN** 출력 끝에 닫히지 않은 question 1건이 나온다
