## ADDED Requirements

### Requirement: 끝난 실행의 잠금은 역할을 막지 않는다
역할 잠금은 실행한 orai가 provider를 기다리는 동안 쥐어야 하고, provider와 그 자손에게 넘기지 않아야 한다(MUST). 마지막 실행이 끝났다고 기록됐는데(`status: stopped`) 다른 프로세스가 잠금을 쥐고 있으면 `orai <역할>`은 새 잠금으로 시작하고, status와 doctor는 실행 중으로 보이지 않아야 한다(SHALL). 실제로 실행 중이라 막을 때는 그 orai의 pid와 다음 행동을 보여야 한다(SHALL).

#### Scenario: 데몬이 잠금을 물려받았다
- **GIVEN** pm의 마지막 실행이 `stopped`이고 다른 프로세스가 `pm.lock`을 쥐고 있다
- **WHEN** `orai pm`
- **THEN** 막히지 않고 시작하며, 그 전에도 `orai status`는 pm을 실행 중으로 보이지 않는다

#### Scenario: 실제로 실행 중
- **GIVEN** pm이 실행 중(`running`, owner_pid 4242)이다
- **WHEN** 다른 터미널에서 `orai pm`
- **THEN** "already running"과 orai pid 4242, 그 터미널이 없으면 그 프로세스를 끝내라는 안내가 나온다
