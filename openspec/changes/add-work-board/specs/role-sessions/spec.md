## MODIFIED Requirements

### Requirement: 스킬이 세션 시작 절차를 소유한다
생성된 Orai 스킬은 "세션 시작" 절에서 새 대화의 지침 읽기, 역할 지침의 "세션 시작"과 Claude 역할의 `channel_ready`, 인계 읽기(`orai handoff`), `orai inbox`와 `orai board`를 안내해야 한다(SHALL).

#### Scenario: 스킬의 세션 시작
- **WHEN** 생성된 `SKILL.md`의 "세션 시작" 절을 읽는다
- **THEN** 지침 읽기, `channel_ready`, `orai handoff --show`, `orai inbox`, `orai board`가 있다
