## ADDED Requirements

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
- **WHEN** 역할이 `orai inbox`로 M을 받는다
- **THEN** 다음 기록 갱신 때 M이 알림 기록에서 빠진다
