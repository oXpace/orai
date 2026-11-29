## ADDED Requirements

### Requirement: 낡은 생성 파일을 알린다
`orai doctor`는 AGENTS 블록, 스킬 파일, 역할 지침의 Orai 블록이 없거나 실행 중인 Orai가 생성할 내용과 다르면 degraded와 `orai setup`을 알려야 한다(SHALL). doctor는 파일을 고치지 않아야 한다(MUST).

#### Scenario: Orai를 올린 뒤
- **GIVEN** 이전 버전이 만든 스킬 파일이 있다
- **WHEN** 새 버전으로 `orai doctor`를 실행한다
- **THEN** 낡은 파일과 `orai setup`이 나오고 파일은 그대로다

#### Scenario: 최신
- **GIVEN** 방금 `orai setup`을 실행했다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 그 항목이 healthy다

### Requirement: 역할 지침의 Orai 블록만 갱신한다
`orai setup`은 역할 지침의 Orai 관리 블록을 만들거나 최신 내용으로 바꾸고, 블록 밖의 내용은 바꾸지 않아야 한다(SHALL). 블록 표식이 깨졌거나 중복되면 그 파일을 고치지 않고 충돌로 알려야 한다(MUST).

#### Scenario: 블록이 없는 기존 지침
- **GIVEN** 블록 없는 역할 지침이 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** 기존 내용은 그대로이고 끝에 블록이 더해지며 백업이 남는다

#### Scenario: 블록이 낡았다
- **GIVEN** 이전 버전의 블록과 프로젝트가 쓴 책임 절이 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** 블록만 바뀌고 책임 절은 그대로다
