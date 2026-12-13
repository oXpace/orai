# Proposal

## Why

Orai 스킬은 SKILL.md 129줄과 `references/workflow.md` 286줄인데, workflow.md의 약 70%가 OpenSpec 2.3.0 스킬 절차의 사본이다(원천은 이미 2.4.1). OpenSpec 스킬과 같은 자리·같은 낱말로 트리거가 겹치고, 본문은 반대("사용자에게 묻고 기다림" 대 "메시지로")다. 사본은 OpenSpec 릴리스마다 뒤처진다. 2026-12-13 결정 1-A: OpenSpec 단계는 OpenSpec 스킬이 맡고, Orai는 메시지·찾기·job·진단과 "역할 세션에서 묻기를 메시지로 바꾸는 규칙"만 맡는다. OpenSpec 스킬은 전역으로 설치한다(결정 I-2). 순수 수락 회신은 선택으로 바꾼다(Q4, AMQ 0.264: 수락만 하는 회신을 보내지 않는다). 근거: 스킬 재설계 조사(2026-12-13, 프로젝트 라이브러리 `research/skill-redesign-20261213.md`).

## What Changes

- SKILL.md 다시 쓰기(150줄 안팎): 지금 어떤 경우인가 → 받기 → 보내기(다섯 요소) → 닫기 → 묻지 않고 계속하기(결정 틀) → OpenSpec과 함께(4행 표) → 찾기·읽기 → job → 이어받기 → 턴 끝 점검. frontmatter에 `license`·`compatibility`·`metadata`, Codex용 `agents/openai.yaml`.
- 참고 문서: `references/messages.md`(kind·thread·정리), `references/roles.md`(기본 흐름·턴 끝 표·멈출 때·보고 형식), `search.md`, `diagnosis.md`. `references/workflow.md`와 `openspec-license.txt`를 만들지 않고, 남은 생성본은 setup이 백업으로 옮긴다.
- 수락 회신은 선택: 첫 진행 메시지가 수락을 겸한다. 수락만 보내고 턴을 끝내지 않는 규칙은 그대로.
- OpenSpec 스킬 전역 설치: `openspec init --tools claude,codex --scope global`. 이미 준비된 프로젝트라도 이 컴퓨터에 스킬이 없으면 같은 명령을 실행한다. doctor가 없는 스킬을 알린다.
- `openspec/config.yaml`에 Orai 표식 블록으로 lifecycle 동작 `orai-report`(구현 완료 → 역할 세션이면 받은 todo에 완료 보고)를 더한다. 파일이 자기 `lifecycle:`을 이미 가지면 더하지 않고 알린다.

## Capabilities

### Modified Capabilities

- `agent-workflow-guide`: 스킬 구성, 역할 흐름 문서, 수락 선택, OpenSpec 절차 사본 제거.
- `openspec-integration`: 전역 스킬 설치, config.yaml의 lifecycle 블록.

## Impact

- 템플릿: `skill.md`, `skill-messages.md`(새), `skill-roles.md`(새), `skill-openai.yaml`(새), `role-block.md`, `agents-block.md`, `engineer.md`, `manager.md`, `role.md`, `openspec-config.yaml`, `openspec-lifecycle.yaml`(새). 지움: `skill-workflow.md`, `openspec-license.txt`
- 코드: `internal/scaffold/scaffold.go`(스킬 파일 표, 거둘 파일, lifecycle 블록, 삭제 동작), `internal/openspec/openspec.go`
- 문서: README, `docs/architecture.md`, `docs/operations.md`, `docs/compatibility.md`
