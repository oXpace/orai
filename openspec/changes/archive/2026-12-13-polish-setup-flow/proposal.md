# Proposal

## Why

결정(2026-12-13): 대화형 기본값은 "바꾼다(추천값)", 비대화형 setup은 대화형과 결과가 같다. 0.10.0의 "기본값은 지금 상태 유지, 비대화형은 아무것도 바꾸지 않고 안내만" 계약을 바꾼다. 에이전트가 부른 setup이 안내만 남겨, 사람이 터미널에서 다시 돌려야 했다. 에이전트에게 설치를 맡길 절차서도 없었다(OpenSpec `install.md` 형식).

## What Changes

- 질문 기본값: Orai를 `mise.toml`에 더함, 없는 연동 표를 더함, 프로젝트 안의 겹치는 지침을 걷어냄, 예전 흔적을 적용. 역할 구성과 검색 엔진은 지금대로. 사용자 폴더 항목은 다른 프로젝트에 영향이 있어 기본이 남기기다.
- 비대화형(`--dry-run` 제외)은 같은 흐름을 묻지 않고 기본값으로 돈다. 바뀌는 것이 없으면 "Files already current."
- 루트 `install.md`: 에이전트용 설치 절차(목표, DONE WHEN, 단계, 멈출 곳, 확인받을 곳).

## Capabilities

### Modified Capabilities

- `guided-setup`, `setup-migrations`, `agent-workflow-guide`(겹치는 지침 정리)

## Impact

- 코드: `internal/setup/{guided,leftover,setup}.go`, `internal/cli/cli.go`, `internal/scaffold/overlap.go`, `internal/migrate`
- 문서: `install.md`(새), README, AGENTS, operations, architecture, `setup --help`, 스킬 진단 참고
