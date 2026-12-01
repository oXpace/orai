# Proposal

> 0.8.0 대상이다. 근거는 이슈 #35(0.7.1을 하루 동안 역할 세션으로 쓴 피드백)이고, 사용자가 0.8.0 방향에 맞는 항목을 넣으라고 했다(2026-12-01).

## Why

역할 세션에서 메시지를 주고받는 데 반복 비용이 크다. 회신 제목이 늘 `Re: (no subject)`이고, 같은 thread에 다시 답하려면 긴 ID를 찾아야 하고, 자기에게 남긴 todo가 새 메시지 알림으로 돌아오고, 거의 동시에 온 메시지는 알림이 하나씩 끼어든다. 재개 뒤에는 받지 않은 메시지가 있는지 매번 `orai inbox`로 확인한다.

## What Changes

- 답장 제목: 원본 제목이 비었으면 원본 본문의 첫 줄로 제목을 단다. `orai todo`와 `orai review`는 첫 줄을 제목으로 쓴다.
- `orai reply --thread <thread>`: 그 thread에서 받은 마지막 메시지에 답한다.
- 자기에게 보낸 메시지는 받은 것으로 둔다. 알림이 오지 않고, `orai todo list`에 대기 항목으로 남는다.
- 알림 묶기: 새 메시지를 찾으면 1초 기다렸다가 그사이에 온 것까지 한 번에 알린다. 알림은 여전히 ID만 담는다.
- `orai inbox --peek`이 메시지마다 첫 줄을 보여 준다.
- 재개 문맥(SessionStart hook)에 받지 않은 메시지 수를 넣는다.
- `orai setup`은 mise 설정 파일을 고치지 않는다(지금도 그렇다. 계약으로 고정한다).
- 하지 않는 것: 알림 본문 미리보기(알림은 ID만이라는 계약, 사용자 결정 대기), 대리 발신 표시, 다중 대상(`--cc`), 근거 묶음·병합 뒤 정리 도우미. design에 이유가 있다.

## Capabilities

### New Capabilities

(없음)

### Modified Capabilities

- `mailbox`: 빈 제목 답장의 제목, 자기에게 보낸 메시지
- `message-commands`: `reply --thread`, peek의 첫 줄
- `notifications`: 짧은 시간에 온 메시지 묶기
- `role-sessions`: 재개 문맥의 받지 않은 메시지 수
- `project-config`: setup이 mise 설정을 고치지 않는다

## Impact

- 메일 형식은 그대로다(AMQ schema 1). 자기에게 보낸 메시지는 `inbox/cur`에 바로 들어가고 drained receipt가 남는다.
- 알림은 최대 약 1초 늦어진다.
