## ADDED Requirements

### Requirement: 알림을 받지 못하는 역할에 보내면 알린다
메시지를 보내는 명령은 수신 역할이 실행 중이지만 알림이 1분 이상 준비되지 않았으면, 보낸 결과 뒤에 그 역할과 까닭을 한 줄로 알려야 한다(SHALL). 전송 결과와 종료 코드는 바꾸지 않고(MUST), `--json` 출력에는 넣지 않는다.

#### Scenario: hook이 돌지 않은 역할에 보낸다
- **GIVEN** 연 지 2분이 지났고 hook이 돌지 않은 역할 dev
- **WHEN** `orai send dev <본문>`을 실행한다
- **THEN** 메시지는 보내지고 종료 코드는 0이며, dev가 알림을 받지 못한다는 안내와 `orai doctor`가 나온다

#### Scenario: 멈춘 역할에 보낸다
- **GIVEN** 실행 중이 아닌 역할 dev
- **WHEN** `orai send dev <본문>`을 실행한다
- **THEN** 안내 없이 보낸 결과만 나온다
