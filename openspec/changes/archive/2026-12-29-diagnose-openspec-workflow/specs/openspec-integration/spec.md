## ADDED Requirements

### Requirement: preset이 주는 lifecycle 동작을 프로젝트에 겹쳐 두지 않는다
`openspec/config.yaml`이 preset을 연결하고 그 preset이 `orai-report`나 `orai-docs`를 주면, setup은 Orai 블록을 더하지 않고 있던 블록은 걷어내야 한다(MUST). 블록 안의 다른 설정과 블록 밖의 내용은 남긴다(MUST). preset이 두 동작을 주는지 알 수 없으면 파일을 바꾸지 않고 그 사실을 알려야 한다(MUST). preset 파일은 고치지 않는다(MUST NOT).

#### Scenario: 동작을 preset으로 옮긴 프로젝트
- **GIVEN** `openspec preset extract`로 Orai의 동작을 preset으로 옮겼다
- **WHEN** `orai setup`을 두 번 실행한다
- **THEN** 프로젝트에 Orai 블록이 없고 두 번째 실행은 파일을 바꾸지 않으며, 그 preset을 쓰는 change가 두 동작을 받는다

#### Scenario: 다른 동작만 주는 preset
- **GIVEN** 연결한 preset에 Orai의 동작이 없다
- **WHEN** `orai setup`을 실행한다
- **THEN** 프로젝트에 Orai 블록이 있다

#### Scenario: preset을 읽지 못한다
- **GIVEN** 연결한 preset의 폴더가 이 컴퓨터에 없거나 OpenSpec이 설치돼 있지 않다
- **WHEN** `orai setup`을 실행한다
- **THEN** `openspec/config.yaml`이 그대로이고 출력이 이유를 알린다

### Requirement: doctor는 lifecycle 동작이 닿지 않는 곳을 알린다
preset을 연결한 프로젝트에서 doctor는 다음을 `openspec.lifecycle` degraded와 고치는 법으로 알려야 한다(SHALL): 읽지 못하는 preset, 프로젝트와 preset에 겹친 동작, 이 버전과 다르거나 빠진 preset의 Orai 동작, Orai의 동작이 preset에만 있는데 그 preset을 쓰지 않는 활성 change. OpenSpec이 preset을 모르거나 결과를 읽을 수 없으면 not-checked다. preset을 연결하지 않았으면 이 항목을 보이지 않는다.

#### Scenario: 겹친 동작
- **GIVEN** 같은 Orai 동작이 프로젝트의 블록과 preset에 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `openspec.lifecycle`이 degraded이고 다음 단계가 `orai setup`이다

#### Scenario: preset을 쓰지 않는 change
- **GIVEN** Orai의 동작이 preset에만 있고 활성 change `old`는 preset을 쓰지 않는다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `openspec.lifecycle`이 degraded이고 `old`와 preset을 쓰게 하는 법이 나온다

### Requirement: doctor는 쓸 수 없는 schema를 알린다
`openspec/config.yaml`의 `schema`를 OpenSpec이 찾지 못하면 doctor는 `openspec.schema`를 degraded로, 쓸 수 있는 이름과 함께 알려야 한다(SHALL). `--deep`은 `openspec/schemas`가 있으면 그 schema들을 검증하고 잘못된 것의 이름과 이유를 알려야 한다(SHALL). OpenSpec의 결과를 읽을 수 없으면 not-checked로 보고하고 다른 진단과 setup을 막지 않아야 한다(MUST). OpenSpec의 기본 schema만 쓰는 프로젝트에는 이 항목을 보이지 않는다.

#### Scenario: 없는 이름
- **GIVEN** `schema: nope`이고 쓸 수 있는 schema는 `spec-driven`뿐이다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `openspec.schema`가 degraded이고 `nope`와 `spec-driven`이 나온다

#### Scenario: 잘못된 프로젝트 schema
- **GIVEN** `openspec/schemas/team`의 YAML이 깨졌다
- **WHEN** `orai doctor --deep`을 실행한다
- **THEN** `openspec.schema`가 degraded이고 `team`과 이유가 나온다

#### Scenario: schema 명령이 없다
- **GIVEN** `openspec schema`가 JSON을 내지 않는다
- **WHEN** `orai doctor --deep`을 실행한다
- **THEN** `openspec.schema`가 not-checked이고 나머지 진단은 그대로다

## MODIFIED Requirements

### Requirement: config.yaml에 Orai lifecycle 동작을 둔다
`[integrations.openspec]`이 있으면 setup은 `openspec/config.yaml`의 Orai 표식 블록에 lifecycle 동작 두 개를 두어야 한다(SHALL): `orai-report`(`change.apply.completed`, `auto`: Orai 역할 세션일 때만 받은 todo에 완료를 보고)와 `orai-docs`(`change.archive.before`, `auto`: 보관하기 전에 `docs.stale`이 이름 댄 문서를 그 change에서 고치고, 사용자에게 묻지 않는다). 파일이 없으면 테스트 우선 시작 규칙과 블록으로 만든다. 블록이 없으면 파일 끝에 더한다. 연결한 preset이 이 동작을 주거나 읽히지 않으면 더하지 않는다. 블록 밖의 내용은 바꾸지 않아야 한다(MUST). 블록 밖에 최상위 `lifecycle:`이 있으면 블록을 더하지 않고 그 사실을 알려야 한다(MUST).

#### Scenario: 이미 있는 config.yaml
- **GIVEN** 사용자가 고친 `openspec/config.yaml`에 `lifecycle:`이 없다
- **WHEN** `orai setup`을 두 번 실행한다
- **THEN** 끝에 Orai 블록이 한 번 생기고 블록 밖 내용은 그대로이며, 두 번째 실행은 파일을 바꾸지 않는다. `openspec lifecycle actions`가 두 동작을 보인다

#### Scenario: 프로젝트가 자기 lifecycle을 가진다
- **GIVEN** `openspec/config.yaml`에 최상위 `lifecycle:`이 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** 파일이 그대로이고 setup 출력이 두 동작을 직접 더하는 법을 알린다
