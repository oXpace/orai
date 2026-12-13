## MODIFIED Requirements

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

## ADDED Requirements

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
