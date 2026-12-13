## MODIFIED Requirements

### Requirement: 열린 요청을 조건으로 좁혀 본다
`orai inbox --open`은 `--kind`, `--thread`, `--before`·`--since`(날짜 `2026-12-01`이나 `14d` 같은 나이), `--stale <기간>`(`3d`, `12h`, `30m`), `--limit N`(가장 오래 머문 것부터 N개)으로 목록을 좁혀야 한다(SHALL). 요청이 아닌 kind는 거부한다.

#### Scenario: 조건으로 좁혀 보기
- **GIVEN** 받은 열린 question 여럿과 todo 하나
- **WHEN** `orai inbox --open --kind todo`를 실행한다
- **THEN** 그 todo만 나온다

#### Scenario: 오래 머문 요청만
- **GIVEN** 보낸 todo 둘 가운데 하나는 4일 전에 수락 회신을 받았고 하나는 오늘 보냈다
- **WHEN** `orai inbox --open --sent --stale 3d`를 실행한다
- **THEN** 4일 전에 수락한 todo만 나온다

## ADDED Requirements

### Requirement: 열린 요청은 머문 시간을 보인다
`orai inbox --open`은 요청마다 마지막 회신(답이 없으면 보낸 때)부터 지난 시간을 상태와 함께 보이고, 가장 오래 머문 요청부터 정렬해야 한다(SHALL). `--json`은 그 기준 시각을 `since`로 낸다.

#### Scenario: 수락 뒤 머문 todo
- **GIVEN** 보낸 todo에 3일 전 `상태: 수락` 회신만 왔다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent`를 실행한다
- **THEN** 그 줄의 상태가 `수락 · 3일`이고, JSON의 `since`가 수락 회신의 시각이다

### Requirement: 요청자는 보낸 요청을 메일 표식으로 정리한다
`orai inbox --settle --before <날짜|나이>`는 자기가 보낸 열린 요청 가운데 그보다 먼저 보낸 것을 (thread, 받는 사람)마다 묶어, 받는 사람에게 kind `decision`, label `settled-through`, `notify: passive`, refs에 그 묶음의 가장 늦은 요청을 단 메시지 하나를 보내야 한다(SHALL). `--to`, `--thread`로 좁히고, `--dry-run`이면 묶음과 건수만 보이고 보내지 않는다. 요청자에게서 같은 thread로 온 `settled-through` 표식은 그 표식이 가리킨 요청과 그보다 먼저 보낸 같은 쌍의 요청을 양쪽 `--open`에서 닫아야 한다(MUST). 다른 받는 사람의 요청은 그대로다.

#### Scenario: 오래된 보낸 요청 정리
- **GIVEN** engineer에게 thread `change/a`로 보낸 열린 todo 둘과 reviewer에게 보낸 열린 question 하나가 모두 20일 전 것이다
- **WHEN** `orai inbox --settle --before 14d --dry-run`을 실행한 뒤 `--dry-run` 없이 다시 실행한다
- **THEN** 미리 보기는 묶음 둘과 요청 셋을 보이고 아무것도 보내지 않으며, 실행하면 표식 메시지 두 개가 가고 보낸 쪽 `--open --sent`와 engineer·reviewer의 `--open`에서 그 요청들이 빠진다

#### Scenario: 받는 사람으로 좁힌다
- **GIVEN** engineer와 reviewer에게 보낸 오래된 열린 요청이 있다
- **WHEN** `orai inbox --settle --before 14d --to engineer`를 실행한다
- **THEN** engineer에게만 표식이 가고 reviewer에게 보낸 요청은 열려 있다
