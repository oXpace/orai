## MODIFIED Requirements

### Requirement: 프로젝트마다 하나씩 실행한다
Orai는 한 프로젝트의 모든 worktree를 통틀어 레인마다 그 레인의 자리 수만큼만 job을 동시에 실행해야 한다(SHALL). 레인을 선언하지 않으면 `default` 레인 하나, 자리 하나다. 자리가 둘 이상인 레인은 worktree마다 한 job만 실행한다. 실행한 task의 자식이 실행 자리를 물려받아 살아 있는 동안에는, Orai가 강제 종료되었더라도 그 자리에서 다음 job을 시작하지 않아야 한다(MUST). 기다린 순서대로 실행된다는 보장은 하지 않는다.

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

## ADDED Requirements

### Requirement: 프로젝트가 정한 요약을 남긴다
`[jobs] summary`가 mise task를 적으면, Orai는 job이 끝난 뒤 그 task를 제한 시간 안에 job의 ID·task·상태·로그 경로를 환경 변수로 주어 실행하고 출력의 앞부분을 결과의 요약으로 남겨야 한다(SHALL). 요약 task의 실패나 초과는 알리기만 하고 job의 결과를 바꾸지 않아야 한다(MUST).

#### Scenario: 요약
- **GIVEN** 요약 task가 로그의 마지막 줄을 출력한다
- **WHEN** job이 실패로 끝난다
- **THEN** 결과는 `failed`이고 요약에 그 줄이 있으며 `run`과 `show`가 보여 준다

#### Scenario: 요약 실패
- **WHEN** 요약 task가 0이 아닌 코드로 끝난다
- **THEN** job 결과는 그대로이고 요약 실패가 기록된다
