# Proposal

## Why

#102: 0.10.0에서 hook 명령이 바뀌어 Codex 역할은 한 번 `/hooks`에서 다시 신뢰해야 하는데, 끝났는지 볼 방법이 없다. doctor는 "Codex가 실행할 때 확인한다"고만 적고, 역할 상태 파일의 `captured_at`은 실행마다 비워지고 `--fresh`에 보관된다.

## What Changes

- SessionStart hook이 역할을 캡처할 때마다 `.orai/roles/<역할>.hook.json`에 시각과 처리한 orai 버전을 남긴다. 실행과 `--fresh`에 지워지지 않는다.
- doctor에 `hook.codex` 항목: 이 컴퓨터에서 실행한 Codex 역할이 있으면 Codex app-server의 `hooks/list`로 Orai hook의 `trustStatus`를 묻는다. trusted·managed는 healthy, untrusted·modified는 degraded와 "다음에 Codex 역할을 열 때 `/hooks`에서 신뢰"를 보인다. 묻지 못하면 not-checked "알 수 없음"과 기록된 마지막 hook 실행 시각을 함께 보인다.
- `orai status`: 멈춘 Codex 역할의 알림 칸에 마지막 hook 실행 시각과 "신뢰 상태: orai doctor"를 보인다. JSON에 `last_hook_run`.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `role-sessions`: hook 실행 기록과 Codex hook 신뢰 진단.

## Impact

- 코드: `internal/runtime/hooktrust.go`, `internal/runtime/runtime.go`(캡처, `RoleStatus`), `internal/runtime/diagnose.go`, `internal/runtime/view.go`, `internal/state/state.go`
- 문서: `docs/architecture.md`, `docs/operations.md`, `docs/compatibility.md`, `docs/history.md`, 생성 스킬 `references/diagnosis.md`
- 이슈: #102
