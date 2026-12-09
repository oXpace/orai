## ADDED Requirements

### Requirement: 일시정지한 역할을 실행 중으로 보이지 않는다
실행 중인 역할의 세션 프로세스가 멈춰 있으면(Ctrl+Z, 프로세스 상태 T) `orai status`는 상태를 `일시정지`로, 알림을 받지 못함으로 보여야 하고 `--json`에 `suspended: true`와 `delivery_ready: false`를 넣어야 한다(SHALL). `orai doctor`는 그 역할을 degraded로 알리고 그 터미널에서 `fg`로 되살리라는 다음 단계를 내야 한다(MUST). 프로세스 상태를 알 수 없으면 멈춘 것으로 보지 않는다.

#### Scenario: Ctrl+Z로 멈춘 역할
- **GIVEN** 실행 중이고 알림이 준비된 역할의 세션 프로세스가 멈춰 있다
- **WHEN** `orai status <역할>`과 `orai doctor`를 실행한다
- **THEN** 상태에 `일시정지`와 `fg`가 나오고 `준비됨`은 나오지 않으며, JSON은 `suspended: true`, doctor는 degraded다

#### Scenario: 되살린 역할
- **GIVEN** 같은 역할을 `fg`로 되살렸다
- **WHEN** `orai status --json`을 실행한다
- **THEN** `suspended`가 없고 알림 준비 판정은 이전과 같다
