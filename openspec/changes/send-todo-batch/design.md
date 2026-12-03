# Design

## Context

- `orai todo <역할> <change>[:<task>]`는 thread `change/<change>`, 첫 줄 `change: <change> task: <task>`로, `--name <이름>`이면 thread `todo/<이름>`, 첫 줄 `todo: <이름>`으로 보낸다. 호출한 worktree에 change가 없으면 보내지 않는다.
- `orai todo list`는 자기 메일함의 보낸 todo를 첫 줄로 찾는다.
- Orai에는 JSON 파서만 있다(표준 라이브러리). 새 의존성을 늘리지 않는다.

## 벤치마킹

| 도구 | 방식 | 출처 |
|---|---|---|
| Taskwarrior `task import` | JSON으로 여러 작업을 파일이나 표준 입력(`-`)에서 받는다. 새 작업은 더하고 기존 작업은 UUID로 찾아 갱신한다 | `doc/man/task.1.in` (upstream) |
| AMQ, OpenSpec | 서로 다른 본문의 요청을 한 번에 보내는 명령이 없다 | 조사 문서 `research/upstream-review-20261202.md` |

## Decisions

### D1. 입력은 JSON 배열이고 파일이나 표준 입력에서 받는다
Taskwarrior와 같다. 항목: `to`(필수), `change`와 선택 `task` 또는 `name`(둘 중 하나), `body` 또는 `file`(선택, 단건의 `--body`·`--file`과 같다). 모르는 키는 거부한다.

### D2. 먼저 모두 검사한다
받는 사람, change 존재(호출한 worktree 기준), 필드 조합을 모든 항목에 대해 먼저 확인하고, 하나라도 틀리면 아무것도 보내지 않고 틀린 항목 번호와 이유를 알린다(종료 코드 2).

### D3. 다시 실행해도 같은 과제를 두 번 보내지 않는다
Taskwarrior의 UUID 대신, 받는 사람 + thread + 첫 줄이 같은 todo를 자기가 이미 보냈으면 그 항목은 `skipped`이고 기존 메시지 ID를 돌려준다. 그래서 중간에 실패한 목록을 그대로 다시 실행하면 실패분만 간다. 같은 과제를 일부러 다시 보내려면 단건 `orai todo`를 쓴다.

### D4. 배달 실패는 나머지를 막지 않는다
검사를 통과한 뒤 어떤 항목의 배달이 실패하면 `failed`와 이유를 적고 다음 항목을 보낸다. 하나라도 실패하면 종료 코드 1이다. 성공은 배달을 뜻하고 수락은 기존 todo 상태로 본다.

### D5. 출력
글: 항목마다 한 줄(`sent|skipped|failed  <받는 사람>  <thread>  <짧은 ID 또는 이유>`). `--json`: 같은 값의 배열.

## Open Questions

없음.
