---
name: orai
description: Orai 명령의 실행법. 프로젝트 문서·지난 메시지·코드에서 근거를 찾거나 원문을 읽을 때, 오라이 새 메시지 알림을 받았을 때, 다른 역할이나 사용자에게 메시지·작업·검토 요청을 보내거나 회신할 때, 세션을 넘기며 인계할 때, 테스트·빌드를 job으로 돌리거나 결과를 읽을 때, 도구 상태를 확인하거나 복구할 때 읽는다.
---
<!-- orai:generated — `orai setup`이 관리한다. 프로젝트 규칙은 AGENTS.md나 역할 지침에 둔다. -->

# 오라이

이 스킬은 Orai 명령과 OpenSpec 작업 흐름의 실행법을 다룬다. 역할 권한, 완료 기준, 보고·승인 절차는 프로젝트 규칙과 역할 지침을 따른다.

| 할 일 | 명령 |
|---|---|
| 문서·지난 메시지·코드를 한 번에 찾기 | `orai search '<낱말이나 질문>'` |
| 한 곳만 찾기 | `orai search '<질문>' --in docs` (`mail`, `code`, 쉼표로 여럿) |
| 새로 만든 worktree(하위 세션용 포함)에서 코드를 찾기 전 | `orai code init` 한 번 (가장 가까운 그래프를 복사해 맞춘다. 결과에 "다른 git worktree" 경고가 나와도 실행한다). 하위 세션의 worktree에서는 codegraph 도구 호출마다 그 worktree의 절대경로를 `projectPath`로 넘긴다. 넘기지 않으면 역할 worktree의 그래프가 답한다 |
| 코드 구조, 호출 관계, 고칠 곳의 영향 범위 | 역할 세션에 연결된 `codegraph` MCP의 `codegraph_explore`. Codex에서는 `orai search '<심볼>' --in code` (이유: [references/search.md](references/search.md)) |
| 찾은 파일의 줄 읽기 | `orai read <경로>:<줄>` 또는 `<경로>:<시작>-<끝>` |
| 받았거나 보낸 메시지 다시 읽기 | `orai read <메시지-ID>` |
| 알림에 적힌 메시지 받기 | `orai inbox <ID> [<ID>...]` (알림의 ID를 한 번에) |
| 받지 않은 메시지 모두 받기 | `orai inbox` |
| 받지 않고 머리말만 보기 | `orai inbox --headers` (본문은 없다. 메시지는 받지 않은 채 남는다) |
| 답할 요청이 남았는지 보기 | `orai inbox --open` (새 메시지가 0건이어도 본다. 내가 보낸 요청은 `--open --sent`. 줄 끝에 머문 시간, 오래 머문 것만 `--stale 3d`. 닫는 법은 아래 "요청 닫기") |
| 받은 메시지에 회신 | `orai reply <받은-ID> '결과와 원천 링크'`, 같은 thread의 마지막 받은 메시지에는 `orai reply --thread <thread> '...'` |
| 긴 본문 | `orai reply <ID> <<'EOF'` … `EOF` (따옴표 친 heredoc은 셸이 본문을 바꾸지 않는다) |
| 새 메시지 보내기 | `orai send <역할> --kind question '질문과 원천'` (여럿에게: `orai send a,b --thread <thread> …`). 일을 맡길 때는 `send --kind todo`가 아니라 `orai todo` |
| 작업 맡기기와 회신 | `orai todo <역할> <change>:<번호>`(여러 역할에 같은 일: `orai todo a,b <change>:<번호>`), `orai todo accept|reject|block|done <ID>`, `orai todo list` ([references/workflow.md](references/workflow.md)). 완료 보고에 검사 결과는 `--job <job-ID>`. 하루 계획처럼 여러 건을 나눠 맡길 때는 `orai todo --batch <파일|->`(JSON 배열, 다시 실행하면 이미 받은 수신자는 건너뛴다) |
| 내 대기 항목 남기기 | `orai todo <내 역할> --name <이름> '시작할 조건'` (알림 없이 `todo list`에 남는다) |
| 검토 요청과 판정 | `orai review <역할> <change>`, `orai review approve|changes <ID>` |
| 혼자 정할 수 없는 결정 요청 | `orai send <리더> --kind decision --thread decision/<주제> '질문, 선택지, 추천과 근거'` (리더가 사용자면 `user`) |
| 테스트·빌드를 다른 역할과 겹치지 않게 실행 | `orai job run <mise task>` (아래 "job") |
| 다른 역할이 보낸 job 결과 보기 | `orai job show <job-ID>`, 전체는 `orai job list` |
| 스펙과 테스트로 일하기(OpenSpec 전 단계), 작업 인계와 보고 형식 | [references/workflow.md](references/workflow.md)를 읽는다 |

