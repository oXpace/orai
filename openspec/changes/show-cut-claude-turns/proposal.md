# Proposal

## Why

Claude 역할의 턴이 Esc나 API 오류로 끊기면 Orai는 알 수 없다. `orai status`는 "알렸지만 받지 않음"까지만 보이고, 사용자는 역할이 todo를 놓친 것인지 턴이 끊긴 것인지 구별하지 못한다(#119, 12-15 보고). Claude Code 2.1.335가 `Interrupt` hook을 더했다. 결정(12-15, C-1): 끊김을 기록해 보이기만 하고 다시 깨우지 않는다.

## What Changes

- Claude 역할의 `--settings`에 `Interrupt`, `StopFailure`, `Stop` hook을 더한다. 명령은 SessionStart와 같은 `orai _capture`다.
- `Interrupt`(턴을 끊음)와 `StopFailure`(API 오류로 턴이 끝남)는 그 세션의 마지막 턴 끊김을 `<역할>.turn.json`에 쓴다: 시각, hook 이름, hook이 준 `source`·`reason`·`via`·`error` 값 그대로. `Stop`(턴이 정상으로 끝남)은 그 기록을 지운다.
- `orai status`는 실행 중인 Claude 역할의 기록이 지금 세션의 것이면 알림 항목에 `마지막 턴 끊김 (user, stop, terminal · 3분 전)`처럼 보이고, `--json`은 `turn_cut`으로 싣는다. 다시 알리거나 깨우지 않는다.
- Codex에는 같은 hook이 없어 바뀌지 않는다.

## 맥 실험 (2026-12-15, Claude Code 2.1.347)

- Esc: `{"hook_event_name":"Interrupt","source":"user","reason":"stop","via":"terminal"}`. SDK 중단(`control_request interrupt`): 같은 값에 `via:"client"`. 끊긴 턴에는 `Stop`이 오지 않는다.
- API 연결 실패: `Interrupt`가 아니라 `StopFailure`, `error:"server_error"`.
- `--settings`의 모르는 hook 이름은 경고와 함께 무시되고 다른 hook은 돈다. 그래서 2.1.335보다 낮은 Claude에서도 역할은 뜨지만 경고가 보이고 끊김은 기록되지 않는다.
- 공식 hook 문서에는 아직 `Interrupt` 필드 설명이 없다. 값은 가공하지 않고 그대로 보인다.

## Capabilities

### Modified Capabilities

- `role-sessions`: Claude 역할의 끊긴 턴 표시

## Impact

- 코드: `internal/providers`(settings), `internal/runtime`(hook 처리, status), `internal/state`(파일), 역할 이름 바꾸기·지우기의 기록 파일
- 문서: architecture 세션 수명주기, operations status, compatibility(Claude 2.1.335), 진단 안내 템플릿
