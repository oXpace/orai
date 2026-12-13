## ADDED Requirements

### Requirement: Codex 역할 설정은 프로젝트 설정 파일로 넣는다
Codex 역할을 실행할 때 Orai는 deprecated 옵션(`-c`, `--config`)을 쓰지 않아야 한다(MUST). SessionStart hook은 main checkout의 `.codex/config.toml`에 이름 `Orai session context`(`statusMessage`)로, 역할의 추론 강도와 주입하는 MCP 서버는 역할 작업 폴더의 `.codex/config.toml`에 Orai 표식 블록으로 써야 한다(SHALL). 블록 밖의 줄은 바꾸지 않아야 하고(MUST), 파일이 이미 정한 같은 키는 그대로 두고 경고한다. 저장소가 추적하는 파일이나 합치면 TOML로 읽히지 않는 파일은 쓰지 않고 실행을 멈춘다. 추적하지 않는 파일은 git 상태에 나타나지 않게 한다. `--dry-run`은 파일을 쓰지 않는다.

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
