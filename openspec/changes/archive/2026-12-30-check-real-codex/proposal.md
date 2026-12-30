# Proposal

## Why

0.15.2와 0.15.4는 Codex의 바뀐 동작 때문에 낸 수정이다. 자동 테스트는 가짜 provider를 써서 둘 다 잡지 못했고, 배포한 뒤 사용자의 세션이 깨져서야 알았다. `mise run compat`은 실제 도구와의 호환을 보는 자리지만 AMQ만 본다.

## What Changes

- `mise run compat`이 PATH의 실제 Codex TUI를 `orai <역할>`로 띄워 새 대화, 알림, `Esc`, `/clear`, 종료, 이어가기의 계약을 본다.
- Codex가 없으면 확인하지 않았다고 알린다. `mise run release`는 Codex가 없으면 게시하지 않는다.

하지 않는 것: Claude Code 계약 검사, Linux에서의 검사, Codex 설치, CI에서 실행, 진짜 모델 호출.

## Capabilities

### New Capabilities

- `codex-contract`: 실제 Codex로 역할 세션의 계약을 검사한다

### Modified Capabilities

없음.

## Impact

- 코드: `cmd/orai`의 테스트, `mise.toml`(compat, release). 제품 동작은 그대로다
- 문서: AGENTS.md, 운영 안내, 배포 계획, 호환성
