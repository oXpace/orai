# Proposal

## Why

`orai inbox`는 받으면 읽음으로 옮긴다. 읽은 질문 뒤에 같은 thread로 참고 메시지가 오면 다음 조회는 "새 메시지 0건"이라, 답하지 않은 질문을 "확인할 요청 없음"으로 잘못 보고했다(이슈 #78). `orai todo list`와 `inbox` 끝의 `unanswered:` 줄은 `orai todo`·`orai review`가 쓴 첫 줄 형식만 세어, 정상 전달한 `send --kind todo`와 질문이 빠졌다(이슈 #79).

## What Changes

- `orai inbox --open`: 자기 메일함에서 받은 요청(question, todo, review_request) 가운데 아직 닫히지 않은 것을 보인다. `--sent`를 더하면 자기가 보내고 아직 닫히지 않은 요청을 보인다. 읽기 전용이며 메시지를 받음 처리하지 않는다.
- 요청이 닫히는 기준은 형식이 아니라 kind다. 형식을 갖춘 todo·검토 요청은 기존 상태·판정 줄로, 형식 없는 요청은 기대한 kind의 답장으로 닫힌다. 형식 없는 todo의 상태는 "답 있음, 상태 미확인"으로 둔다.
- `orai inbox --close <ID>`: 답 없이 처리한 받은 요청을 목록에서 뺀다. 아무에게도 보내지 않는다.
- `inbox` 끝의 `unanswered:` 줄이 같은 기준으로 세고 `orai inbox --open`을 안내한다.
- 하지 않는 것: 다른 역할의 메일함 읽기, 자유 형식 메시지를 todo 형식으로 바꿔 다시 보내기(#79의 "편입"은 kind 기준 판정으로 대신한다), `orai todo list`의 범위 변경.

## Capabilities

### Modified Capabilities

- `message-commands`: 열린 요청 목록, 처리 표시, `unanswered:` 줄의 기준

## Impact

- `internal/mail`·`internal/work`(요청과 답장 짝짓기), `internal/cli`(inbox 플래그), 로컬 상태 `.orai/`에 처리 표시, 도움말·`docs/operations.md`·스킬 안내.
