# openspec-integration Specification

## Purpose

프로젝트가 선언하면 Orai가 OpenSpec을 프로젝트에 준비하고, 상태를 진단하며, 역할 세션의 텔레메트리를 기본으로 끈다.

## Requirements

### Requirement: 새 프로젝트는 OpenSpec 연동을 선언한다
`orai setup`이 새로 만드는 `orai.toml`은 `[integrations.openspec]`과 shelf 묶음 `openspec/specs`를 포함해야 한다(SHALL). 기존 `orai.toml`에는 대화형 setup에서 사용자가 고르고 진행을 확인했을 때만 그 표를 더한다(`project-config`의 "현재 schema만 읽는다").

#### Scenario: 빈 폴더에서 setup
- **WHEN** 빈 프로젝트에서 `orai setup --no-tools`를 실행한다
- **THEN** `orai.toml`에 `[integrations.openspec]`과 `specs = "openspec/specs"` 묶음이 있다

#### Scenario: 표가 없는 기존 프로젝트
- **GIVEN** `[integrations.openspec]`이 없는 `orai.toml`
- **WHEN** `orai setup`을 실행한다
- **THEN** `openspec/` 파일을 만들지 않고 doctor의 `openspec`은 not-configured다

### Requirement: OpenSpec이 없어도 setup은 실패하지 않는다
OpenSpec이 설치돼 있지 않으면 `orai setup`은 OpenSpec 단계를 건너뛰고 설치 안내를 남겨야 하며(SHALL), `orai doctor`는 `openspec`을 blocked로 보고해야 한다(SHALL). 1.x는 unsupported로 보고하고 실행하지 않아야 한다(MUST).

#### Scenario: 설치되지 않았다
- **WHEN** OpenSpec이 PATH에 없는 상태로 `orai setup`을 실행한다
- **THEN** setup은 성공하고 설치 명령을 안내한다

#### Scenario: 1.x가 설치돼 있다
- **WHEN** OpenSpec 1.x가 있는 상태로 `orai setup`을 실행한다
- **THEN** init을 실행하지 않고 doctor가 `openspec`을 unsupported로 보고한다

### Requirement: 역할 세션의 텔레메트리는 기본으로 끈다
Orai가 시작하는 역할 세션과 Orai가 실행하는 OpenSpec 명령은 `OPENSPEC_TELEMETRY=0`을 받아야 한다(SHALL). `[integrations.openspec]`에 `telemetry = true`가 있으면 넣지 않는다.

#### Scenario: 기본
- **WHEN** 연동이 선언된 프로젝트에서 역할을 시작한다
- **THEN** 자식 환경에 `OPENSPEC_TELEMETRY=0`이 있다

#### Scenario: 프로젝트가 켰다
- **GIVEN** `telemetry = true`
- **WHEN** 역할을 시작한다
- **THEN** Orai는 `OPENSPEC_TELEMETRY`를 넣지 않고 사용자의 값을 그대로 둔다

### Requirement: deep 진단은 스펙을 검증한다
`orai doctor --deep`은 `openspec validate --specs` 결과를 `openspec.specs`로 보고해야 한다(SHALL). 검증 명령의 종료 코드가 0이 아니어도 보고서를 읽어 실패한 스펙 이름을 보여 주고, 결과를 읽을 수 없거나 실패한 스펙 없이 명령이 실패하면 healthy로 보고하지 않아야 한다(MUST).

#### Scenario: 스펙 하나가 잘못됐다
- **GIVEN** Purpose가 없는 스펙
- **WHEN** 검증 명령이 보고서를 출력하고 종료 코드 1로 끝난다
- **THEN** `openspec.specs`가 degraded이고 그 스펙 이름이 나온다

### Requirement: 선언하지 않은 OpenSpec 폴더를 알린다
`openspec/`가 있는데 `[integrations.openspec]`이 없으면 setup의 OpenSpec 줄과 doctor의 `openspec` 다음 조치가 그 표를 넣으면 켜진다고 알려야 한다(SHALL). `orai.toml`은 고치지 않는다.

#### Scenario: OpenSpec 폴더가 있는데 선언이 없다
- **GIVEN** `openspec/`가 있고 `[integrations.openspec]`이 없다
- **WHEN** `orai setup`이나 `orai doctor`를 실행한다
- **THEN** `[integrations.openspec]`을 넣으라는 안내가 나온다

### Requirement: setup은 OpenSpec 스킬을 전역으로 설치한다
`[integrations.openspec]`이 있고 OpenSpec 2.0 이상이 설치돼 있으면, `orai setup`은 `openspec/changes`가 없거나 이 컴퓨터에 OpenSpec 스킬(`~/.claude/skills/openspec`, `~/.agents/skills/openspec`)이 없을 때 `openspec init --tools claude,codex --scope global`을 실행해야 한다(SHALL). 둘 다 있으면 실행하지 않는다. `orai doctor`는 프로젝트는 준비됐는데 스킬이 없으면 degraded와 `orai setup`을 알려야 한다(SHALL).

#### Scenario: 처음 setup
- **GIVEN** OpenSpec 2.4.1이 설치되고 `openspec/changes`가 없다
- **WHEN** `orai setup`을 실행한다
- **THEN** `--tools claude,codex --scope global`을 포함한 init이 한 번 실행되고 스킬이 사용자 폴더에 생긴다
- **AND** 다시 `orai setup`을 실행하면 init이 실행되지 않는다

