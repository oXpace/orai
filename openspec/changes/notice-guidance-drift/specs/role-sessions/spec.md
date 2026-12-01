## ADDED Requirements

### Requirement: 실행 때 낡은 지침을 알린다
`orai <역할>`은 생성한 지침(AGENTS.md 블록, 스킬, 역할 지침 블록)이 이 Orai 버전이 쓸 내용과 다르면 시작 안내에 `orai setup`을 안내하는 경고 한 줄을 내야 한다(SHALL). `--quiet`여도 경고는 낸다. 지침을 고치지 않아야 한다(MUST).

#### Scenario: 낡은 지침으로 실행
- **GIVEN** 생성된 스킬 파일이 없다
- **WHEN** `orai lead -q`를 실행한다
- **THEN** 경고 줄에 `orai setup`이 있고 스킬은 여전히 없다
