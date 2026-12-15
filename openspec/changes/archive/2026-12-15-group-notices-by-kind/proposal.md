# Proposal

## Why

todo 진행 회신(status)이 잦으면 역할이 새 todo를 놓친다(2026-12-15 사용자 보고). 알림은 `IDs:` 한 줄에 도착 순서대로 ID만 싣고, 새 메시지를 찾으면 1초만 모은다. Claude 채널은 바쁠 때 온 알림을 다음 턴에 묶어 넘기고 Codex queue는 스레드가 쉴 때만 턴을 시작하므로, 턴이 끝나면 요청 ID와 상태·답 ID가 섞인 한 줄을 받는다. 에이전트는 그 가운데 일부를 빠뜨린다. 결정(사용자 선택지 C): 알림 묶음을 정리한다. Stop hook이나 todo를 깨우지 않게 바꾸는 일은 하지 않는다.

## What Changes

- 알림 첫 줄에 개수와 묶음별 개수를 붙이고, ID를 묶음별 줄로 나눈다: `요청`(todo, review_request, question, decision, brainstorm), `기타`(kind 없음·알 수 없음·머리말을 읽지 못함), `상태·답`(status, answer, review_response, 그리고 passive 메시지). 요청이 먼저 온다.
- kind는 passive 판정이 이미 읽는 머리말(앞 4KB)에서 함께 얻는다. 본문은 읽지 않는다. ID마다 한 연결에 한 번 읽는다.
- 새로 온 깨우는 ID가 모두 상태·답이면 처음 본 때부터 10초까지 모아서 알린다. 요청·기타가 하나라도 오면 바로(지금처럼 1초 모은 뒤) 알린다.
- 다시 알림(3분, 한 번), passive 보류, 알린 기록은 그대로다. 다시 알림도 같은 형식을 쓴다.

## Capabilities

### Modified Capabilities

- `notifications`: 알림 문구(묶음별 개수와 줄), 상태·답만 있을 때의 대기

## Impact

- 코드: `internal/mail`(머리말 kind·notify 함께 읽기), `internal/providers`(문구, 분류, 대기), `internal/channel`, `internal/runtime`
- 문서: architecture 알림 절, operations, README, AGENTS.md 원칙 3, Orai 스킬·지침 템플릿, history 검증 기록
- 형식 변경: 알림 문구를 해석하는 외부 도구가 있다면 새 형식을 따라야 한다
