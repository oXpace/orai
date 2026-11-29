# Proposal

## Why

`orai setup`은 다시 실행하면 AGENTS 블록과 스킬을 최신으로 바꾸지만, Orai를 올렸을 때 그럴 필요가 있다고 알려 주지 않는다. 역할 지침은 한 번 만든 뒤 고치지 않으므로 소통 수칙과 todo 흐름이 바뀌어도 기존 역할에 닿지 않는다. OpenSpec 2.1.1은 스킬의 `generatedBy` 버전과 본문 차이로 낡은 파일을 찾고 `openspec update`가 고친다.

## What Changes

- `orai doctor`가 생성 파일(AGENTS 블록, 스킬 파일)이 이 버전의 내용과 다르면 degraded와 `orai setup`을 알린다.
- 사용자가 요청했다(2026-11-29): doctor가 낡은 지침을 알리고, `orai setup`을 실행하면 역할 지침까지 갱신된다.
- 역할 지침에 Orai가 관리하는 블록(협업: 메시지 실행법, 흐름 문서의 위치, 메시지 kind)을 둔다. `setup`은 블록 안만 갱신하고 블록 밖은 프로젝트 소유로 둔다. 블록이 없는 기존 지침에는 끝에 블록을 더한다(백업).
- **BREAKING(문서 계약)**: "역할 지침은 덮어쓰지 않는다"를 "블록 밖은 덮어쓰지 않는다"로 바꾼다.

## Capabilities

### New Capabilities

(없음)

### Modified Capabilities

- `agent-workflow-guide`: 생성 파일 낡음 진단, 역할 지침의 관리 블록

## Impact

- 코드: `internal/scaffold`(역할 지침 블록), doctor 항목. 템플릿: role, manager, engineer. 문서: operations, architecture.
- 열린 질문: 역할 지침을 git에 커밋할지(지금은 `.agents/.gitignore`의 `/roles/`로 컴퓨터마다 따로 둔다).
