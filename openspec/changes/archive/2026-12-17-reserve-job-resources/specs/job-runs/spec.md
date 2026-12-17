## ADDED Requirements

### Requirement: 여러 자원을 한 번에 예약한다
`orai.toml`의 `[jobs.resources.<이름>]`(`slots` 또는 `values`)는 프로젝트의 모든 레인과 worktree가 함께 쓰는 자원을, `[jobs.tasks.<task>] requires`는 task가 요구하는 자원을 선언한다. job은 자기 레인의 자리와 요구한 자원마다 자리 하나를 모두 잡았을 때만 task를 시작해야 하고(SHALL), 기다리는 동안에는 어떤 자리도 쥐고 있지 않아야 한다(MUST). 자원 자리는 실행 자리와 같이 task의 자식에게 넘어가고 detach한 프로세스는 놓는다. `values`가 있으면 job은 잡은 자리의 값을 `ORAI_RESOURCE_<이름>`(대문자, `-`는 `_`)으로 task에 넘겨야 한다(SHALL). 없는 자원, `slots` 0, 중복 요구, 개수가 다른 `values`는 설정 오류다. 자원 설정이 없으면 동작은 바뀌지 않는다. 기다린 순서대로 실행된다는 보장은 하지 않는다.

#### Scenario: 겹치는 자원
- **GIVEN** `gradle`, `device` 자원과 `jvm`(gradle), `ui`(gradle, device), `install`(device) task가 서로 다른 레인에 있다
- **WHEN** `jvm`이 실행 중일 때 `ui`와 `install`을 실행한다
- **THEN** `ui`는 기다리고 `install`은 바로 실행되며, `ui`는 `jvm`이 끝나 두 자원이 모두 비면 시작한다

#### Scenario: 자원 값
- **GIVEN** `[jobs.resources.device] values = ["emulator-5554"]`
- **WHEN** device를 요구하는 task가 실행된다
- **THEN** task는 `ORAI_RESOURCE_DEVICE=emulator-5554`를 받고, 기록의 `resources`에 이름·자리·값이 남는다

#### Scenario: 남은 자식
- **GIVEN** device를 요구한 task가 detach 없이 자식을 남기고 끝났다
- **WHEN** device를 요구하는 다른 job을 실행한다
- **THEN** 그 자식이 device를 쥔 동안 새 job은 시작하지 않는다

### Requirement: 오래 기다린 job에게 자원을 양보한다
자원을 요구하며 `[jobs] yield_after`(기본 2분)보다 오래 기다린 job이 있으면, 그보다 늦게 요청된 job은 그 job이 요구하는 자원을 잡지 않아야 한다(SHALL). 겹치지 않는 자원만 요구하는 job, 자원을 요구하지 않는 job은 그대로 진행한다. 관리하는 Orai가 없는 대기 job에는 양보하지 않는다(MUST NOT).

#### Scenario: 계속 들어오는 JVM 시험
- **GIVEN** `ui`(gradle, device)가 device를 기다리며 `yield_after`를 넘겼다
- **WHEN** gradle이 비었을 때 `jvm`을 실행한다
- **THEN** `jvm`은 `waiting_reason` `yield`로 기다리고, `ui`가 시작한 뒤 실행된다

### Requirement: 기다리는 이유를 보인다
기다리는 job의 기록, `orai job show`·`list`와 JSON은 `waiting_reason`(`lane`, `worktree`, `resource`, `yield`, `stale`)과 `waiting_on`(레인 또는 자원, 쥔 job ID, 쥔 프로세스의 pid·명령, 양보할 때는 그 job)을 보여야 한다(SHALL). task를 시작하면 이 둘을 지운다.

#### Scenario: 자원 대기
- **GIVEN** `jvm`이 gradle을 쥐고 실행 중이다
- **WHEN** `ui`가 기다린다
- **THEN** `orai job show <ui>`와 JSON에 `waiting_reason` `resource`, `waiting_on`에 `gradle`과 `jvm`의 job ID, pid가 있다

### Requirement: 자리를 잡은 직후 다시 확인한다
job은 필요한 자리를 모두 잡은 직후 task를 시작하기 전에 취소와 `--wait-timeout`을 다시 확인해야 하고, 어느 하나에 걸리면 task를 시작하지 않고 잡은 자리를 모두 놓아야 한다(MUST). 대기 시간은 실행 제한에서 빼지 않는다.

#### Scenario: 대기 끝의 취소와 시간 초과
- **GIVEN** 자원을 기다리는 job
- **WHEN** 취소되거나 `--wait-timeout`을 넘긴다
- **THEN** task는 시작하지 않고, 그 자원을 요구하는 다른 job은 바로 시작한다
