## ADDED Requirements

### Requirement: reply는 thread로 대상을 고를 수 있다
`orai reply --thread <thread>`는 자기 받은편지함에서 그 thread의, 자기가 보내지 않은 가장 최근 메시지에 답해야 한다(SHALL). 그런 메시지가 없으면 보내지 않아야 한다(MUST).

#### Scenario: 같은 thread에 다시 답하기
- **GIVEN** thread `change/add-x`에서 메시지 두 개를 받았다
- **WHEN** `orai reply --thread change/add-x '확인했다'`를 실행한다
- **THEN** 답장의 refs는 나중에 받은 메시지의 ID다

### Requirement: peek은 첫 줄을 보여 준다
`orai inbox --peek`의 글 출력은 메시지마다 보낸 쪽, kind, thread와 함께 본문 첫 줄을 보여 줘야 한다(SHALL). 메시지를 받지 않아야 한다(MUST).

#### Scenario: 받지 않고 첫 줄 보기
- **GIVEN** 본문 첫 줄이 `change: add-x task: 1.2`인 받지 않은 메시지
- **WHEN** `orai inbox --peek`을 실행한다
- **THEN** 출력에 그 첫 줄이 있고 메시지는 받지 않은 채로 남는다
