# Proposal

## Why

0.6.0에서 `--kind todo` 메시지로 역할 사이 일을 주고받아 보니 잘 동작했다. 지금 안내는 OpenSpec change를 맡길 때만 다루고, 누가 스펙을 정하고 누가 검토·검수하며 정하기 어려운 것을 누구에게 올리는지가 없다. 사용자가 기본 역할 구조를 정했다(2026-11-29): 리더가 스펙을 정하고, 매니저가 배정·검토·검수하고, 엔지니어가 설계·테스트·구현한다.

## What Changes

- 작업 흐름 문서의 "역할 사이에서"에 기본 흐름을 넣는다: 리더의 스펙 → 매니저의 배정(`todo`) → 엔지니어의 수락 → 기술·테스트 설계와 실패 테스트의 검토(`review_request`) → 서브에이전트를 쓴 구현 → 완료 회신 → 매니저의 검수.
- 미리 정하지 못한 방향은 매니저와 엔지니어가 상의하고, 충돌·상위 방향·스펙 변경은 리더에게 `decision`(thread `decision/<주제>`)으로 올린다.
- 리더의 기본값은 사용자 메일함(`user`)이다. `--preset manager-engineer:leader=<역할>`로 역할을 리더로 둘 수 있다.
- `todo` 회신의 둘째 줄에 `상태: 수락|반려|막힘|완료`를 적는다. change 없는 todo는 `todo/<짧은 이름>` thread와 첫 줄 `todo: <짧은 이름>`을 쓴다.
- manager·engineer 역할 지침을 이 흐름으로 다시 쓴다.
- 하지 않는 것: 상태 저장, 임대, 강제, 새 메시지 kind. 형식만 정한다.

## Capabilities

### New Capabilities

(없음)

### Modified Capabilities

- `agent-workflow-guide`: 기본 역할 흐름, todo 상태, 의사결정 요청

## Impact

- 템플릿: `skill-workflow.md`, `skill.md`, `manager.md`, `engineer.md`. 프리셋의 leader 자리. 이 저장소의 생성 파일.
