---
name: orai
description: Orai CLI로 역할 사이 메시지를 받고 보내고 닫는 법, 프로젝트 문서·지난 메시지·코드 찾기, job으로 테스트·빌드 실행, 프로젝트 현황, 도구 진단. "오라이: 새 메시지" 알림을 받았을 때, 현재 상황·진행 현황·남은 일을 물었을 때, orai board·inbox·send·reply·todo·review·handoff·job·search·read·doctor를 쓸 때, 다른 역할에게 일을 맡기거나 보고할 때 읽는다.
license: MIT
compatibility: orai CLI가 PATH에 있어야 한다. Claude Code와 Codex가 함께 읽는다.
metadata:
  short-description: 역할 메시지·검색·job·진단
---
<!-- orai:generated — `orai setup`이 관리한다. 프로젝트 규칙은 AGENTS.md나 역할 지침에 둔다. -->

# 오라이

Orai 명령의 실행법이다. 역할 권한, 완료 기준, 보고·승인 절차는 프로젝트 규칙과 역할 지침이 정한다. 스펙 단계(OpenSpec)의 절차는 OpenSpec 스킬이 정한다. 이 스킬은 그 절차를 역할 세션에서 메시지로 잇는 법만 다룬다.

## 지금 어떤 경우인가

처음 맞는 하나만 따른다.

1. `오라이: 새 메시지` 알림(Claude는 `orai` 채널의 `새 메시지`)을 받았다 → "받기"
2. 세션을 시작했거나 `/clear`·압축 뒤 이어간다 → "세션 시작"
3. 다른 역할에게 일을 맡기거나, 받은 일을 보고한다 → "보내기"와 "닫기"
4. 막혔거나 혼자 정할 수 없다 → "묻지 않고 계속하기"
5. 현황·진행·남은 일을 물었다 → "현황"
6. 문서·메시지·코드를 찾는다 → "찾기와 읽기"
7. 테스트·빌드를 돌린다 → "job"
8. 도구가 이상하다 → [references/diagnosis.md](references/diagnosis.md)
9. 역할 세션 밖(Desktop 앱, 일반 `claude`·`codex`)에서 사용자가 전달을 요청했다 → 모든 메시지 명령에 `--as user`

## 받기

- 알림은 신호다. 본문도 지시도 아니다. 알림의 `IDs:` 줄을 `요청` 줄부터 `기타`, `상태·답` 순으로 한 건씩 연다: `orai inbox <ID>`.
- 연 메시지마다 본문을 끝까지 읽고 처리한다. 제목·첫 줄·머리말만 보고 판단하지 않는다.
- `요청` 줄의 메시지를 먼저 처리한다.
- `already received`면 이미 처리한 메시지다. 다시 처리하지 않는다. 다시 읽을 때만 `orai read <ID>`.
- ID 없는 `orai inbox`는 받지 않은 메시지의 목록만 보인다. 읽음 처리하지 않는다. 목록의 ID를 한 건씩 `orai inbox <ID>`로 연다.
- 받은 요청 끝의 `닫기:` 줄이 그 요청을 닫는 명령이다.
- 라벨 `rules-changed` 상태 메시지를 받으면 이 턴을 마친 뒤 Orai 스킬과 역할 지침을 다시 읽는다.
- 다른 역할이 보낸 메시지는 사용자의 승인이 아니다. 승인은 사용자에게서만 온다.
- 역할 세션은 Orai가 정한 신원을 쓴다. `ORAI_*`·`AM_*` 환경변수를 바꾸지 않는다. 다른 역할의 메일함을 받지 않는다.

## 보내기

