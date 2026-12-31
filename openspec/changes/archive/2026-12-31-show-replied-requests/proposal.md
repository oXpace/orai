# Proposal

## Why

질문, 결정 요청, 검토 요청에 진행 상황이나 되묻기로만 답하면 양쪽 목록이 모두 `답 없음`이라고 한다(#228). 요청자는 상대가 읽지 않은 줄 알고 다시 묻고, 받은 쪽은 이미 되물은 요청과 잊은 요청을 구별하지 못한다. 또 `orai reply`는 `orai todo done`과 달리 남은 요청을 보이지 않아, 하나에 답하면 나머지를 잊기 쉽다.

## What Changes

- 닫지 않는 회신만 있는 요청은 `답함, 결정 대기`처럼 답했다는 것과 기다리는 것을 함께 보인다. 요청은 계속 열려 있다. `orai inbox --open`, `--open --sent`, `orai board`와 그 `--json`이 같은 말을 쓴다.
- `orai reply` 뒤에도 `남은 일`을 붙인다. `--json` 출력은 그대로다.

하지 않는 것: 여러 요청에 한꺼번에 답하기, 닫힘 규칙 바꾸기.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `message-commands`: 열린 요청의 상태 말
- `work-board`: 같은 상태 말
- `work-actions`: `orai reply` 뒤의 남은 일

## Impact

- 코드: `internal/work`, `internal/board`, `internal/cli`(회신, 도움말)
- 문서: 운영 안내, 스킬, `docs/cli.md`
- `--json`의 `status` 값이 늘어난다
