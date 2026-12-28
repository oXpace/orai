# job-runs Specification

## Purpose

여러 worktree의 역할이 테스트와 빌드를 겹치지 않게 실행하고, 어느 코드의 결과인지 서로 읽을 수 있게 한다.

## Requirements

### Requirement: 선언된 task 하나를 지정해 실행한다
`orai job run <task>`는 호출한 위치에서 mise가 보여 주는 전역이 아닌 task 가운데 이름이 정확히 같은 것 하나를 지정해 실행해야 하고, 그 task의 의존 task는 mise가 같은 job 안에서 실행한다(SHALL). task 이름 생략, 옵션, 패턴, 여러 task, 셸 명령은 받지 않아야 한다(MUST). task 이름 뒤 `--` 다음의 인자는 해석하지 않고 순서와 내용 그대로 그 task에 넘겨야 하고(SHALL), job 기록에 남겨 결과와 함께 보여야 한다(SHALL).

#### Scenario: 선언된 task
- **GIVEN** 역할 worktree의 `mise.toml`에 `test` task가 있다
- **WHEN** 그 worktree에서 `orai job run test`를 실행한다
- **THEN** 그 worktree의 `test`가 실행되고 job ID가 출력된다

#### Scenario: 의존 task
- **GIVEN** `check` task가 `lint`와 `test`에 의존한다
- **WHEN** `orai job run check`를 실행한다
- **THEN** 세 task가 job 하나로 실행되고 기록된다

#### Scenario: 패턴과 없는 이름
- **WHEN** `orai job run 'te*'`나 선언되지 않은 이름으로 실행한다
- **THEN** 아무 task도 실행하지 않고 종료 코드 2로 끝난다

#### Scenario: task 이름 생략
- **WHEN** `orai job run`을 task 이름 없이 실행한다
- **THEN** 아무 task도 실행하지 않고 종료 코드 2로 끝난다

#### Scenario: task 인자
- **GIVEN** `test` task가 인자를 받는다
- **WHEN** `orai job run test -- --device "Pixel 9" --verbose`를 실행한다
- **THEN** `test`가 세 인자 `--device`, `Pixel 9`, `--verbose`를 받아 실행되고, `orai job show <ID>`가 그 인자를 보인다

#### Scenario: 구분자 없는 추가 인자
- **WHEN** `orai job run test extra`를 실행한다
- **THEN** 아무 task도 실행하지 않고 종료 코드 2로 끝나며, 인자는 `--` 뒤에 쓰라고 안내한다

### Requirement: 호출자의 위치와 권한으로 실행한다
job은 호출한 프로세스의 자식으로, 호출한 작업 디렉터리와 권한에서 실행되고 입력을 받지 않아야 한다(SHALL). Orai는 job을 샌드박스 밖이나 다른 프로세스에 넘겨 실행하지 않아야 한다(MUST). 역할이 없어도 쓸 수 있다.

#### Scenario: 끝날 때까지 기다림
- **WHEN** `orai job run build`를 실행한다
- **THEN** 명령은 task가 끝난 뒤에 결과와 함께 끝난다

#### Scenario: 다른 프로젝트 폴더
- **GIVEN** 현재 폴더가 `--project`로 준 프로젝트나 그 worktree에 속하지 않는다
- **WHEN** `orai job run test`를 실행한다
- **THEN** 실행하지 않고 오류로 끝난다

### Requirement: 프로젝트마다 하나씩 실행한다
Orai는 한 프로젝트의 모든 worktree를 통틀어 레인마다 그 레인의 자리 수만큼만 job을 동시에 실행해야 한다(SHALL). 레인을 선언하지 않으면 `default` 레인 하나, 자리 하나다. 자리가 둘 이상인 레인은 worktree마다 한 job만 실행한다. 실행한 task의 자식이 실행 자리를 물려받아 살아 있는 동안에는, Orai가 강제 종료되었더라도 그 자리에서 다음 job을 시작하지 않아야 한다(MUST). `orai job detach`로 띄운 프로세스는 예외다. 기다린 순서대로 실행된다는 보장은 하지 않는다.