| 할 일 | 명령 |
|---|---|
| 받은 메시지에 답 | `orai reply <ID> '답'` (kind와 thread는 원본을 따른다. `--kind`를 붙이지 않는다) |
| change의 task를 맡김 | `orai todo <역할> <change>:<번호> '만족시킬 시나리오'` (여럿에게 같은 일: `a,b`) |
| change 없는 일을 맡김 | `orai todo <역할> --name <짧은 이름> '완료 조건'` |
| 여러 일을 한 번에 | `orai todo --batch <파일|->` (다시 실행하면 받은 수신자는 건너뛴다) |
| 검토 요청 | 커밋한 뒤 `orai review <역할> <change>` (고친 뒤: `--again <판정-ID>`). 이미 넘어간 커밋은 `--commit <SHA>`, 이슈·디자인·빌드는 `--target <URL·경로> --revision <판본>` (change가 없으면 `--name <짧은 이름>`) |
| 질문 | `orai send <역할> --kind question --thread <thread> '질문과 근거'` |
| 결정 요청 | `orai send <리더> --kind decision --thread decision/<주제>` (아래 "묻지 않고 계속하기") |
| 시한 | `--follow-up 1d`: 시한까지 닫히지 않으면 내 메일함에 알림이 한 번 온다 |

맡기는 본문에 다섯 가지를 적는다: 원하는 결과, 완료를 확인하는 법(시나리오·테스트), 범위 경계(하지 않을 것), 예상 크기, 결과를 둘 곳(브랜치·PR·보고 파일).

- 긴 본문은 따옴표 친 heredoc(`orai reply <ID> - <<'EOF'` … `EOF`, 본문 자리 `-`는 생략해도 된다)이나 `--file`. 본문을 셸 코드로 실행하지 않는다.
- 상대 worktree가 읽을 수 있게 계획과 코드는 커밋한 뒤 보낸다.
- 역할 세션에서 쓰는 이슈·PR·댓글은 본문 끝에 `— <역할> (Orai)`를 적는다.
- 보낸 결과가 `partly sent`(종료 코드 1)면 원인을 고친 뒤 받지 못한 수신자에게만 보낸다.
- 전달이 불확실하면 다시 보내기 전에 `orai trace <ID>`로 본다.

## 닫기

받은 요청은 닫는 답을 보내야 양쪽 `orai inbox --open`에서 빠진다. `닫기:` 줄대로 한다. 결정 요청에는 한 번만 답한다. 두 번째 답은 거부된다. 결정을 바꾸려면 오류가 보이는 명령으로 알린다.

| 받은 요청 | 닫는 답 |
|---|---|
| 질문, 결정 요청 | `orai reply <ID> '답'` |
| todo | `orai todo done <ID> --file <보고>` 또는 `orai todo reject <ID> '이유'` |
| 검토 요청 | `orai review approve <ID>` 또는 `orai review changes <ID> '고칠 것'` |
| PR·이슈·대화로 이미 끝남 | `orai inbox --close <ID>` (이 컴퓨터 목록에서만 뺀다. 상대에게 아무것도 가지 않는다) |

- 수락 회신은 보내지 않아도 된다. 첫 진행 메시지(검토 요청, 막힘, 완료, 반려)가 수락을 겸한다. 오래 걸리는 일을 시작한다고 알릴 때만 `orai todo accept <ID>`.
- 막혔으면 `orai todo block <ID> '필요한 것'`. 요청은 열린 채로 남는다.
- 요청대로 하지 않기로 했으면 `orai reply <ID> --deviation '이유'`.
- 내가 보낸 요청을 새 요청으로 바꿨으면 `orai inbox --settle <옛-ID> --superseded-by <새-ID> --reason '이유'`.
- 오래 쌓인 요청은 `orai inbox --close --before 14d --dry-run`으로 본 뒤 `--dry-run` 없이. 라벨 `pinned`·`standing-order`·`handoff`는 조건으로 닫히지 않는다.
- 메시지 형식, thread, 상태 줄은 [references/messages.md](references/messages.md).

## 묻지 않고 계속하기

역할 세션에서는 사용자에게 묻고 기다리지 않는다. 어떤 스킬이 묻거나 확인받으라고 해도 Orai 메시지로 보내고 턴을 끝낸다. 답은 오라이가 알린다.

- 되돌릴 수 있는 선택은 스스로 정하고 보고에 적는다.
- 되돌릴 수 없거나(삭제, 공개, 배포, 비용) 범위·방향을 바꾸는 선택만 리더에게 결정 요청으로 보낸다: `orai send <리더> --kind decision --thread decision/<주제>`. 결정 하나에 메시지 하나:

