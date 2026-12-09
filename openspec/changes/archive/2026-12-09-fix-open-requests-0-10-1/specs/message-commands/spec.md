## MODIFIED Requirements

### Requirement: 받은 편지 목록은 답하지 않은 요청을 알린다
`orai inbox`와 `orai inbox --headers`의 글 출력은 자기가 받고 아직 닫히지 않은 요청(`orai inbox --open`과 같은 판정)이 있으면 kind별 수와 `orai inbox --open` 안내를 끝에 알려야 한다(SHALL). 형식과 상관없이 kind로 센다. 자기 메일함만 읽는다. 그 수가 10건 이상이면 같은 줄에 조건으로 일괄 정리하는 명령(`orai inbox --close --before 14d --dry-run`)도 알려야 한다(SHALL).

#### Scenario: 답하지 않은 요청
- **GIVEN** 받은 todo 두 개 가운데 하나에만 `상태: 완료` 줄로 답했다
- **WHEN** `orai inbox`를 실행한다
- **THEN** 출력 끝에 닫히지 않은 todo 1건과 `orai inbox --open`이 나온다

#### Scenario: 자유 형식 질문
- **GIVEN** `orai send`로 받은, 답하지 않은 question 하나
- **WHEN** `orai inbox`를 실행한다
- **THEN** 출력 끝에 닫히지 않은 question 1건이 나온다

#### Scenario: 열린 요청이 많다
- **GIVEN** 답하지 않은 받은 question 10건
- **WHEN** `orai inbox`를 실행한다
- **THEN** 출력 끝 줄에 question 10건과 `orai inbox --close --before 14d --dry-run`이 나온다

### Requirement: 닫히지 않은 요청을 다시 찾는다
`orai inbox --open`은 자기 메일함에서 받은 요청(kind question, todo, review_request) 가운데 닫히지 않은 것을, `--open --sent`는 자기가 보낸 요청 가운데 닫히지 않은 것을 보여 줘야 한다(SHALL). 메시지를 받음 처리하거나 본문을 보여 주거나 다른 역할의 메일함을 읽지 않아야 한다(MUST). 요청은 기대한 답(question에는 answer, review_request에는 판정 줄이나 review_response, todo에는 원본 형식과 상관없이 마지막 상태 줄이 `상태: 완료`·`상태: 반려`인 회신)이나 처리 표시로만 닫힌다. 진행 상황 회신(`상태: 수락`, `상태: 막힘`)으로는 닫히지 않고, 그 상태가 목록의 상태로 보여야 한다(SHALL). 상태 줄 없는 status 답장만 받은 todo는 상태를 확인하지 못했다고 표시한다.

#### Scenario: 읽은 질문 뒤에 참고 메시지가 왔다
- **GIVEN** 받은 question 하나를 `orai inbox`로 읽었고, 같은 thread의 참고 메시지도 받았으며, 질문에는 답하지 않았다
- **WHEN** `orai inbox`를 실행한 뒤 `orai inbox --open`을 실행한다
- **THEN** `orai inbox`는 새 메시지가 없다고 하고, `--open`은 그 질문 1건을 보이며 메시지의 수신 상태는 바뀌지 않는다

#### Scenario: 질문에 답했다
- **GIVEN** 받은 question에 `orai reply`로 답했다
- **WHEN** `orai inbox --open`을 실행한다
- **THEN** 그 질문은 목록에 없다

#### Scenario: 자유 형식 todo를 보냈다
- **GIVEN** `orai send engineer --kind todo --thread task/a '…'`로 보냈고, engineer가 상태 줄 없는 status로 답했다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo가 `답 있음, 상태 미확인`으로 나온다

#### Scenario: 자유 형식 todo에 todo done으로 답했다
- **GIVEN** `orai send engineer --kind todo`로 보낸 todo에 engineer가 `orai todo done <ID>`로 답했다
- **WHEN** 양쪽이 `orai inbox --open`과 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo는 어느 목록에도 없다

