## ADDED Requirements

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
