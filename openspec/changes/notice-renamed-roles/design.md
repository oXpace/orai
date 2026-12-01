# Design

## Context

- 실측(2026-12-01): rename 뒤 `lead`가 `dev`의 옛 검토 요청에 `Reply`하면 `requireHandles`가 `unknown or incomplete mailbox: dev`를 낸다. 옛 메일함 폴더는 rename이 비우고 지운다. 새 이름으로 보내는 것은 된다.
- 다른 역할이 받은 메시지의 `from`과 thread(`p2p/dev__lead`)에는 옛 이름이 남는다. AMQ 형식이라 고치지 않는다(`add-role-migration` D3).

## 벤치마킹

| 도구 | 이름이 바뀐 뒤 옛 이름 | 출처 |
|---|---|---|
| GitHub 저장소 이름 변경 (문서, 검색으로 찾고 요지 확인) | 웹과 git 작업을 새 이름으로 이어 준다. 옛 이름으로 새 저장소를 만들면 이어 주기가 끊긴다 | docs.github.com renaming-a-repository |
| Terraform `moved` (문서, `add-role-migration`) | 옛 주소를 새 주소로 옮겼다고 선언에 남기고, plan이 이동을 보여 준다 | `add-role-migration`에서 확인 |

## Decisions

### D1. 기록
rename과 remove는 `.orai/renamed-roles.json`에 `{"<옛>": {"to": "<새>", "at": "<시각>"}}`나 `{"<옛>": {"archived": "<보관 경로>", "at": "<시각>"}}`를 더한다. 같은 옛 이름이 다시 바뀌면 덮어쓴다. `.orai/roles/` 안에 두지 않는다: 그 폴더의 `<이름>.json`은 역할 상태 파일이라, `roles.leftover`가 `renamed`라는 남은 역할로 읽고 그 이름의 역할과 부딪힌다(`internal/runtime/leftover.go`).

### D2. 안내만 하고 보내지 않는다
선언되지 않은 받는 사람이 기록에 있으면 오류 문구에 새 이름이나 보관 사실을 붙이고 종료 코드는 지금과 같다. 자동으로 새 이름에 배달하지 않는다. 받는 사람이 바뀐 것을 보내는 쪽이 알고 다시 보내는 것이 역할 신원 고정 계약과 맞고, 옛 이름을 다시 선언하는 경우와 부딪히지 않는다(GitHub도 이름 재사용 때 이어 주기를 끊는다).

### D3. 옛 이름을 다시 선언하면
`orai.toml`에 그 이름이 다시 선언되면 기록을 쓰지 않는다. 기록은 지우지 않는다.

## Open Questions

없음. 자동 배달은 사용자 결정으로 하지 않는다(0.9.0 계획, 추천안).
