# Proposal

## Why

- #115: Orai는 Codex 역할의 추론 강도, SessionStart hook, MCP 서버를 `-c`로 넣는다. Codex는 `-c`가 하나라도 있으면 TUI를 공유 app-server 대신 내장 서버로 띄우고(0.177.4 `tui/src/daemon_startup.rs` `config_exclusion`), `--help`는 `-c`를 deprecated로 표시한다. 사용자 원칙(2026-12-13): deprecated된 것은 쓰지 않는다. 결정: 안 ① 프로젝트 설정 파일.
- #125: Codex `/hooks`에 Orai hook이 "Unnamed hook"으로 보인다. AMQ는 `statusMessage`로 이름을 붙였다(upstream `ccd507e`, #1876).

A1 실험(격리 `CODEX_HOME`, 0.177.4, #115 댓글): 프로젝트 `.codex/config.toml`로 넣은 hook·MCP·추론 강도는 공유 데몬에서 모두 동작했고 `codex queue` 알림도 닿았다. linked worktree는 hook을 main checkout의 `.codex/config.toml`에서 읽는다(`config/src/loader/local.rs`, 실측 확인).

## What Changes

- Codex 역할 실행에서 `-c`를 없앤다. 인자는 `resume`, `--model`, `--add-dir`, 프롬프트뿐이다.
- 역할을 실행할 때 Orai가 표식 블록(`# orai:begin …`~`# orai:end`)으로 쓴다: main checkout `.codex/config.toml`에 SessionStart hook(`statusMessage = "Orai session context"`), 역할 작업 폴더 `.codex/config.toml`에 `model_reasoning_effort`와 `[mcp_servers.*]`. 같은 폴더면 한 파일이다. 블록 밖 줄은 바꾸지 않는다.
- 파일이 이미 같은 키를 정하면 그 값을 두고 실행 안내에 경고한다. 합친 결과가 TOML로 읽히지 않으면 쓰지 않고 실행을 멈춘다. 저장소가 그 파일을 추적하면 쓰지 않고 멈춘다. 추적하지 않는 파일은 git이 무시하지 않으면 `.git/info/exclude`에 넣는다. `--dry-run`은 쓰지 않고 쓸 파일(`codex_config`)만 보인다.
- doctor의 hook 신뢰 확인은 `-c` 없이 프로젝트 설정 그대로 `hooks/list`를 묻는다.
- hook 정의가 바뀌므로 Codex가 처음 한 번 `/hooks` 검토를 묻는다(이전 `-c` hook의 신뢰는 쓰지 않는다).

## Capabilities

### Modified Capabilities

- `role-sessions`: Codex 역할 설정을 프로젝트 설정 파일로 넣는다.

## Impact

- 코드: `internal/providers/codexconfig.go`, `internal/providers/providers.go`(`CodexArgs`), `internal/runtime/codexconfig.go`, `internal/runtime/runtime.go`, `internal/runtime/hooktrust.go`
- 문서: `docs/architecture.md`, `docs/operations.md`, `docs/compatibility.md`, 릴리스 노트(올릴 때 `/hooks` 승인 한 번)
