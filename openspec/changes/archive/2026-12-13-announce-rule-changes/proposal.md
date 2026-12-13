# Proposal

## Why

#126: 0.11.0 doctor는 역할 지침 사본이 뒤처진 것(`guide.<역할>`)을 보이지만, 실행 중인 역할은 doctor를 돌리기 전에는 모르고, 역할 호스트는 끝날 때까지 옛 orai로 돈다. AMQ는 업그레이드나 스킬 버전이 바뀌면 살아 있는 seat마다 passive status를 한 번 보내고, seat마다 알린 버전을 잠금 아래 기록해 중복을 막으며, 배달에 실패하면 다음에 다시 시도한다(upstream `1b4cb62`, #2381).

## What Changes

- 역할의 규칙 버전 = orai 버전 + Orai 스킬(`.agents/skills/orai/`)과 그 역할 지침의 내용 해시. 개발 빌드(`dev`)는 알리지 않는다.
- `orai setup`이 끝난 뒤, 역할을 실행할 때, SessionStart hook이 돌 때(PATH의 새 orai), 실행 중인 역할마다 기록된 규칙 버전과 비교한다. 다르면 자기 메일함에 label `rules-changed`, kind `status`, `notify: passive` 메시지 하나를 넣고 버전을 기록한다. 처음 보는 역할은 기록만 한다. 새 대화로 여는 역할은 문서를 읽으므로 기록만 한다.
- 역할별 잠금(`.orai/roles/<역할>.rules.lock`) 아래에서 판정해 동시에 여러 번 불려도 버전마다 한 번이다. 배달이 실패하면 기록하지 않아 다음 기회에 다시 보낸다. 이 일로 setup, 실행, hook이 실패하지 않는다.

## Capabilities

### Modified Capabilities

- `notifications`: Orai나 지침이 바뀌면 실행 중 역할에 한 번 알린다.

## Impact

- 코드: `internal/runtime/rules.go`, `internal/runtime/runtime.go`(`Launch`, `Capture`), `internal/cli/cli.go`(setup 뒤)
- 문서: `docs/operations.md`(버전 올리기), `docs/architecture.md`(알림)
