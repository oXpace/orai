## ADDED Requirements

### Requirement: 과제 없는 change는 끝난 것으로 세지 않는다
OpenSpec이 셀 과제를 찾지 못한 change를 `변경` 묶음은 `과제 없음`으로 보여야 하고(SHALL), `보관 전`으로 보이거나 세지 않아야 한다(MUST NOT).

#### Scenario: 과제가 없는 change
- **GIVEN** 체크 목록이 없는 change `draft`
- **WHEN** `orai board`를 실행한다
- **THEN** `draft`가 `과제 없음`으로 있고 `보관 전`이 아니다

## MODIFIED Requirements

### Requirement: 변경 묶음은 역할 worktree의 change를 보인다
OpenSpec을 쓰면 `변경`은 역할 worktree마다 `openspec list --json`이 내는 활성 change의 이름, 완료한 task 수/전체 task 수(셀 과제가 없으면 `과제 없음`), 역할을 보여야 하고(SHALL), 모두 체크했지만 보관하지 않은 change를 `보관 전`으로 보여야 한다(MUST). 같은 폴더는 한 번만 읽고, 이름과 진행이 같으면 역할을 한 줄에 묶고 다르면 따로 보인다. 제목 줄은 change 수, 남은 task 수, 보관 전 수를 보인다. `orai board --changes`는 `변경` 묶음만 전부 나열해야 한다(SHALL). 역할이 없으면 프로젝트 폴더를 읽는다.

#### Scenario: 병합 전 진행
- **GIVEN** 역할 worktree에서 `add-x`는 다섯 가운데 둘, `fix-y`는 셋 가운데 셋을 체크했다
- **WHEN** `orai board`를 실행한다
- **THEN** `변경` 묶음에 `add-x 2/5`와 `fix-y 3/3 보관 전`이 역할 이름과 함께 있다

#### Scenario: 같은 폴더를 쓰는 역할
- **GIVEN** 같은 worktree를 쓰는 두 역할
- **WHEN** `orai board`를 실행한다
- **THEN** change마다 한 줄에 두 역할이 있고 `openspec`은 한 번만 실행된다

#### Scenario: 전체 목록
- **GIVEN** 활성 change 열두 개(task가 없는 것 포함)
- **WHEN** `orai board`와 `orai board --changes`를 실행한다
- **THEN** 앞은 열 개와 나머지 수, `orai board --changes`를 보이고, 뒤는 열두 개를 모두 보인다
