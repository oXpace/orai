# Proposal

## Why

- Codex 0.179의 TUI는 기본으로 공유 app-server daemon에 붙는다. hook과 셸 명령은 그 서버 프로세스에서 돌고, 서버를 처음 띄운 실행의 환경변수를 쓴다. daemon은 그 실행이 끝나도 남는다(#141).
- 그래서 나중에 연 Codex 역할의 SessionStart hook이 옛 실행의 `ORAI_RUN_NONCE`로 돌아 `stale launch hook`으로 실패했다(Pockets `orai pm`, "Hook failed · exited with code 1"). 신원이 기록되지 않아 `/clear` 따라가기가 끊긴다. 다른 역할·프로젝트의 Codex 역할이 같은 daemon에 붙으면 명령이 처음 띄운 역할의 신원(`ORAI_ROLE`, `ORAI_PROJECT`, 메일함)으로 돈다.

## What Changes

- Codex 역할을 `--no-daemon`으로 실행한다(새 대화와 재개 모두). 역할마다 자기 서버가 그 실행의 환경으로 돌고 역할과 함께 끝난다.
- doctor `tool.codex`가 `codex --help`의 `--no-daemon`을 요구한다.

## Capabilities

### New Capabilities

### Modified Capabilities

- `role-sessions`: Codex 역할의 실행 방식

## Impact

- 코드: `internal/providers`(`CodexArgs`), `internal/doctor`(요구 플래그)
- 문서: architecture, compatibility, operations(Codex 설정 파일 절, 복구 표, 마이그레이션), history, README 상태 줄, release 단계 표
