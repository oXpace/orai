# Proposal

> 0.8.0 대상이다. 근거는 이슈 #35의 "역할 worktree가 메인 checkout 색인을 쓴다"와, 세션이 하위 세션을 만들며 worktree를 따로 만든다는 사용자 설명(2026-12-01)이다. 규칙은 사용자가 추천안으로 정했다(2026-12-01).

## Why

세션이 하위 세션용 worktree를 만들 때마다 코드 그래프가 없다. 그러면 전역 codegraph 서버가 상위 폴더로 올라가 메인 checkout의 색인을 쓰고, 그 브랜치에서 고친 코드는 결과에 없다. 또 `.codegraph/.gitignore`를 커밋한 프로젝트(Pockets)는 모든 checkout에 빈 `.codegraph` 폴더가 생겨, Orai가 색인이 있다고 잘못 판단했다.

## What Changes

- 색인이 있는지는 `.codegraph/codegraph.db`로 판단한다. 폴더만 있는 것은 색인이 아니다.
- `orai code init`은 현재 폴더가 같은 저장소의 worktree이면 그곳도 맡는다. 색인이 없는 checkout에는 가장 적게 다른 색인을 복사한 뒤 `codegraph sync`로 맞추고, 복사할 색인이 없거나 복사본이 열리지 않으면 처음부터 만든다. `orai setup`도 같은 방법을 쓴다.
- 스킬은 새 worktree에서 코드를 찾기 전에 `orai code init`을 한 번 실행하게 안내한다.
- 하지 않는 것: worktree 생성 훅으로 자동 실행(지원 여부 미확인), 전역 codegraph 설정 변경.

## Capabilities

### Modified Capabilities

- `code-graph`: 색인 판정과 worktree 색인 복사

## Impact

- worktree마다 색인 사본만큼 디스크를 쓴다(Pockets 복제본 57MB).
