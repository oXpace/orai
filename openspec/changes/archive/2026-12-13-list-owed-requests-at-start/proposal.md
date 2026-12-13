# Proposal

## Why

#127: 0.11.0은 재개·clear 문맥에 답할 요청의 **건수**만 넣는다. 역할은 어느 요청이 가장 오래 기다렸는지, 맡긴 쪽이 정한 시한을 넘겼는지 알려면 `orai inbox --open`을 따로 돌려야 하고, 문맥이 짧게 끝나면 그 단계를 건너뛰기 쉽다. AMQ는 턴 경계와 SessionStart 안내에 답할 요청을 ID·경과 시간·다음 시한과 함께 최대 5건 보인다(upstream `9b3d7e4` #2077, `a91da02` #2338).

## What Changes

- 재개 문맥과 clear 문맥의 답할 요청 안내가 건수에 더해 오래 기다린 순으로 최대 5건을 짧은 ID, 종류, 보낸 역할, 요청 뒤 경과 시간과 함께 보인다. 맡긴 쪽이 `--follow-up` 시한을 걸었으면 남은 시간이나 넘긴 시간도 보인다. 5건을 넘으면 나머지 건수를 적는다.
- 10건 이상일 때의 정리 안내와, 메일함을 읽지 못하면 0건이 아니라 오류로 알리는 동작은 그대로다.
- 메시지를 받지 않는다(읽기 전용).

## Capabilities

### Modified Capabilities

- `role-sessions`: 세션 문맥의 답할 요청 안내에 ID·경과·시한을 더한다.

## Impact

- 코드: `internal/runtime/runtime.go`(`owedNote`), `internal/work/followup.go`(시한 읽기)
- 문서: `docs/operations.md`
