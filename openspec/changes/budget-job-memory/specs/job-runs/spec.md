## ADDED Requirements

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
`[jobs.budget] pause_on_memory_pressure = true`이면 `memory`를 적은 job은 시스템이 메모리 압력 경고 이상을 알리는 동안 시작하지 않고(`pressure`), 정상으로 돌아오면 시작해야 한다(SHALL). 압력을 읽지 못하는 환경에서는 예산만 쓴다.

#### Scenario: 압력 보류와 재개
- **GIVEN** 압력 읽기가 경고를 돌려준다
- **WHEN** `memory`를 적은 job을 실행한다
- **THEN** `pressure`로 기다리고, 압력이 정상으로 바뀌면 시작한다. `memory`를 적지 않은 job은 그동안에도 실행된다

#### Scenario: 대기 뒤 예약이 남지 않는다
- **GIVEN** 예산을 기다리는 job
- **WHEN** 취소되거나 `--wait-timeout`을 넘기거나 `--require-same-source`가 불일치로 끝난다
- **THEN** 그 job의 예약은 남지 않는다

### Requirement: 자리를 놓기 전에 결과 파일을 모은다
`[jobs] collect`의 glob(job 폴더 기준, `**`는 여러 폴더)에 맞고 그 job이 시작한 뒤 쓴 파일을, job은 자리를 놓기 전에 자기 기록 폴더로 복사해야 한다(SHALL). 개수·크기 상한을 넘는 파일은 복사하지 않고 기록에 적는다. 요약 task는 `ORAI_JOB_FILES`, `ORAI_JOB_RECORD`, `ORAI_JOB_CWD`, `ORAI_JOB_STARTED_AT`을 받는다.

#### Scenario: 덮어쓴 JUnit XML
- **GIVEN** 첫 job이 실패한 XML을 쓰고, 둘째 job이 같은 경로에 성공 XML을 쓴다
- **WHEN** 첫 job의 기록을 본다
- **THEN** 첫 job이 모은 파일과 요약에는 실패가 남는다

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
