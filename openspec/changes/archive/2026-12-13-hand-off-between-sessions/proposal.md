# Proposal

## Why

#118: 릴리스나 마일스톤 경계에서 같은 역할의 세션을 새로 열면, 이전 대화에서 어디까지 했고 왜 멈췄는지를 과거 대화와 메일함을 다시 읽어 복구해야 한다. 새 메시지가 없어도 남은 일은 있을 수 있다. 대화 기록은 provider가 소유하므로(원칙 1) Orai는 대화를 옮기지 않고, 역할이 직접 쓴 짧은 인계만 다음 세션에 이어 준다.

저장 위치는 사용자가 정했다(2026-12-13): **자기 메일함 메시지 + 라벨**. AMQ가 오래 지킬 지시를 라벨 메시지(`pinned`, `standing-order`)로 두고 갱신·철회를 새 메시지의 refs로 남기는 방식과 같다(upstream `389088c` #1984, `4dde99c` #2125). 디스크 형식이 그대로라 `amq`와 다른 컴퓨터에서도 보이고, 원문은 바뀌지 않는다.

## What Changes

- `orai handoff [--work <이름>] <본문>`: 역할이 자기 자신에게 kind `status`, label `handoff`, thread `handoff/<역할>[/<이름>]`인 메시지를 남긴다. 같은 thread의 이전 인계를 refs로 가리켜 대체한다. 자기에게 보낸 메시지라 알림도 대기 메시지도 없다. 16 KiB를 넘는 본문은 거부한다(권장 분량은 스킬이 안내한다).
- `orai handoff --show [--work <이름>] [--json]`: 최신 인계의 본문을 보인다. 인계 작업이 여럿이면 목록만 보인다. `--list`는 끝낸 것까지 작업마다 최신 하나씩 보인다.
- `orai handoff --close [--work <이름>] [<이유>]`: label `handoff`, `handoff-closed`인 메시지로 그 작업의 인계를 끝낸다. 끝낸 인계는 다시 제시되지 않는다.
- 새 세션 시작 프롬프트와 clear 문맥에 열린 인계(최대 3건)의 작업 이름, 짧은 ID, 경과, 제목과 읽는 명령을 넣는다. 재개·compact 문맥에는 넣지 않는다(같은 대화에 반복하지 않는다). 인계가 없으면 기존과 같다.
- 인계는 요청이 아니다. 승인이나 완료, 메시지의 수신·todo 상태를 바꾸지 않는다. `handoff`는 역할 이름으로 쓸 수 없다(예약어).

## Capabilities

### Modified Capabilities

- `role-sessions`: 인계를 남기고 새 세션이 이어받는다.

## Impact

- 코드: `internal/work/handoff.go`, `internal/cli/handoff.go`, `internal/runtime/runtime.go`(`Kickoff`, `ClearContext`), `internal/config/config.go`(예약어)
- 문서: 생성 스킬(인계 절), `docs/operations.md`, `docs/architecture.md`, `orai handoff --help`
