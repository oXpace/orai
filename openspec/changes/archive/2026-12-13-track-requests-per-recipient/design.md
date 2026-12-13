# Design

## Context

0.10.1이 보낸 요청을 수신자마다 판정하게 했다(`internal/work/work.go`의 `perRecipient`, `sentStatus`, `requestStatus`). 표시는 남은 수신자만 이어 붙이고, 여러 수신자에게 맡기는 정식 명령은 없다. `mail.Root.Send`는 수신자를 차례로 배달하다 실패하면 오류만 돌려주고 보낸 쪽 사본도 쓰지 않는다. 그래서 이미 받은 수신자에게 간 요청이 보낸 쪽 목록에서 사라지고, 다시 보내면 받은 수신자가 두 번 받는다.

벤치마킹(AMQ v0.230.0, upstream):
- `internal/thread/obligation.go`: 의무를 (요청, 수신자) 단위로 센다. 닫는 label `closingLabels = settled-through, done, merged, closed, wontfix, withdrawn`. 수신자가 닫는 답(`OwnerCloses`): review_request는 review_response나 `done`·`merged`·`closed`, question은 answer나 `done`·`closed`, todo는 `done`·`merged`·`closed`·`wontfix`.
- `internal/cli/outgoing.go`의 `printIndeterminateDelivery`: 부분 배달이면 JSON에 `delivery{delivered, pending, failed, error}`를 내고 오류로 끝난다. 다시 보내지 않는다. 첫 수신자부터 실패하면 낼 메시지가 없다.

## Decisions

### D1. 여러 수신자 todo는 메시지 하나

`orai todo a,b`는 `send a,b`와 같은 경로로 메시지 하나를 보낸다(계획서 1번 B안). AMQ와 같은 모델이라 디스크 형식이 그대로이고 thread도 하나다. 수신자 목록 검사는 `send`의 `recipients`를 그대로 쓴다.

### D2. 수신자별 표시와 `recipients[]`

`sentStatus`가 수신자마다 `Recipient{name, status, closed, answered_at}`를 만든다. 닫은 수신자의 상태는 닫은 답(`완료`·`반려`, 판정 `승인`·`수정 요청`, label 이름, 질문은 `답함`), 열린 수신자는 0.10.1의 상태(`수락`, `막힘`, `답 있음, 상태 미확인`, `답 없음`). 글 표시는 0.10.1의 앞부분을 지키고 수신자마다 붙인다: `2명 중 1명 닫힘 · engineer 완료 · user 답 없음`. 한 수신자 요청도 JSON에 `recipients` 하나를 낸다(받은 요청에는 없다). `orai todo list`는 같은 판정의 글을 쓴다.

### D3. AMQ 닫는 label

`requestStatus`는 수신자가 보낸 답 가운데 위 표의 label이 있으면 닫는다. 이 저장소의 명령은 label을 쓰지 않으므로 AMQ에서 온 답과 맞추는 용도다. `settled-through`(요청자 쪽 정리)는 7번 change에서 다룬다.

### D4. 부분 배달

- `mail.Send`는 첫 배달 뒤 실패하면 보낸 쪽 사본을 쓰고, `SendResult`에 `Delivery{delivered, failed, pending, error}`를 담아 `*PartialDeliveryError`와 함께 돌려준다. 첫 수신자부터 실패하면 지금처럼 아무것도 남기지 않는다. 사본을 쓰는 것은 AMQ(`outbox.written: false`)와 다르다. Orai는 보낸 요청 목록과 batch 재실행을 보낸 쪽 사본으로 판단하므로, 사본이 없으면 이미 받은 수신자에게 간 요청이 사라지고 다시 보내진다.
- CLI(`send`, `todo`, `reply`)는 결과를 출력하고 종료 코드 1로 끝난다. 글 출력은 배달된 수신자와 남은 수신자, 다시 보낼 명령을 알린다.
- 배달되지 않은 수신자(failed와 pending)는 `.orai/open-requests/<역할>.undelivered.json`(ID → 수신자 목록)에 적는다. 메일 헤더는 바꾸지 않는다(AMQ schema 1). 보낸 요청 판정은 이 수신자를 `배달 안 됨`으로 보이고 닫힘 판정에서 뺀다.

### D5. batch 재실행

`SentTodos`의 색인을 (수신자, thread, 첫 줄) 단위로 넓힌다. 보낸 쪽 사본의 `to` 가운데 배달 안 됨 기록이 없는 수신자만 "받음"으로 센다. batch 항목의 `to`가 여럿이면 아직 받지 않은 수신자에게만 보내고, 모두 받았으면 skipped, 일부만 배달되면 partial(`delivery` 포함)이다. 한 수신자 항목의 동작은 그대로다.

## Risks / Trade-offs

- [배달 안 됨 기록은 이 컴퓨터에만 있다] → 다른 컴퓨터의 같은 역할 목록에서는 그 수신자가 `답 없음`으로 남는다. 보낸 순간 종료 코드와 `delivery`로 알리는 것이 주 경로다.
- [보낸 쪽 사본을 부분 배달에도 쓰는 것이 AMQ와 다르다] → 사본 형식은 같고 내용도 배달된 메시지와 같아 디스크 호환에는 영향이 없다.
