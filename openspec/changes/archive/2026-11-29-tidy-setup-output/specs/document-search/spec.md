## ADDED Requirements

### Requirement: 엔진을 보이게 한다
새 `orai.toml`은 `engine = "builtin"`을 적어야 한다(SHALL). `engine`이 없는데 이 컴퓨터의 색인 때문에 QMD가 쓰이면 doctor가 `shelf.engine`으로 계속 쓰는 방법과 바꾸는 방법을 알려야 한다(SHALL).

#### Scenario: 색인 때문에 QMD를 쓰면 알린다
- **GIVEN** `engine`이 없고 QMD 색인이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `shelf.engine`이 `engine = "qmd"`와 `engine = "builtin"`을 안내한다
