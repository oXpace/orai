## ADDED Requirements

### Requirement: 한 결정 요청에는 한 번만 답한다
`orai reply`는 보내는 사람이 그 결정 요청에 이미 `decision`이나 `answer`로 답했으면 두 번째 `decision`이나 `answer`를 보내지 않고 종료 코드 2로 끝나야 한다(SHALL). 앞선 답의 ID와 결정을 바꾸는 명령을 알려야 하고(MUST), 그 명령은 요청자에게 배달되어야 한다(MUST). 그 요청의 ID를 직접 가리키는 자기 답만 세고, 되묻는 질문, status, 이탈 이유, 다른 사람의 답은 세지 않아야 한다(MUST NOT). 결정 요청이 아닌 메시지의 회신은 막지 않는다. 앞선 답을 확인하지 못하면 보내야 한다(MUST). 이 컴퓨터에서 동시에 보낸 두 답은 차례로 판정해 하나만 배달해야 한다(SHALL). 5초 안에 차례를 얻지 못하면 확인하지 못한 것으로 보고 보낸다.

#### Scenario: 두 번 답한다
- **GIVEN** lead가 결정 요청에 `orai reply <ID> '1번'`으로 답했다
- **WHEN** lead가 `orai reply <ID> '2번'`을 실행한다
- **THEN** 배달하지 않고 종료 코드 2로 끝나며, 앞선 답의 ID와 바꾸는 명령을 보인다

#### Scenario: 결정을 바꾼다
- **GIVEN** 두 번째 답이 거부됐다
- **WHEN** 안내한 명령을 새 결정으로 고쳐 실행한다
- **THEN** 요청자가 그 요청을 가리키는 status 회신을 받고, 새 열린 요청은 생기지 않는다

#### Scenario: 되물은 뒤 답한다
- **GIVEN** lead가 결정 요청에 question으로 되물었다
- **WHEN** lead가 `orai reply <ID> '2번'`을 실행한다
- **THEN** 답이 배달된다

#### Scenario: 동시에 답한다
- **WHEN** 같은 역할의 두 프로세스가 같은 결정 요청에 동시에 답한다
- **THEN** 하나만 배달된다
