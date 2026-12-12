# Design

## Context

`work.Open`은 보낸 순서(ID)로 정렬하고 경과를 보이지 않는다. `orai inbox --close --sent`는 이 컴퓨터의 파일에만 적는다(0.10.1). 기대한 회신이 오지 않을 때 맡긴 쪽을 다시 깨우는 경로는 없다.

벤치마킹(AMQ v0.230.0, upstream):
- `thread open`은 오래된 순으로 보이고 `--limit`을 정렬 뒤에 적용한다.
- `thread settle --older-than <기간> [--owed-by] [--thread] [--dry-run]`(`docs/cli.md`): 요청자가 (thread, owner)마다 label `settled-through`인 decision 하나를 보내고, refs가 가리킨 anchor와 같은 쌍·같은 thread에서 anchor 이전 요청을 닫는다(`internal/thread/obligation.go`의 `settleThrough`). 요청자만 정리한다.
- `send --follow-up <기간>`(`internal/followup/followup.go`): 받는 사람 하나일 때만, 보낸 쪽 메일함 `follow-ups/<request-id>.json`(schema 1: request_id, to, thread, subject, request_kind, sent, due, notice_id, notify)에 타이머를 쓴다. drain·read·알림 때 시한 지난 타이머를 처리해, 받는 쪽이 닫는 답을 보냈거나 요청자가 닫았으면 지우고, 아니면 notice_id로 만든 알림(kind status, label `follow-up`, from·to 자신, refs 요청, context.follow_up)을 inbox/new에 넣은 뒤 지운다. notice_id가 고정이라 다시 처리해도 같은 알림이다.

## Decisions

### D1. 경과의 기준과 정렬

기준 시각(`since`)은 그 요청을 가리키는 마지막 회신(여러 수신자면 수신자 가운데 가장 늦은 것), 회신이 없으면 보낸 시각이다(계획서 2번). 글 출력은 상태 뒤에 ` · 3일`(1시간 미만은 분, 하루 미만은 시간)을 붙인다. 정렬은 `since`가 이른 것부터라 `--limit N`은 가장 오래 머문 N개다. `--stale <기간>`은 `now - since >= 기간`인 것만 남긴다. 기간은 `Nd`, `Nh`, `Nm`.

### D2. 정리 표식은 새 옵션 `--settle`

`--close --sent`는 0.10.1 계약대로 이 컴퓨터에만 적는다(기존 동작을 없애지 않는다). 메일 표식은 `orai inbox --settle --before <W> [--to <역할>] [--thread <T>] [--dry-run]`이다. 열린 보낸 요청 가운데 보낸 시각이 W보다 이른 것을 (thread, 받는 사람)으로 묶고, 묶음마다 kind `decision`, label `settled-through`, `notify: passive`(정리는 행동을 요구하지 않는다, 계획서 결정 4), refs [묶음의 가장 늦은 요청 ID], 본문 첫 줄 `settled-through: <ID>`를 그 받는 사람에게 보낸다. 여러 수신자 요청은 아직 닫지 않은 받는 사람마다 묶인다.

판정: 요청 R(보낸 사람 S, 받는 사람 O, thread T)은 S가 O에게 thread T로 보낸 `settled-through` 표식의 anchor ID가 R.ID 이상이면 O에 대해 닫힌다(ID는 UTC 시각으로 시작한다). 보낸 쪽은 자기 outbox에서, 받는 쪽은 받은 메일에서 표식을 찾는다. 상태 이름은 `정리됨`.

### D3. follow-up 타이머

- `orai todo`·`orai review`의 `--follow-up <기간>`(`Nd`, `Nh`, `Nm`). 받는 사람이 둘 이상이면 AMQ처럼 거부한다. 배달 뒤 AMQ와 같은 이름·형식으로 타이머를 쓴다. notice_id는 `mail.NewID(due)`.
- 처리(`work.PromoteFollowUps`): 타이머 폴더에 시한 지난 것이 없으면 메일함을 읽지 않는다. 있으면 `Open(sent)`의 판정(정리 표식 포함)으로 그 요청이 열렸는지 본다. 닫혔으면 지우고, 열렸으면 알림을 inbox/new에 넣고(이미 같은 ID가 있으면 넣지 않는다) 지운다. AMQ의 잠금 대신 no-replace 배달과 고정 ID로 두 번 처리해도 알림이 하나다.
- 알림: AMQ와 같은 헤더(kind status, label `follow-up`, from·to 자신, refs 요청, context.follow_up, notify는 깨움). 본문은 `시한까지 닫히지 않은 요청: <제목>`과 `orai inbox --open --sent`.
- 처리하는 곳: Claude 채널과 Codex 알림기의 `Pending` 직전, 그리고 `orai inbox`(받기 전). 알림은 보통 메시지처럼 ID만 알린다.
- 알림 경로 계약("알림은 메시지를 파싱하지 않는다"): 대기 ID 읽기는 그대로 파일 이름만 쓴다. 그 앞의 처리는 `follow-ups/` 목록만 보고, 시한 지난 타이머가 있을 때만 메일함을 읽는다. 알림기 경로는 Claude 채널 테스트로 확인한다.
- 보낸 쪽이 자기에게 넣은 메시지(알림)는 보낸 요청의 답으로 세지 않는다. 세면 알림이 `답 있음, 상태 미확인`으로 바꾸고 경과를 처음부터 세게 된다.
- `--open`, `--headers`, `--close`처럼 목록만 보는 명령은 타이머를 처리하지 않는다. 받는 `orai inbox`만 처리한다.
- 로컬 `--close --sent` 표시는 타이머 판정에 넣지 않는다(알림기는 그 파일 위치를 모른다). 그런 요청은 시한에 한 번 알릴 수 있다.

## Risks / Trade-offs

- [알림기가 꺼져 있으면 시한이 지나도 알리지 않는다] → 다음 `orai inbox`나 역할 세션 시작 때 처리한다(AMQ도 drain·read 때 처리한다).
- [표식은 되돌릴 수 없다] → `--dry-run`으로 먼저 보고, 표식은 깨우지 않는다.
