# Proposal

## Why

Claude 역할은 `Esc`나 API 오류로 턴이 끊기면 `orai status`와 `orai board`가 보이지만, Codex 역할은 같은 hook이 없다고 보고 빠져 있었다. Codex 0.180.0에는 `Interrupt`와 `Stop` hook이 있다.

## What Changes

- Codex 역할의 `.codex/config.toml` 블록에 `Interrupt`와 `Stop` hook을 더하고, 끊긴 턴을 Claude와 같은 자리에 보인다.
- `orai doctor`의 `hook.codex`가 세 hook의 신뢰 상태를 모두 본다.
- 올린 뒤 처음 여는 Codex 역할에서 `/hooks` 검토를 한 번 더 묻는다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `role-sessions`: 끊긴 턴 표시를 두 provider로 넓히고, Codex hook 신뢰 진단과 설정 파일 요구를 고친다

## Impact

- 코드: `internal/providers/codexconfig.go`, `internal/runtime/status.go`, `internal/runtime/hooktrust.go`
- 문서: 운영 안내(마이그레이션 포함), 아키텍처, 호환성, 진단 스킬
