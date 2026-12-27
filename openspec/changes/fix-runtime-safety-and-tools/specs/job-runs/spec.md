# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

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
