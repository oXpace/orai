## MODIFIED Requirements

### Requirement: 실제 Codex에서 역할 세션의 계약을 검사한다
`mise run compat`은 PATH의 Codex를 `orai <역할>`로 띄워, 새 대화와 이어가기, `/clear`, `Esc`, 알림에서 대화 기록과 신원이 맞는지, 답하지 않은 요청의 턴 끝 알림이 한 번만 가고 다음 턴이 그대로 끝나는지 검사해야 한다(SHALL). 로그인 없이 돌아야 하고(MUST), 사용자의 `~/.codex`, 실행 중인 Codex, 공용 daemon을 쓰거나 바꾸지 않아야 한다(MUST NOT). 띄운 프로세스는 끝날 때 남기지 않는다(MUST NOT).

#### Scenario: 계약이 맞는다
- **GIVEN** 지원하는 Codex가 PATH에 있다
- **WHEN** `mise run compat`을 실행한다
- **THEN** 새 대화, 알림, `Esc`, `/clear`, 종료, 이어가기를 차례로 확인하고 통과한다

#### Scenario: 이어갈 수 없는 인자
- **GIVEN** 이어가기에 `--add-dir`을 넘긴다(0.15.1의 인자)
- **WHEN** Codex 0.178.0 이상으로 검사한다
- **THEN** 이어가기에서 Codex의 오류 문구와 함께 실패한다

#### Scenario: 역할이 공용 daemon에 붙는다
- **GIVEN** `--no-daemon` 없이 띄운다(0.15.3의 인자)
- **WHEN** 역할을 끝낸다
- **THEN** 남은 프로세스를 이름 대고 실패한다
