# notifications Specification

## Purpose

새 메시지가 왔다는 사실만 역할 세션에 알리고, 받기와 처리는 역할이 명시적으로 하게 해 알림·적재·수신·완료를 서로 다른 상태로 둔다.

## Requirements

### Requirement: 알림은 메시지 ID와 묶음별 개수만 담는다
알림 문구는 `오라이: 새 메시지 N건 (<묶음> <수>, …)` 줄과, 비지 않은 묶음마다 `<묶음> IDs: <짧은 id,…>` 줄로 이뤄져야 한다(SHALL). 묶음은 `요청`, `기타`, `상태·답` 순서이고 묶음 안은 도착 순서다. 짧은 ID는 메시지 ID 끝의 무작위 16진수 8자리이고, 그렇게 끝나지 않는 ID는 전체를 싣는다. Claude 채널에서는 첫 줄의 `오라이: `를 뺀다(Claude가 `orai:`를 붙인다). 메시지 본문, 보낸 사람, 제목을 담지 않는다(MUST).

#### Scenario: 메시지 하나가 도착한다
- **GIVEN** 알림이 준비된 Codex 역할 세션
- **WHEN** 그 역할에게 todo 하나가 배달된다
- **THEN** 세션이 받는 알림은 `오라이: 새 메시지 1건 (요청 1)\n요청 IDs: <그 ID의 끝 8자리>`이고 본문이 없다

#### Scenario: Claude 채널의 알림
- **GIVEN** 알림이 준비된 Claude 역할 세션
- **WHEN** 그 역할에게 question 하나가 배달된다
- **THEN** 채널 알림의 내용은 `새 메시지 1건 (요청 1)\n요청 IDs: <그 ID의 끝 8자리>`다

#### Scenario: 요청과 상태가 섞여 온다
- **GIVEN** 알림이 준비된 역할
- **WHEN** status S1, todo T, answer S2가 이 순서로 함께 배달된다
- **THEN** 알림은 `오라이: 새 메시지 3건 (요청 1, 상태·답 2)\n요청 IDs: T\n상태·답 IDs: S1, S2`다

### Requirement: 알림은 메시지를 소비하지 않는다
notifier와 채널은 `inbox/new` 목록만 읽어야 하며 메시지를 옮기거나 receipt를 쓰지 않아야 한다(MUST). 수신과 receipt는 역할이 받기 명령을 실행할 때만 생긴다.

#### Scenario: 알림 뒤 메일함
- **WHEN** 메시지 알림이 전달된다
- **THEN** 그 메시지는 여전히 `inbox/new`에 있고 drained receipt가 없다

### Requirement: 같은 연결에서 같은 ID를 다시 알리지 않는다
한 연결 동안 이미 알린 ID는 다시 알리지 않아야 한다(SHALL). 단, 알린 뒤 3분이 지나도 받지 않은 ID는 같은 연결에서 한 번만 다시 알려야 하고(SHALL), 그 뒤에는 다시 알리지 않는다. 다시 알린 것은 알린 기록에 `re_ring: true`로 남긴다. 전달이 실패한 ID는 다음 확인 주기에 다시 시도하고, 재연결하면 아직 `inbox/new`에 남은 ID를 다시 알린다.

#### Scenario: 두 번째 메시지
- **GIVEN** ID A를 이미 알렸다
- **WHEN** ID B가 도착한다
- **THEN** 다음 알림은 B만 담는다

#### Scenario: 전달 실패
- **GIVEN** 알림 전달이 한 번 실패했다
- **WHEN** 다음 확인 주기가 온다
- **THEN** 같은 ID를 다시 전달하고 메시지는 메일함에 그대로다

#### Scenario: 받지 않은 알림
- **GIVEN** ID A를 알렸고 3분이 지나도록 A가 `inbox/new`에 남아 있다
- **WHEN** 다음 확인 주기가 온다
- **THEN** A를 한 번 더 알리고 기록에 `re_ring: true`인 줄이 남으며, 그 뒤 확인 주기에는 A를 더 알리지 않는다

