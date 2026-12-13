# Proposal

## Why

2026-12-13 사용자 결정 A: "무슨 역할이 될 줄 알고 미리 정의한다는 게 이상하다." setup은 역할마다 지침 파일을 만들고, 사용자가 쓴 파일(Pockets의 PM.md·STAFF.md)에도 Orai 블록을 넣어 setup마다 고쳤다. 블록은 역할과 무관한 협업 규칙과 리더 줄 하나였고, AGENTS.md·스킬과 겹쳤다. 사용자 파일을 계속 고쳐 #136 같은 잡음도 생겼다. 비교한 도구(Claude Code 서브에이전트, CrewAI, AutoGen, AMQ)는 역할 본문을 사용자가 쓰고 도구는 형식과 실행만 맡는다.

## What Changes

- Orai는 역할 지침에 쓰지 않는다. `--role`은 지침을 만들지 않고 `guide`도 적지 않는다. `--preset manager-engineer`만 예시 지침을 한 번 만든다(블록·세션 시작 절 없이).
- 이전 버전이 넣은 Orai 블록은 setup이 백업한 뒤 걷어낸다. doctor `guidance`가 남은 블록을 알린다.
- 매 턴 규칙(묻기는 메시지로, peer 메시지는 승인이 아님, 받은 요청마다 다음 메시지)은 AGENTS.md의 Orai 블록으로 옮긴다.
- 역할 사실(이름·provider, 다른 역할, 리더)은 새 대화의 세션 시작 문구에 넣는다. Claude의 `channel_ready`는 스킬의 "세션 시작"이 이미 맡는다.

## Capabilities

### Modified Capabilities

- `agent-workflow-guide`: 역할 지침 블록 제거, 리더 전달, 매 턴 규칙 위치
- `role-sessions`: 세션 시작 문구의 역할 사실

## Impact

- 템플릿: `role-block.md`·`role.md` 지움, `manager.md`·`engineer.md`, `agents-block.md`
- 코드: `internal/scaffold`(지침 계획, `RoleSpec.Guide`), `internal/runtime`(세션 문구)
- 문서: README, operations, architecture, `setup --help`
