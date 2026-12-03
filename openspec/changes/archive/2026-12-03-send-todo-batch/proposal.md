# Proposal

## Why

하루 계획을 5~7개 과제로 나눠 한 역할이나 여러 역할에 맡길 때, `orai todo`를 과제마다 실행하고 발신 기록과 작업 목록을 다시 대조했다(이슈 #80). 과제마다 받는 사람, 완료 조건, thread가 달라 `send a,b`(같은 본문을 여럿에게)로는 묶을 수 없다.

## What Changes

- `orai todo --batch <파일|->`: JSON 배열의 항목마다 기존 단건 `orai todo`와 같은 형식으로 보내고, 항목마다 받는 사람·thread·메시지 ID·결과(sent, skipped, failed)를 낸다.
- 보내기 전에 모든 항목을 검사해, 하나라도 잘못되면(선언되지 않은 역할, 없는 change, 빠진 필드) 아무것도 보내지 않는다.
- 같은 목록을 다시 실행하면 이미 보낸 항목(같은 받는 사람, thread, 첫 줄을 자기가 보낸 기록이 있음)은 건너뛰고 나머지만 보낸다.
- 하지 않는 것: 상대의 수락 판정(기존 todo 상태로 본다), 받은 todo에 대한 일괄 회신, 다른 형식(YAML, TOML) 입력.

## Capabilities

### Modified Capabilities

- `work-actions`: todo 일괄 등록

## Impact

- `internal/work`(일괄 등록, 보낸 기록 조회), `internal/cli`(todo 플래그), 도움말·`docs/operations.md`·스킬 안내.
