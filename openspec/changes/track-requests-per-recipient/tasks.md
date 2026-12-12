# Tasks

## 1. 부분 배달

- [x] 1.1 `mail.Send`가 부분 배달에 사본을 남기고 `delivery`와 `PartialDeliveryError`를 돌려준다(D4)
- [x] 1.2 `send`·`reply`·`todo`가 부분 배달 결과를 출력하고 배달 안 된 수신자를 기록한다(D4)

## 2. 수신자별 판정

- [x] 2.1 `sentStatus`가 수신자별 상태와 `recipients[]`를 만들고 배달 안 된 수신자를 뺀다(D2, D4)
- [x] 2.2 `requestStatus`가 AMQ 닫는 label을 닫는 답으로 인정한다(D3)

## 3. 여러 수신자 todo

- [x] 3.1 `orai todo a,b`와 batch의 여러 수신자, 수신자 단위 재실행 색인(D1, D5)
- [x] 3.2 도움말, 스킬의 메시지 표, `docs/operations.md`를 고치고 이 저장소의 생성 파일을 갱신한다
