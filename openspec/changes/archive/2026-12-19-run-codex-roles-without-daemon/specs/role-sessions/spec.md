## ADDED Requirements

### Requirement: Codex 역할은 공유 daemon 없이 실행한다
Codex 역할은 새 대화와 재개 모두 `--no-daemon`으로 실행해야 한다(MUST). hook과 셸 명령이 다른 실행이 띄운 공유 app-server의 환경(옛 run nonce, 다른 역할·프로젝트의 신원)으로 돌지 않고, 역할의 서버가 역할과 함께 끝나야 한다.

#### Scenario: 다른 실행이 띄운 daemon이 떠 있다
- **GIVEN** 이전 Codex 역할 실행이 띄운 공유 daemon이 다른 run nonce를 들고 떠 있다
- **WHEN** `orai <codex 역할>`로 저장된 대화를 재개한다
- **THEN** provider 인자에 `--no-daemon`이 있고, SessionStart hook은 이번 실행의 nonce로 신원을 기록한다
