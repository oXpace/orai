# Proposal

## Why

mise 2026.12(`[skills]`, `mise skills sync`, 아직 experimental)는 스킬을 `.agents/skills/<이름>`에 심볼릭 링크로 걸고, 링크는 사용자 홈의 공유 캐시(`~/.local/share/mise/skills/…/<커밋>/`, 읽기 전용 파일)를 가리킨다. 2026-12-15 맥 실험(mise 2026.12.6): 그 링크가 `.agents/skills/orai`이면 `orai doctor`는 guidance를 degraded로 보고, `orai setup`은 링크를 따라가 캐시의 SKILL.md를 덮어썼다. 같은 커밋을 링크한 모든 프로젝트가 그 캐시를 쓴다. 반대 순서(Orai가 먼저 만든 폴더)는 mise가 건드리지 않고 건너뛴다.

## What Changes

- `.agents/skills/orai`가 심볼릭 링크면 setup은 스킬 파일을 쓰거나 옮기지 않는다.
- doctor `guidance`는 그 경우 healthy로 두고, 링크 대상과 Orai가 쓰지 않는다는 것을 이유에 적는다.

## Capabilities

### Modified Capabilities

- `agent-workflow-guide`: 링크된 스킬 폴더

## Impact

- 코드: `internal/scaffold`(Plan, Diagnose)
- 문서: architecture setup 절, operations setup 절, compatibility(mise skills)