#### Scenario: 두 worktree
- **GIVEN** 레인 설정이 없고 한 worktree에서 job이 실행 중이다
- **WHEN** 다른 worktree에서 job을 실행한다
- **THEN** 뒤의 job은 실행 중인 job을 알린 뒤 기다렸다가 실행된다

#### Scenario: 강제 종료 뒤 남은 자식
- **GIVEN** job의 Orai 프로세스가 강제 종료됐고 task의 자식은 실행 중이다
- **WHEN** 새 job을 실행한다
- **THEN** 그 자식이 끝날 때까지 새 task는 시작하지 않는다

#### Scenario: job 안의 job
- **WHEN** job으로 실행한 task가 같은 프로젝트의 `orai job run`을 부른다
- **THEN** 안쪽 명령은 기다리지 않고 바로 오류로 끝난다

#### Scenario: 자리가 둘인 레인
- **GIVEN** `[jobs.lanes.build]`가 `slots = 2`, `tasks = ["build"]`이다
- **WHEN** 두 worktree에서 `build`를 실행하고, 그중 한 worktree에서 `build`를 하나 더 실행한다
- **THEN** 앞의 둘은 함께 돌고 셋째는 기다리며, 다른 레인의 task는 이 레인을 기다리지 않는다

#### Scenario: 그냥 띄운 자식
- **GIVEN** task가 `sleep 600 &`처럼 detach 없이 자식을 남기고 끝났다(종료 코드와 무관)
- **WHEN** 새 job을 실행한다
- **THEN** 새 job은 그 자식이 끝날 때까지 실행되지 않는다

### Requirement: 앞 job이 정상이면 계속 기다린다
Orai는 실행에만 기본 제한 시간(60분)을 두고, 실행 자리를 얻은 뒤부터 세야 한다(SHALL). 대기는 자리를 잡은 job을 Orai가 관리하고 있는 동안 기본적으로 끝내지 않아야 한다(MUST). 자리를 잡은 job이 이미 끝났거나, 관리하던 Orai 없이 실행 기한을 넘겼거나, 누구인지 알 수 없는 상태가 1분 동안 이어지면 대기를 끝낸다. `--wait-timeout`을 주면 전체 대기 시간도 제한한다.

#### Scenario: 긴 job 뒤의 대기
- **GIVEN** 앞 job의 실행이 25분 남았다
- **WHEN** `--wait-timeout` 없이 job을 실행한다
- **THEN** 앞 job과 남은 실행 기한을 알리고, 그 job이 끝날 때까지 기다린 뒤 실행한다

#### Scenario: 앞에 여러 job
- **GIVEN** 앞선 두 job이 차례로 50분씩 실행된다
- **WHEN** `--wait-timeout` 없이 job을 실행한다
- **THEN** 100분을 기다리더라도 실패하지 않고 실행된다

#### Scenario: Orai 없이 남은 task
- **GIVEN** 앞 job의 Orai는 강제 종료됐고 task는 실행 기한 안에서 돌고 있다
- **WHEN** 새 job을 실행한다
- **THEN** 기한까지 기다리고, 기한이 지나고 1분 뒤에도 자리가 잡혀 있으면 상태 `wait_timeout`과 자리를 쥔 프로세스의 pid·명령 이름으로 끝난다

#### Scenario: 끝난 job이 남긴 자리
- **GIVEN** 앞 job은 끝났고 그 자식이 실행 자리를 잡고 있다
- **WHEN** 그 상태가 1분 동안 이어진다
- **THEN** 기다리던 job은 task를 실행하지 않고 상태 `wait_timeout`과 자리를 쥔 프로세스의 pid·명령 이름으로 끝난다

#### Scenario: 대기 제한 지정
- **GIVEN** 앞 job의 실행이 25분 남았다
- **WHEN** `--wait-timeout 5m`으로 job을 실행한다
- **THEN** 5분 뒤 task를 실행하지 않고 상태 `wait_timeout`으로 끝난다

