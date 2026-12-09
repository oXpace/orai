# Proposal

## Why

0.10.0으로 올린 날 실사용에서 0.10.0이 새로 연 "열린 요청" 목록을 운영 기준으로 쓸 수 없다는 보고가 잇따랐다.

- 막힘·수락을 회신한 todo가 `inbox --open`에 `답 없음`으로 보이고 `todo list`와 어긋난다(#109).
- 형식 없는 todo에 `orai todo done`으로 `상태: 완료`를 회신해도 양쪽 목록에서 닫히지 않는다(#104).
- 여러 수신자에게 보낸 todo는 모두 답해도 닫히지 않고(#97), 형식 있는 todo는 반대로 첫 수신자의 완료만으로 닫힌다.
- 업그레이드 직후 한 역할에 지난 요청 1,849건이 잡혔는데 정리 수단은 ID 하나씩 닫는 `--close`뿐이다(#98, #106).
- Ctrl+Z로 멈춘 역할이 `실행 중 · 알림 준비됨`으로 보인다(#99).
- 활성 change가 37개인 프로젝트에서 status의 `작업` 줄이 역할마다 전부를 되풀이해 역할 상태를 가린다(#108).
- 보내는 메시지가 10MB를 넘으면 배달된 뒤 받는 쪽에서 파싱에 실패한다(AMQ 0.222.0이 같은 문제를 보내기 전 검사로 막았다).

## What Changes

- 열린 요청 판정: todo는 형식과 상관없이 마지막 `상태:` 줄로 판정하고, 닫히지 않은 진행 상태(수락·막힘)를 그대로 보인다. 여러 수신자에게 보낸 todo·검토 요청은 수신자마다 그 수신자의 답으로 판정해 모두 닫아야 닫히고, 그 전에는 남은 수신자를 상태 칸에 보인다. `todo list`도 같은 판정을 쓴다.
- `orai inbox --close`가 여러 ID나 조건(`--before`, `--since`, `--kind`, `--thread`)을 받고 `--dry-run`으로 미리 보인다. `--sent`로 보낸 요청도 닫는다. `--open`도 같은 조건과 `--limit`으로 좁힌다. 받은 열린 요청이 10건 이상이면 `unanswered:` 줄이 일괄 정리 명령을 안내한다. 기본 기간 창은 두지 않는다(사용자 결정).
- 실행 중인 역할의 세션 프로세스가 멈춰 있으면(ps 상태 T) status가 `일시정지`, JSON `suspended: true`로 보이고 알림 준비됨으로 보이지 않으며, doctor가 degraded로 `fg` 안내를 낸다.
- status 글 출력의 `작업` 항목은 change 수·남은 task 수와 남은 task가 많은 셋으로 요약하고, 같은 worktree를 쓰는 역할은 한 번만 보인다. 전체는 `orai status --changes`. JSON은 그대로다.
- `send`·`reply`는 직렬화한 메시지가 10MB를 넘으면 배달하지 않는다.
- 스킬에 "요청 닫기" 절(요청 종류별 닫는 답, 지킬 것)을 넣는다.
- 하지 않는 것: 수신자별 상세 표시와 `orai todo a,b`(#101, #105), 수락 경과(#103), 정리 표시를 메일로 남기기(0.11.0).

## Capabilities

### Modified Capabilities

- `message-commands`: 열린 요청 판정, 일괄 정리, 많을 때 안내
- `work-status`: 작업 항목 요약
- `role-sessions`: 일시정지한 역할
- `mailbox`: 보낼 때 크기 검사

## Impact

- `internal/work`(판정, 일괄 표시), `internal/cli`(inbox·status 플래그, 도움말), `internal/runtime`(일시정지, 작업 요약, doctor), `internal/mail`(크기 검사), 스킬 템플릿, `docs/operations.md`, README.
