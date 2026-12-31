## MODIFIED Requirements

### Requirement: 닫히지 않은 요청을 다시 찾는다
`orai inbox --open`은 자기 메일함에서 받은 요청(kind question, todo, review_request와 결정 요청) 가운데 닫히지 않은 것을, `--open --sent`는 자기가 보낸 요청 가운데 닫히지 않은 것을 보여 줘야 한다(SHALL). 메시지를 받음 처리하거나 본문을 보여 주거나 다른 역할의 메일함을 읽지 않아야 한다(MUST). 요청은 기대한 답(question에는 answer, review_request에는 판정 줄이나 review_response, todo에는 원본 형식과 상관없이 마지막 상태 줄이 `상태: 완료`·`상태: 반려`인 회신)이나 처리 표시로만 닫힌다. 진행 상황 회신(`상태: 수락`, `상태: 막힘`)으로는 닫히지 않고, 그 상태가 목록의 상태로 보여야 한다(SHALL). 받은 쪽이 요청자에게 닫지 않는 회신(진행 상황, 되묻기, 이탈 이유, 판정 줄 없는 회신)만 보냈으면 답이 없다고 하지 않고, 답했다는 것과 아직 기다리는 것을 함께 보여야 한다(MUST): question은 `답함, 최종 답 대기`, 결정 요청은 `답함, 결정 대기`, review_request는 `답함, 판정 대기`, 상태 줄 없는 todo는 `답 있음, 상태 미확인`. `답 없음`은 받은 쪽이 아무 회신도 하지 않은 요청에만 쓴다. 글과 `--json`, 보낸 쪽과 받은 쪽이 같은 말을 쓴다.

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

#### Scenario: 진행 상황만 보낸 결정 요청
- **GIVEN** lead가 받은 결정 요청에 `orai reply <ID> --kind status '비용을 알아본다'`로만 답했다
- **WHEN** lead가 `orai inbox --open`을, 보낸 dev가 `orai inbox --open --sent`를 실행한다
- **THEN** 두 목록에 그 요청이 `답함, 결정 대기`로 있다

#### Scenario: 되물은 질문
- **GIVEN** 받은 question에 `orai reply <ID> --kind question`으로 되물었다
- **WHEN** `orai inbox --open --json`을 실행한다
- **THEN** 그 요청의 `status`가 `답함, 최종 답 대기`다

#### Scenario: 다른 사람이 가리켰다
- **GIVEN** 요청을 받지 않은 역할이 그 요청을 `refs`로 가리키는 메시지를 요청자에게 보냈다
- **WHEN** 요청자가 `orai inbox --open --sent`를 실행한다
- **THEN** 그 요청은 `답 없음`이다