#### Scenario: 실행 초과
- **WHEN** task가 실행 제한 시간을 넘긴다
- **THEN** task를 멈추고, task의 종료 코드와 무관하게 상태 `timeout`으로 끝난다

#### Scenario: 쥔 프로세스 표시
- **GIVEN** 앞 job은 끝났고 그 자식이 실행 자리를 잡고 있다
- **WHEN** 새 job이 기다린다
- **THEN** 자리를 쥔 프로세스의 pid와 명령 이름, job 뒤에도 살아야 하면 `orai job detach`로 띄우라는 안내, 끝내는 `orai job cancel <ID>`를 보인다. 기다리는 다른 Orai는 쥔 프로세스로 보이지 않는다

### Requirement: 통과만 성공으로 끝낸다
Orai는 종료한 job을 `passed`, `failed`, `changed`, `timeout`, `wait_timeout`, `interrupted`, `cancelled`, `source_mismatch`, `error` 중 하나로 구분해야 한다(SHALL). `passed`만 종료 코드 0이고, 사용법 오류는 2, 나머지는 1이어야 하며, 자동으로 다시 실행하지 않아야 한다(MUST). 중단 신호, 실행 제한, 취소는 task의 프로세스 그룹 전체를 끝내야 한다(MUST).

#### Scenario: task 실패
- **WHEN** task가 종료 코드 7로 끝난다
- **THEN** 상태는 `failed`, 기록된 task 종료 코드는 7, 명령의 종료 코드는 1이다

#### Scenario: 실행 중 코드 변경
- **GIVEN** 실행을 시작한 뒤 worktree의 HEAD나 무시되지 않는 파일이 바뀌었다
- **WHEN** task가 종료 코드 0으로 끝난다
- **THEN** 상태는 `changed`이고 명령의 종료 코드는 1이다

#### Scenario: 중단 신호
- **GIVEN** 실행 중 Orai가 중단 신호를 받았다
- **WHEN** task가 종료 코드 0으로 끝난다
- **THEN** 상태는 `interrupted`이고 명령의 종료 코드는 1이다

#### Scenario: 실행 준비 실패
- **WHEN** mise가 없거나, task 목록, 잠금, 기록 중 하나를 쓸 수 없다
- **THEN** task 실패로 보고하지 않고 `error`와 원인을 출력하며 종료 코드 1로 끝난다

#### Scenario: 취소
- **GIVEN** TERM을 무시하는 자식을 띄운 job이 실행 중이다
- **WHEN** `orai job cancel <ID>`를 실행한다
- **THEN** 그룹 전체가 TERM, 유예 뒤 KILL을 받고 상태는 `cancelled`이며 실행 자리가 풀린다. 기다리던 job을 취소하면 task를 시작하지 않고 `cancelled`다

#### Scenario: Orai가 없는 job의 취소는 기다리는 job을 건드리지 않는다
- **GIVEN** Orai가 없는 job의 task가 자리를 쥐고, 다른 프로세스의 `orai job run`이 그 자리를 기다린다
- **WHEN** 앞 job을 `orai job cancel <ID>`로 취소한다
- **THEN** 앞 job은 `cancelled`이고, 기다리던 job과 그 프로세스 그룹은 신호를 받지 않고 이어서 실행된다

### Requirement: 결과를 코드 상태와 함께 남긴다
Orai는 job을 요청할 때와 실행을 시작할 때 worktree의 HEAD와 무시되지 않는 내용의 해시를 모두 기록해야 한다(SHALL). 둘이 다르면 시작할 때 알리고 결과에 표시해야 한다(MUST). `--require-same-source`이면 task를 실행하지 않고 `source_mismatch`와 원인을 남겨야 한다(MUST).

#### Scenario: 커밋하지 않은 변경
- **GIVEN** worktree에 커밋하지 않은 수정과 추적하지 않는 파일이 있다
- **WHEN** job을 실행한다
- **THEN** 기록된 해시가 그 내용을 반영한다

#### Scenario: Git 밖
- **GIVEN** 프로젝트가 Git 저장소가 아니다
- **WHEN** job을 실행한다
- **THEN** 코드 상태 없이 결과를 남기고, `--require-same-source`는 사용법 오류다

