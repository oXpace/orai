# Design

## Context

- 답장은 원본의 thread를 잇고 refs에 원본 ID를 넣는다. kind는 question→answer, review_request→review_response, todo→status다(`mailbox` 스펙).
- `work.Unanswered`와 `orai todo list`는 `orai todo`·`orai review`가 쓴 첫 줄(`change: …`, `todo: …`, `review: …`)로 요청을 찾고 `상태:`·`판정:` 줄로 닫는다.
- 메일은 자기 메일함만 읽는다(0.8 결정, 신원 경계).

## 벤치마킹

| 도구 | 방식 | 출처 |
|---|---|---|
| AMQ `amq thread open` (upstream, 0.154.0에서 다듬음) | 요청 kind의 첫 메시지가 "빚"이 되고, 기대한 kind의 답, 닫는 label, 보낸 쪽 정리(settle)로 닫힌다. 본문을 읽지 않고 메시지를 옮기지 않는다. `--owed-by`·`--owed-to`로 방향을 나눈다. 진행 상황 답장만으로는 닫히지 않게 바꿨다(닫는 표시 없이 남은 39/319건이 이유) | upstream CHANGELOG, 조사 문서 `research/upstream-review-20261202.md` |

## Decisions

### D1. 명령은 `orai inbox --open`이다
사용자 결정(2026-12-02): `todo`는 별도 예약어라 용도가 헷갈린다. 받은편지함에서 "아직 열려 있는 것"을 보는 일이라 `inbox`에 둔다. 쓰임새는 한 줄로 고정한다: "새 메시지가 0건이어도 답할 요청이 남았는지 본다".

### D2. 방향
기본은 받은 요청(내가 답할 것), `--sent`는 보낸 요청(답을 기다리는 것)이다. AMQ의 `--owed-by`·`--owed-to`와 같은 구분을 낱말 하나로 줄였다.

### D3. 닫힘 판정
| 요청 | 닫힘 |
|---|---|
| question | refs에 그 ID가 있는 answer |
| review_request | 형식 있음: `판정:` 줄 답장. 형식 없음: refs에 그 ID가 있는 review_response |
| todo | 형식 있음: `상태: 완료` 또는 `상태: 반려` 답장. 형식 없음: 닫히지 않고, status 답장이 있으면 "답 있음, 상태 미확인"으로 표시 |
| 모두 | 받은 쪽의 `--close`, 같은 요청을 다시 보낸 경우는 각각 따로 센다 |

AMQ처럼 진행 상황 답장(`상태: 수락`, `막힘`)만으로는 닫지 않는다.

### D4. 처리 표시는 로컬 상태에 둔다
`--close <ID>`는 `.orai/open-requests/<핸들>.json`에 ID와 시각을 적는다. 메일함 디스크 형식(AMQ schema 1)을 바꾸지 않고, 상대에게 알리지 않는다. 받은 요청에만 쓸 수 있다. 같은 ID를 두 번 닫아도 한 건이다.

### D5. 출력
글: 요청마다 짧은 ID, 보낸 사람(또는 받는 사람), kind, thread, 제목, 받은 시각, 상태(답 없음 / 답 있음·상태 미확인). 본문은 내지 않는다(`orai inbox <ID> --again`으로 읽는다). `--json`은 같은 값을 배열로 낸다. 0건이면 그렇다고 한 줄로 말한다.

### D6. `unanswered:` 줄
같은 판정으로 받은 요청 수를 kind별로 세고 `(orai inbox --open)`을 안내한다. 0.8 이전 메일도 kind로 세게 되므로 수가 늘 수 있다. 릴리스 노트에 적는다.

## Open Questions

없음.
