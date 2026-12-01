## ADDED Requirements

### Requirement: 여러 받는 사람에게 한 번에 보낸다
`orai send`의 받는 사람 자리에 쉼표로 여럿을 주면 한 메시지를 모두에게 배달해야 한다(SHALL). 하나라도 선언되지 않은 받는 사람이면 아무에게도 보내지 않고, 둘 이상인데 `--thread`가 없으면 거부해야 한다(MUST). 일부만 배달됐으면 성공으로 보고하지 않는다.

#### Scenario: 두 역할에게 보내기
- **GIVEN** 역할 `manager`와 `engineer`가 선언돼 있다
- **WHEN** `orai send manager,engineer --thread change/add-x '결과'`를 실행한다
- **THEN** 두 메일함에 같은 ID의 메시지가 하나씩 들어가고 `to`에 둘이 있다

#### Scenario: thread 없이 여럿
- **WHEN** `orai send manager,engineer '결과'`를 실행한다
- **THEN** 아무에게도 보내지 않고 종료 코드 2로 끝난다

### Requirement: 여러 ID를 한 번에 받는다
`orai inbox`에 ID를 여럿 주면 ID마다 받거나, 이미 받았다고 하거나, 찾을 수 없다고 알려야 한다(SHALL). 찾지 못한 ID가 있어도 나머지는 처리하고 종료 코드 1로 끝나야 한다(MUST). ID가 하나일 때의 출력은 바뀌지 않는다.

#### Scenario: 알림 하나의 세 ID
- **GIVEN** 받지 않은 A, 이미 받은 B, 없는 ID C
- **WHEN** `orai inbox A B C`를 실행한다
- **THEN** A는 전문으로 나와 받은 것이 되고, B는 `already received`, C는 찾을 수 없다고 나오며 종료 코드는 1이다
