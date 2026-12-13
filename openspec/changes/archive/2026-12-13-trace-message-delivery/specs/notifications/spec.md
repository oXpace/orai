## ADDED Requirements

### Requirement: 알린 ID를 역할별 기록에 남긴다
Claude 채널과 Codex notifier는 메시지를 알릴 때마다 역할별 기록 파일(`.orai/roles/<역할>.notified.jsonl`)에 알린 ID마다 한 줄(ID, 시각, provider, pid, 실행 nonce)을 남겨야 한다(SHALL). 기록은 알림 뒤에 쓰고, 기록에 실패해도 알림은 실패하지 않아야 한다(MUST). 파일이 상한을 넘으면 회전본 하나로 넘긴다. 알림 내용은 그대로 ID만 담는다.

#### Scenario: 알린 기록
- **GIVEN** 역할 dev의 채널이 준비됐다
- **WHEN** 새 메시지 mail-1을 알린다
- **THEN** dev의 기록 파일에 mail-1, provider claude, 그 채널의 pid와 nonce가 한 줄 남는다

#### Scenario: 기록 파일이 크다
- **GIVEN** 기록 파일이 상한을 넘었다
- **WHEN** 다음 ID를 알린다
- **THEN** 기존 파일은 회전본으로 옮겨지고 새 파일에 기록한다. 회전본은 하나만 남는다
