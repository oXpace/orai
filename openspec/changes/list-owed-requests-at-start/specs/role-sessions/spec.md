## MODIFIED Requirements

### Requirement: 세션 문맥은 답할 요청 수를 알린다
역할 세션을 새로 열거나 다시 열 때의 프롬프트와 SessionStart hook이 넣는 compact 문맥·clear 문맥은 받은 열린 요청(`orai inbox --open`의 판정, 이 컴퓨터의 처리 표시 포함)이 있으면 `답할 요청 N건`과 `orai inbox --open`을 알려야 한다(SHALL). 오래 기다린 순으로 최대 5건을 짧은 ID, 종류, 보낸 역할, 요청 뒤 경과 시간과 함께 보여야 하고, 맡긴 쪽이 건 follow-up 시한이 있으면 남은 시간이나 넘긴 시간을 함께 보여야 한다(SHALL). 5건을 넘으면 나머지 건수를 알린다. 열린 요청을 읽지 못하면 0건처럼 아무것도 알리지 않는 대신 확인하지 못했다고 알려야 한다(MUST). 메시지를 받지 않는다.

#### Scenario: 답하지 않은 요청이 있는 재개
- **GIVEN** 역할이 받은 question 하나와 todo 하나를 읽었지만 답하지 않았다
- **WHEN** 다시 연 세션의 프롬프트, compact 문맥, clear 문맥을 만든다
- **THEN** 세 곳에 `답할 요청 2건`, 두 요청의 짧은 ID와 종류, `orai inbox --open`이 있다

#### Scenario: 시한이 지난 요청
- **GIVEN** 맡긴 쪽이 `--follow-up 10m`으로 보낸 todo를 역할이 읽었고 10분이 넘게 지났다
- **WHEN** compact 문맥을 만든다
- **THEN** 그 요청 옆에 시한을 넘겼다는 표시가 있다

#### Scenario: 여섯 건 이상
- **GIVEN** 답할 요청이 7건이다
- **WHEN** compact 문맥을 만든다
- **THEN** 가장 오래 기다린 5건의 ID가 있고 `외 2건`이 있다

#### Scenario: 메일함을 읽지 못한다
- **GIVEN** 역할의 처리 표시 파일이 깨져 열린 요청을 판정할 수 없다
- **WHEN** compact 문맥을 만든다
- **THEN** 문맥에 `답할 요청을 확인하지 못함`과 `orai inbox --open`이 있다
