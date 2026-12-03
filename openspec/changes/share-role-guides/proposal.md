# Proposal

## Why

`orai setup`은 `.agents/.gitignore` 블록으로 역할 지침(`.agents/roles/`)을 저장소에서 뺀다. 그래서 컴퓨터마다 지침을 따로 고쳐 쓰고, 다른 맥에서 같은 역할을 열면 지침이 다르다. 공유하려면 `guide` 경로를 바꿔야 했다. 사용자 결정(2026-12-02): 역할 지침은 git으로 공유한다.

## What Changes

- `orai setup`이 `.agents/.gitignore` 블록에서 `/roles/`를 빼, 공유 설정(`orai.toml`)에 선언된 역할의 지침이 저장소에 들어가게 한다.
- 이 컴퓨터에만 있는 역할(`orai.local.toml`에만 선언)의 지침은 저장소의 로컬 exclude(`.git/info/exclude` 블록)로 뺀다.
- setup은 아직 추적되지 않는 공유 역할 지침이 있으면 커밋하라고 한 줄 안내한다. 커밋은 하지 않는다.
- 하지 않는 것: 지침 내용 병합, 자동 커밋, 기존 `guide` 경로 이동.

## Capabilities

### Modified Capabilities

- `agent-workflow-guide`: 역할 지침의 공유 범위

## Impact

- `internal/scaffold`(ignore 블록, 로컬 exclude, 안내), 스킬 진단 안내(`skill-diagnosis.md`), `docs/operations.md`(지침 공유 절), 릴리스 노트(동작 변경: 지침이 untracked로 나타남).
