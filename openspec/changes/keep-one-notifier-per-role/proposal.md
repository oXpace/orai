# Proposal

## Why

#82(0.9.1, macOS, Claude Code 2.1.334): PM·STAFF에 Design을 추가한 뒤 STAFF가 Design에 보낸 요청이 Design 대화에서 처리되지 않았다. 제보자가 확인한 사실은 다음과 같다.

- Design 세션 ID를 `--resume`한 Claude가 서로 다른 터미널에 둘 있었고, 각각 `orai _channel`을 하나씩 띄웠다. STAFF는 Claude 하나, 채널 하나였다.
- `orai status`는 Design을 `running=true`, `delivery_ready=true`, `last_error=null`로 보였고 받지 않은 메시지는 17건이었다.
- 17건의 ID가 모두 Design 대화 기록에 `queue-operation: enqueue`로 남았지만 그 대화의 응답이나 `orai inbox` 실행은 없었다.

두 번째 Claude가 어떻게 생겼는지는 아직 모른다(제보자 답 대기). `orai <역할>`은 역할 잠금을 잡은 뒤 provider를 띄우므로 같은 역할의 두 번째 실행은 거부돼야 한다. 원인과 무관하게 코드에서 확인한 빈틈은 셋이다.

1. 채널 상태 파일(`<역할>.channel.json`)은 역할 이름 하나로 정해지고, 채널 프로세스는 시작과 종료 때 자기 상태를 무조건 쓴다. 채널이 둘이면 나중에 쓴 쪽이 이기고, `준비됨`이 사람이 보는 대화를 가리키지 않는다.
2. 같은 역할에 채널이 둘이면 둘 다 같은 ID를 각자의 Claude에 알린다. 어느 쪽이 받을지 정해져 있지 않다.
3. 채널은 무엇을 언제 알렸는지 남기지 않는다. 알림이 나갔는데 받지 않은 상태와, 알림이 나가지 않은 상태를 구별할 수 없다. 제보자가 물은 "특정 메시지의 알림이 어느 대화로 갔는지"에 0.9.1은 답할 수 없다.

## What Changes

- 역할마다 알림을 보내는 채널은 하나다. 채널은 역할별 채널 잠금을 잡은 뒤에만 알린다. 잠금을 못 잡은 채널은 대기하고, `channel_ready` 결과로 다른 채널이 알림을 맡고 있다고 알린다. 잠금을 쥔 채널이 등록된 실행이 아니면 잠금을 놓아 등록된 실행의 채널에 넘긴다. 맡은 채널이 끝나면 대기하던 채널이 이어받는다.
- 채널은 역할 상태의 nonce가 자기 nonce와 같을 때만 알린다. 등록된 실행이 아닌 채널은 알리지 않고 대기로 내려간다.
- 채널 상태 파일은 잠금을 가진 채널만 쓴다. 대기 중인 채널은 따로 기록한다.
- 알림 기록: 채널과 Codex notifier가 아직 받지 않은 메시지 가운데 알린 ID와 알린 시각을 상태 파일에 남긴다.
- `orai status`의 알림 항목에 `알렸지만 받지 않음 N건 (가장 오래된 것 M분 전)`과 같은 역할의 대기 채널을 보인다. 대기 채널이 있으면 JSON의 `delivery_ready`도 false다. `orai doctor`는 알린 지 10분이 지나도록 받지 않은 메시지나 대기 채널이 있으면 그 역할을 degraded로 보고한다.
- 하지 않는 것:
  - 받지 않은 메시지를 주기적으로 다시 알리기. design의 Open Questions에 둔다.
  - 두 번째 Claude가 생긴 경로 자체를 막기. 원인을 모르므로 제보자 답을 받은 뒤 별도로 다룬다. 잠금이 뚫린 것으로 확인되면 Orai 결함으로 고친다.
  - 대기 채널을 다른 Claude로 옮기기. 채널은 부모 Claude의 표준 입출력에 묶여 있다.

## Capabilities

### Modified Capabilities

- `notifications`: 역할마다 알림 경로 하나, 등록된 실행만 알림, 알림 기록
- `role-sessions`: `orai status`·`orai doctor`의 알림 항목

## Impact

- `internal/channel`(잠금, nonce 확인, 상태 기록), `internal/providers`(`CodexNotifier`의 알림 기록), `internal/state`(채널 잠금·대기 파일 경로), `internal/runtime`(`roleStatus`, `Diagnose`, 화면), `internal/runtime/migrate.go`(역할 이름 변경 때 새 상태 파일 처리).
- 문서: `docs/architecture.md`(상태 파일 표, 알림 경로), `docs/operations.md`(알림 문제 진단·복구 절차).
- `wake-only-when-needed`와 같은 알림 경로(`channel.poll`, `CodexNotifier.deliver`)를 고친다. 그 change보다 먼저 넣는다(design D6).
- 이슈: #82는 이 change와 원인 판정이 모두 끝나야 닫는다.
