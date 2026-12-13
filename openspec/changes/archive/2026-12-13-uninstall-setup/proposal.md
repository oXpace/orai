# Proposal

## Why

Orai를 걷어내는 방법이 백업 되돌리기뿐이었다. CodeGraph `uninstall`·OpenSpec `uninstall`처럼 설치의 대칭이 필요하다(0.13.0 계획 X1).

## What Changes

- `orai setup --uninstall [--purge] [--dry-run]`: 스킬과 링크, AGENTS.md·`.gitignore`·`.git/info/exclude`·`.agents/.gitignore`·`openspec/config.yaml`·`.codex/config.toml`의 Orai 블록, AGENTS.md만 가져오는 CLAUDE.md, 역할 worktree의 `.miserc.local.toml`을 한 백업 실행으로 걷어낸다. `--purge`는 메일함과 `.orai`의 로컬 상태까지. 실행 중인 역할이 있으면 거부한다.
- 남기는 것: `orai.toml`(다시 setup), 역할 지침(프로젝트 것), 역할 worktree(git 작업), 전역 mise의 도구(다른 프로젝트).

## Capabilities

### Modified Capabilities

- `guided-setup`: 걷어내기

## Impact

- 코드: `internal/uninstall`(새), `internal/cli/cli.go`, `internal/providers/codexconfig.go`, `internal/scaffold`
- 문서: README, operations, architecture, `setup --help`