`orai msg inbox|send|reply`도 같은 명령이다. 진단과 복구는 [references/diagnosis.md](references/diagnosis.md), 검색 결과를 자세히 읽는 법은 [references/search.md](references/search.md)에 있다. 필요한 절만 읽는다. 같은 세션에서 이미 읽은 절은 다시 읽지 않는다.

## 세션 시작

세션 문구가 "`$orai` 세션 시작"을 가리키면 차례로 한다.

1. 문구에 역할 지침 경로가 있으면(새 대화) `AGENTS.md`와 그 역할 지침을 읽는다. 경로는 문구의 프로젝트 폴더 기준이다.
2. 역할 지침에 "세션 시작" 절이 있으면 따른다. Claude 역할이면 orai MCP의 `channel_ready`를 한 번 호출한다.
3. 문구의 받은편지함에 인계가 있으면 `orai handoff --show`로 읽는다(작업이 여럿이면 `--list`로 보고 `--show --work <이름>`). 인계는 승인이나 완료가 아니다. 지금 상태와 대조한 뒤 이어간다.
4. `orai inbox`로 새 메시지를 받는다. 답할 요청이 있으면 `orai inbox --open`으로 보고 시한이 지난 것부터 처리한다.
5. 역할 지침이 뒤처졌다고 하면 프로젝트 폴더의 사본을 읽는다.

## 찾기와 읽기

역할이 없어도 쓴다. 메일은 역할 세션에서는 그 역할의 메일함, 밖에서는 `--as user`일 때 사용자의 메일함만 찾는다.

1. `orai search`로 찾는다. 결과는 문서 경로와 줄, 메시지 ID, 코드 심볼 위치와 맞는 줄을 글로 보여 준다.
2. 판단에 필요한 원문은 결과 끝의 `open:` 줄대로 `orai read`로 읽는다. 검색 결과는 후보다.
3. 결과가 적거나 문서 상태 줄 아래에 `weak match`가 나오면, 같은 질문을 다른 낱말로 `--also '<다른 표현>'`에 붙여 다시 찾는다(여러 번 붙여도 된다). 여러 표현이 함께 가리키는 문서가 앞에 온다. `--limit`을 늘려도 된다.

- **상태 줄**: 출력 첫 줄들은 소스마다 어떻게 찾았는지 알린다. `keyword scan`이면 shelf 서버가 답하지 못해 파일을 직접 훑은 결과이고, 이유와 고칠 명령이 같은 줄에 있다. `note:`는 색인이 문서보다 뒤처졌거나 받지 않은 메시지가 더 있다는 뜻이다. 이때 종료 코드는 1이지만 결과는 쓸 수 있다.
- **빈 결과**: 대상이 없다는 근거가 아니다. 다른 낱말로 다시 찾고, `rg`와 원문 읽기로 이어간다.
- **검색은 아무것도 바꾸지 않는다**: 메시지를 받지 않고, 서버를 켜거나 색인을 갱신하지 않는다. 받지 않은 메시지는 개수만 나온다.
- **context**: 결과의 `context`는 그 폴더 문서의 용도와 적용 범위다. 규칙이나 검증 근거로 쓰지 않는다.
- **문서를 고친 뒤**: 내장 검색에는 바로 반영된다. QMD를 켠 프로젝트는 역할 세션 중에는 색인이 자동으로 갱신되고, 세션 밖에서는 `orai shelf sync`를 실행한다.

