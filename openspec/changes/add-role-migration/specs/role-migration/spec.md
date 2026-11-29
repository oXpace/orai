## ADDED Requirements

### Requirement: 역할 이름을 바꾸면 흔적을 함께 옮긴다
`orai role rename <옛> <새>`는 세션이 꺼진 역할의 `orai.toml` 표, 메일함, 저장된 대화, 지침을 새 이름으로 옮겨야 한다(SHALL). 실행 중인 세션이 있으면 아무것도 바꾸지 않아야 한다(MUST).

#### Scenario: 받지 않은 메시지가 있는 역할의 이름 바꾸기
- **GIVEN** 역할 `dev`의 메일함에 받지 않은 메시지가 있고 세션이 꺼져 있다
- **WHEN** `orai role rename dev engineer`를 실행한다
- **THEN** `engineer`의 `orai inbox`에 그 메시지가 나오고 `roles.leftover`가 없다

### Requirement: 역할을 지우면 보관한다
`orai role remove <이름>`은 표를 지우고 메일함과 상태를 보관 폴더로 옮겨야 하며, 영구 삭제하지 않아야 한다(MUST).

#### Scenario: 역할 지우기
- **WHEN** `orai role remove old`를 실행한다
- **THEN** `orai.toml`에 `old`가 없고 메일함은 보관 폴더에 있다
