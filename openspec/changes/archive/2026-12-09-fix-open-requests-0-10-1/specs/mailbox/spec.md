## ADDED Requirements

### Requirement: 한도를 넘는 메시지는 보내지 않는다
`send`와 `reply`는 직렬화한 메시지가 메시지 크기 한도(10MB)를 넘으면 아무에게도 배달하지 않고 실패를 알려야 한다(MUST). 받는 쪽이 읽지 못할 메시지를 배달한 뒤 성공으로 보고하지 않는다.

#### Scenario: 큰 본문
- **WHEN** 10MB를 넘는 본문으로 `orai send dev`를 실행한다
- **THEN** 아무것도 배달되지 않고 실패와 한도가 나온다
