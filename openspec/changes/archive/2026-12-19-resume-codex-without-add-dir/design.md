# Design

- 근거: openai/codex 7903aa4ee(PR #67511), `codex-rs/tui/src/app/startup.rs`의 `SessionSelection::Resume`. 로드되지 않은 스레드는 `thread/read`가 `environments: None`을 돌려주므로(app-server `thread_from_stored_thread`) 넘긴 `--add-dir`를 확인할 수 없다.
- 재개 때 `--add-dir`를 다른 형태로 넘기지 않는다. 저장된 roots가 정본이고, Codex가 거부하는 인자를 남길 이유가 없다.
- 0.178.0 미만 Codex는 실행을 막지 않고 degraded로만 알린다. 그 버전이 재개 때 저장된 roots를 되살리는지 확인하지 않았다.
