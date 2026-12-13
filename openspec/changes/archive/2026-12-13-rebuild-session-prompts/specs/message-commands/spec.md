## ADDED Requirements

### Requirement: 받은 요청마다 닫는 명령을 보인다
`orai inbox`와 `orai inbox <ID>`는 받은 질문·todo·검토 요청을 보일 때 그 요청을 닫는 명령을 `닫기:` 줄로 함께 보여야 한다(SHALL): 질문은 `orai reply`, todo는 `orai todo done`과 `reject`, 형식 있는 검토 요청은 `orai review approve`와 `changes`. 요청이 아닌 메시지와 자기에게 보낸 메시지에는 붙이지 않는다.

#### Scenario: 받은 질문과 todo
- **GIVEN** 받지 않은 question, todo, status가 하나씩 있다
- **WHEN** `orai inbox`를 실행한다
- **THEN** question 아래 `닫기: orai reply <ID>`, todo 아래 `닫기: orai todo done <ID>`가 있고 `닫기:` 줄은 둘뿐이다
