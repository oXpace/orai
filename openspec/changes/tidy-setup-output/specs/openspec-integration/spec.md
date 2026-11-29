## ADDED Requirements

### Requirement: 선언하지 않은 OpenSpec 폴더를 알린다
`openspec/`가 있는데 `[integrations.openspec]`이 없으면 setup의 OpenSpec 줄과 doctor의 `openspec` 다음 조치가 그 표를 넣으면 켜진다고 알려야 한다(SHALL). `orai.toml`은 고치지 않는다.

#### Scenario: OpenSpec 폴더가 있는데 선언이 없다
- **GIVEN** `openspec/`가 있고 `[integrations.openspec]`이 없다
- **WHEN** `orai setup`이나 `orai doctor`를 실행한다
- **THEN** `[integrations.openspec]`을 넣으라는 안내가 나온다
