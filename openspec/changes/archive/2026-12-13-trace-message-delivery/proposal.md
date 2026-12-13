# Proposal

## Why

#82: 나중에 추가한 역할에 보낸 요청이 그 대화와 어긋나 보였는데, 어느 단계(적재·알림·수신)에서 어긋났는지 사후에 확인할 방법이 없었다. 채널과 notifier는 알린 ID를 상태 파일에 두지만 메시지를 받으면 지운다. AMQ는 `amq trace <id>`로 디스크에 남은 근거만 이어 보이고, 근거가 없는 단계는 성공으로 추정하지 않는다.

## What Changes

- 알린 기록: Claude 채널과 Codex notifier가 알릴 때마다 역할별 `.orai/roles/<역할>.notified.jsonl`에 한 줄씩 남긴다(ID, 시각, provider, pid, 실행 nonce). 256 KiB에서 회전본 하나(`.1`)로 넘긴다. 알림을 막거나 실패시키지 않는다.
- `orai trace <ID> [--json]`: 적재(보낸 편지함 사본과 헤더), 배달(수신자마다 inbox/new·cur·dlq), 알림(수신자 기록), 수신(drained 영수증), 회신(refs로 이 ID를 가리키는 메시지)을 보인다. 단계마다 `evidence`·`no_evidence`·`error`와, 근거가 없으면 다음 단계를 붙인다. 메시지를 찾지 못하면 결과를 모두 보인 뒤 종료 코드 3.
- 다른 메일함은 헤더만 읽고 본문은 보이지 않는다. `trace`는 역할 이름으로 쓸 수 없다(예약어).

## Capabilities

### New Capabilities

- `message-trace`: 메시지 하나의 전달 경로를 디스크 근거로 보인다.

### Modified Capabilities

- `notifications`: 알린 ID를 역할별 기록 파일에 남긴다.

## Impact

- 코드: `internal/providers/ledger.go`, `internal/channel/channel.go`, `internal/providers/providers.go`, `internal/mail/trace.go`, `internal/cli/trace.go`, `internal/config/config.go`(예약어)
- 문서: `docs/architecture.md`, `docs/operations.md`, 생성 스킬 `references/diagnosis.md`
- 이슈: #82 원인 판정에 쓴다(이 변경으로 닫지 않는다)
