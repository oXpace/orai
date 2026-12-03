# Design

## Context

- Claude 역할: `orai <역할>`이 `claude --mcp-config`로 `orai _channel`을 stdio MCP 서버로 넘긴다. 채널은 부모 Claude가 물려준 `ORAI_ROLE`·`ORAI_RUN_NONCE`·`ORAI_STATE_DIR`로 자기를 정한다(`channel.FromEnv`). initialize와 `channel_ready` 호출 뒤 `inbox/new`를 감시하고, 처음 보는 ID를 `notifications/claude/channel`로 알린다(`channel.poll`). 알린 ID 목록은 메모리에만 있다.
- 채널 상태 파일 `<역할>.channel.json`에는 `nonce`, `pid`, `ready`, `last_error`만 있다. 채널은 시작할 때와 끝날 때 이 파일을 무조건 쓴다(`Channel.writeState`).
- Codex 역할: notifier는 실행기(`orai <역할>`) 안에서 돌고 역할 잠금과 수명이 같다. 같은 역할에 notifier가 둘일 수 없다. `<역할>.delivery.json`에 `last_enqueued_at`이 있지만 ID는 없다.
- `orai status`의 `delivery_ready`는 역할 잠금, 캡처 여부, 상태 파일과 delivery 파일의 nonce 일치, `ready`로 판정한다(`roleStatus`).
- 역할 잠금은 실행기가 provider를 띄우기 전에 잡고, provider에 fd로 물려준다(`Launch`, `RoleLock`). 이 맥에서 Orai 0.6.0으로 띄운 Claude 역할(Claude Code 2.1.332)에서 실행기와 Claude가 모두 잠금 파일을 쥐고 있음을 `lsof`로 확인했다(2026-12-03 실측). 잠금 코드는 0.9.1까지 바뀌지 않았지만 0.9.1 실행으로는 확인하지 않았다.

## 근거

- #82 제보(2026-12-03): 같은 Design 세션 ID를 재개한 Claude가 서로 다른 터미널에 둘 있었고 채널도 둘이었다. 상태는 준비됨이었고 미수신 17건이 대화 기록에 enqueue만 됐다.
- AMQ 0.209.0(`amq wake --help`, 실측): 알림 재전송 기본값이 `--retry-until drained`(받을 때까지 다시 알림)다. `amq wake check`는 같은 에이전트의 wake가 살아 있는지와 다음 조치를 보고한다. Claude Code 대화상자 hook의 표시가 10분 넘게 남아 있으면 주의 출력을 낸다.
- 위 AMQ 동작은 도움말로만 확인했다. 같은 에이전트에 wake를 둘 띄워 보지는 않았다(터미널 입력 주입이 있어 실행하지 않음).

## Decisions

### D1. 역할별 채널 잠금
채널은 시작하면 `<역할>.channel.lock`에 배타 잠금(`flock`, non-blocking)을 시도한다. 잠금을 잡은 채널만 소유자로서 `<역할>.channel.json`을 쓰고 알린다. 역할 잠금(`<역할>.lock`)은 실행기와 provider가 이미 쥐고 있어 채널이 다시 잡을 수 없으므로 따로 둔다.

### D2. 잠금을 못 잡은 채널은 대기한다
- 대기 채널은 MCP 요청에는 정상으로 답한다. 알리지 않고 메일함도 읽지 않는다.
- `channel_ready` 결과 문구에 "이 역할의 알림은 다른 채널(pid N)이 맡고 있다. 같은 역할을 다른 터미널에서도 열었는지 확인하라"를 담는다. 오류가 아닌 결과로 돌려준다. 오류로 돌려주면 모델이 반복 호출할 수 있다. 사람이 보는 대화에서 바로 원인이 드러나게 하려는 것이다.
- 대기 채널은 2초마다(기존 `Fallback` 주기) 잠금을 다시 시도한다. 소유자가 끝나면 이어받고, 이미 `channel_ready`를 받았으면 바로 준비 상태가 되어 남은 ID를 알린다.
- 대기 중에는 `<역할>.channel.standby.json`에 `nonce`, `pid`, `since`를 쓰고, 이어받거나 끝날 때 지운다. 대기 채널이 여럿이면 각자 자기 pid를 키로 한 항목을 쓴다(파일 하나에 pid별 항목).

MCP 재연결로 새 채널이 옛 채널보다 먼저 뜨는 경우도 이 경로로 처리된다. 새 채널은 잠시 대기하다가 옛 채널이 끝나면 이어받는다.

### D3. 등록된 실행의 채널만 알린다
소유자 채널도 알리기 전에 역할 상태 파일(`<역할>.json`)의 `nonce`가 자기 `ORAI_RUN_NONCE`와 같은지 확인한다. 확인은 알림을 보낼 때마다 한다. 상태 파일 읽기는 이미 status가 하는 것과 같은 비용이다.

