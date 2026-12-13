## MODIFIED Requirements

### Requirement: 여러 받는 사람에게 한 번에 보낸다
`orai send`의 받는 사람 자리에 쉼표로 여럿을 주면 한 메시지를 모두에게 배달해야 한다(SHALL). 하나라도 선언되지 않은 받는 사람이면 아무에게도 보내지 않고, 둘 이상인데 `--thread`가 없으면 거부해야 한다(MUST). 일부만 배달됐으면 성공으로 보고하지 않는다. 그때 결과에는 메시지 ID와 `delivery`(배달된 받는 사람 `delivered`, 실패한 받는 사람 `failed`, 시도하지 않은 받는 사람 `pending`, 오류 `error`)를 내고 종료 코드 1로 끝나야 하며(MUST), 다시 보내지 않는다. `orai todo`와 `orai reply`도 같은 결과를 낸다.

#### Scenario: 두 역할에게 보내기
- **GIVEN** 역할 `manager`와 `engineer`가 선언돼 있다
- **WHEN** `orai send manager,engineer --thread change/add-x '결과'`를 실행한다
- **THEN** 두 메일함에 같은 ID의 메시지가 하나씩 들어가고 `to`에 둘이 있다

#### Scenario: thread 없이 여럿
- **WHEN** `orai send manager,engineer '결과'`를 실행한다
- **THEN** 아무에게도 보내지 않고 종료 코드 2로 끝난다

#### Scenario: 일부만 배달됐다
- **GIVEN** `manager,engineer,reviewer` 가운데 engineer의 메일함에 쓸 수 없다
- **WHEN** `orai send manager,engineer,reviewer --thread t '…' --json`을 실행한다
- **THEN** 결과의 `delivery`가 delivered `manager`, failed `engineer`, pending `reviewer`이고 종료 코드는 1이며, 보낸 쪽 사본이 남는다

### Requirement: 여러 수신자에게 보낸 요청은 수신자마다 판정한다
둘 이상에게 보낸 todo·review_request는 수신자마다 그 수신자가 보낸 답으로 판정해 모두 닫았을 때만 닫혀야 하고, 그 전에는 닫은 수와 수신자마다의 상태(닫은 수신자는 닫은 답의 상태)를 보여야 한다(MUST). `orai inbox --open --sent`와 `orai todo list`가 같은 판정을 쓴다. `--open --sent --json`은 보낸 요청마다 `recipients`(이름 `name`, 상태 `status`, 닫힘 `closed`, 최근 회신 시각 `answered_at`)를 내야 한다(SHALL). 이 컴퓨터에 배달되지 않았다고 기록된 수신자는 `배달 안 됨`으로 보이고 닫힘 판정에서 빠진다. 여럿에게 보낸 question은 답 하나로 닫힌다.

#### Scenario: 여러 수신자에게 보낸 todo
- **GIVEN** `engineer,user`에게 보낸 todo에 engineer만 `상태: 완료`로 답했다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent`와 `orai todo list`를 실행한다
- **THEN** 그 todo가 `2명 중 1명 닫힘 · engineer 완료 · user 답 없음`으로 남고, user도 완료나 반려로 답하면 목록에서 빠진다

#### Scenario: 수신자별 JSON
- **GIVEN** `engineer,user`에게 보낸 todo에 engineer만 `상태: 완료`로 답했다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent --json`을 실행한다
- **THEN** 그 요청의 `recipients`에 engineer(`완료`, closed true, 회신 시각)와 user(`답 없음`, closed false)가 있다

#### Scenario: 배달되지 않은 수신자
- **GIVEN** `engineer,reviewer`에게 보낸 todo가 reviewer에게 배달되지 않았고, engineer가 완료로 답했다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo는 목록에 없다

## ADDED Requirements

### Requirement: AMQ 닫는 label도 닫는 답이다
열린 요청 판정은 받는 쪽이 보낸 회신에 AMQ가 쓰는 닫는 label이 있으면 그 요청을 그 받는 쪽에 대해 닫힌 것으로 봐야 한다(SHALL). todo는 `done`·`merged`·`closed`·`wontfix`, review_request는 `done`·`merged`·`closed`, question은 `done`·`closed`다.

#### Scenario: AMQ done label로 닫았다
- **GIVEN** 보낸 todo에 받은 쪽이 label `done`을 단 status로 답했다(AMQ에서 보낸 답)
- **WHEN** 양쪽이 `orai inbox --open`과 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo는 어느 목록에도 없다
