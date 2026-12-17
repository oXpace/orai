# Proposal

## Why

검수자가 `orai review` 요청을 읽고 다른 일로 돌아가면 판정 전에도 `orai status`의 새 메시지는 0이다. 다른 역할과 사용자는 검수·질문·작업이 남았는지 status만으로 알 수 없다(#170). 받은 요청 중 닫히지 않은 수는 세션 문구의 받은편지함 줄(`답할 요청 N`)이 이미 `orai inbox --open`의 판정으로 센다.

## What Changes

- `orai status`와 `orai status <역할>`에 `미결` 항목: `검수 N · 질문 N · 작업 N (시한 지남 N)`. 0인 종류는 빼고, 모두 0이면 `-`, 세지 못하면 `확인 못 함 (<이유>)`.
- `--json`에 `open_requests`(`review_request`, `question`, `todo`, `late`), 세지 못하면 `open_requests` 없이 `open_requests_error`.
- 집계는 그 역할의 `orai inbox --open`(받은 요청, 이 컴퓨터의 닫기 표시 포함)과 같다. 보낸 요청과 `user` 메일함은 넣지 않는다. 메시지를 받거나 판정하지 않고 본문을 보이지 않는다.

## Capabilities

### Modified Capabilities

- `work-status`: 역할 상태에 미결 요청 수

## Impact

- 코드: `internal/runtime`(`openRequests`, `RoleStatus`, 상태 표)
- 문서: README 시나리오 표, operations 역할 실행 절, 진단 안내 템플릿과 `setup --no-tools`