다르면 그 채널은 등록된 실행이 아니다. 알리지 않고, 채널 잠금을 놓고 대기로 내려간다. 대기 항목에 `reason: not the current run`을 적고, 그 뒤로는 잠금을 다시 잡지 않는다. 그래야 등록된 실행의 채널이 2초 안에 잠금을 잡아 알림을 이어받는다. 잠금을 쥔 채 알리지만 않으면, 두 번째 `orai <역할>`이 새 nonce를 쓴 경우 아무 채널도 알리지 않는 상태가 생긴다.

같은 nonce를 물려받은 Claude가 둘이면 D3로는 구별되지 않는다. 그 경우는 D1이 막는다.

### D4. 알림 기록
- 소유자 채널과 Codex notifier는 상태 파일에 `notified`(전체 ID → 처음 알린 시각, Unix 초)를 쓴다. `inbox/new`에서 사라진 ID는 지운다. 그래서 항목 수는 받지 않은 메시지 수를 넘지 않는다.
- 알림을 보낼 때마다 `last_notified_at`도 쓴다.
- 쓰는 시점은 알림을 보낸 직후와, 받은 메시지 때문에 목록이 줄었을 때다. 감시 주기마다 쓰지 않는다.
- 이 기록은 "Orai가 그 연결로 알림을 보냈다"까지만 뜻한다. provider가 그 알림을 대화에 보였는지, 대화가 처리했는지는 Orai가 알 수 없다. 문서와 status 문구에 그렇게 적는다.

### D5. status와 doctor
- `orai status`의 알림 항목:
  - 받지 않은 메시지 가운데 `notified`에 있는 것이 있으면 `알렸지만 받지 않음 N건 (가장 오래된 것 M분 전)`을 덧붙인다.
  - 대기 파일에 살아 있는 pid가 있으면 `같은 역할의 채널 N개 대기 (pid …)`를 덧붙이고 `준비됨`으로 표시하지 않는다.
  - JSON에는 `notified_pending`(개수), `oldest_notified_at`, `standby_channels`(pid 목록)를 더한다. 기존 필드의 이름은 바꾸지 않는다. 표와 JSON의 판정이 같아야 한다는 기존 요구에 따라, 대기 채널이 살아 있으면 `delivery_ready`도 false다. 알림이 사람이 보는 대화로 간다고 보장할 수 없기 때문이다. 이는 `delivery_ready`의 판정 조건이 하나 늘어나는 것이며, 기존 판정 조건은 그대로다.
- `orai doctor`의 `role.<역할>`:
  - 알린 지 10분이 지나도록 받지 않은 메시지가 있으면 degraded다. 다음 조치는 "그 역할 터미널에서 진행 중인 턴이나 대화상자를 확인하고 `orai inbox`"다.
  - 대기 채널이 살아 있으면 degraded다. 다음 조치는 두 Claude를 모두 끄고 `orai <역할>`로 한 번 다시 여는 것이다.
  - 10분은 AMQ 대화상자 hook의 주의 기준과 같은 값이다. 긴 턴이 정상인 역할도 있으므로 failed가 아니라 degraded로 둔다.

### D6. `wake-only-when-needed`보다 먼저 넣는다
두 change 모두 `channel.poll`과 `CodexNotifier.deliver`를 고친다. passive 메시지는 알리지 않으므로 `notified`에 넣지 않는다. 이 change가 먼저 들어가면 그 change는 "passive ID는 `notified`에 넣지 않는다"는 한 줄만 더하면 된다.

### D7. 역할 이름 변경
`orai.toml`에서 역할 이름을 바꿀 때 옮기는 상태 파일 목록(`stateFiles`)은 바꾸지 않는다. 채널 잠금과 대기 파일은 실행 중에만 뜻이 있다. 실행 중인 역할의 이름 변경은 이미 거부된다.

## Risks

- 소유자 채널이 살아 있지만 그 Claude를 사람이 보지 않는 경우에는 알림이 그 Claude로 간다. 대신 사람이 보는 쪽 대화의 `channel_ready` 결과, `orai status`, doctor가 모두 이 상태를 드러낸다. 소유권을 사람이 보는 쪽으로 옮기는 수단은 두지 않는다. 두 Claude를 모두 끄고 한 번 다시 여는 것이 복구 절차다.
- 대기 파일의 pid가 재사용될 수 있다. 판정할 때는 그 pid의 명령줄에 `_channel`이 있는지 함께 본다(macOS `ps`).

## Open Questions

- 받지 않은 메시지를 주기적으로 다시 알릴지. AMQ의 기본값은 받을 때까지 다시 알리기다. #82에서는 알림이 이미 Claude 큐에 들어가 있었으므로 재알림은 큐를 더 쌓을 뿐 원인을 풀지 못했을 것으로 본다. D4 기록으로 알렸지만 받지 않은 사례가 쌓이면 다시 판단한다. 지금 추천은 넣지 않는 것이다.
- 두 번째 Claude가 생긴 경로. 제보자 답(프로세스 계통, 각 프로세스의 `ORAI_RUN_NONCE`, 역할 잠금 보유)을 받아 판정한다. 잠금이 뚫린 것이면 이 change와 별도로 고친다.