#### Scenario: 기다리는 사이 파일 변경
- **GIVEN** job이 자리를 기다리는 사이 같은 HEAD에서 파일이 바뀌었다
- **WHEN** 자리를 얻어 실행한다
- **THEN** 바뀐 코드로 실행하고 결과에 기다리는 사이 바뀌었다고 남긴다

#### Scenario: 기다리는 사이 HEAD 교체와 같은 소스 요구
- **GIVEN** `--require-same-source`로 요청한 job이 기다리는 사이 HEAD가 바뀌었다
- **WHEN** 자리를 얻는다
- **THEN** task를 실행하지 않고 상태는 `source_mismatch`, 원인은 HEAD 이동이다. 바뀌지 않았으면 그대로 실행한다

### Requirement: 결과를 읽기 전용으로 보여 준다
`orai job list`와 `orai job show <ID>`는 역할과 무관하게 프로젝트의 job을 사람이 읽는 글과 `--json`으로 보여 줘야 한다(SHALL). 두 명령은 task를 실행하거나 상태를 바꾸지 않아야 한다(MUST).

#### Scenario: 다른 역할의 결과
- **GIVEN** 다른 역할이 보낸 job ID가 있다
- **WHEN** `orai job show <ID>`를 실행한다
- **THEN** 결과, 로그의 끝부분과 경로, 그 job의 worktree가 지금도 같은 코드인지가 나온다

#### Scenario: 낡은 통과
- **GIVEN** 통과한 뒤 그 worktree의 코드가 바뀌었다
- **WHEN** `list`나 `show`로 본다
- **THEN** 그 통과는 현재 코드의 결과가 아니라고 표시된다

#### Scenario: 강제 종료된 job
- **GIVEN** 끝 상태를 기록하지 못하고 Orai 프로세스가 죽었다
- **WHEN** `orai job list`를 실행한다
- **THEN** 그 job은 `interrupted`로 보이고, 실행 자리가 아직 잡혀 있으면 그 사실도 나온다

### Requirement: 스킬이 job을 안내한다
생성되는 Orai 스킬은 `orai job` 사용법을 안내해야 한다(SHALL).

#### Scenario: 생성된 스킬
- **WHEN** `orai setup --no-tools` 뒤 `SKILL.md`를 읽는다
- **THEN** `orai job run <task>`, 끝날 때까지 기다린다는 점, 오래 걸리면 호출하는 도구의 백그라운드 실행을 쓰라는 안내, 로그 문구를 기다리는 반복문 대신 `orai job wait <ID>`를 쓰라는 안내가 있다

### Requirement: 프로젝트가 정한 요약을 남긴다
`[jobs] summary`가 mise task를 적으면, Orai는 job이 끝난 뒤 그 task를 제한 시간 안에 job의 ID·task·상태·로그 경로를 환경 변수로 주어 실행하고 출력의 앞부분을 결과의 요약으로 남겨야 한다(SHALL). 요약 task의 실패나 초과는 알리기만 하고 job의 결과를 바꾸지 않아야 한다(MUST).

#### Scenario: 요약
- **GIVEN** 요약 task가 로그의 마지막 줄을 출력한다
- **WHEN** job이 실패로 끝난다
- **THEN** 결과는 `failed`이고 요약에 그 줄이 있으며 `run`과 `show`가 보여 준다

#### Scenario: 요약 실패
- **WHEN** 요약 task가 0이 아닌 코드로 끝난다
- **THEN** job 결과는 그대로이고 요약 실패가 기록된다

### Requirement: 오래 살 자식은 detach로 띄운다
`orai job detach [--log <파일>] -- <명령…>`은 job 안에서만 쓰고(MUST), 띄운 프로세스가 실행 자리를 물려받지 않게 해야 한다(MUST). 자리 파일을 연 fd는 번호가 아니라 파일로 찾는다. 띄운 프로세스는 새 세션에서 입력 없이 돌고, 그 job의 취소·시간 초과로 끝내지 않아야 한다(MUST). pid·명령·로그를 job 기록에 남겨 `orai job show`가 생존과 함께 보여야 한다(SHALL).

