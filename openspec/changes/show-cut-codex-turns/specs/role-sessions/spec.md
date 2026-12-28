## RENAMED Requirements

- FROM: `### Requirement: Claude 역할의 끊긴 턴을 보인다`
- TO: `### Requirement: 역할의 끊긴 턴을 보인다`

## MODIFIED Requirements

### Requirement: 역할의 끊긴 턴을 보인다
Claude 역할 세션은 `Interrupt`, `StopFailure`, `Stop` hook으로, Codex 역할 세션은 `Interrupt`, `Stop` hook으로 Orai의 hook 명령을 실행해야 한다(SHALL). `Interrupt`와 `StopFailure`는 그 세션의 마지막 턴 끊김(시각, hook 이름, hook이 준 `source`·`reason`·`via`·`error` 값 그대로, 세션 ID)을 기록해야 하고, 같은 세션의 `Stop`은 그 기록을 지워야 한다(SHALL). 다른 실행·subagent·다른 세션의 hook은 기록을 바꾸지 않고 오류도 내지 않아야 한다(MUST). `orai status`는 실행 중인 역할의 기록이 지금 세션의 것일 때만 알림 항목에 끊김과 그 값, 경과 시간을 보이고 `--json`의 `turn_cut`으로 실어야 한다(SHALL). 끊김으로 역할을 다시 깨우거나 다시 알리지 않는다(MUST NOT).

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

#### Scenario: Codex 역할을 Esc로 끊었다
- **GIVEN** 실행 중인 Codex 역할 lead가 Orai의 hook을 신뢰한다
- **WHEN** lead 세션의 턴을 `Esc`로 끊는다
- **THEN** `orai status lead`의 알림 항목에 `마지막 턴 끊김`과 경과 시간이 있고, 다음 턴이 정상으로 끝나면 사라진다

#### Scenario: Codex의 모델 요청 오류
- **WHEN** Codex 역할의 턴이 모델 요청 오류로 끝난다
- **THEN** Codex가 hook을 돌리지 않으므로 기록은 바뀌지 않고, 운영 안내는 이 경우를 알 수 없다고 적는다

### Requirement: Codex hook 신뢰 상태를 진단한다
`orai doctor`는 이 컴퓨터에서 실행한 Codex 역할이 있으면 Codex app-server의 `hooks/list`로 Orai hook(SessionStart, Interrupt, Stop)의 신뢰 상태를 물어 `hook.codex`로 보여야 한다(SHALL). 판정은 Orai hook 명령과 같은 항목만 본다. 모두 trusted·managed면 healthy, 하나라도 untrusted·modified면 degraded와 "다음에 Codex 역할을 열 때 `/hooks`에서 신뢰"를 다음 단계로 보인다. SessionStart와 Interrupt·Stop은 영향이 다르므로 어느 쪽인지 알려야 한다(SHALL). 묻지 못하거나 답을 읽지 못하면 신뢰됨으로 보이지 않고 알 수 없다고(unknown) 기록된 마지막 hook 실행 시각을 보여야 한다(MUST).

#### Scenario: 신뢰가 필요하다
- **GIVEN** Codex가 Orai hook을 modified로 답한다
- **WHEN** `orai doctor`
- **THEN** `hook.codex`는 degraded이고 다음 단계에 `/hooks`가 있다

#### Scenario: 묻지 못했다
- **GIVEN** app-server가 5초 안에 답하지 않는다
- **WHEN** `orai doctor`
- **THEN** `hook.codex`는 not-checked "unknown"이고 마지막 hook 실행 시각을 함께 보인다

#### Scenario: 실행한 Codex 역할이 없다
- **GIVEN** Codex 역할을 선언만 하고 이 컴퓨터에서 실행하지 않았다
- **WHEN** `orai doctor`
- **THEN** app-server를 띄우지 않고 `hook.codex`는 not-checked다

#### Scenario: 사람의 다른 hook
- **GIVEN** 같은 폴더에 신뢰하지 않은 사람의 SessionStart hook이 있고 Orai hook은 trusted다
- **WHEN** 신뢰 상태를 판정한다
- **THEN** 결과는 trusted다

#### Scenario: 끊긴 턴 hook만 신뢰하지 않았다
- **GIVEN** SessionStart는 trusted이고 Interrupt나 Stop은 untrusted다
- **WHEN** `orai doctor`
- **THEN** `hook.codex`는 degraded이고 끊긴 Codex 턴을 보일 수 없다는 것과 `/hooks`를 알린다

#### Scenario: 아직 쓰지 않은 hook
- **GIVEN** Orai를 올린 뒤 Codex 역할을 열지 않아 설정 파일에 Interrupt·Stop이 없다
- **WHEN** `orai doctor`
- **THEN** `hook.codex`는 degraded이고 Codex 역할을 다시 열라고 안내한다

### Requirement: Codex 역할 설정은 프로젝트 설정 파일로 넣는다
Codex 역할을 실행할 때 Orai는 deprecated 옵션(`-c`, `--config`)을 쓰지 않아야 한다(MUST). SessionStart hook은 main checkout의 `.codex/config.toml`에 이름 `Orai session context`(`statusMessage`)로, Interrupt·Stop hook은 `Orai turn record`로, 역할의 추론 강도와 주입하는 MCP 서버는 역할 작업 폴더의 `.codex/config.toml`에 Orai 표식 블록으로 써야 한다(SHALL). 블록 밖의 줄은 바꾸지 않아야 하고(MUST), 파일이 이미 정한 같은 키는 그대로 두고 경고한다. 저장소가 추적하는 파일이나 합치면 TOML로 읽히지 않는 파일은 쓰지 않고 실행을 멈춘다. 추적하지 않는 파일은 git 상태에 나타나지 않게 한다. `--dry-run`은 파일을 쓰지 않는다.

#### Scenario: worktree의 Codex 역할
- **GIVEN** Codex 역할의 작업 폴더가 linked worktree이고 추론 강도와 codegraph MCP가 있다
- **WHEN** 역할을 실행한다
- **THEN** 명령에 `-c`가 없고, main checkout 파일에 hook 블록이, worktree 파일에 추론 강도와 `[mcp_servers.codegraph]` 블록이 있으며, 두 파일이 `git status`에 나오지 않는다

#### Scenario: 사용자가 쓴 줄
- **GIVEN** 역할 작업 폴더의 `.codex/config.toml`에 사용자의 설정과 `[mcp_servers.penpot]`이 있다
- **WHEN** 역할을 두 번 실행한다
- **THEN** 사용자의 줄은 그대로이고 Orai 블록은 한 벌이다

#### Scenario: 저장소가 추적하는 파일
- **GIVEN** `.codex/config.toml`이 커밋돼 있다
- **WHEN** 그 폴더에서 Codex 역할을 실행한다
- **THEN** 파일은 그대로이고 실행은 추적을 끊으라는 안내와 함께 멈춘다
