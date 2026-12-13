# Proposal

## Why

두 역할에 같은 일을 맡기면 누가 끝냈고 누가 남았는지 목록으로 알 수 없고(#101), 여러 역할에 todo를 맡길 정식 경로가 없어 형식 없는 `send a,b --kind todo`를 쓰게 된다(#105). 여러 수신자 가운데 일부에게만 배달되면 결과가 오류 문구에만 남아, 누구에게 다시 보내야 하는지 기계가 읽을 수 없다(0.7.0의 P3). AMQ는 요청을 (요청, 수신자) 단위로 세고, 부분 배달을 `delivery`로 낸다.

## What Changes

- `orai todo a,b <change>[:<task>]`(와 `--name`): 메시지 하나를 여러 수신자에게 보낸다.
- `orai inbox --open --sent`와 `orai todo list`가 여러 수신자 요청에 닫은 수신자의 상태까지 보인다(`2명 중 1명 닫힘 · engineer 완료 · user 답 없음`). `--json`은 보낸 요청마다 `recipients[]`(이름, 상태, 닫힘 여부, 최근 회신 시각)를 낸다. 형식 없는 `send a,b --kind todo`도 같다.
- AMQ의 닫는 label도 닫는 답으로 인정한다: todo는 수신자의 `done`·`merged`·`closed`·`wontfix`, 검토 요청은 `done`·`merged`·`closed`, 질문은 `done`·`closed`.
- 일부 수신자에게만 배달되면 `send`·`todo`의 결과에 `delivery`(`delivered`, `failed`, `pending`, `error`)를 내고 종료 코드 1로 끝난다. 다시 보내지는 않는다. 보낸 쪽 사본은 남겨 열린 요청 목록과 재실행 판단에 쓰고, 배달되지 않은 수신자는 이 컴퓨터에 기록해 판정에서 뺀다.
- `orai todo --batch` 항목의 `to`에 여러 수신자를 받고, 다시 실행하면 이미 받은 수신자는 건너뛰고 배달되지 않은 수신자에게만 보낸다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `work-actions`: todo의 여러 수신자, batch의 여러 수신자와 부분 배달 재실행.
- `message-commands`: 부분 배달 결과, 닫는 label, 수신자별 상태와 `recipients[]`.

## Impact

- 코드: `internal/mail/queue.go`(`Send`의 부분 배달 결과), `internal/work/work.go`(수신자별 판정, label, 재실행 색인), `internal/cli/work.go`·`cli.go`(수신자 목록, 부분 배달 기록과 출력)
- 상태: `.orai/open-requests/<역할>.undelivered.json`(새 파일, Orai 상태. 메일 디스크 형식은 그대로)
- 문서: 스킬의 메시지 표, `docs/operations.md`의 열린 요청 절, 도움말
- 이슈: #101, #105
