## MODIFIED Requirements

### Requirement: 알림을 받지 못하는 까닭을 보인다
실행 중인 역할의 알림이 준비되지 않았으면 `orai status`는 알림 항목에 까닭을 보이고 `--json`의 `not_ready`에 `reason`, `detail`, `since`를 넣어야 한다(SHALL). 까닭은 hook이 돌지 않음(`hook_not_run`), 이번 실행에서 hook이 거부함(`hook_refused`), 마지막 알림 실패(`delivery_failed`), 알림 연결 대기(`notifier_waiting`), Claude Code가 알림을 버림(`channel_off`)이다. `orai doctor`는 그 상태가 1분 이상 이어진 역할과, 기다려도 달라지지 않는 `channel_off`인 역할을 degraded로 알리고 그 역할 터미널에서 할 일을 적어야 한다(SHALL). 일시정지와 대기 채널은 각자의 안내를 따른다.

#### Scenario: hook이 돌지 않은 Codex 역할
- **GIVEN** 연 지 2분이 지났고 SessionStart hook이 돌지 않은 Codex 역할
- **WHEN** `orai status <역할>`과 `orai doctor`를 실행한다
- **THEN** 알림 항목은 `준비 안 됨 · hook이 아직 돌지 않음`이고, doctor는 `role.<역할>`을 degraded로 알리며 `/hooks` 신뢰와 첫 입력을 안내한다

#### Scenario: hook이 거부했다
- **GIVEN** 이번 실행이 시작된 뒤 hook이 신원 기록을 거부한 역할
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 알림 항목에 거부한 까닭이 나온다

#### Scenario: 막 연 역할
- **GIVEN** 연 지 1분이 지나지 않은, 알림이 준비되지 않은 역할
- **WHEN** `orai doctor`를 실행한다
- **THEN** 알림이 준비되지 않았다는 이유로 degraded가 되지 않는다

## ADDED Requirements

### Requirement: Claude Code가 알림을 버리는 환경을 알린다
Claude Code가 channel 알림을 버리게 하는 환경변수가 켜져 있으면 `orai <역할>`의 시작 화면은 변수 이름과 알림이 오지 않는다는 것을 경고해야 한다(SHALL). 그 실행의 알림은 준비된 것으로 보이지 않아야 하고(MUST NOT), `channel_ready`의 결과는 역할에게 `orai inbox`로 확인하라고 알려야 한다(SHALL). Claude Code 설정 파일의 `env`에 있는 변수도 실행 뒤에는 같은 방식으로 알린다. Orai는 사용자의 환경변수를 바꾸지 않아야 한다(MUST NOT).

대상은 `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC`, `DISABLE_TELEMETRY`(비어 있지 않으면 `0`이어도), `CLAUDE_CODE_DISABLE_FEATURE_FLAGS`, `DISABLE_GROWTHBOOK`, `DO_NOT_TRACK`(참일 때)이다.

#### Scenario: 알림을 끄는 변수로 실행
- **GIVEN** 셸에 `DISABLE_TELEMETRY=0`이 있다
- **WHEN** Claude 역할을 `orai <역할> -q`로 연다
- **THEN** `DISABLE_TELEMETRY` 때문에 알림을 받지 않는다는 경고가 나오고 역할은 열린다

#### Scenario: 실행 중인 역할의 상태
- **GIVEN** Claude Code 설정 파일의 `env`에 `DISABLE_TELEMETRY`가 있고 Claude 역할이 실행 중이다
- **WHEN** `orai status <역할>`과 `orai doctor`를 실행한다
- **THEN** 알림 항목은 `준비 안 됨 · Claude Code가 알림을 받지 않음: DISABLE_TELEMETRY`이고, doctor는 바로 degraded로 알리며 그 변수 없이 다시 열라고 안내한다

#### Scenario: 꺼진 값
- **GIVEN** `DO_NOT_TRACK=0`이 있다
- **WHEN** Claude 역할을 연다
- **THEN** 경고하지 않고 알림은 평소처럼 준비된다
