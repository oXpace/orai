## ADDED Requirements

### Requirement: 띄운 job이 끝나기를 기다린다
`orai job wait <ID>`는 그 job이 어떤 결과로든 끝날 때까지 기다린 뒤 `orai job run`과 같은 결과 줄과 종료 코드(`passed`만 0, 나머지 1)로 끝나야 한다(SHALL). 끝났는지는 로그의 문구가 아니라 job의 기록과 그 job을 띄운 Orai가 살아 있는지로 판정해야 한다(MUST). 기다림에는 상한이 있어야 하고(기본 60분, `--timeout`), 상한에 닿으면 종료 코드 124로 끝나야 한다(SHALL). 이 명령은 job을 바꾸거나 끝내지 않아야 한다(MUST).

#### Scenario: 실행 중인 job
- **GIVEN** job이 실행 중이다
- **WHEN** 다른 셸에서 `orai job wait <ID>`를 실행한다
- **THEN** job이 끝날 때까지 기다리고, 요약까지 남은 결과와 그 결과의 종료 코드로 끝난다

#### Scenario: 끝난 job
- **WHEN** 이미 끝난 job의 ID로 실행한다
- **THEN** 기다리지 않고 끝난다. `failed`, `changed`, `timeout`, `wait_timeout`, `interrupted`, `cancelled`, `source_mismatch`, `error`는 모두 종료 코드 1이다

#### Scenario: 자리를 기다리는 job
- **GIVEN** job이 다른 job의 자리를 기다린다
- **WHEN** `orai job wait <ID>`를 실행한다
- **THEN** 자리를 잡고 실행이 끝날 때까지 기다린다

#### Scenario: Orai가 죽은 job
- **GIVEN** 끝 상태를 기록하지 못하고 그 job의 Orai가 죽었다
- **WHEN** `orai job wait <ID>`를 실행한다
- **THEN** `job show`와 같이 `interrupted`로 끝난다

#### Scenario: 상한
- **GIVEN** job이 상한 안에 끝나지 않는다
- **WHEN** `orai job wait <ID> --timeout 10m`이 10분에 닿는다
- **THEN** 지금 상태와 기다리는 이유를 보이고 종료 코드 124로 끝나며, job은 계속 돈다

#### Scenario: 없는 ID
- **WHEN** 기록이 없는 ID로 실행한다
- **THEN** 기다리지 않고 job이 없다고 알리며 실패한다

## MODIFIED Requirements

### Requirement: 스킬이 job을 안내한다
생성되는 Orai 스킬은 `orai job` 사용법을 안내해야 한다(SHALL).

#### Scenario: 생성된 스킬
- **WHEN** `orai setup --no-tools` 뒤 `SKILL.md`를 읽는다
- **THEN** `orai job run <task>`, 끝날 때까지 기다린다는 점, 오래 걸리면 호출하는 도구의 백그라운드 실행을 쓰라는 안내, 로그 문구를 기다리는 반복문 대신 `orai job wait <ID>`를 쓰라는 안내가 있다
