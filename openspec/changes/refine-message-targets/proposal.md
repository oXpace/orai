# Proposal

> 초안, 사용자 검토 전이다. 구현하지 않는다(0.9.0 후보, `.agents/notes/0.9.0-plan.md`).

## Why

- 같은 결과를 결정권자와 검토자에게 따로 두 번 보냈다(#35·#41의 남은 항목). 메일함의 `Send`는 받는 사람 여럿을 받지만 `orai send`는 하나만 받는다.
- 알림 하나에 ID가 여럿이면 `orai inbox <ID>`를 ID마다 부른다(#37의 남은 항목). 0.8.0에서 `already received`와 1초 묶기는 넣었다.

## What Changes

- `orai send a,b <본문>`: 쉼표로 받는 사람 여럿에게 한 메시지를 보낸다. thread가 필요하다.
- `orai inbox <ID> <ID>…`: ID마다 받거나, 이미 받았다고 하거나, 찾을 수 없다고 한다. 한 ID일 때의 출력은 그대로다.
- 하지 않는 것: GitHub 댓글 같은 외부 게시, `reply`의 다중 대상, 알림 내용 바꾸기.

## Capabilities

### Modified Capabilities

- `message-commands`: 여러 받는 사람, 여러 ID

## Impact

- `internal/cli`(`send`, `inbox`), `--json` 출력(여러 ID일 때 배열, 필드는 그대로). 메일함 형식 그대로(AMQ schema 1의 `to`는 원래 목록이다).
