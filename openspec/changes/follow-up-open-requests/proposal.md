# Proposal

## Why

수락한 뒤 멈춘 요청이 알림 없이 묻혀, 오래 걸리는 일과 잊힌 일을 구분할 수 없다(#103). 맡긴 쪽이 기다릴 시한이 없어 기대한 메시지가 오지 않아도 아무도 모른다(`.agents/notes/handoff-stall-analysis.md` 3절). 보낸 요청은 정리할 수단이 이 컴퓨터의 표시뿐이라 상대 목록과 다른 컴퓨터에는 남는다. AMQ는 요청에 follow-up 타이머를 두고(`send --follow-up`), 요청자가 `settled-through` 메일 표식으로 오래된 요청을 양쪽에서 닫는다(`thread settle`).

## What Changes

- `orai inbox --open`(받은·보낸)이 요청마다 경과(마지막 회신, 답이 없으면 보낸 때부터)를 보이고 오래 머문 것부터 정렬한다. `--stale <기간>`은 그만큼 넘게 머문 요청만 보인다. JSON에 `since`를 더한다.
- `orai inbox --settle --before <날짜|기간>`: 요청자가 자기가 보낸 열린 요청을 (thread, 받는 사람)마다 `settled-through` label을 단 decision 메시지 하나로 정리한다. `notify: passive`, `--to`·`--thread`로 좁히고 `--dry-run`으로 미리 본다. 표식은 양쪽 `--open`에서 그 쌍의 그 시점까지 요청을 닫는다. `--close --sent`(이 컴퓨터만)는 그대로 둔다.
- `orai todo`·`orai review`의 `--follow-up <기간>`: 받는 사람 하나인 요청에 시한을 걸고, 시한이 지나도 열려 있으면 맡긴 쪽 메일함에 알림 메시지를 한 번 넣어 깨운다. 닫혔으면 알리지 않고 타이머만 지운다. 타이머는 AMQ와 같은 `follow-ups/<요청-ID>.json`(schema 1)이다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `message-commands`: 경과 표시와 정렬, `--stale`, `--settle`과 `settled-through` 판정.
- `work-actions`: `--follow-up` 시한과 알림.

## Impact

- 코드: `internal/work/work.go`(경과, 정리 표식 판정, follow-up 타이머·알림), `internal/cli/work.go`·`cli.go`(옵션), `internal/channel/channel.go`·`internal/runtime/runtime.go`(알림기가 시한 지난 타이머를 처리)
- 메일함: `agents/<역할>/follow-ups/`(AMQ와 같은 위치와 형식)
- 문서: 도움말, 스킬, `docs/operations.md`
- 이슈: #103