#### Scenario: 수락만 받은 todo
- **GIVEN** 보낸 형식 있는 todo에 `상태: 수락` 회신만 왔다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo가 목록에 `수락`으로 있다

#### Scenario: 막힘을 받은 todo
- **GIVEN** 보낸 todo에 `상태: 막힘` 회신만 왔다
- **WHEN** 양쪽이 `orai inbox --open`과 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo가 두 목록에 `막힘`으로 있다

### Requirement: 답 없이 처리한 요청을 목록에서 뺀다
`orai inbox --close <ID>...`는 주어진 요청을 닫힌 것으로 이 컴퓨터의 로컬 상태에 기록해야 하고, 아무에게도 메시지를 보내지 않아야 한다(MUST). 기본은 받은 요청이고 `--sent`면 보낸 요청이다. 그 방향의 요청이 아닌 ID는 거부한다. 같은 ID를 다시 닫아도 기록은 하나다. ID 대신 조건(`--before`, `--since`, `--kind`, `--thread`)을 주면 그 조건에 맞는 열린 요청을 모두 닫아야 하고, `--dry-run`이면 대상과 건수만 보이고 아무것도 바꾸지 않아야 한다(MUST). ID와 조건을 함께 주거나 둘 다 없으면 거부한다. 0.10.0의 `--close=<ID>`도 받는다.

#### Scenario: 처리 표시
- **GIVEN** 받은 question에 답하지 않고 다른 경로로 처리했다
- **WHEN** `orai inbox --close <그 ID>`를 실행한 뒤 `orai inbox --open`을 실행한다
- **THEN** 그 질문은 목록에 없고 메일함에 새 메시지가 생기지 않았다

#### Scenario: 여러 ID
- **WHEN** `orai inbox --close <ID1> <ID2>`를 실행한다
- **THEN** 두 요청이 목록에서 빠지고 닫은 건수 2가 나온다

#### Scenario: 날짜로 한 번에 닫기
- **GIVEN** 다른 경로로 처리한 지난 요청 여럿
- **WHEN** `orai inbox --close --before 2026-12-01 --dry-run`을 실행한 뒤 `--dry-run` 없이 다시 실행한다
- **THEN** 미리 보기의 건수와 닫은 건수가 같고, 미리 보기는 아무것도 바꾸지 않았으며 보낸 메시지는 0건이다

#### Scenario: 보낸 요청 닫기
- **WHEN** 보낸 쪽이 `orai inbox --close --sent --before 2999-01-01`을 실행한다
- **THEN** `orai inbox --open --sent`에 남은 요청이 없다

## ADDED Requirements

### Requirement: 여러 수신자에게 보낸 요청은 수신자마다 판정한다
둘 이상에게 보낸 todo·review_request는 수신자마다 그 수신자가 보낸 답으로 판정해 모두 닫았을 때만 닫혀야 하고, 그 전에는 닫은 수와 남은 수신자의 상태를 보여야 한다(MUST). `orai inbox --open --sent`와 `orai todo list`가 같은 판정을 쓴다. 여럿에게 보낸 question은 답 하나로 닫힌다.

#### Scenario: 여러 수신자에게 보낸 todo
- **GIVEN** `engineer,user`에게 보낸 todo에 engineer만 `상태: 완료`로 답했다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent`와 `orai todo list`를 실행한다
- **THEN** 그 todo가 `2명 중 1명 닫힘 · user 답 없음`으로 남고, user도 완료나 반려로 답하면 목록에서 빠진다

### Requirement: 열린 요청을 조건으로 좁혀 본다
`orai inbox --open`은 `--kind`, `--thread`, `--before`·`--since`(날짜 `2026-12-01`이나 `14d` 같은 나이), `--limit N`(오래된 것부터 N개)으로 목록을 좁혀야 한다(SHALL). 요청이 아닌 kind는 거부한다.

#### Scenario: 조건으로 좁혀 보기
- **GIVEN** 받은 열린 question 여럿과 todo 하나
- **WHEN** `orai inbox --open --kind todo`를 실행한다
- **THEN** 그 todo만 나온다
