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
- **THEN** `orai job run <task>`, 끝날 때까지 기다린다는 점, 오래 걸리면 호출하는 도구의 백그라운드 실행을 쓰라는 안내가 있다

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