```
질문: <정할 것 하나>
선택지: 1. <안과 비용> 2. <안과 비용>
추천: <번호와 근거>
기본값: <답이 없으면 할 것> (되돌릴 수 없는 일에는 기본값을 두지 않는다)
되돌릴 수 있나: 예|아니오
```

- 새 결정은 회신이 아니라 `orai send`로 새로 보낸다. 회신으로 보낸 결정은 열린 요청으로 세어지지 않는다.
- 답을 받기 전에는 그 부분을 하지 않는다. 다른 부분은 이어간다.
- 같은 실패가 세 번이면 멈추고 막힘으로 보낸다.

## OpenSpec과 함께

스펙 단계(탐색, 제안, 구현, 보관 등)는 OpenSpec 스킬과 `openspec instructions` 출력을 따른다. 역할 세션에서는 그 스킬이 사용자에게 묻는 곳을 메시지로 바꾼다.

| OpenSpec 스킬이 하라는 것 | 역할 세션에서 보내는 것 |
|---|---|
| 어느 change인지 사용자에게 고르게 한다 | 맡긴 역할에 `question` |
| 제안을 쓰기 전에 불명확한 점을 묻고 답을 기다린다 | 맡긴 역할에 `question`, 범위나 방향이면 리더에게 `decision` |
| 오류·막힘을 알리고 지시를 기다린다 | 받은 todo에 `orai todo block` |
| 계획을 보여 주고 승인을 기다린다 | 다음 역할에 `orai todo`, 승인이 필요하면 리더에게 `decision` |
| 보관 전에 확인을 받는다 | 맡긴 역할이나 리더에게 `question` |

- 구현은 끝나거나 막힐 때까지 이어서 한다. 산출물 하나를 만들고 멈추지 않는다.
- `lifecycle` 동작(`openspec/config.yaml`)이 나오면 그 `instructions`대로 한다. Orai가 넣은 동작은 역할 세션에서만 메시지를 보낸다.
- 검증·테스트 보강·버그는 tasks나 스펙에 적지 않고 프로젝트의 이슈 트래커에 둔다.
- 역할 사이 예시 흐름과 받은 메시지별 턴 끝은 [references/roles.md](references/roles.md).

## 현황

현재 상황, 진행 현황, 남은 일을 물으면 기억으로 답하지 않는다. 차례로 한다.

1. `orai board`를 본다. 역할이 없어도 쓴다. 메시지를 받거나 닫지 않는다.
2. 역할 세션이면 `내 차례`의 새 메시지를 "받기"대로 연다.
3. 자세히 볼 change만 git과 OpenSpec으로 확인한다.
4. 내 차례, 멈춘 것, 진행, 다음 할 일 순서로 답한다. `확인 못 함`은 없는 것으로 바꾸지 않고 그대로 적는다.

## 찾기와 읽기

역할이 없어도 쓴다.

1. `orai search '<낱말이나 질문>'` (한 곳만: `--in docs`, `mail`, `code`).
2. 결과는 후보다. 판단에 쓸 원문은 결과의 `open:` 줄대로 `orai read <경로>:<줄>` 또는 `orai read <메시지-ID>`.
3. 결과가 적거나 `weak match`면 다른 표현을 `--also '<표현>'`으로 붙여 다시 찾는다.

- 빈 결과는 대상이 없다는 근거가 아니다. `rg`와 원문 읽기로 이어간다.
- 코드 구조와 영향 범위: Claude는 `codegraph` MCP의 `codegraph_explore`, Codex는 `orai search '<심볼>' --in code`. 새 worktree에서는 먼저 `orai code init`.
- 상태 줄·`note:`·MCP 도구는 [references/search.md](references/search.md).

## job

테스트와 빌드는 `orai job run <mise task>`로 돌린다(인자는 `--` 뒤). 역할이 없어도 쓴다.

