# Proposal

## Why

리더가 사용자면 스펙·결과·decision이 `user` 메일함으로 가는데, 사람에게 알리는 경로가 없다. decision을 기다리는 역할은 사람이 메일함을 열 때까지 멈춘다.

## What Changes

- `user` 메일함에 새 메시지가 오면 데스크톱 알림을 띄운다: macOS는 `osascript`, Linux는 `notify-send`가 있을 때만. 2초 제한, 제어 문자 제거.
- 내용은 "user에게 새 메시지 N건 (보낸 역할)"뿐이다. 본문과 ID 목록은 담지 않는다. passive 메시지는 혼자 알리지 않는다.
- 띄우는 쪽은 실행 중인 역할 notifier(Claude 채널 중 알림을 맡은 것, Codex notifier)다. 잠금과 공유 기록(`.orai/roles/user.notice.json`)으로 메시지마다 한 번만 띄우고, 역할이 끝나면 다른 역할이 이어받는다.
- 띄운 알림은 `user`의 알린 기록에 provider `<notifier>/desktop`으로 남아 `orai trace`에 보인다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `notifications`: user 메일함 데스크톱 알림.

## Impact

- 코드: `internal/desktop`(새 패키지), `internal/providers/usernotice.go`, `internal/channel/channel.go`, `internal/providers/providers.go`, `internal/runtime/runtime.go`, `internal/mail/trace.go`(`Sender`)
- 문서: `docs/architecture.md`, `docs/operations.md`, `docs/compatibility.md`
