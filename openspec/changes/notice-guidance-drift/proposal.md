# Proposal

> 0.8.0 대상이다(사용자 범위 확정, 2026-11-30). 겹치는 외부 지침은 이번에는 알리기만 한다(사용자 결정, 2026-11-30).

## Why

- 생성한 지침(AGENTS.md 블록, 스킬, 역할 지침 블록)이 Orai 버전과 달라도 `orai doctor`를 돌려야만 안다. 역할은 낡은 안내대로 일한다.
- 다른 도구가 넣은 지침이 Orai와 같은 내용을 반복해 세션마다 토큰을 쓴다. 이 맥에서는 전역 `~/.claude/CLAUDE.md`·`~/.codex/AGENTS.md`의 CodeGraph 블록, `~/.claude/skills`의 OpenSpec 스킬 14개와 AMQ 스킬이 그렇다. 이슈 #35는 CodeGraph의 UserPromptSubmit 훅이 코드와 무관한 입력에도 약 3000자를 붙였다고 했다.

## What Changes

- `orai <역할>`은 생성한 지침이 이 버전과 다르면 시작 안내에 경고 한 줄(`orai setup` 안내)을 낸다. `--quiet`여도 낸다.
- `orai doctor`와 `orai setup`의 진단에 `guidance.overlap`을 더한다. 프로젝트와 사용자 폴더에서 CodeGraph 지시 블록, CodeGraph를 부르는 UserPromptSubmit 훅, OpenSpec·AMQ 스킬을 찾아 위치와 지우는 방법을 알린다. 파일은 바꾸지 않는다.
- 하지 않는 것: 자동 수정, 전역 파일 쓰기, 설치 명령 바꾸기.

## Capabilities

### Modified Capabilities

- `role-sessions`: 실행 때 낡은 지침 알림
- `agent-workflow-guide`: 겹치는 외부 지침 진단

## Impact

- 전역 파일을 읽기만 한다. 겹침이 있으면 `orai doctor`는 degraded(종료 코드 1)다.
