## ADDED Requirements

### Requirement: 세션 문맥은 답할 요청 수를 알린다
SessionStart hook이 넣는 재개 문맥과 clear 문맥은 받은 열린 요청(`orai inbox --open`의 판정, 이 컴퓨터의 처리 표시 포함)이 있으면 `답할 요청 N건: orai inbox --open`을 알려야 한다(SHALL). 열린 요청을 읽지 못하면 0건처럼 아무것도 알리지 않는 대신 확인하지 못했다고 알려야 한다(MUST). 메시지를 받지 않는다.

#### Scenario: 답하지 않은 요청이 있는 재개
- **GIVEN** 역할이 받은 question 하나와 todo 하나를 읽었지만 답하지 않았다
- **WHEN** 재개 문맥과 clear 문맥을 만든다
- **THEN** 두 문맥에 `답할 요청 2건: orai inbox --open`이 있다

#### Scenario: 메일함을 읽지 못한다
- **GIVEN** 역할의 처리 표시 파일이 깨져 열린 요청을 판정할 수 없다
- **WHEN** 재개 문맥을 만든다
- **THEN** 문맥에 `답할 요청을 확인하지 못함`과 `orai inbox --open`이 있다
