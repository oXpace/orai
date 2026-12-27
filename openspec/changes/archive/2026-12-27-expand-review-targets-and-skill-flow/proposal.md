# Proposal

## Why

`orai review`는 지금 worktree의 HEAD만 검토 대상으로 쓴다. 다음 작업으로 넘어갔거나 커밋하지 않은 변경이 있거나 대상이 이슈·디자인·빌드면 `orai send`로 형식을 직접 만들어야 한다(#192). 생성 스킬은 모든 회신이 요청을 닫는 것처럼 적혀 있고(#190), 판정 뒤에 이어질 일을 확인하는 절차가 없어 양쪽이 서로 기다린다(#191).

## What Changes

- `orai review --commit <rev>`: HEAD 대신 그 커밋을 검토 대상으로 쓴다.
- `orai review --target <URL|경로> [--revision <판본>]`: 저장소 밖의 산출물을 검토 대상으로 쓴다. change가 없으면 `--name`을 쓴다.
- 메시지 스킬에 유형을 고르는 예와 요청을 닫는 회신·닫지 않는 회신의 표를 넣는다.
- 역할 스킬에 판정 뒤와 턴을 끝내기 전에 확인할 것을 넣는다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `work-actions`: 검토 대상 지정
- `agent-workflow-guide`: 닫힘 기준과 판정 뒤 확인 안내

## Impact

- 코드: `internal/work`, `internal/cli/work.go`
- 스킬 템플릿과 생성 파일, `docs/operations.md`, `orai review --help`
- 메일 형식은 그대로다. 검토 요청의 첫 줄에 `target:` 꼴이 더해진다