#### Scenario: detach한 자식
- **GIVEN** task가 `orai job detach -- emulator …`로 에뮬레이터를 띄우고 끝났다
- **WHEN** 에뮬레이터가 살아 있는 동안 새 job을 실행한다
- **THEN** 새 job은 기다리지 않고 실행되고, `orai job show <앞 ID>`가 에뮬레이터의 pid와 생존을 보인다

#### Scenario: 번호를 바꾼 자리 fd
- **GIVEN** task가 자리 fd를 다른 번호로 옮긴 뒤 `orai job detach`를 부른다
- **WHEN** 띄운 프로세스가 살아 있는 동안 새 job을 실행한다
- **THEN** 새 job은 기다리지 않고 실행된다

#### Scenario: 취소와 detach
- **GIVEN** 실행 중인 task가 프로세스 하나는 detach로, 하나는 그냥 띄웠다
- **WHEN** `orai job cancel <ID>`를 실행하거나 실행 제한 시간이 지난다
- **THEN** 그냥 띄운 것은 끝나고 detach한 것은 남는다

#### Scenario: job 밖의 detach
- **WHEN** job 밖에서 `orai job detach -- sleep 1`을 실행한다
- **THEN** 아무것도 띄우지 않고 종료 코드 2로 끝난다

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
자원을 기다리며(`waiting_reason` `resource` 또는 `yield`) `[jobs] yield_after`(기본 2분)보다 오래 기다린 job이 있으면, 그보다 늦게 요청된 job은 그 job이 요구하는 자원을 잡지 않아야 한다(SHALL). 겹치지 않는 자원만 요구하는 job, 자원을 요구하지 않는 job은 그대로 진행한다. 관리하는 Orai가 없는 대기 job에는 양보하지 않는다(MUST NOT).

#### Scenario: 계속 들어오는 JVM 시험
- **GIVEN** `ui`(gradle, device)가 device를 기다리며 `yield_after`를 넘겼다
- **WHEN** gradle이 비었을 때 `jvm`을 실행한다
- **THEN** `jvm`은 `waiting_reason` `yield`로 기다리고, `ui`가 시작한 뒤 실행된다

### Requirement: 기다리는 이유를 보인다
기다리는 job의 기록, `orai job show`·`list`와 JSON은 `waiting_reason`(`lane`, `worktree`, `resource`, `yield`, `stale`, `budget`, `pressure`)과 `waiting_on`(레인 또는 자원, 쥔 job ID, 쥔 프로세스의 pid·명령, 양보할 때는 그 job, 예산·압력일 때는 합계나 압력 단계)을 보여야 한다(SHALL). task를 시작하면 이 둘을 지운다.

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

### Requirement: 메모리 예산 안에서만 시작한다
`[jobs.tasks.<task>] memory`(예상 사용량)를 적은 task는, `[jobs.budget] memory`가 있을 때 실행 중인 job들의 `memory` 합과 자기 것이 예산 안일 때만 시작해야 한다(SHALL). 자리와 자원을 모두 잡은 뒤 판정하고, 예산이 안 되면 잡은 것을 모두 놓고 기다린다. 한 task의 `memory`가 예산보다 크면 기다리지 않고 오류로 끝나야 한다(MUST). 예약은 그 job을 관리하는 Orai가 살아 있는 동안만 센다. 실행 중인 job은 예산 때문에 끝내지 않는다(MUST NOT). `memory`를 적지 않은 task는 예산에 묶이지 않는다.

#### Scenario: 자원이 다른 두 무거운 job
- **GIVEN** 예산 12GiB, 서로 다른 레인의 task 둘이 각각 `memory = "8GiB"`
- **WHEN** 하나가 실행 중일 때 다른 하나를 실행한다
- **THEN** 뒤의 job은 `waiting_reason` `budget`으로 기다리다가 앞 job이 끝나면 시작한다

