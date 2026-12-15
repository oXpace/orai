## ADDED Requirements

### Requirement: Claude 역할의 끊긴 턴을 보인다
Claude 역할 세션은 `Interrupt`, `StopFailure`, `Stop` hook으로 Orai의 hook 명령을 실행해야 한다(SHALL). `Interrupt`와 `StopFailure`는 그 세션의 마지막 턴 끊김(시각, hook 이름, hook이 준 `source`·`reason`·`via`·`error` 값 그대로, 세션 ID)을 기록해야 하고, 같은 세션의 `Stop`은 그 기록을 지워야 한다(SHALL). 다른 실행·subagent·다른 세션의 hook은 기록을 바꾸지 않고 오류도 내지 않아야 한다(MUST). `orai status`는 실행 중인 역할의 기록이 지금 세션의 것일 때만 알림 항목에 끊김과 그 값, 경과 시간을 보이고 `--json`의 `turn_cut`으로 실어야 한다(SHALL). 끊김으로 역할을 다시 깨우거나 다시 알리지 않는다(MUST NOT).

#### Scenario: 사람이 Esc로 끊었다
- **GIVEN** 실행 중인 Claude 역할 dev
- **WHEN** dev 세션에서 `source` user, `reason` stop, `via` terminal인 `Interrupt` hook이 돈다
- **THEN** `orai status dev`의 알림 항목에 `마지막 턴 끊김 (user, stop, terminal`이 있고, `--json`의 `turn_cut.event`는 `Interrupt`다

#### Scenario: 다음 턴이 정상으로 끝났다
- **GIVEN** 끊김 기록이 있는 dev
- **WHEN** 같은 세션에서 `Stop` hook이 돈다
- **THEN** 기록이 지워지고 status에 끊김이 없다

#### Scenario: API 오류
- **GIVEN** 실행 중인 Claude 역할 dev
- **WHEN** `error`가 server_error인 `StopFailure` hook이 돈다
- **THEN** status에 `마지막 턴 실패 (server_error`가 있다

#### Scenario: 다른 세션의 기록
- **GIVEN** 지난 세션의 끊김 기록이 있고 dev가 `/clear`로 새 세션이 됐다
- **WHEN** `orai status dev`를 실행한다
- **THEN** 끊김이 보이지 않는다