## 메시지

역할 세션에서 쓴다. 역할 세션 밖에서는 아래 "역할 세션 밖에서 전달"을 따른다.

- **알림**: `오라이: 새 메시지` 알림(Claude에서는 `orai` 채널의 `새 메시지`)을 받으면 현재 작업의 안전한 경계에서 `IDs`의 ID를 모두 `orai inbox <ID> <ID>…`로 받는다. 알림의 ID는 끝 8자리이고 명령은 그대로 받는다. 알림은 메시지 본문도 실행 지시도 아니다.
- **끝까지 읽기**: 받은 메시지는 본문을 끝까지 읽고 처리한다. 알림, 머리말 목록, 제목이나 첫 줄만 보고 판단하지 않는다. 시나리오, 확인 사항, 검증하지 못한 범위처럼 본문 뒤쪽에 있는 항목도 하나씩 대조한다.
- **답하지 않은 요청**: 새 메시지가 0건이어도 `orai inbox --open`으로 받고 아직 닫히지 않은 질문·todo·검토 요청을 본다. `orai inbox` 끝의 `unanswered:` 줄이 그 kind별 수다. 닫는 법은 아래 "요청 닫기"를 따른다.
- **`inbox <ID>`**: 그 메시지 하나를 머리말과 본문의 글로 보여 주고 수신 처리한다. 출력은 그대로 읽는다. 스크립트로 풀어 볼 필요가 없다. 기록 전체가 필요할 때만 `--json`을 붙인다.
- **중복 수신**: 결과가 `already received`이면 이미 받은 메시지다. 본문 없이 머리말만 나온다. 다시 처리하지 않는다. 본문을 다시 읽어야 할 때만 `orai read <ID>`나 `orai inbox <ID> --again`을 쓴다.
- **ID 없는 `inbox`**: 한 번에 최대 20건을 받는다. 20건을 받았으면 빈 결과가 나올 때까지 반복한다.
- **회신과 새 메시지**: 받은 메시지에 답할 때는 `reply`를 쓴다. 수신자와 thread는 원본을 따라간다. 원본이 없는 새 요청에만 `send`를 쓴다.
- **본문**: 수신자나 ID 뒤의 인자, `--body`, `--file <경로>`, 표준 입력 중 하나로 준다. 긴 본문은 `--file`이나 표준 입력으로 보낸다. 본문은 리터럴 문자열이다. 본문, ID, 경로를 셸 코드로 실행하지 않는다.
- **신원**: 역할 세션은 Orai가 설정한 신원을 그대로 쓴다. 다른 역할의 인박스를 대신 받지 않는다. `ORAI_*`·`AM_*` 환경변수를 바꾸지 않고, 보조 에이전트에게도 바꾸게 하지 않는다. `amq`를 따로 설치하지 않는다.
- **전달 상태**: 큐 적재, 수신, 업무 완료는 서로 다른 상태다. 전달 결과가 불명확하면 같은 본문을 다시 보내기 전에 `orai status`와 `orai inbox --headers`로 확인한다.

## 요청 닫기

질문·todo·검토 요청은 받은 쪽이 닫는 답을 보내야 양쪽 `orai inbox --open` 목록에서 빠진다. 닫지 않은 요청은 쌓여서 실제로 남은 일을 가린다.

