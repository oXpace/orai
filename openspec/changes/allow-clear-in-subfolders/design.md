# Design

## Context

`Capture`는 기록된 ID와 다른 ID(첫 캡처, clear)일 때만 `samePath(hook cwd, 역할 cwd)`를 본다. 역할 cwd는 실행 때 심볼릭 링크를 푼 절대 경로다.

## 근거

- 이 맥의 Claude transcript 32개에서 첫 cwd와 다른 cwd 35개 중 32개가 첫 cwd의 하위 폴더였다(2026-12-02 실측, 역할 세션만 본 것은 아니고 clear 시점을 잰 것도 아니다).
- claude-mem은 hook의 원시 cwd보다 `CLAUDE_PROJECT_DIR`을 먼저 쓴다(0.9.1 조사). Codex에는 같은 신호가 없고 검증하지 않은 신호라 쓰지 않는다.

## Decisions

### D1. 하위 폴더만 넓힌다
양쪽 경로의 심볼릭 링크를 푼 뒤 `filepath.Rel`이 `..`로 시작하지 않으면 안이다. 같은 실행의 nonce가 이미 맞아야 하므로, 넓히는 범위는 그 역할 세션이 자기 작업 폴더 안에서 옮겨 다닌 경우뿐이다.

### D2. 첫 캡처에도 같은 조건을 쓴다
Orai는 역할 작업 폴더에서 provider를 시작하므로 첫 캡처는 보통 작업 폴더에서 온다. 조건을 둘로 나누면 코드와 스펙만 복잡해진다.

### D3. 밖은 그대로 거부한다
작업 폴더 밖의 clear는 다른 checkout에서 일하는 중일 수 있다. 0.9.1과 같은 오류를 낸다.

## Open Questions

없음.
