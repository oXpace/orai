# Proposal

> 초안, 사용자 검토 전이다. 구현하지 않는다(0.9.0 후보, `.agents/notes/0.9.0-plan.md`).

## Why

QMD 자동 sync는 역할 호스트마다 따로 돈다. 0.8.0(#50)에서 감시를 3초 주기 확인으로 바꿔 파일 핸들 문제는 없어졌지만, 역할이 N개면 같은 문서 목록을 N번 확인한다(#44). 잠금은 sync 실행만 하나로 줄인다. 또 자동 sync만 끌 방법이 없어 QMD 의미 검색까지 끄는 `engine = "builtin"`이 유일한 회피책이고, 자동 sync가 켜져 있는지, 누가 돌리는지, 언제 마지막으로 sync했는지 `status`·`doctor`에 보이지 않는다(#47).

## What Changes

- 프로젝트마다 역할 호스트 하나만 문서를 확인한다. 그 호스트가 끝나면 다른 호스트가 넘겨받는다.
- `[integrations.shelf] autosync = false`로 자동 sync만 끈다(`orai.local.toml`에 두면 이 컴퓨터만). 기본은 켜짐이다.
- `orai doctor`·`orai status`가 자동 sync의 상태(꺼짐, 확인하는 역할, 마지막 sync 시각)를 보인다.
- 하지 않는 것: 파일 핸들 수 진단(원인이 #50으로 사라졌다), 별도 상주 프로세스.

## Capabilities

### Modified Capabilities

- `shelf-autosync`: 프로젝트당 하나만 확인, 끄는 설정, 상태 표시

## Impact

- `internal/shelf/autosync.go`, `internal/config`(새 선택 키, schema 번호는 그대로), `internal/doctor`, `orai status` 글·JSON(필드 추가).
