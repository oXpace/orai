# Proposal

## Why

#136: 0.12.0 doctor가 Pockets에서 `orai setup`이 방금 갱신한 역할 지침 블록을 "has local changes"(문구 오류 "is has")로 degraded 처리하고 `git push`를 안내했다. 실제로는 커밋하지 않은 변경이고, 프로젝트 폴더에서 도는 역할은 이미 새 지침을 읽는다. 같은 출력의 CodeGraph 경고는 "1.6.7로 만든 색인, 실행 파일도 1.6.7인데 재색인 권고"였다. 실제 이유는 `frameworksChangedSinceIndex`(Go가 새로 감지됨)였다.

## What Changes

- 지침 비교가 커밋하지 않은 수정과 올리지 않은 커밋을 나눠 알리고 각각 `git commit`·`git push`를 안내한다. 커밋하지 않은 차이가 Orai 블록 안뿐이면 healthy로 두고 커밋할 파일만 안내하며, status와 세션 문맥에는 붙이지 않는다.
- CodeGraph 재색인 경고가 status의 실제 이유(바뀐 프레임워크, 추출 버전, CodeGraph 버전)를 적는다.

## Capabilities

### Modified Capabilities

- `role-sessions`: 지침 사본 비교의 로컬 수정 구분
- `code-graph`: 재색인 권고의 이유

## Impact

- 코드: `internal/runtime/guide.go`, `internal/runtime/view.go`, `internal/codegraph/codegraph.go`
- 문서: `docs/architecture.md`, `docs/operations.md`, 스킬 `references/diagnosis.md`
