# Design

## Context

- 지금: 최상위 `help` 상수와 명령별 `*Help` 상수가 따로 있고, `commands`·`commandHelp` 맵도 손으로 맞춘다. `docs_test.go`(PR #134)는 명령이 최상위 도움말·운영 안내에 있는지와 각 명령 `--help`의 옵션이 운영 안내에 있는지만 본다. 최상위 요약 줄과 명령 `--help`의 어긋남은 잡지 않는다.
- 벤치마킹: mise는 `mise.usage.kdl` 한 곳에서 `--help`와 `docs/cli/*.md`를 만들고 CI가 생성물 최신을 본다. CodeGraph·OpenSpec은 commander 정의에서 `--help`를 만든다(문서는 손으로 씀).

## Decisions

- 원천은 명령별 `--help` 원문이다. 새 형식(KDL, 구조화 옵션 표)을 만들지 않는다: 지금 도움말은 사람이 읽는 설명이 길고, 옵션 구조를 따로 두면 설명과 다시 어긋난다.
- 표 `commandTable`: `{name, group, summary, help}`. `group`은 "에이전트가 쓰는 것"과 "설정·운영" 둘. `commands`(알려진 낱말)와 `commandHelp`(명령 → 도움말)는 표에서 만든다. `inbox`·`send`·`reply`는 `msg` 도움말을 함께 쓰는 별칭이다.
- 최상위 명령 줄 = 명령 도움말의 첫 문단(usage 블록)에서 `usage: orai `·`orai `를 떼고, 모든 명령에 붙는 `[--project PATH]`를 뺀 줄들 + 한 줄 설명. 그래서 usage 블록을 고치면 최상위가 따라간다.
- 규칙(테스트): 명령 도움말 본문에서 줄 머리(공백 2~4칸)에 정의한 `--옵션`은 그 명령의 usage 블록에 있어야 한다. 다른 명령의 옵션을 설명 중에 언급하는 것은 대상이 아니다.
- `docs/cli.md`: 최상위 도움말과 명령마다 `--help` 원문. 테스트가 생성 결과와 같은지 보고, `ORAI_UPDATE_DOCS=1`이면 다시 쓴다. `mise run gen`이 이것을 돌린다.
- 기존 `TestEveryCommandIsInHelpAndOperations`·`TestEveryHelpFlagIsInOperations`는 표를 쓰도록 바꾸고 유지한다(운영 안내가 명령·옵션을 설명하는지).
