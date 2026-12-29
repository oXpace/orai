# Proposal

## Why

`docs.stale`은 `[docs.owners]`가 틀려도 정상이라고 답하고, 맞는 문서에도 계속 알린다. 임시 저장소에서 재현했다.

- 패턴에 맞는 파일이 하나도 없어도 정상이다.
- 문서를 `git mv`로 옮겨 그 경로가 비어도 정상이다. 커밋하지 않고 지워도 "고치는 중"으로 보고 정상이다.
- 커밋되지 않은 문서가 표에 하나 있으면 나머지 문서도 비교하지 않는다.
- 코드가 바뀌었지만 문서에 고칠 것이 없으면, 문서를 억지로 커밋할 때까지 계속 알린다.
- 병합 이력에서 틀린다. 코드를 충돌 없이 합친 merge 커밋을 새 변경으로 세고, 문서를 합친 merge 커밋을 문서 갱신으로 봐서 확인하지 않은 변경을 끈다.

## What Changes

- 맞는 파일이 없는 패턴과 없는 문서를 이름 대고 정상으로 답하지 않는다. 비교하지 못한 문서가 있어도 나머지는 비교한다. 종료 코드는 그대로다.
- 커밋 메시지의 trailer `Docs-Checked: <문서>`를 그 커밋까지 확인한 기록으로 본다.
- merge 커밋은 문서 갱신으로도 코드 변경으로도 세지 않는다.
- OpenSpec lifecycle의 `orai-docs`와 진단 스킬이 기록을 남기는 법을 안내한다.

하지 않는 것: 절 단위 비교(다음 change), 대응표 자동 만들기, 기록을 만드는 명령.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `doc-ownership`: 틀린 표, 확인 기록, 병합 이력
- `openspec-integration`: `orai-docs`가 확인 기록을 남기게 한다

## Impact

- 코드: `internal/docowners`, `internal/cli`(도움말), `internal/scaffold/templates`, `mise.toml`(release-check)
- 문서: README, 운영 안내, 아키텍처, `docs/cli.md`
