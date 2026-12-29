## ADDED Requirements

### Requirement: 시작 규칙은 범위와 영향을 적게 한다
생성되는 OpenSpec 시작 규칙은 proposal에 change가 하는 것과 하지 않는 것을, design에 있던 동작을 바꿀 때 그것을 쓰는 곳과 유지·변경·제거를 적게 하고, tasks의 항목을 따로 끝났는지 판정할 수 있게 쓰게 해야 한다(SHALL). 이미 있는 `openspec/config.yaml`의 규칙은 바꾸지 않아야 한다(MUST NOT).

#### Scenario: 새 프로젝트의 작성 규칙
- **WHEN** 생성된 `openspec/config.yaml`의 `rules`를 읽는다
- **THEN** proposal, design, tasks에 각각 그 규칙이 있다

#### Scenario: 규칙을 고친 프로젝트
- **GIVEN** `openspec/config.yaml`이 있고 `rules`에 proposal이 없다
- **WHEN** `orai setup`을 실행한다
- **THEN** `rules`가 그대로다

### Requirement: 맡은 과제만 체크한다
안내는 구현하는 역할이 맡은 과제만 체크하고 change의 나머지 과제는 미완료로 남기게 해야 한다(SHALL).

#### Scenario: change의 일부를 맡았다
- **WHEN** 생성된 `references/roles.md`의 "예시 흐름" 절을 읽는다
- **THEN** 맡은 과제만 체크하고 나머지는 미완료로 남기라는 지시가 있다

## MODIFIED Requirements

### Requirement: Orai 스킬은 OpenSpec 단계 요청을 가로채지 않는다
Orai 스킬은 OpenSpec 단계의 절차를 담지 않고 OpenSpec 스킬과 `openspec instructions` 출력을 따르게 해야 한다(SHALL). Orai 스킬의 description은 OpenSpec과 그 단계 이름을 담지 않아야 한다(MUST). 스킬은 OpenSpec 스킬이 사용자에게 묻거나 기다리라고 하는 곳(고를 change, 제안 전 불명확한 점, 막힘, 계획 승인, 보관 확인)마다 역할 세션에서 보낼 Orai 메시지를 표로 정해야 한다(SHALL). AGENTS.md의 Orai 블록은 어떤 스킬이 사용자에게 묻고 기다리라고 해도 역할 세션에서는 Orai 메시지(`question`, `decision`)로 보내고 기다리지 않는다고 알려야 한다(SHALL).

#### Scenario: 단계 요청은 OpenSpec 스킬로 간다
- **WHEN** 생성된 `SKILL.md`의 description을 읽는다
- **THEN** OpenSpec, propose, apply, verify, sync, archive가 없다

#### Scenario: 단계별 절
- **WHEN** 생성된 Orai 스킬 파일을 읽는다
- **THEN** 탐색·제안·구현·검증·보관의 절차 절이 없고, 스펙 단계는 OpenSpec 스킬을 따르라는 지시가 있다

#### Scenario: 안전한 보관
- **WHEN** 생성된 Orai 스킬 파일을 읽는다
- **THEN** `openspec archive`를 `--yes`로 실행하라는 지시가 없다(보관 절차는 OpenSpec 스킬이 정한다)

#### Scenario: 묻기는 메시지로
- **WHEN** 생성된 `SKILL.md`의 "OpenSpec과 함께"와 AGENTS.md의 Orai 블록을 읽는다
- **THEN** 다섯 경우마다 보낼 메시지가 있는 표가 있고, 블록에 스킬이 묻고 기다리라고 해도 묻지 않고 Orai 메시지로 보낸다는 줄이 있다
