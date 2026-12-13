# Proposal

## Why

- #113: `orai inbox --open`과 `--close --dry-run`은 요청의 상태만 보이고, 그 상태가 어느 회신에서 나왔는지는 보이지 않는다. 메일함을 대조한 뒤 "이미 다른 경로로 답했는지", "같은 스레드의 후속이 이 요청의 답인지"를 다시 찾느라 비용이 든다. AMQ trace와 Requests 보기는 판정 근거가 된 회신을 함께 보인다.
- #129: 맡긴 쪽이 요청을 새 요청으로 바꿔도 옛 요청은 양쪽 목록에 남는다. 받은 쪽이 "요청대로 하지 않음"의 이유를 남길 방법도 없다. AMQ는 `thread settle --superseded-by <새 ID> --reason`으로 옛 요청을 닫으며 후속과 이유를 `settled-through` 표식의 context(`superseded_by`, `settlement_reason`)에 남기고, 받은 쪽은 label `deviation`인 직접 status 회신으로 이유를 남긴다(upstream `fb93bc2`, #2062). Orai는 이미 같은 `settled-through` 표식을 읽고 쓴다.

## What Changes

- `orai inbox --open --why`와 `orai inbox --close … --dry-run --why`: 요청마다 그 요청을 refs로 직접 가리키는 메시지(ID, 보낸 쪽, kind, 시각, label, 상태 줄, 대체·이탈 이유)를 근거로, 같은 스레드에서 요청 뒤에 오간 다른 메시지를 참고로 나눠 보인다. JSON은 요청마다 `evidence`와 `related`. 기본 목록은 그대로이고 본문은 보이지 않으며 아무것도 받거나 닫지 않는다.
- `orai inbox --settle <옛-ID> --superseded-by <새-ID> --reason <이유> [--dry-run]`: 내가 보낸 열린 요청을 내가 보낸 더 새 요청으로 대체한다. 옛 요청의 열린 수신자에게 AMQ와 같은 `settled-through` 표식(context `superseded_by`, `settlement_reason`, 깨우지 않음)을 보내 양쪽 `--open`에서 닫는다. 같은 스레드·수신자에 옛 요청보다 먼저 보낸 열린 요청이 있으면 함께 닫히므로 거부하고 그 ID를 알린다.
- `orai reply <ID> --deviation '<이유>'`: 받은 요청에 label `deviation`인 status 회신을 보낸다. 요청은 열린 채로 남는다.
- `orai trace`의 회신 단계가 대체 표식의 후속 요청과 이유, 이탈 회신의 이유를 보인다.

## Capabilities

### Modified Capabilities

- `message-commands`: 요청의 회신 근거 보기, 대체, 이탈 이유.

## Impact

- 코드: `internal/mail`(보내기 context, 회신 옵션), `internal/work`(근거 수집, 대체), `internal/cli/cli.go`·`work.go`·`trace.go`
- 문서: `docs/operations.md`, 생성 스킬의 "요청 닫기"
