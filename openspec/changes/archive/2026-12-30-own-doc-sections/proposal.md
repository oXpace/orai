# Proposal

## Why

`docs.stale`은 파일 단위로만 비교한다. `docs/operations.md`처럼 여러 기능을 담은 문서는 어느 절이든 고치면 전부 갱신한 것이 되어, 정작 낡은 절이 보이지 않는다. 이 저장소의 표를 절로 바꿔 보니 가려져 있던 절 14곳이 나왔고, 읽어 보니 그 가운데 여섯 절에 틀리거나 빠진 내용이 있었다.

테스트 파일만 바꾼 커밋도 문서를 낡은 것으로 센다.

## What Changes

- 대응표의 문서 자리에 `문서#제목`을 받는다. 그 절(하위 절 포함)의 글이 바뀐 커밋만 갱신으로 본다.
- 맞는 제목이 없거나 둘 이상이면 틀린 표로 알린다.
- `Docs-Checked`가 절을 받는다. 파일만 적은 기록은 모든 절을 덮는다.
- `[docs] ignore`에 적은 경로의 변경은 세지 않는다.
- 파일만 적은 표는 그대로 동작한다.

하지 않는 것: 대응표 자동 만들기, Markdown 밖의 문서 형식, `===`·`---` 밑줄 제목.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `doc-ownership`: 절 단위 비교와 기록, 빼는 경로

## Impact

- 코드: `internal/docowners`, `internal/config`
- 문서: 도움말, 운영 안내, 아키텍처, README, `orai-docs`와 진단 스킬 문구, 이 저장소의 `orai.toml`
