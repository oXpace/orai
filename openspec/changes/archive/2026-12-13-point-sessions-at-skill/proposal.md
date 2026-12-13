# Proposal

## Why

사용자 피드백(2026-12-13, 사실 줄과 명령 형태를 본 뒤): 스킬을 충분히 쓸 수 있는데 문구가 명령어에 기대고, 정보가 너무 많다. 명령과 파라미터는 문구에 드러내지 말고 스킬 설명에 두는 편이 낫다. 받은편지함 상태 표시는 좋다.

스킬 로딩 사실(스킬 재설계 조사 2.1, Codex 0.177.4 소스):
- Codex는 사용자 입력 글의 `$<스킬 이름>` 언급을 찾아 그 스킬 본문을 넣는다(`skills/src/selection.rs` `collect_explicit_skill_mentions`). 목록 예산이 차서 설명이 잘려도 언급한 스킬은 실린다. 다만 다음 턴에는 다시 언급하지 않으면 들고 가지 않는다.
- Claude Code는 한 번 읽은 스킬을 대화에 남긴다. 이름을 지목하면 그 스킬을 부른다.

그래서 문구는 스킬을 이름으로 한 번 부르고, 세션 시작 절차(명령과 옵션)는 스킬의 "세션 시작" 절이 소유한다. 매 턴 지킬 규칙은 지금처럼 역할 블록에 둔다.

## What Changes

- 새로 연 세션, 다시 연 세션, clear 뒤 문구는 다음 줄만 담는다.
  - 제목 줄
  - 새 대화면 `프로젝트 폴더 <경로> · 역할 지침 <경로>`
  - 받은편지함 한 줄(`새 메시지 N · 답할 요청 N (시한 지남 M) · 인계 N`, 없는 항목은 빼고, 모두 없으면 `비어 있음`)
  - 뒤처진 역할 지침
  - `` `$orai` 스킬의 "세션 시작"을 따른다. ``
- compact 문맥은 제목, 프로젝트 폴더·역할 지침, 받은편지함 줄만 담는다.
- 답할 요청의 ID 목록과 인계 제목은 문구에서 빼고 수만 보인다. 목록은 스킬이 안내하는 `orai inbox --open`, `orai handoff`로 본다.
- Claude 역할의 `channel_ready`와 역할 지침의 "세션 시작" 절도 스킬의 "세션 시작" 절이 안내한다.
- 스킬에 "세션 시작" 절을 둔다: 새 대화면 지침 읽기 → 역할 지침의 "세션 시작"과 Claude의 `channel_ready` → 인계 읽기 → `orai inbox`와 `--open` → 뒤처진 지침 처리.

## Capabilities

### Modified Capabilities

- `role-sessions`: 세션 문구와 hook 문맥.

## Impact

- 코드: `internal/runtime/runtime.go`, `internal/scaffold/templates/skill.md`
- 문서: `docs/architecture.md`, `docs/operations.md`
