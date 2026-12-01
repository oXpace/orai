# Proposal

> 초안, 사용자 검토 전이다. 구현하지 않는다(0.9.0 후보, `.agents/notes/0.9.0-plan.md`).

## Why

`MatchPattern`은 쉼표 대안, `{a,b}`, 조각마다 `filepath.Match`, `**`만 읽는다. QMD가 쓰는 `!(a|b)`(extglob 부정)와 앞에 `!`를 붙인 제외 항목을 읽지 못해, 같은 묶음 선언을 두 엔진이 다르게 읽는다(이슈 #48). 0.7.0부터 내장 검색이 기본 엔진이라 이런 패턴을 쓰는 프로젝트(Pockets: QMD 문서 992개, 내장 검색 23개)는 문서 대부분을 찾지 못한다. QMD 자동 sync의 `covers()`도 같은 함수를 써서 하위 폴더 문서 변경을 놓친다.

## What Changes

- 묶음 패턴의 `!(a|b)` 조각과 `!`로 시작하는 제외 항목을 QMD와 같게 읽는다.
- 읽지 못하는 extglob(`@(…)`, `+(…)`, `*(…)`, `?(…)`)을 만나면 `orai doctor`가 그 묶음을 알린다.
- 하지 않는 것: 새 의존성, glob 문법 전체 구현.

## Capabilities

### Modified Capabilities

- `document-search`: 묶음 패턴의 부정과 제외

## Impact

- `internal/shelf/search.go`(`MatchPattern`), 자동 sync의 `covers()`(같은 함수), `internal/doctor`.