#### Scenario: 그 사이에 받았다
- **GIVEN** ID A를 알렸고 3분 안에 A를 받았다
- **WHEN** 3분이 지난다
- **THEN** A를 다시 알리지 않는다

### Requirement: 준비되기 전에는 알리지 않는다
Codex 역할은 같은 nonce로 신원 캡처가 끝난 뒤에, Claude 역할은 채널 initialize와 `channel_ready` 호출 뒤에만 알림을 보내야 한다(SHALL). 그 전에 도착한 메시지는 준비된 뒤 알린다.

#### Scenario: 캡처 전에 메시지가 왔다
- **GIVEN** Codex 역할의 신원 캡처가 아직 끝나지 않았다
- **WHEN** 메시지가 도착한다
- **THEN** 알림을 보내지 않고, 캡처가 끝난 뒤 그 ID를 알린다

### Requirement: 잇달아 온 메시지는 한 번에 알린다
notifier는 새 메시지를 찾으면 잠시(1초) 기다린 뒤 그사이 도착한 메시지까지 한 알림에 담아야 한다(SHALL). 새로 알릴 깨우는 메시지가 모두 `상태·답`이면 처음 찾은 때부터 10초가 지날 때까지 알리지 않고 모아야 하며(SHALL), 그사이 `요청`이나 `기타`가 오면 기다리지 않고 함께 알려야 한다(SHALL). 기다리는 동안에도 다시 알림, 연결 확인, user 알림은 멈추지 않는다.

#### Scenario: 거의 동시에 온 세 메시지
- **GIVEN** 준비된 역할에게 메시지 세 개가 0.5초 안에 도착한다
- **WHEN** notifier가 알린다
- **THEN** 세 ID가 담긴 알림 하나가 간다

#### Scenario: 상태만 온다
- **GIVEN** 준비된 역할
- **WHEN** status 하나가 배달되고 4초 뒤 answer 하나가 배달된다
- **THEN** 첫 status를 찾은 뒤 10초가 지나기 전에는 알리지 않고, 그 뒤 두 ID를 담은 알림 하나가 간다

#### Scenario: 기다리는 중에 요청이 온다
- **GIVEN** status S를 찾아 기다리는 중이다
- **WHEN** todo T가 배달된다
- **THEN** 10초를 채우지 않고 `요청 IDs: T`와 `상태·답 IDs: S`를 담은 알림 하나가 간다

### Requirement: 역할마다 알림을 보내는 채널은 하나다
Claude 채널은 역할별 채널 잠금을 잡은 뒤에만 알림을 보내고 채널 상태 파일을 써야 한다(MUST). 잠금을 잡지 못한 채널은 알리지 않고 메일함도 읽지 않아야 하며(MUST), `channel_ready` 결과로 다른 채널이 그 역할의 알림을 맡고 있음을 알려야 한다(SHALL). 대기 중인 채널은 잠금을 다시 시도해, 맡던 채널이 끝나면 이어받아야 한다(SHALL).

#### Scenario: 같은 역할에 두 번째 채널이 뜬다
- **GIVEN** 역할 R의 채널 A가 알림을 맡고 있다
- **WHEN** R의 채널 B가 initialize와 `channel_ready` 호출을 마치고 R에게 메시지가 배달된다
- **THEN** 알림은 A로만 가고, B의 `channel_ready` 결과에는 다른 채널이 알림을 맡고 있다는 문구와 A의 pid가 있다

#### Scenario: 대기 채널은 상태 파일을 덮지 않는다
- **GIVEN** 채널 A가 R의 알림을 맡고 상태 파일에 준비됨으로 기록했다
- **WHEN** R의 채널 B가 시작했다가 끝난다
- **THEN** R의 채널 상태 파일은 여전히 A의 pid와 준비됨이다