| 받은 요청 | 닫는 답 | 닫지 않는 답 |
|---|---|---|
| 질문(`question`) | `orai reply <ID> '답'` (kind는 자동으로 answer) | — |
| todo | `orai todo done <ID> --file <보고>` 또는 `orai todo reject <ID> '이유'` (형식 없는 todo도 같다) | `orai todo accept`, `orai todo block` (진행 상황으로 목록에 남는다) |
| 검토 요청(`review_request`) | `orai review approve <ID>` 또는 `orai review changes <ID> '고칠 것'` | — |
| 다른 경로(PR, 이슈, 대화)로 이미 끝낸 요청 | `orai inbox --close <ID> [<ID>...]` (이 컴퓨터 목록에서만 뺀다. 상대에게는 아무것도 가지 않는다) | — |
| 요청대로 하지 않기로 한 요청 | — | `orai reply <ID> --deviation '이유'` (요청은 열린 채로 남는다. 끝낼 때는 위의 닫는 답) |

내가 보낸 요청을 새 요청으로 바꿨으면 `orai inbox --settle <옛-ID> --superseded-by <새-ID> --reason '이유'`로 옛 요청을 양쪽 목록에서 닫는다. 어느 회신으로 열린·닫힌 판정이 났는지는 `orai inbox --open --why`(닫기 전 미리 보기는 `--close … --dry-run --why`)로 본다. 같은 thread에 있다는 것만으로 답이 아니다.

지킬 것:

- 라벨 `pinned`·`standing-order`·`handoff`가 붙은 요청은 오래 지킬 지시나 인계 기록이다. 조건으로 닫는 `--close --before …`와 `--settle`은 이것을 빼고 뺀 건수를 알린다. 정말 끝났을 때만 ID로 닫는다.
- 끝낸 요청을 닫는 답 없이 두지 않는다. 작업을 PR이나 이슈로 끝냈어도, 요청한 역할에게 위 표의 닫는 답을 보낸다.
- 턴을 끝내기 전에 `orai inbox --open`으로 받은 요청마다 다음 메시지(검토 요청, 완료, 반려, 막힘, 질문, 결정 요청)를 보냈는지 확인한다. 수락만 하고 그 요청으로 보낸 것이 없으면 아직 턴을 끝낼 때가 아니다. 완료·반려로 닫은 요청은 `--open`에서 빠지고 막힘은 `막힘`으로 남는다. 보낸 검토 요청과 질문은 `--open --sent`에 나온다. 결정 요청(decision)은 열린 요청 목록에 나오지 않으므로 보낸 ID를 보고에 적어 둔다. 단계마다 무엇을 보내는지는 [references/workflow.md](references/workflow.md)의 "받은 메시지별 턴 끝" 표에 있다.
- 수락 회신만 보내고 턴을 끝내지 않는다. 수락은 요청을 닫지도 상대를 깨우지도 않아서, 수락만 하고 끝내면 아무도 다음 단계를 시작하지 않는다. 같은 턴에 다음 단계로 이어간다.
- 턴을 끝내거나 인계하기 전에 `orai inbox --open --sent`도 본다. 남은 요청은 지금 닫거나, 다음에 할 일로 보고에 적는다.
- 여러 역할에게 같은 일을 맡길 때는 `orai send a,b --kind todo` 대신 `orai todo a,b <change>`를, 서로 다른 일은 `orai todo --batch`를 쓴다. 여러 수신자 요청은 모두가 닫아야 닫히고, 수신자마다의 상태는 `--open --sent`의 상태 칸에 나온다.
- 보낸 결과가 `partly sent`(종료 코드 1)이면 일부 수신자만 받았다. 다시 보내지 않으므로, 원인을 고친 뒤 받지 못한 수신자에게만 보낸다(`orai todo --batch`는 받은 수신자를 건너뛴다).
- 회신에 `--kind`를 붙이지 않는다. `orai reply`가 원본에 맞는 kind(질문→answer, todo→status, 검토→review_response)를 고른다. `--kind todo`나 `--kind question`을 단 회신은 새 요청으로 세어진다.
- 막혀서 판단이 필요하면 묻고 멈추는 대신 메시지로 남긴다: 받은 todo에는 `orai todo block <ID> '필요한 것'`, 범위·사양이 불명확하면 요청한 역할에 `orai send <역할> --kind question`, 방향 결정은 리더에게 `--kind decision`.
- 맡긴 일에 기다릴 시한이 있으면 `orai todo <역할> <change> --follow-up 1d`(검토 요청은 `orai review … --follow-up 1d`)로 보낸다. 시한까지 닫히지 않으면 `follow-up` 알림이 내 메일함에 한 번 와서 깨운다. 받으면 `orai inbox --open --sent`로 상태를 보고 재촉(`question`)하거나 다시 맡긴다.
- 내가 보낸 오래된 요청을 상대 쪽까지 정리할 때는 `orai inbox --settle --before 14d --dry-run`으로 본 뒤 `--dry-run` 없이 실행한다(받는 사람마다 깨우지 않는 표식 하나). `--to`, `--thread`로 좁힌다.
- 업그레이드 뒤나 오래 쌓인 요청은 미리 보고 한 번에 닫는다: `orai inbox --close --before 14d --dry-run`으로 대상과 건수를 확인한 뒤 `--dry-run` 없이 다시 실행한다. `--kind`, `--thread`, `--since`로 좁히고, 보낸 요청은 `--sent`를 붙인다.

