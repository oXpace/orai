## MODIFIED Requirements

### Requirement: 메모리 압력이 높으면 새 job을 미룬다
`[jobs.budget] pause_on_memory_pressure = true`이면 `memory`를 적은 job은 시스템의 메모리 압력이 경고일 때 `memory`를 예약한 이 프로젝트의 다른 job이 실행 중이면, 위험일 때는 언제나 시작하지 않고(`pressure`) 그 조건이 풀리면 시작해야 한다(SHALL). 경고에서 혼자이고 예산 안이면 바로 시작한다. 대기 사유는 압력 단계, 요청량, 예약량, 예산을 보여야 한다(SHALL). 압력을 읽지 못하는 환경에서는 예산만 쓴다.

#### Scenario: 경고 중 단독 job
- **GIVEN** 압력 읽기가 경고를 돌려주고, 메모리를 예약한 실행 중 job이 없다
- **WHEN** `memory`가 예산 이하인 job을 실행한다
- **THEN** 기다리지 않고 시작한다

#### Scenario: 압력 보류와 재개
- **GIVEN** 압력 읽기가 경고를 돌려주고, 메모리를 예약한 다른 job이 실행 중이다
- **WHEN** `memory`를 적은 job을 실행한다
- **THEN** `pressure`로 기다리고, 앞 job이 끝나거나 압력이 정상으로 바뀌면 시작한다. `memory`를 적지 않은 job은 그동안에도 실행된다

#### Scenario: 위험 단계
- **GIVEN** 압력 읽기가 위험을 돌려주고, 실행 중인 다른 job이 없다
- **WHEN** `memory`를 적은 job을 실행한다
- **THEN** `pressure`로 기다리고, 대기 사유에 `critical`과 요청량·예약량이 나온다. 압력이 경고로 내려오면 시작한다

#### Scenario: 대기 뒤 예약이 남지 않는다
- **GIVEN** 예산을 기다리는 job
- **WHEN** 취소되거나 `--wait-timeout`을 넘기거나 `--require-same-source`가 불일치로 끝난다
- **THEN** 그 job의 예약은 남지 않는다
