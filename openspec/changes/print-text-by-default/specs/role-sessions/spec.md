## MODIFIED Requirements

### Requirement: 역할 상태는 항목표로 보여 준다
`orai status <역할>`은 상태·실행·대화·폴더·알림·메일을 항목표로 내야 한다(SHALL). 인자 없는 `orai status`는 역할마다 같은 항목표를 내고, `--json`이면 역할마다의 JSON을 내야 한다(MUST). 값과 판정은 JSON과 같되 전달 오류는 이번 실행의 것만 보여야 한다. 검색 엔진은 표시하지 않는다.

#### Scenario: 실행 중인 역할
- **GIVEN** 알림이 준비된 실행 중인 역할과 새 메시지 2개
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** `실행 중`, provider·모델·effort, 세션 ID 앞 8자, 작업 폴더, `준비됨`, `새 메시지 2`가 항목마다 한 줄로 나온다

#### Scenario: 멈춘 역할
- **GIVEN** 이어갈 수 있는 멈춘 역할
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 상태에 `멈춤 · 이어가기: orai <역할>`이 나오고 알림은 `-`로 나온다

#### Scenario: 이어갈 수 없는 멈춘 역할
- **GIVEN** 재개 판정이나 작업 폴더 검사를 통과하지 못하는 멈춘 역할
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 이어가기 대신 종료 안내와 같은 다음 행동이 나온다

#### Scenario: 실행한 적 없는 역할
- **GIVEN** 저장된 상태가 없고 실행할 수 있는 역할
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** `멈춤 · 시작: orai <역할>`과 빈 대화(`-`)가 나온다

#### Scenario: 알림 문제
- **GIVEN** 실행 중이지만 알림이 준비되지 않았거나 마지막 전달 오류가 있다
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 알림 항목에 확인된 상태나 오류가 나오고 `준비됨`으로 표시하지 않는다

#### Scenario: 이전 실행이 남긴 전달 오류
- **GIVEN** 실행 중인 역할과 이전 실행의 nonce로 기록된 전달 오류
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 그 오류를 보이지 않고 알림은 `준비 안 됨`으로 나온다

#### Scenario: 없는 역할
- **WHEN** 설정에 없는 이름으로 `orai status <이름>`을 실행한다
- **THEN** 설정된 역할 목록과 함께 종료 코드 2로 끝난다

#### Scenario: 인자 없는 status
- **WHEN** `orai status`를 실행한다
- **THEN** 역할마다 항목표가 나온다

#### Scenario: 인자 없는 status의 JSON
- **WHEN** `orai status --json`을 실행한다
- **THEN** 이전과 같은 JSON이 나온다
