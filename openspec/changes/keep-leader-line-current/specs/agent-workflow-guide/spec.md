## MODIFIED Requirements

### Requirement: 리더는 기본으로 사용자다
`manager-engineer` 프리셋은 리더 자리를 사용자 메일함 `user`로 두고, `--preset manager-engineer:leader=<역할>`이면 그 이름으로 두어야 한다(SHALL). 그 역할은 따로 선언한다. 리더 이름은 프리셋의 다른 역할과 같을 수 없다(MUST). setup은 그 값을 `orai.toml`의 `leader`에 적고, `leader`가 있으면 모든 역할 지침의 Orai 블록에 리더 줄을 두어 `orai setup`마다 그 값으로 갱신해야 한다(SHALL). `leader`가 없으면 블록에 리더 줄을 넣지 않는다.

#### Scenario: 리더는 기본으로 사용자다
- **WHEN** `orai setup --preset manager-engineer`를 실행한다
- **THEN** `orai.toml`의 `leader`가 `user`이고 manager 지침 블록의 리더가 `user`다

#### Scenario: 리더를 역할로 바꾼다
- **GIVEN** `lead` 역할을 따로 선언한다
- **WHEN** `orai setup --preset manager-engineer:leader=lead`를 실행한다
- **THEN** manager 지침 블록의 리더가 `lead`다

#### Scenario: 리더를 바꾼다
- **GIVEN** `leader = "lead"`로 만든 프로젝트에서 `orai.toml`의 `leader`를 `user`로 고쳤다
- **WHEN** `orai setup`을 실행한다
- **THEN** 역할 지침 블록의 리더가 `user`이고 블록 밖 내용은 그대로다

#### Scenario: leader가 없는 기존 프로젝트
- **GIVEN** 0.8로 만든 manager 지침이 있고 `orai.toml`에 `leader`가 없다
- **WHEN** `orai setup`을 실행한다
- **THEN** 블록에 리더 줄이 생기지 않는다