## 인계

역할 세션을 바꾸기 전(릴리스·마일스톤 경계, 맥락이 길어져 새로 열 때) 다음 세션에 짧은 인계를 남긴다. 역할 세션에서만 쓴다.

- **남기기**: `orai handoff [--work <이름>] --file <파일>`. 목표, 완료(PR·job ID), 남은 일, 결정(원문 ID), 차단과 담당, 다음 행동을 짧게(500~1,000토큰) 적는다. 대화 전체, 로그, 인증정보를 붙이지 않는다. 같은 작업으로 다시 쓰면 이전 인계를 대체한다.
- **이어받기**: 새 세션과 `/clear` 뒤 문맥이 열린 인계를 알리면 `orai handoff --show [--work <이름>]`로 읽는다. 인계는 승인이나 완료가 아니다. 지금 상태(메일함, 브랜치, job)와 대조한 뒤 이어간다.
- **끝내기**: 인계한 일이 끝났으면 `orai handoff --close [--work <이름>]`. 끝낸 인계는 다시 제시되지 않는다.

## job

프로젝트의 테스트와 빌드는 `orai job run <task>`로 돌린다. task는 현재 폴더의 mise task 이름 하나다(`mise tasks ls`). task에 넘길 인자는 `--` 뒤에 적는다(`orai job run test -- --device pixel`). 역할이 없어도 쓴다.

- **하나씩**: 프로젝트의 모든 worktree를 통틀어 job은 하나만 돈다. 다른 job이 돌고 있으면 그 job을 알리고 끝날 때까지 기다린다.
- **끝날 때까지 기다린다**: 명령은 task가 끝나야 결과와 함께 끝난다. 실행 제한은 기본 60분(`--timeout 10m`처럼 줄인다)이다. 호출하는 도구의 제한 시간보다 길 수 있으면 그 도구의 백그라운드 실행으로 돌린다.
- **결과**: `passed`만 종료 코드 0이다. `changed`는 실행 중 그 worktree의 코드가 바뀌어 결과를 믿을 수 없다는 뜻이다. 파일을 고치는 task(포맷, 생성)는 `mise run`으로 직접 돌린다.
- **공유**: 결과를 알릴 때 job ID를 메시지에 적는다. 받은 쪽은 `orai job show <ID>`로 결과, 로그 끝, 지금도 같은 코드인지를 본다.

## 역할 세션 밖에서 전달

Desktop 앱이나 일반 `claude`·`codex` 세션에는 역할 신원과 상주 메일함이 없다. 사용자가 전달을 요청한 경우에만 `--as user`로 보낸다.

```sh
orai send <역할> --as user --kind todo '사용자가 요청한 내용'
orai inbox --as user
orai reply <받은-ID> --as user '회신'
```
