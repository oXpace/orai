# Proposal

## Why

#107: 역할 세션은 프로젝트 폴더(메인 체크아웃)의 지침 사본을 읽는다. worktree에서 지침을 고쳐 push해도 프로젝트 폴더를 갱신하기 전까지 옛 지침으로 열리고, status·doctor·세션 안내 어디에도 표시가 없다. 프로젝트 폴더는 여러 역할이 쓰므로 역할 세션이 마음대로 pull할 수도 없다.

## What Changes

- doctor에 역할마다 `guide.<역할>`: 지침 파일을 추적 브랜치(`@{u}`)의 같은 경로와 비교해 "뒤처짐"(추적 브랜치가 바뀜)과 "로컬 수정"(프로젝트 폴더에서 바뀜)을 구분해 보인다. 마지막 fetch 기준이며 fetch·pull은 하지 않는다.
- `orai status`: 뒤처지거나 로컬 수정이 있으면 `지침` 칸을 보인다. JSON에 `guide`.
- SessionStart 안내(재개·clear 문맥): 뒤처지거나 로컬 수정이 있으면 한 줄을 더한다.
- git 저장소가 아니거나 추적 브랜치가 없거나 git이 추적하지 않는 지침이면 "비교하지 못함"(doctor not-checked)이고, status와 세션 안내에는 아무것도 붙이지 않는다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `role-sessions`: 역할 지침 사본의 뒤처짐을 알린다.

## Impact

- 코드: `internal/runtime/guide.go`, `internal/runtime/diagnose.go`, `internal/runtime/runtime.go`, `internal/runtime/view.go`
- 문서: `docs/architecture.md`, `docs/operations.md`, 생성 스킬 `references/diagnosis.md`
- 이슈: #107
