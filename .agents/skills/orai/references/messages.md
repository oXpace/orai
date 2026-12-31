<!-- orai:generated — `orai setup`이 관리한다. 프로젝트 규칙은 AGENTS.md나 역할 지침에 둔다. -->

# 메시지 형식과 정리

[SKILL.md](../SKILL.md)의 "보내기"·"닫기"로 부족할 때 읽는다.

## kind

| kind | 쓰는 때 | 닫는 답 |
|---|---|---|
| `question` | 답이 필요한 질문 | `answer` (`orai reply`가 고른다) |
| `todo` | 일을 맡김 (`orai todo`) | `status`의 `상태: 완료` 또는 `상태: 반려` |
| `review_request` | 검토 요청 (`orai review`) | `review_response`의 `판정:` |
| `decision` | 리더에게 결정 요청. thread는 `decision/`로 시작한다 | 리더의 `decision` (`orai reply`가 고른다) |
| `status` | 진행 공유, 수락·막힘 | 닫을 것이 없다. 원 요청은 열려 있다 |

고르는 예: 고쳐 달라 → `todo`. 이 커밋이 맞는지 판정해 달라 → `review_request`. 어느 쪽인지 알려 달라 → `question`. 절반 끝났다 → `status`.

회신은 `orai reply`가 원본에 맞는 kind를 고른다. `--kind todo`나 `--kind question`을 단 회신은 새 요청으로 세어진다.

## thread와 첫 줄

`orai todo`와 `orai review`가 이 형식을 쓴다. 본문에는 내용만 적는다. `orai send`로 직접 보낼 때도 같은 형식을 지킨다.

본문에 토큰·키를 넣지 않는다. 보낸 뒤 `the message body may hold a secret` 경고가 나오면 보고에 그 사실을 적는다.

| 일 | thread | 첫 줄 |
|---|---|---|
| change의 task | `change/<이름>` | `change: <이름> task: 1.2` (번호는 `tasks.md`의 것. `openspec instructions apply`의 순서 id가 아니다) |
| change 없는 일 | `todo/<짧은 이름>` | `todo: <짧은 이름>`, 둘째 줄부터 완료 조건 |
| 검토 요청 | `change/<이름>` | `change: <이름> commit: <SHA>` |
| 커밋이 아닌 것의 검토 (`--target`) | `change/<이름>`, change가 없으면 `review/<짧은 이름>` | `change: <이름> target: <URL·경로> rev: <판본>` 또는 `review: <짧은 이름> target: …` |
| 결정 요청 | `decision/<주제>` | 질문 한 줄 |

- todo 회신의 둘째 줄: `상태: 수락|반려|막힘|완료`. 검토 회신의 둘째 줄: `판정: 승인|수정 요청`.
- 지난 맥락은 `orai search '<이름>' --in mail`로 찾되, thread가 `change/<이름>`인 메시지만 그 일로 본다.
- change 사이 선후는 `.openspec.yaml`의 `x-after: [<선행 change>]`에 적고, 선행 change가 보관된 뒤에 맡긴다. 아무도 강제하지 않으므로 맡기기 전에 `openspec list`로 본다.

## 수락

- 수락 회신은 선택이다. 받은 쪽의 첫 진행 메시지가 수락을 겸한다.
- 수락은 요청을 닫지 않고 맡긴 쪽을 깨우지 않는다(`notify: passive`). 맡긴 쪽은 수락을 기다리며 턴을 쓰지 않는다.
- 수락만 보내고 턴을 끝내지 않는다. 같은 턴에 다음 단계로 간다.

## 무엇이 요청을 닫는가

원 요청에 단 회신만 본다. 읽은 것(`orai inbox <ID>`)과 회신이 아닌 메시지는 닫지 않는다.

| 요청 | 닫힘 | 계속 열림 |
|---|---|---|
| `todo` | `상태: 완료`, `상태: 반려` | `상태: 수락`, `상태: 막힘`, 진행 공유 |
| `review_request` | `판정: 승인`, `판정: 수정 요청` (그 회차만 닫힌다) | 판정 줄이 없는 회신 (`답함, 판정 대기`) |
| `question` | 답 | 진행 공유, 되묻기 (`답함, 최종 답 대기`) |
| `decision` | 리더의 결정 | 진행 공유, 되묻기 (`답함, 결정 대기`) |

- 검토가 닫혀도 그 일을 맡긴 todo는 따로 남는다. todo는 맡은 쪽이 `orai todo done`으로 닫는다.
- 예: 맡은 쪽이 수락했다 → 맡긴 쪽의 `orai inbox --open --sent`에 수락 상태로 남는다. 완료를 보냈다 → 양쪽 목록에서 빠진다. 왜 남았는지는 `--why`가 보인다.

## 열린 요청 보기

| 명령 | 보는 것 |
|---|---|
| `orai inbox --open` | 받은 요청 중 닫히지 않은 것. 줄 끝에 머문 시간. `--stale 3d`로 오래된 것만 |
| `orai inbox --open --sent` | 보낸 요청 중 답을 기다리는 것. 여러 수신자면 수신자마다 상태 |
| `orai inbox --open --why` | 요청마다 닫힘·열림 판정의 근거 메시지 |
| `orai todo list [--all]` | 내 메일함의 열린 todo와 마지막 상태. `--all`은 닫힌 것까지 |

같은 thread에 있다는 것만으로 답이 아니다. 판정 근거는 `--why`로 본다.

## 정리

| 할 일 | 명령 |
|---|---|
| 다른 경로로 끝낸 요청을 이 컴퓨터 목록에서 빼기 | `orai inbox --close <ID>…` |
| 조건으로 한 번에 빼기 | `orai inbox --close --before 14d --dry-run` 뒤 `--dry-run` 없이 (`--kind`, `--thread`, `--since`, 보낸 것은 `--sent`) |
| 내가 보낸 오래된 요청을 상대 쪽까지 정리 | `orai inbox --settle --before 14d --dry-run` 뒤 `--dry-run` 없이 (`--to`, `--thread`) |
| 보낸 요청을 새 요청으로 바꿈 | `orai inbox --settle <옛-ID> --superseded-by <새-ID> --reason '이유'` |

라벨 `pinned`·`standing-order`·`handoff`는 오래 지킬 지시나 인계 기록이다. 조건으로 닫는 명령은 이것을 빼고 뺀 건수를 알린다. 정말 끝났을 때만 ID로 닫는다.

## 여러 수신자

- 같은 일을 여럿에게: `orai todo a,b <change>`. 다른 일은 `orai todo --batch`. `orai send a,b`는 `--thread`가 필요하다.
- 여러 수신자 요청은 모두가 닫아야 닫힌다. 수신자마다 상태는 `--open --sent`에 있다.
- `partly sent`(종료 코드 1)면 다시 보내지 않는다. 원인을 고친 뒤 받지 못한 수신자에게만 보낸다.

## 나에게 남기는 메모

`orai todo <내 역할> --name <이름> '시작할 조건'`. 알림 없이 받은 것으로 남고 `orai todo list`에 보인다.
