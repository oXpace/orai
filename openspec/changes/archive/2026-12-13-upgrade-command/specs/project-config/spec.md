## MODIFIED Requirements

### Requirement: setup은 mise 설정을 고치지 않는다
`orai setup`은 프로젝트의 `mise.toml`, `.mise.toml`, `mise.local.toml`을 직접 쓰지 않아야 한다(MUST). 대화형 setup에서 사용자가 Orai 더하기를 고르고 진행을 확인했을 때만 `mise use github:oXpace/orai`를 실행해 mise가 자기 파일을 고치게 할 수 있다(MAY). 번호를 박는 `--pin`은 쓰지 않는다(MUST NOT).

#### Scenario: 도구가 적힌 mise.toml
- **GIVEN** `[tools]`가 있는 `mise.toml`
- **WHEN** `orai setup`을 실행한다
- **THEN** `mise.toml`의 내용은 바이트 단위로 같다

#### Scenario: 대화형에서 고정을 고른다
- **GIVEN** Orai가 없는 `mise.toml`
- **WHEN** 대화형 setup에서 더하기를 고르고 진행한다
- **THEN** Orai는 `mise.toml`을 쓰지 않고 `mise use github:oXpace/orai`를 한 번 실행한다
