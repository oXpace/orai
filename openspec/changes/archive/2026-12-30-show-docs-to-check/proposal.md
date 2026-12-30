# Proposal

## Why

`docs.stale`은 `orai doctor`를 실행해야 보인다. 역할은 검토를 요청하거나 완료를 보고하면서 문서를 빠뜨리고, 받는 쪽도 모른다.

역할 worktree에서 `orai doctor`를 실행해도 main checkout을 비교한다. 역할이 고친 코드와 문서가 보이지 않아, 보관 전에 `docs.stale`을 읽는 OpenSpec 동작 `orai-docs`가 그 change의 변경을 놓친다.

## What Changes

- `orai review`(HEAD 검토)와 `orai todo done`이 이번 작업이 바꾼 경로의 확인하지 않은 문서를 한 줄로, `--json`은 `docs_to_check`로 보인다. 보내기와 종료 코드는 그대로다.
- `docs.stale`이 부른 쪽 worktree를 비교한다.

하지 않는 것: 보내기를 막기, 받는 쪽 메시지에 적기.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `work-actions`: 확인하지 않은 문서 보이기
- `doc-ownership`: 비교하는 checkout

## Impact

- 코드: `internal/docowners`, `internal/cli`
- 문서: 도움말, 운영 안내, 아키텍처, README, 역할 스킬
