# Proposal

## Why

0.9.1부터 같은 ID로 온 compact·resume hook은 cwd를 보지 않는다. 그러나 신원을 처음 기록하거나 `/clear`로 바꿀 때는 hook의 cwd가 역할 작업 폴더와 정확히 같아야 한다. hook의 cwd는 세션의 `cd`를 따라가므로, 하위 폴더로 옮긴 뒤 `/clear`하면 거부되고 새 대화에 역할 문맥이 들어가지 않으며 다음 실행의 이어가기가 옛 대화를 가리킨다(#73 후속).

## What Changes

- 신원을 처음 기록하거나 clear로 바꿀 때, hook의 cwd가 역할 작업 폴더이거나 그 하위 폴더면 받는다.
- 작업 폴더 밖(형제 폴더, 상위 폴더, 심볼릭 링크로 밖을 가리키는 경로)은 지금처럼 거부한다.
- 하지 않는 것: `CLAUDE_PROJECT_DIR` 같은 provider 전용 신호, cwd 검사 제거.

## Capabilities

### Modified Capabilities

- `role-sessions`: 신원 캡처의 cwd 조건

## Impact

- `internal/runtime/runtime.go`(`Capture`, 경로 비교), `docs/architecture.md`의 신원 캡처 설명.
