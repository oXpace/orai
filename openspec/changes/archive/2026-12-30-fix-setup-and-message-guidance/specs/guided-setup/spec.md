## ADDED Requirements

### Requirement: 묻는 동안 바뀐 설정 파일을 덮어쓰지 않는다
대화형 setup은 진행을 고른 뒤 어떤 파일도 쓰기 전에 `orai.toml`과 `orai.local.toml`이 질문을 시작할 때 읽은 내용과 같은지 확인해야 한다(SHALL). 고치거나 지우거나 새로 만들어 다르면 바뀐 파일 이름과 다시 실행하라는 안내를 내고, 아무것도 바꾸지 않은 채 종료 코드 1로 끝나야 한다(MUST). 다시 고르기는 파일을 새로 읽는다.

#### Scenario: 질문 중에 orai.toml을 고친다
- **GIVEN** 대화형 setup이 질문을 보이고 있다
- **WHEN** 다른 편집기에서 `orai.toml`을 고친 뒤 setup에서 진행을 고른다
- **THEN** 고친 내용이 그대로 남고, 백업과 다른 파일도 생기지 않으며, 종료 코드는 1이다

#### Scenario: 질문 중에 orai.local.toml이 생긴다
- **GIVEN** `orai.local.toml` 없이 대화형 setup을 시작했다
- **WHEN** 질문 중에 그 파일이 생긴 뒤 진행을 고른다
- **THEN** 그 파일을 덮어쓰지 않고 멈춘다

#### Scenario: 다시 고른다
- **GIVEN** 질문 중에 `orai.toml`이 바뀌었다
- **WHEN** 요약에서 다시 고르기를 고르고 답한 뒤 진행을 고른다
- **THEN** 바뀐 내용을 바탕으로 적용한다
