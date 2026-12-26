## MODIFIED Requirements

### Requirement: 에이전트 명령 이름은 역할 이름이 될 수 없다
`search`, `read`, `code`, `inbox`, `send`, `reply`, `job`, `todo`, `review`, `role`, `board`는 예약어여야 하며 `orai.toml`의 역할 이름으로 쓰면 거부해야 한다(MUST).

#### Scenario: 예약어 역할
- **GIVEN** `[roles.search]`가 있는 `orai.toml`
- **WHEN** 설정을 읽는다
- **THEN** 예약어라는 오류로 거부된다

#### Scenario: job 역할
- **GIVEN** `[roles.job]`이 있는 `orai.toml`
- **WHEN** 설정을 읽는다
- **THEN** 예약어라는 오류로 거부된다

#### Scenario: todo 역할
- **GIVEN** `[roles.todo]`가 있는 `orai.toml`
- **WHEN** 설정을 읽는다
- **THEN** 예약어라는 오류로 거부된다

#### Scenario: role 역할
- **GIVEN** `[roles.role]`이 있는 `orai.toml`
- **WHEN** 설정을 읽는다
- **THEN** 예약어라는 오류로 거부된다

#### Scenario: board 역할
- **GIVEN** `[roles.board]`가 있는 `orai.toml`
- **WHEN** 설정을 읽는다
- **THEN** 예약어라는 오류로 거부된다

### Requirement: 닫히지 않은 요청을 다시 찾는다
`orai inbox --open`은 자기 메일함에서 받은 요청(kind question, todo, review_request와 결정 요청) 가운데 닫히지 않은 것을, `--open --sent`는 자기가 보낸 요청 가운데 닫히지 않은 것을 보여 줘야 한다(SHALL). 메시지를 받음 처리하거나 본문을 보여 주거나 다른 역할의 메일함을 읽지 않아야 한다(MUST). 요청은 기대한 답(question에는 answer, review_request에는 판정 줄이나 review_response, todo에는 원본 형식과 상관없이 마지막 상태 줄이 `상태: 완료`·`상태: 반려`인 회신)이나 처리 표시로만 닫힌다. 진행 상황 회신(`상태: 수락`, `상태: 막힘`)으로는 닫히지 않고, 그 상태가 목록의 상태로 보여야 한다(SHALL). 상태 줄 없는 status 답장만 받은 todo는 상태를 확인하지 못했다고 표시한다.

#### Scenario: 읽은 질문 뒤에 참고 메시지가 왔다
- **GIVEN** 받은 question 하나를 `orai inbox <ID>`로 읽었고, 같은 thread의 참고 메시지도 받았으며, 질문에는 답하지 않았다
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

### Requirement: AMQ 닫는 label도 닫는 답이다
열린 요청 판정은 받는 쪽이 보낸 회신에 AMQ가 쓰는 닫는 label이 있으면 그 요청을 그 받는 쪽에 대해 닫힌 것으로 봐야 한다(SHALL). todo는 `done`·`merged`·`closed`·`wontfix`, review_request는 `done`·`merged`·`closed`, question과 결정 요청은 `done`·`closed`다.

#### Scenario: AMQ done label로 닫았다
- **GIVEN** 보낸 todo에 받은 쪽이 label `done`을 단 status로 답했다(AMQ에서 보낸 답)
- **WHEN** 양쪽이 `orai inbox --open`과 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo는 어느 목록에도 없다

### Requirement: 받은 요청마다 닫는 명령을 보인다
`orai inbox --all`과 `orai inbox <ID>`는 받은 질문·결정 요청·todo·검토 요청을 보일 때 그 요청을 닫는 명령을 `닫기:` 줄로 함께 보여야 한다(SHALL): 질문과 결정 요청은 `orai reply`, todo는 `orai todo done`과 `reject`, 형식 있는 검토 요청은 `orai review approve`와 `changes`. 요청이 아닌 메시지와 자기에게 보낸 메시지에는 붙이지 않는다.

#### Scenario: 받은 질문과 todo
- **GIVEN** 받지 않은 question, todo, status가 하나씩 있다
- **WHEN** `orai inbox --all`을 실행한다
- **THEN** question 아래 `닫기: orai reply <ID>`, todo 아래 `닫기: orai todo done <ID>`가 있고 `닫기:` 줄은 둘뿐이다

## ADDED Requirements

### Requirement: 결정 요청은 답할 때까지 열린 요청이다
kind가 `decision`이고 thread가 `decision/`로 시작하며 `refs`가 없는 메시지는 결정 요청으로, 질문·todo·검토 요청과 같이 열린 요청으로 세어야 한다(SHALL). `orai inbox --open`(`--sent` 포함), `orai inbox`의 답하지 않은 요청 줄, 세션 문구의 받은편지함 줄, `orai board`가 같은 판정을 써야 한다(MUST). 받은 쪽이 그 메시지를 `refs`로 가리키는 `decision`이나 `answer`로 답하면 닫힌다(`orai reply`의 기본 kind는 `decision`이다). 되묻는 질문과 이탈 이유는 닫지 않는다. 답인 `decision`과 `settled-through` 표식은 요청으로 세지 않아야 한다(MUST NOT). `--kind decision`, `--close`, `--settle`도 결정 요청에 쓸 수 있다.

#### Scenario: 읽고 답하지 않은 결정 요청
- **GIVEN** dev가 `orai send lead --kind decision --thread decision/db '…'`로 보냈고 lead가 읽기만 했다
- **WHEN** lead가 `orai inbox --open`을, dev가 `orai inbox --open --sent`를 실행한다
- **THEN** 두 목록에 그 결정 요청이 있고, lead의 `orai inbox` 끝 줄이 decision 1건을 알린다

#### Scenario: 결정했다
- **GIVEN** 같은 결정 요청
- **WHEN** lead가 `orai reply <ID> '2번'`으로 답한다
- **THEN** 두 쪽의 `--open`과 `--open --sent` 어디에도 결정 요청도 그 답도 없다

#### Scenario: 되물었다
- **GIVEN** 같은 결정 요청
- **WHEN** lead가 `orai reply <ID> --kind question '비용은?'`으로 되묻는다
- **THEN** 결정 요청은 lead의 목록에 남고 그 질문은 dev의 목록에 있다

#### Scenario: 정리 표식
- **GIVEN** 같은 결정 요청
- **WHEN** dev가 `orai inbox --settle`로 정리한다
- **THEN** 두 쪽의 목록에 결정 요청도 표식도 없다

#### Scenario: 다른 thread의 decision
- **GIVEN** thread가 `decision/`로 시작하지 않는 `decision` 메시지
- **WHEN** 받은 쪽이 `orai inbox --open`을 실행한다
- **THEN** 그 메시지는 목록에 없다
