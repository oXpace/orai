## ADDED Requirements

### Requirement: setup은 mise 설정을 고치지 않는다
`orai setup`은 프로젝트의 `mise.toml`, `.mise.toml`, `mise.local.toml`을 읽기만 하고 고치지 않아야 한다(MUST).

#### Scenario: 도구가 적힌 mise.toml
- **GIVEN** `[tools]`가 있는 `mise.toml`
- **WHEN** `orai setup`을 실행한다
- **THEN** `mise.toml`의 내용은 바이트 단위로 같다