#### Scenario: 맡던 채널이 끝난다
- **GIVEN** 채널 A가 알림을 맡고, `channel_ready`를 받은 채널 B가 대기 중이며, 받지 않은 메시지 M이 있다
- **WHEN** A가 끝난다
- **THEN** B가 잠금을 잡아 상태 파일을 쓰고 M의 ID를 알린다

### Requirement: 등록된 실행의 채널만 알린다
Claude 채널은 역할 상태가 자기 실행 nonce와 다른 nonce를 가리키면 알림을 보내지 않아야 한다(MUST). 그때는 채널 잠금을 놓아 대기로 내려가야 하며, 그 뒤로 잠금을 다시 잡지 않아야 한다(SHALL). 역할 상태를 읽지 못하는 것(없음, 쓰는 중)만으로는 내려가지 않는다. 등록된 실행의 채널이 대기 중이면 그 채널이 이어받는다.

#### Scenario: 이전 실행의 채널
- **GIVEN** 역할 상태의 nonce가 N2이고 nonce N1로 시작한 채널만 잠금을 잡고 준비됐다
- **WHEN** 그 역할에게 메시지가 배달된다
- **THEN** 알림을 보내지 않고 N1 채널의 대기 항목에 등록된 실행이 아니라는 이유가 있다

#### Scenario: 등록된 실행이 대기 중이다
- **GIVEN** nonce N1 채널이 잠금을 쥐고, 역할 상태의 nonce는 N2이며, `channel_ready`를 받은 N2 채널이 대기 중이다
- **WHEN** 그 역할에게 메시지 M이 배달된다
- **THEN** N1 채널은 잠금을 놓고, N2 채널이 잠금을 잡아 M의 ID를 알린다

### Requirement: 알린 기록을 남긴다
Claude 채널과 Codex notifier는 아직 받지 않은 메시지 가운데 알린 ID와 처음 알린 시각, 마지막으로 알린 시각을 상태 파일에 남겨야 한다(SHALL). 받아서 `inbox/new`에서 사라진 ID는 기록에서 지워야 한다(MUST). 기록은 Orai가 알림을 보냈다는 사실만 뜻하며, 이를 위해 메일함을 옮기거나 receipt를 쓰지 않는다.

#### Scenario: 알린 뒤 받지 않았다
- **GIVEN** 준비된 역할
- **WHEN** 메시지 M이 배달되어 알림이 가고 역할이 받지 않는다
- **THEN** 상태 파일의 알림 기록에 M의 ID와 알린 시각이 있고 M은 `inbox/new`에 있다

#### Scenario: 받은 뒤
- **GIVEN** 알림 기록에 M이 있다
- **WHEN** 역할이 `orai inbox <M의 ID>`로 M을 받는다
- **THEN** 다음 기록 갱신 때 M이 알림 기록에서 빠진다

### Requirement: 깨울 필요 없는 메시지는 혼자 알리지 않는다
notifier는 머리말에 `notify: passive`가 있는 메시지만 새로 온 동안에는 알림을 보내지 않아야 하고(MUST), 다른 메시지를 알릴 때 아직 받지 않은 passive 메시지의 ID를 같은 알림에 실어야 한다(SHALL). `notify`가 없거나 다른 값이면 지금처럼 알린다.

#### Scenario: 수락 회신만 왔다
- **GIVEN** 알림이 준비된 역할
- **WHEN** `notify: passive`인 메시지 하나가 배달된다
- **THEN** 알림이 가지 않고 메시지는 `inbox/new`에 남는다

#### Scenario: 뒤이어 깨우는 메시지가 왔다
- **GIVEN** 받지 않은 passive 메시지 P가 있다
- **WHEN** `notify`가 없는 question W가 배달된다
- **THEN** 알림 하나에 `요청 IDs: W`와 `상태·답 IDs: P`가 함께 있다

