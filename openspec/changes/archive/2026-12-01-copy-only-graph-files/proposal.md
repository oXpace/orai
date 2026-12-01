# Proposal

## Why

0.8.0의 색인 복사가 원본 `.codegraph/`를 통째로 복사해, 원본을 쓰는 서버의 `writer.pid`·`daemon.pid`까지 옮겼다. `writer.pid`에는 경로 없이 pid만 있어서 복사본의 CodeGraph 서버는 원본 서버가 쓰기 잠금을 잡았다고 보고 auto-sync 없이 읽기 전용으로 떴다. 고친 코드가 그래프에 반영되지 않는데 Orai는 성공으로 보고했다(이슈 #56, CodeGraph 1.6.2 실측).

## What Changes

- 색인 복사는 `codegraph.db`와 `codegraph.db-wal`만 옮긴다. 잠금·로그·소켓 파일과 `-shm`은 옮기지 않는다.

## Capabilities

### Modified Capabilities

- `code-graph`: 새 worktree의 색인 복사가 옮기는 파일

## Impact

- `internal/codegraph/seed.go`. 0.8.1 패치.