#### Scenario: 예산보다 큰 요청
- **GIVEN** 예산 12GiB, task의 `memory = "20GiB"`
- **WHEN** 그 task를 실행한다
- **THEN** 기다리지 않고 상태 `error`와 두 값을 알리는 메시지로 끝난다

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

### Requirement: 자리를 놓기 전에 결과 파일을 모은다
`[jobs] collect`의 glob(job 폴더 기준, `**`는 여러 폴더)에 맞고 task를 시작하기 직전과 비교해 새로 생겼거나 달라진 파일을, job은 자리를 놓기 전에 자기 기록 폴더로 복사해야 한다(SHALL). 개수·크기 상한을 넘는 파일은 복사하지 않고 기록에 적는다. 요약 task는 `ORAI_JOB_FILES`, `ORAI_JOB_RECORD`, `ORAI_JOB_CWD`, `ORAI_JOB_STARTED_AT`을 받는다.

#### Scenario: 덮어쓴 JUnit XML
- **GIVEN** 첫 job이 실패한 XML을 쓰고, 둘째 job이 같은 경로에 성공 XML을 쓴다
- **WHEN** 첫 job의 기록을 본다
- **THEN** 첫 job이 모은 파일과 요약에는 실패가 남는다

#### Scenario: 수정 시각이 1초 단위인 파일
- **GIVEN** task가 쓴 파일의 수정 시각이 초 단위로 잘려 job의 시작 시각보다 이르다
- **WHEN** job이 끝난다
- **THEN** 그 파일을 모은다

#### Scenario: 이어 달린 두 job
- **GIVEN** 첫 job이 파일을 쓰고 끝난 같은 초에, 아무것도 쓰지 않는 둘째 job이 시작한다
- **WHEN** 둘째 job이 끝난다
- **THEN** 둘째 job은 첫 job의 파일을 모으지 않는다

### Requirement: 남긴 프로세스를 알린다
스스로 끝난 task가 detach하지 않은 자손을 살려 둔 채 끝나면 job은 그것을 `leftover`(pid, 명령)로 기록해야 하고, 그 자손이 자리를 쥐지 않으면 경고해야 한다(SHALL). Orai는 그 자손을 끝내지 않는다.

#### Scenario: 핸들을 닫은 자식
- **GIVEN** task가 실행 자리 파일을 닫은 자식을 띄우고 끝났다
- **WHEN** 같은 레인의 다음 job을 실행한다
- **THEN** 첫 job의 기록에 그 자식이 `leftover`로 남고 경고가 보이며, 다음 job은 기다리지 않는다

### Requirement: 깨진 기록을 빈 큐로 보지 않는다
`orai job list`는 읽을 수 없는 기록을 빼지 않고 상태 `error`와 이유로 보여야 한다(SHALL). 그 ID가 쥔 자리는 비어 있는 것으로 보지 않는다(MUST NOT).

#### Scenario: 깨진 job.json
- **GIVEN** 실행 자리를 쥔 job의 `job.json`이 깨졌다
- **WHEN** `orai job list`를 보고 새 job을 실행한다
- **THEN** 목록에 그 job이 `error`로 보이고, 새 job은 바로 시작하지 않는다

### Requirement: 프로세스를 확인하지 못하면 알린다
`ps`나 `lsof`가 실패해 task가 남긴 프로세스나 자리를 쥔 프로세스를 알 수 없으면, Orai는 "없음"으로 보이지 않고 확인하지 못했다는 사실과 이유를 알려야 한다(SHALL). job 기록에는 `process_note`로 남긴다. job의 결과 상태는 바꾸지 않아야 한다(MUST NOT).

#### Scenario: ps 실패
- **GIVEN** `ps`를 실행할 수 없는 샌드박스
- **WHEN** job이 통과한다
- **THEN** 상태는 `passed`이고, 출력과 `orai job show`가 남은 프로세스를 확인하지 못했다고 알린다

#### Scenario: lsof 실패
- **GIVEN** 자리가 잡혀 있고 `lsof`가 없다
- **WHEN** 자리를 쥔 것이 무엇인지 안내한다
- **THEN** `lsof`로 확인하지 못했다고 적는다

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
