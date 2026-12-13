## MODIFIED Requirements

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
