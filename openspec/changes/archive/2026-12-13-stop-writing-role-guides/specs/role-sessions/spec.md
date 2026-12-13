## ADDED Requirements

### Requirement: 세션 시작 문구가 역할 사실을 알린다
새 대화의 세션 시작 문구는 역할 이름과 provider, 다른 역할들과 provider, `leader`가 있으면 리더를 한 줄로 담아야 한다(SHALL). Orai는 이 사실을 역할 지침에 쓰지 않는다(MUST NOT).

#### Scenario: 새 대화
- **GIVEN** 역할 lead(codex), dev(claude), `leader = "user"`
- **WHEN** lead의 새 대화를 시작한다
- **THEN** 문구에 "역할 lead(codex) · 다른 역할 dev(claude) · 리더 user"가 있다
