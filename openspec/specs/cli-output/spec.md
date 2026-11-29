# cli-output Specification

## Purpose

사람이 읽는 setup과 doctor 출력을 짧고 일관되게 하고, 내부 동작을 드러내지 않으며, 색은 터미널에서만 쓴다.

## Requirements

### Requirement: 터미널에서만 색을 쓴다
doctor와 setup은 출력이 터미널이고 `NO_COLOR`가 없고 `TERM`이 `dumb`가 아닐 때만 색을 써야 한다(SHALL). 그 밖에는 색 코드 없는 글을 내야 한다(MUST).

#### Scenario: 터미널에서만 색을 쓴다
- **WHEN** 출력이 파이프이거나 `NO_COLOR`가 있다
- **THEN** 색 코드가 없다

### Requirement: 내부 명령을 찍지 않는다
setup과 shelf·code 명령은 실행하는 외부 도구의 명령 줄을 출력하지 않아야 한다(SHALL). 명령이 실패하면 오류에 그 명령을 적어야 한다(MUST).

#### Scenario: 내부 명령은 보이지 않는다
- **WHEN** shelf가 qmd 명령을 실행한다
- **THEN** 출력에 `+ qmd …` 줄이 없고, 실패하면 오류에 명령이 나온다

### Requirement: setup은 단계마다 표시와 한 줄을 낸다
setup은 파일 변경과 도구 단계를 줄마다 ✓(완료), -(꺼짐·건너뜀), ✗(실패), !(참고) 중 하나로 시작해야 한다(SHALL). shelf 단계는 확인 줄 없이 한 줄로 결과와 주소를 내야 한다(SHALL).

#### Scenario: setup은 단계마다 표시 하나와 한 줄을 낸다
- **WHEN** 도구 단계가 완료, 건너뜀, 실패로 끝난다
- **THEN** 각 줄이 ✓, -, ✗로 시작한다
