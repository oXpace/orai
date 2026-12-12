# Design

## Context

벤치마킹(AMQ v0.230.0 `docs/trace.md`, upstream): `amq trace <id> [--json]`은 읽기 전용으로 메일함 사본, 배달 위치, 영수증, refs로 이어진 회신, 좌석마다 남기는 알림 시도 기록(`notification-attempts.jsonl`과 회전본 하나)을 잇는다. 단계마다 `evidence`·`no_evidence`·`error`, 근거가 없으면 `detail`과 `next_step`을 붙이고, 알림 성공을 깨우기 상태·메일 파일·영수증에서 추정하지 않는다. 기록은 `ledger_absent`·`ledger_present_no_record`·`record_present`로 구분한다. 못 찾으면 결과를 다 낸 뒤 종료 코드 3.

## Decisions

- 명령 이름은 AMQ와 같은 `orai trace`. 메시지 원문 읽기(`orai read`)와 목적이 달라 옵션으로 붙이지 않는다.
- 기록 파일은 Orai 상태(`.orai/roles/`)라 AMQ 형식과 무관하다. 한 줄 = 알린 ID 하나: `{"id","at"(UTC RFC3339),"provider","pid","nonce"}`. 한 번 알린 ID들은 한 번의 write로 붙인다.
- 기록은 알림(emit, `codex queue`)이 성공한 뒤 쓰고 실패를 무시한다. 기록은 trace의 근거이지 전달의 일부가 아니다. Claude는 알림을 맡은 채널만 알리므로 쓰는 쪽도 하나다.
- 상한 256 KiB, 넘으면 `.1`로 옮긴다(회전본은 하나). 읽을 때는 회전본부터 모든 기록을 보인다. 새 실행이 같은 ID를 다시 알리면 nonce가 다른 기록이 하나 더 생긴다. 잘린 마지막 줄은 건너뛴다.
- passive 메시지는 혼자 알리지 않으므로 기록이 없는 게 정상이다. trace는 그 사실을 알림 단계의 detail로 적는다.
- 이 버전 전에 보낸 메시지에는 기록 파일이 없다(`ledger_absent`). 다음 단계는 "알림을 보냈다고 추정하지 않는다"와 지금 상태를 볼 명령(`orai status <역할>`)이다.
- 헤더만 읽는다(`mail.ReadHeader`, 앞 64 KiB에서 헤더만 디코드). JSON 스키마는 `orai/trace/v1`: `{schema, message_id, status(found|partial|not_found), legs{message,delivery,notification,receipt,reply}}`.
- 짧은 ID(끝 8자리)는 모든 메일함에서 찾고, 둘 이상이면 전체 ID를 요구한다.
- AMQ의 `route`·`--follow`(다른 프로젝트 루트)는 옮기지 않는다. Orai 메일함은 프로젝트 하나다.
- 배달 위치는 파일이 있는지로 정한다. 헤더를 읽지 못한 사본(손상, dlq로 옮겨진 것)도 그 자리에 있다고 보이고, 읽지 못한 이유를 적재 단계에 적는다. 보낸 쪽 사본까지 읽지 못하면 적재는 `error`, 전체는 `partial`이다.
- 회신 단계는 refs로 이 ID를 가리키는 모든 메시지다. 정리 표식(`settled-through`)과 follow-up 알림도 refs를 가지므로 label을 함께 보인다.
- 역할 이름 바꾸기·지우기는 알린 기록(회전본 포함)과 hook 기록을 다른 상태 파일처럼 옮기거나 보관한다. 새 이름에 이미 있으면 새 이름의 것을 둔다.
