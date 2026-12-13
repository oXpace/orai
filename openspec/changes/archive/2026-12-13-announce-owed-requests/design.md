# Design

## Context

벤치마킹(AMQ 0.210.0, upstream): SessionStart(startup, resume, clear, compact) 안내에 "Requests still owed an answer: amq thread open --owed-by <handle>" 한 줄을 넣고, 메일함을 읽지 못하면 0건이 아니라 오류를 알린다. Orai의 재개 문맥은 `pendingNote`로 받지 않은 메시지 수만 붙이고 오류는 조용히 버린다.

## Decisions

- 판정은 `orai inbox --open`과 같은 `work.Unanswered`(이 컴퓨터의 `--close` 표시 `.orai/open-requests/<역할>.json` 포함)를 쓴다. 그래서 문맥의 수와 명령의 목록이 같다.
- 0건이면 아무것도 붙이지 않는다. 10건 이상이면 `unanswered:` 줄과 같은 기준으로 `orai inbox --close --before 14d --dry-run`을 함께 알린다(옛 메일이 많은 프로젝트에서 매 세션 큰 수만 보이지 않게).
- 오류(표시 파일이 깨짐, 메일함을 읽지 못함)는 `답할 요청을 확인하지 못함: <이유> (orai inbox --open)`으로 알린다. 받지 않은 메시지 수의 기존 동작(오류면 조용히 생략)은 바꾸지 않는다.
- clear 문맥에도 같은 줄을 붙인다. clear 뒤가 #78의 경로다.
