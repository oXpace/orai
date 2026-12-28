# Proposal

## Why

역할이 만든 커밋과 이슈·PR이 모두 사람 이름으로 남아 어느 역할이 했는지 알 수 없다.

## What Changes

- 역할 세션의 git 작성자와 커미터 이름을 `<이름> (<역할>)`로 한다. email은 그대로다.
- 역할이 쓰는 이슈·PR·댓글 끝에 `— <역할> (Orai)`를 적게 스킬이 안내한다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `role-sessions`: 역할 세션의 git 이름과 서명 안내를 더한다

## Impact

- 코드: `internal/runtime/gitname.go`, `internal/runtime/roleenv.go`
- 문서: 스킬, 운영 안내, 아키텍처