### Requirement: 알린 ID를 역할별 기록에 남긴다
Claude 채널과 Codex notifier는 메시지를 알릴 때마다 역할별 기록 파일(`.orai/roles/<역할>.notified.jsonl`)에 알린 ID마다 한 줄(ID, 시각, provider, pid, 실행 nonce)을 남겨야 한다(SHALL). 기록은 알림 뒤에 쓰고, 기록에 실패해도 알림은 실패하지 않아야 한다(MUST). 파일이 상한을 넘으면 회전본 하나로 넘긴다. 기록은 알림 내용을 바꾸지 않는다.

#### Scenario: 알린 기록
- **GIVEN** 역할 dev의 채널이 준비됐다
- **WHEN** 새 메시지 mail-1을 알린다
- **THEN** dev의 기록 파일에 mail-1, provider claude, 그 채널의 pid와 nonce가 한 줄 남는다

#### Scenario: 기록 파일이 크다
- **GIVEN** 기록 파일이 상한을 넘었다
- **WHEN** 다음 ID를 알린다
- **THEN** 기존 파일은 회전본으로 옮겨지고 새 파일에 기록한다. 회전본은 하나만 남는다

### Requirement: user 메일함 도착을 데스크톱에 알린다
실행 중인 역할 notifier는 `user` 메일함에 새 메시지가 오면 데스크톱 알림을 띄워야 한다(SHALL): macOS는 `osascript`, Linux는 `notify-send`가 있을 때만. 알림은 "user에게 새 메시지 N건 (보낸 역할)"만 담고, 그 가운데 답할 요청이 있으면 종류와 수를 건수 뒤에 붙여야 한다(MUST). 요청 판정은 `orai inbox --open`과 같다. 본문, 제목, ID를 담지 않아야 한다(MUST NOT). 알림 프로세스는 2초 안에 끝나지 않으면 멈추고, 제어 문자는 지운다. passive 메시지는 혼자 알리지 않는다.

#### Scenario: user에게 새 메시지
- **GIVEN** 역할 lead와 dev가 각각 user에게 메시지를 보냈고 역할 notifier가 실행 중이다
- **WHEN** notifier가 다음 패스를 돈다
- **THEN** 데스크톱 알림 하나가 "user에게 새 메시지 2건 (dev, lead)"를 보인다

#### Scenario: 깨우지 않는 메시지
- **GIVEN** user에게 온 새 메시지가 passive 하나뿐이다
- **THEN** 알림을 띄우지 않는다

#### Scenario: 답할 요청이 섞여 있다
- **GIVEN** dev가 user에게 결정 요청을, lead가 status를 보냈다
- **WHEN** notifier가 다음 패스를 돈다
- **THEN** 알림이 "user에게 새 메시지 2건 (결정 1) (dev, lead)"를 보인다

### Requirement: user 알림은 메시지마다 한 번이다
여러 역할 notifier가 실행 중이어도 같은 메시지로 데스크톱 알림을 두 번 띄우지 않아야 한다(MUST). 알림을 띄우지 못하면 1분 뒤 다시 시도하고(그 사이 어느 notifier도 띄우지 않는다), 알림을 띄우던 역할이 끝나면 다른 역할이 이어받는다. 띄운 알림은 `user`의 알린 기록에 남는다.

#### Scenario: Claude 채널과 Codex notifier가 함께 돈다
- **GIVEN** Claude 역할과 Codex 역할이 함께 실행 중이다
- **WHEN** user에게 메시지가 오고 두 notifier가 패스를 돈다
- **THEN** 알림은 한 번이고, user의 알린 기록에 provider `claude/desktop` 또는 `codex/desktop`으로 남는다

#### Scenario: 알림이 실패했다
- **GIVEN** 알림 프로세스가 2초 안에 끝나지 않았다
- **WHEN** 1분 안의 다음 패스와 1분이 지난 뒤의 패스
- **THEN** 1분 안에는 어느 notifier도 다시 띄우지 않고, 1분이 지나면 같은 메시지로 다시 알린다

