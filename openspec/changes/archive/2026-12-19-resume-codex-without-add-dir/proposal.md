# Proposal

## Why

- Codex 0.178.0부터 `codex resume`은 스레드에 저장된 작업 폴더를 되살리고, 함께 넘긴 `--add-dir`는 저장된 로컬 작업 폴더에서 확인될 때만 받는다. 디스크에서 다시 연 스레드는 확인할 수 없어서 재개 전에 "Cannot confirm --add-dir in the current workspace before resuming."로 끝난다. Orai는 재개에도 `--add-dir <프로젝트 폴더>`를 붙이므로 모든 Codex 역할의 이어가기가 실패했다(Pockets `orai pm`).

## What Changes

- Codex 재개 인자에서 `--add-dir`를 뺀다. 새 대화에는 그대로 넘긴다(Codex가 스레드에 저장해 재개 때 되살린다).
- doctor `tool.codex`: Codex가 0.178.0 미만이면 degraded로 알리고 업그레이드를 안내한다. 그 버전에서 `--add-dir` 없이 재개하면 worktree 역할이 프로젝트 폴더에 쓰지 못할 수 있다.

## Capabilities

### Modified Capabilities

- `role-sessions`: 저장된 세션의 재개 인자

## Impact

- 코드: `internal/providers`(`CodexArgs`), `internal/doctor`(`CodexResumeRoots`)
- 문서: architecture(Codex 인자), compatibility(Codex·Claude 확인 버전, 재개 규칙), history, operations(0.15.1 → 0.15.2), README 상태 줄, release 단계 표
