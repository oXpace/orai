# work-status Specification

## Purpose

`orai status`를 역할 세션과 도구의 상태에 한정한다. 열린 요청과 change 진행은 `orai board`(`work-board`)가 보인다.

## Requirements

### Requirement: status는 세션과 도구만 보인다
`orai status`와 `--json`은 역할이 받은 열린 요청과 OpenSpec change 진행을 싣지 않아야 한다(MUST NOT). 새 메시지 수(`메일`)는 알림이 막혔는지 보는 근거로 남긴다. `orai status --changes`는 `orai board --changes`를 안내하고 종료 코드 2로 끝나야 한다(MUST).

#### Scenario: 미결과 작업이 없다
- **GIVEN** 열린 요청과 진행 중인 change가 있는 역할
- **WHEN** `orai status`와 `orai status --json`을 실행한다
- **THEN** 글에 `미결`·`작업` 항목이 없고 JSON에 `open_requests`·`changes`가 없으며, 새 메시지 수는 그대로 있다

#### Scenario: 옮긴 옵션
- **WHEN** `orai status --changes`를 실행한다
- **THEN** 종료 코드 2로 끝나고 오류에 `orai board --changes`가 있다
