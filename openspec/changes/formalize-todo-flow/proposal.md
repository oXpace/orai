# Proposal

> 초안이다(2026-11-29). 사용자 확인 뒤 구현한다.

## Why

0.6.0에서 `--kind todo` 메시지로 역할 사이 일을 주고받아 보니 잘 동작했다. 지금 안내는 OpenSpec change를 맡길 때(`--thread change/<이름>`)만 다룬다. change 없이 맡기는 todo에는 받는 쪽이 언제 무엇을 답하는지, 맡긴 쪽이 어떻게 닫는지가 없어 역할마다 다르게 쓴다.

## What Changes

- 작업 흐름 문서에 todo 흐름을 정식 절로 넣는다: 맡기기 → 수락 또는 반려 → 막히면 질문 → 완료 회신 → 맡긴 쪽의 확인.
- change가 있으면 지금 규칙(`change/<이름>` thread, 첫 줄 `change: <이름> task: <번호>`)을 그대로 쓰고, 없으면 `todo/<짧은 이름>` thread와 첫 줄 `todo: <짧은 이름>`을 쓴다.
- 회신 첫 줄 다음 줄에 상태(`상태: 수락|반려|막힘|완료`)를 적는다. todo에 대한 회신은 이미 `status` kind다.
- 하지 않는 것: 상태 저장, 임대, 강제. 메시지 형식만 정한다(현황 보기는 `add-work-status-view`, 0.8).

## Capabilities

### New Capabilities

(없음)

### Modified Capabilities

- `agent-workflow-guide`: change 없는 todo의 흐름과 회신 상태

## Impact

- 템플릿: `skill-workflow.md`, `skill.md`의 메시지 절, manager·engineer 역할 지침. 이 저장소의 생성 파일. 코드 변경 없음.
