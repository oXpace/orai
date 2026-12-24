## ADDED Requirements

### Requirement: status는 세션과 도구만 보인다
`orai status`와 `--json`은 역할이 받은 열린 요청과 OpenSpec change 진행을 싣지 않아야 한다(MUST NOT). 새 메시지 수(`메일`)는 알림이 막혔는지 보는 근거로 남긴다. `orai status --changes`는 `orai board --changes`를 안내하고 종료 코드 2로 끝나야 한다(MUST).

#### Scenario: 미결과 작업이 없다
- **GIVEN** 열린 요청과 진행 중인 change가 있는 역할
- **WHEN** `orai status`와 `orai status --json`을 실행한다
- **THEN** 글에 `미결`·`작업` 항목이 없고 JSON에 `open_requests`·`changes`가 없으며, 새 메시지 수는 그대로 있다

#### Scenario: 옮긴 옵션
- **WHEN** `orai status --changes`를 실행한다
- **THEN** 종료 코드 2로 끝나고 오류에 `orai board --changes`가 있다

## REMOVED Requirements

### Requirement: 역할 상태에 change 진행을 보여 준다
**Reason**: 프로젝트의 일은 `orai board`가 보인다.
**Migration**: `orai board`, 전체 목록은 `orai board --changes`. JSON은 `orai board --json`의 `changes`.

### Requirement: 진행을 읽지 못하면 빈 것으로 보이지 않는다
**Reason**: `work-board`의 "긴 묶음은 줄이고 확인하지 못한 것은 0과 구별한다"로 옮겼다.
**Migration**: `orai board --json`의 `unknown`.

### Requirement: 역할 상태에 받은 요청 중 닫히지 않은 수를 보인다
**Reason**: 역할이 `orai inbox`에서 보는 것과 겹치고, 수만으로는 누가 누구를 기다리는지 알 수 없다.
**Migration**: `orai board`. JSON은 `orai board --json`의 `mine`, `stalled`, `waiting`.
