# role-migration Specification

## Purpose

`orai.toml`에서 이름을 바꾸거나 지운 역할이 남긴 메일함, 대화, 지침을 잃지 않게 옮긴다.

## Requirements

### Requirement: 역할 이름을 바꾸면 흔적을 함께 옮긴다
`orai role rename <옛> <새>`는 `<새>`가 `orai.toml`에 선언돼 있고 `<옛>`은 선언에서 빠졌을 때, `<옛>`의 메일함(받지 않은 메시지 포함), 저장된 대화와 알림 상태, 어느 역할도 쓰지 않는 지침 파일을 `<새>`로 옮겨야 한다(SHALL). 둘 중 하나라도 실행 중이거나, 옮길 자리에 같은 파일이 있으면 아무것도 바꾸지 않아야 한다(MUST). `orai.toml`은 고치지 않는다.

#### Scenario: 받지 않은 메시지가 있는 역할의 이름 바꾸기
- **GIVEN** `orai.toml`에서 역할 `dev`를 `engineer`로 바꿨고, `dev`의 메일함에 받지 않은 메시지가 있다
- **WHEN** `orai role rename dev engineer`를 실행한다
- **THEN** `engineer`의 받지 않은 메시지에 그 메시지가 있고 `roles.leftover`가 없다

#### Scenario: 아직 선언된 이름
- **WHEN** `orai.toml`에 남아 있는 역할로 `orai role rename`을 실행한다
- **THEN** 아무것도 옮기지 않고 종료 코드 2로 끝난다

### Requirement: 역할을 지우면 보관한다
`orai role remove <이름>`은 선언에서 빠진 역할의 메일함과 상태, 지침을 `.orai/archive/<이름>-<시각>/`으로 옮겨야 하며, 영구 삭제하지 않아야 한다(MUST).

#### Scenario: 역할 지우기
- **GIVEN** `orai.toml`에서 역할 `dev`를 지웠다
- **WHEN** `orai role remove dev`를 실행한다
- **THEN** 메일함은 `.orai/archive/dev-<시각>/mailbox`에 있고 `roles.leftover`가 없다

### Requirement: 바뀌거나 지운 이름으로 보내면 알린다
`orai role rename`과 `orai role remove`는 옛 이름의 새 이름이나 보관 위치를 기록해야 한다(SHALL). 선언되지 않은 이름으로 보내거나 답할 때 그 기록이 있으면, 보내지 않고 새 이름이나 보관 사실을 알려야 한다(MUST). 그 이름이 다시 선언되면 기록을 쓰지 않는다.

#### Scenario: 바뀐 이름에게서 받은 메시지에 답하기
- **GIVEN** `lead`가 `dev`에게서 검토 요청을 받았고, 그 뒤 `orai role rename dev engineer`를 실행했다
- **WHEN** `lead`가 그 검토 요청에 `orai reply`한다
- **THEN** 보내지 않고, 오류에 `engineer`가 나온다

#### Scenario: 지운 이름으로 보내기
- **GIVEN** `orai role remove dev`를 실행했다
- **WHEN** `orai send dev '안녕'`을 실행한다
- **THEN** 보내지 않고, 오류에 `dev`가 지워졌다는 것과 보관 위치가 나온다
