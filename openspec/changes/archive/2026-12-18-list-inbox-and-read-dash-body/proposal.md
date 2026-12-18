# Proposal

## Why

- #179: `orai send|todo|reply`의 본문 자리에 `-`를 주고 heredoc을 넘기면 stdin을 읽지 않고 글자 `-`를 본문으로 보낸다. 성공처럼 끝나서 본문 없는 요청이 조용히 전달됐다(0.14.0에서 4건).
- #180: 인자 없는 `orai inbox`는 받지 않은 메시지를 본문과 함께 모두 읽음 처리한다. 긴 출력에서 건너뛴 짧은 승인 회신이 확인 전에 목록에서 사라졌다.

## What Changes

- 본문 위치 인자가 정확히 `-`이면 stdin에서 읽는다(`send`, `reply`, `reply --thread`, `--deviation`, `handoff`, `todo`와 회신, `review`와 판정). stdin이 터미널이면 거부, `-`와 `--body`·`--file`을 함께 주면 거부.
- 인자 없는 `orai inbox`는 `--headers`와 같은 목록만 보이고 받지 않는다. 목록 끝에 `orai inbox <ID>`로 한 건씩 열라고 안내한다.
- **BREAKING** 예전 일괄 받기는 `orai inbox --all [--limit N]`. `--limit`은 `--all`(또는 `--open`)과만 쓴다. 인자 없는 `--json`은 목록 배열이다.
- 스킬: 알림 ID를 `요청` 줄부터 한 건씩 열고 끝까지 읽는다.

## Capabilities

### Modified Capabilities

- `message-commands`: 본문 입력, 기본 목록, 일괄 받기, 닫기 줄
- `notifications`: 알린 기록 시나리오의 받는 명령

## Impact

- 코드: `internal/cli`(`readBody`, `workBody`, inbox 분기, 도움말), `internal/search` 안내 문구
- 문서: README, operations(메시지 절, 0.15.0 → 0.15.1 마이그레이션), architecture, 스킬 템플릿과 `setup --no-tools`, `docs/cli.md`