#### Scenario: 이 컴퓨터에 스킬이 없다
- **GIVEN** `openspec/changes`가 있고 사용자 폴더에 OpenSpec 스킬이 없다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `openspec`이 degraded이고 다음 단계가 `orai setup`이다
- **AND** `orai setup`을 실행하면 init이 실행되고 doctor가 healthy다

### Requirement: config.yaml에 Orai lifecycle 동작을 둔다
`[integrations.openspec]`이 있으면 setup은 `openspec/config.yaml`의 Orai 표식 블록에 lifecycle 동작 두 개를 두어야 한다(SHALL): `orai-report`(`change.apply.completed`, `auto`: Orai 역할 세션일 때만 받은 todo에 완료를 보고)와 `orai-docs`(`change.archive.before`, `auto`: 보관하기 전에 `docs.stale`이 이름 댄 문서를 그 change에서 고치고, 고칠 것이 없으면 `Docs-Checked` 기록을, 틀린 대응표는 수정을 하게 하며, 사용자에게 묻지 않는다). 파일이 없으면 테스트 우선 시작 규칙과 블록으로 만든다. 블록이 없으면 파일 끝에 더한다. 연결한 preset이 이 동작을 주거나 읽히지 않으면 더하지 않는다. 블록 밖의 내용은 바꾸지 않아야 한다(MUST). 블록 밖에 최상위 `lifecycle:`이 있으면 블록을 더하지 않고 그 사실을 알려야 한다(MUST).

#### Scenario: 이미 있는 config.yaml
- **GIVEN** 사용자가 고친 `openspec/config.yaml`에 `lifecycle:`이 없다
- **WHEN** `orai setup`을 두 번 실행한다
- **THEN** 끝에 Orai 블록이 한 번 생기고 블록 밖 내용은 그대로이며, 두 번째 실행은 파일을 바꾸지 않는다. `openspec lifecycle actions`가 두 동작을 보인다

#### Scenario: 프로젝트가 자기 lifecycle을 가진다
- **GIVEN** `openspec/config.yaml`에 최상위 `lifecycle:`이 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** 파일이 그대로이고 setup 출력이 두 동작을 직접 더하는 법을 알린다

### Requirement: 프로젝트에 둔 OpenSpec 스킬을 지킨다
프로젝트에 OpenSpec 스킬이 있거나(도구를 가리지 않는다) OpenSpec 설정이 `skillsScope: project`면 전역 init을 실행하지 않아야 한다(MUST). 이때 `openspec/changes`가 없으면 `openspec init --tools none`으로 폴더만 만들어야 한다(SHALL). 프로젝트의 스킬 폴더에 이미 있는 OpenSpec 스킬은 지우거나 고치지 않는다(MUST). doctor는 Claude Code나 Codex의 스킬이 프로젝트에 있으면 스킬이 준비된 것으로 보고, 프로젝트에 두기로 했지만 어디에도 없으면 degraded와 프로젝트에 까는 OpenSpec 명령을 알려야 한다(SHALL).

#### Scenario: 프로젝트에 설치된 OpenSpec 스킬
- **GIVEN** 프로젝트에 고친 `.agents/skills/openspec-propose`와 `openspec/changes`가 있고 이 컴퓨터에 전역 스킬이 없다
- **WHEN** `orai setup`을 실행한다
- **THEN** init이 실행되지 않고 그 스킬의 파일이 그대로 남는다
- **AND** `orai doctor`의 `openspec`이 healthy다

#### Scenario: 스킬은 있고 change 폴더가 없다
- **GIVEN** 프로젝트에 OpenSpec 스킬이 있고 `openspec/changes`가 없다
- **WHEN** `orai setup`을 실행한다
- **THEN** `openspec init --tools none`이 한 번 실행되어 `openspec/changes`가 생기고 스킬 파일은 그대로다

#### Scenario: 프로젝트에 스킬을 두기로 한 설정
- **GIVEN** `openspec/config.yaml`에 `skillsScope: project`가 있고 스킬은 어디에도 없다
- **WHEN** `orai setup`과 `orai doctor`를 실행한다
- **THEN** 전역 init이 실행되지 않고 설정이 그대로다
- **AND** doctor의 `openspec`이 degraded이고 다음 단계가 `openspec init --tools claude,codex --scope project`다

### Requirement: Orai 블록 안에 들어온 설정을 남긴다
OpenSpec은 새 설정을 마지막 최상위 키 뒤, 곧 Orai 블록 안에 쓸 수 있다. 블록 안에 Orai가 쓰지 않은 최상위 키가 있으면 블록을 새로 쓰거나 걷어낼 때 블록 뒤로 옮겨 남겨야 한다(MUST).

#### Scenario: OpenSpec이 블록 안에 쓴 설정
- **GIVEN** OpenSpec이 `skillsScope`와 `githubCopilot`을 `# orai:end` 바로 앞에 썼다
- **WHEN** `orai setup`을 두 번 실행한다
- **THEN** 두 설정이 블록 뒤에 그대로 있고, 두 번째 실행은 파일을 바꾸지 않는다

#### Scenario: 블록을 걷어낼 때도 남긴다
- **GIVEN** 블록 안에 `skillsScope`가 있다
- **WHEN** `orai setup --uninstall`을 실행한다
- **THEN** 블록은 없어지고 `skillsScope`는 남는다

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
