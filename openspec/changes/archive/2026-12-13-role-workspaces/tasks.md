# Tasks

## 1. worktree

- [x] 1.1 setup이 역할 worktree를 `orai/<역할>`로 추가, 첫 커밋 전 안내, 백업 op `worktree`와 restore
- [x] 1.2 doctor·`orai.toml` 안내가 `git worktree add` 대신 `orai setup`을 가리킴

## 2. 역할 mise 환경

- [x] 2.1 `internal/roleenv`: 선택 목록, 선택 파일, env 합치기, 신원 키, 겹침
- [x] 2.2 setup: 선택 파일, 역할 env 틀, `.gitignore`, 도구 단계(trust, install)
- [x] 2.3 역할 세션 환경, Claude `CLAUDE_ENV_FILE`
- [x] 2.4 doctor `role.<역할>.env`, rename·remove

## 3. 문서

- [x] 3.1 README, architecture, operations, compatibility, `--help`
