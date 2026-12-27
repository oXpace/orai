## ADDED Requirements

### Requirement: 내 차례에 열린 인계를 보인다
`내 차례`는 내가 남긴 열린 인계마다 작업 이름, 짧은 ID, 남긴 뒤의 경과, 읽는 명령을 보이고 `--json`의 `mine.handoffs`에 `id`, `work`, `created`를 넣어야 한다(SHALL). 인계의 첫 줄과 본문, 다른 역할의 인계는 보이지 않아야 한다(MUST NOT).

#### Scenario: 멈춘 일의 인계
- **GIVEN** dev가 `orai handoff --work a`로 남긴 열린 인계가 있다
- **WHEN** dev와 lead가 각각 `orai board`를 실행한다
- **THEN** dev의 `내 차례`에 `a`와 `orai handoff --show --work a`가 있고 첫 줄은 없으며, lead의 출력에는 그 인계가 없다
