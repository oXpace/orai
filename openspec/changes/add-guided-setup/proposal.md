# Proposal

## Why

`orai setup`은 묻지 않는다. 그래서 setup이 정하지 않는 선택은 사용자가 문서를 찾아 손으로 해야 한다. 문서 검색 엔진을 QMD에서 내장 검색으로 바꾸는 방법(`[integrations.shelf] engine = "builtin"` 뒤 `orai shelf stop`)을 사용자가 잊어 다시 물었고(2026-12-03), 겹치는 OpenSpec 스킬과 CodeGraph 지시 블록은 doctor가 알리기만 해 계속 남는다. 프로젝트에 Orai 버전을 고정하지 않은 상태도 setup은 한 줄 참고로만 알린다. 사용자 요청(2026-12-03): setup이 단계마다 묻고 그 자리에서 설정하게 한다.

## What Changes

- 터미널에서 실행한 `orai setup`은 단계마다 묻는다: Orai 설치(프로젝트 고정), 역할 구성(역할이 없을 때), 문서 검색 엔진, OpenSpec, 코드 그래프, 겹치는 외부 지침 정리. 모든 질문에 답한 뒤 바뀔 내용을 한 번 보여 주고, 확인을 받아야 적용한다.
- 모든 질문의 기본값(Enter)은 "지금 상태 유지"다. Enter만 누르면 지금의 `orai setup`과 같은 결과다.
- 터미널이 아니거나(`CI` 포함), 역할 세션 안이거나, `--no-interactive`이면 지금처럼 묻지 않고, 파일 밖의 것을 지우거나 고치지 않는다.
- 새 옵션: `--interactive`·`--no-interactive`(강제). 엔진 같은 선택을 옵션으로 받는 것은 넣지 않는다.
- setup이 바꾼 것을 실행마다 목록(`manifest.json`)으로 남기고, `orai setup --backups`로 보고 `orai setup --restore <시각>`으로 되돌린다. 되돌리기 전 상태도 백업한다.
- 버전: 0.10.0에 넣는다(사용자 결정, 2026-12-03: setup을 건드리는 0.10.0에 함께). setup이 파일을 직접 고치는 안으로 정했다.
- 하지 않는 것: 외부 도구(QMD, OpenSpec, CodeGraph, Codex, Claude Code) 설치·업그레이드, 표식 없는 손글씨 지침 수정, 커밋, 전체 화면 TUI.

## Capabilities

### New Capabilities

- `guided-setup`: 대화형 setup의 진입 조건, 질문 순서와 기본값, 확인 뒤 적용, 각 단계가 하는 일, 바꾼 것의 기록과 되돌리기

### Modified Capabilities

- `project-config`: 대화형 setup이 동의를 받아 `orai.toml`·`orai.local.toml`에 키를 더하고 `mise use`를 실행할 수 있다
- `agent-workflow-guide`: 겹치는 외부 지침을 동의를 받아 백업 뒤 걷어낼 수 있다
- `openspec-integration`: 이미 있는 OpenSpec 스킬을 동의를 받아 백업 뒤 걷어낼 수 있다

## Impact

- `internal/setup`(질문·요약·확인), `internal/cli`(옵션, 진입 조건), `internal/scaffold`(키 추가 계획, 외부 지침 걷어내기 계획, 백업 목록, 되돌리기), `internal/shelf`(엔진 전환 단계).
- 도움말, `docs/operations.md`(설치·엔진 전환 절), `docs/architecture.md`(setup 흐름).
- 비대화형 setup과 `--dry-run`의 동작·출력은 바뀌지 않는다. 대화형은 새 동작이라 깨지는 변경이 없다.
