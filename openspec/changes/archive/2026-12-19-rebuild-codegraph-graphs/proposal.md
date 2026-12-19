# Proposal

## Why

- CodeGraph를 올리면 `codegraph status --json`이 `reindexRecommended: true`를 낸다. Orai 0.15.2의 setup(`orai upgrade` 포함)은 그래프가 있으면 "already indexed"로 넘어가고, 진단은 사람에게 실행 파일 절대경로가 붙은 `codegraph index <폴더>`를 안내했다(Pockets `.worktrees/staff`). `orai upgrade --help`는 "다음 setup이 재색인한다"고 약속하므로 문서와 동작이 어긋났다.

## What Changes

- `orai setup`과 `orai code init`이 CodeGraph가 다시 지으라고 하는 그래프(`reindexRecommended`가 참이거나 `index.state`가 complete가 아닌 것)를 `codegraph index --quiet <폴더>`로 다시 짓는다. setup에서 실패하면 그 줄에만 알리고 setup 전체를 실패시키지 않는다.
- doctor·`orai code check`의 재색인 안내는 `orai code init`이다. 실행 파일 경로는 detail(`binary`)에만 둔다.
- guide.* 다음 단계 문구를 줄인다.

## Capabilities

### Modified Capabilities

- `code-graph`: 재색인 권고

## Impact

- 코드: `internal/codegraph`(SetupStep, Lifecycle init, Diagnose), `internal/runtime`(guide 다음 단계), `internal/cli`(`orai code --help`)
- 문서: architecture(CodeGraph), compatibility(CodeGraph 행), operations(재색인 권고, 0.15.2 → 0.15.3), history, README 상태 줄, release 단계 표