### Requirement: Orai나 지침이 바뀌면 실행 중 역할에 한 번 알린다
`orai setup`이 끝난 뒤, 역할을 실행할 때, SessionStart hook이 돌 때 Orai는 실행 중인 역할마다 규칙 버전(orai 버전과 Orai 스킬·그 역할 지침 내용의 해시)을 그 역할에 기록된 것과 비교해야 한다(SHALL). 다르면 그 역할의 메일함에 kind `status`, label `rules-changed`, `notify: passive`인 메시지 하나를 넣고 새 버전을 기록해야 한다(SHALL). 처음 보는 역할과 새 대화로 여는 역할은 기록만 한다. 같은 버전은 동시에 여러 번 판정해도 한 번만 알려야 하고(MUST), 배달에 실패하면 기록하지 않아 다음 판정에서 다시 보낸다. 개발 빌드는 알리지 않는다. 이 판정의 실패로 setup, 실행, hook이 실패하지 않는다.

#### Scenario: 스킬이 바뀌었다
- **GIVEN** lead가 실행 중이고 규칙 버전이 기록돼 있다
- **WHEN** `orai setup`이 Orai 스킬을 바꾼다
- **THEN** lead의 `inbox/new`에 label `rules-changed`인 passive status 하나가 있고, 다시 판정해도 더 생기지 않는다

#### Scenario: 실행 중이 아닌 역할
- **GIVEN** dev는 실행 중이 아니다
- **WHEN** 규칙 버전이 바뀐 뒤 판정한다
- **THEN** dev에게는 아무것도 가지 않는다

#### Scenario: 배달 실패
- **GIVEN** lead의 메일함에 쓸 수 없다
- **WHEN** 바뀐 규칙을 판정한 뒤 쓸 수 있게 되어 다시 판정한다
- **THEN** 첫 판정은 오류를 남기고 기록하지 않으며, 두 번째 판정이 알림을 배달한다

### Requirement: 알림은 머리말의 kind로 묶음을 나눈다
머리말에 `notify: passive`가 있는 메시지는 `상태·답`이어야 한다(SHALL). 나머지는 kind로 나눈다: todo, review_request, question, decision, brainstorm은 `요청`, status, answer, review_response는 `상태·답`, 그 밖의 kind, kind 없음, 머리말을 읽지 못한 메시지는 `기타`다. kind와 notify는 머리말(파일 앞 4KB)에서만 읽고 본문은 읽지 않아야 한다(MUST). 같은 ID의 머리말은 한 연결에 한 번만 읽는다.

#### Scenario: 머리말이 깨진 메시지
- **GIVEN** 알림이 준비된 역할
- **WHEN** 머리말을 읽을 수 없는 메시지 B가 배달된다
- **THEN** 알림은 기다리지 않고 `기타 IDs: B` 줄로 B를 알린다

#### Scenario: 수락 회신
- **GIVEN** 받지 않은 passive status P와 question W가 있다
- **WHEN** notifier가 W를 알린다
- **THEN** P는 `상태·답 IDs:` 줄에 있다

### Requirement: 알림을 받지 못하는 역할에 보내면 알린다
메시지를 보내는 명령은 수신 역할이 실행 중이지만 알림이 1분 이상 준비되지 않았으면, 보낸 결과 뒤에 그 역할과 까닭을 한 줄로 알려야 한다(SHALL). 전송 결과와 종료 코드는 바꾸지 않고(MUST), `--json` 출력에는 넣지 않는다.

#### Scenario: hook이 돌지 않은 역할에 보낸다
- **GIVEN** 연 지 2분이 지났고 hook이 돌지 않은 역할 dev
- **WHEN** `orai send dev <본문>`을 실행한다
- **THEN** 메시지는 보내지고 종료 코드는 0이며, dev가 알림을 받지 못한다는 안내와 `orai doctor`가 나온다

#### Scenario: 멈춘 역할에 보낸다
- **GIVEN** 실행 중이 아닌 역할 dev
- **WHEN** `orai send dev <본문>`을 실행한다
- **THEN** 안내 없이 보낸 결과만 나온다