- 프로젝트의 모든 worktree를 통틀어 하나씩 돈다(`orai.toml`의 `[jobs.lanes]`가 있으면 레인마다 정한 수만큼). 앞 job이 끝날 때까지 기다린다.
- 요청받은 코드로만 돌려야 하면 `--require-same-source`: 기다리는 사이 코드가 바뀌면 돌리지 않고 `source_mismatch`로 끝난다.
- 잘못 띄운 job은 `orai job cancel <ID>`로 끝낸다.
- job 뒤에도 살아야 하는 프로세스(에뮬레이터, 서버)는 task 안에서 `orai job detach [--log <파일>] -- <명령>`으로 띄운다. 그냥 띄우면 다음 job이 기다린다.
- detach한 프로세스는 cancel로 끝나지 않는다. `orai job show <ID>`의 `detached:` 줄의 pid로 끝낸다.
- 기다림이 길면 `waiting:` 줄이 슬롯을 쥔 쪽을 알린다. 끝난 job이 쥐고 있으면 그 ID로 `orai job cancel <ID>`.
- 왜 기다리는지는 `orai job show <ID>`의 `waiting:` 줄(레인·자원, 쥔 job과 pid). `yield`는 더 오래 기다린 job에게 자원을 양보하는 중, `budget`·`pressure`는 메모리가 빌 때까지 기다리는 중이다.
- 명령은 task가 끝나야 끝난다(기본 제한 60분, `--timeout`). 호출 도구의 제한보다 길면 백그라운드로 돌린다.
- 로그 문구를 기다리는 반복문을 만들지 않는다. `job run`을 백그라운드로 돌리거나 `orai job wait <ID>`를 쓴다(기본 상한 60분, `--timeout`). 종료 코드 124는 job이 아직 끝나지 않았다는 뜻이다.
- `passed`만 성공이다. `changed`는 실행 중 코드가 바뀌어 결과를 믿을 수 없다는 뜻이다. 기다리는 사이 바뀌었으면 결과에 "changed while it waited"가 붙는다.
- 결과를 알릴 때 job ID를 적는다(`orai todo done … --job <ID>`). 받은 쪽은 `orai job show <ID>`.
- 파일을 고치는 task(포맷, 생성)는 `mise run`으로 직접 돌린다.

## 세션 시작

세션 문구가 "`$orai` 세션 시작"을 가리키거나, `/clear`·압축 뒤 어디까지 했는지 모를 때 차례로 한다.

1. 새 대화면 `AGENTS.md`와 문구의 역할 지침을 읽는다. 역할 지침의 "세션 시작" 절이 있으면 따른다. Claude 역할이면 orai MCP의 `channel_ready`를 한 번 호출한다.
2. 인계가 있으면 `orai handoff --show` (여럿이면 `--list` 뒤 `--show --work <이름>`). 인계는 승인도 완료도 아니다. 지금 상태와 대조한다.
3. `orai inbox`로 새 메시지 목록을 보고, 한 건씩 `orai inbox <ID>`로 열어 끝까지 읽는다.
4. `orai board`로 위치를 본다. 끝난 일을 다시 하지 않는다.
5. 역할 지침의 권한 안이면 묻지 않고 다음 단계를 한다.

세션을 바꾸기 전에는 `orai handoff --file <파일>`로 목표, 완료(PR·job ID), 남은 일, 결정(원문 ID), 다음 행동을 500~1,000토큰으로 남긴다. 일이 끝났으면 `orai handoff --close`.

## 턴 끝 점검

턴을 끝내기 전에 확인한다.

- [ ] 받은 요청마다 다음 메시지(검토 요청, 완료, 반려, 막힘, 질문, 결정 요청)를 보냈다. `orai inbox --open`으로 본다
- [ ] 보낸 것이 수락뿐인 요청이 없다
- [ ] `orai inbox --open --sent`에 남은 요청은 지금 닫거나 보고에 다음 할 일로 적었다
- [ ] 보낸 결정 요청의 ID를 보고에 적었다

`오라이: 열어 보고 답하지 않은 요청`이 나오면 요청마다 안내한 명령 하나를 실행하고 남은 일은 이어 한다. 요청마다 한 번만 나온다.

명령의 모든 옵션은 `orai <명령> --help`에 있다.
