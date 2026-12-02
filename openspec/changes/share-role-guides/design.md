# Design

## Context

- `scaffold`는 `.agents/.gitignore`에 `/roles/` 블록을 쓴다. 로컬 설정에만 있는 것(로컬 역할의 worktree 등)은 `.git/info/exclude`의 Orai 블록에 쓰고, 필요 없어지면 빈 블록으로 줄인다.
- 역할 지침의 Orai 블록은 setup이 갱신하고 블록 밖은 프로젝트가 쓴다(`agent-workflow-guide` 스펙).

## 벤치마킹

| 도구 | 방식 | 출처 |
|---|---|---|
| Claude Code 프로젝트 서브에이전트 | `.claude/agents/`에 두고 "팀이 함께 쓰고 고칠 수 있게 버전 관리에 넣으라"고 한다 | code.claude.com/docs/en/sub-agents |
| Claude Code 메모리 | 프로젝트 `CLAUDE.md`는 버전 관리로 공유하고, 개인 설정은 `CLAUDE.local.md`에 두고 `.gitignore`에 넣는다 | code.claude.com/docs/en/memory |

공유하는 지침과 개인 지침을 파일로 나누고, 개인 것만 git에서 뺀다. Orai에서는 공유 역할과 로컬 역할이 그 경계다.

## Decisions

### D1. `.agents/.gitignore` 블록은 빈 블록으로 남긴다
블록을 지우면 다음 setup이 같은 표식을 다시 찾지 못해 옛 버전과 섞일 때 판단이 어렵다. 로컬 exclude와 같이 빈 블록으로 줄인다.

### D2. 로컬 역할의 지침은 로컬 exclude로 뺀다
`orai.local.toml`에만 선언된 역할의 `guide` 경로를 `.git/info/exclude` 블록에 더한다. 그 역할을 공유 설정으로 옮기면 다음 setup에서 빠진다.

### D3. 커밋은 사람이 한다
setup은 추적되지 않은 공유 역할 지침 경로를 모아 `git add <경로>`를 안내만 한다. 원칙 7(되돌리기 어려운 작업은 확인 뒤)과 기존 동작(setup은 커밋하지 않음)을 따른다.

### D4. 호환
0.9.x로 만든 프로젝트는 setup 뒤 지침이 untracked로 나타난다. 컴퓨터마다 내용이 다르면 먼저 커밋하는 쪽의 내용이 공유본이 된다. 릴리스 노트에 적는다.

## Open Questions

없음.
