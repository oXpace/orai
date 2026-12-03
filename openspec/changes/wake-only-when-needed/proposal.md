# Proposal

## Why

notifier는 새 메시지마다 알림을 보내 받는 역할의 턴을 시작한다. `orai todo accept`의 수락 회신처럼 받는 쪽이 할 일이 없는 메시지도 턴 하나를 쓰고, 그 턴은 대화 문맥 전체를 다시 읽는다.

## What Changes

- 메시지 머리말의 선택 필드 `notify: passive`(AMQ와 같은 이름과 값)를 읽어, passive 메시지만 남은 동안은 알리지 않는다. 다음에 다른 메시지를 알릴 때 그 ID들을 함께 싣는다.
- `orai todo accept`의 수락 회신을 passive로 보낸다. 반려·막힘·완료 회신과 그 밖의 메시지는 지금처럼 깨운다.
- 알림 경로는 파일 전체가 아니라 머리말만 읽는다. 머리말을 읽지 못한 메시지는 깨우는 것으로 본다.
- 하지 않는 것: `orai send`의 passive 옵션, 우선순위로 알림 거르기, 알림 문구 변경.

## Capabilities

### Modified Capabilities

- `notifications`: passive 메시지는 혼자 알리지 않는다
- `mailbox`: 알림 경로가 머리말의 `notify`만 읽는다
- `work-actions`: 수락 회신은 passive다

## Impact

- `internal/mail`(머리말 필드, 대기 목록), `internal/providers`(notifier·Claude 채널의 알림 판단), `internal/work`(accept), 메일 디스크 형식은 AMQ schema 1과 호환(선택 필드 추가). 릴리스 노트 호환 절.
