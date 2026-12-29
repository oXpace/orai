## ADDED Requirements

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

## MODIFIED Requirements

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
`[integrations.openspec]`이 있으면 setup은 `openspec/config.yaml`의 Orai 표식 블록에 lifecycle 동작 두 개를 두어야 한다(SHALL): `orai-report`(`change.apply.completed`, `auto`: Orai 역할 세션일 때만 받은 todo에 완료를 보고)와 `orai-docs`(`change.archive.before`, `auto`: 보관하기 전에 `docs.stale`이 이름 댄 문서를 그 change에서 고치고, 사용자에게 묻지 않는다). 파일이 없으면 테스트 우선 시작 규칙과 블록으로 만든다. 블록이 없으면 파일 끝에 더한다. 블록 밖의 내용은 바꾸지 않아야 한다(MUST). 블록 밖에 최상위 `lifecycle:`이 있으면 블록을 더하지 않고 그 사실을 알려야 한다(MUST).

#### Scenario: 이미 있는 config.yaml
- **GIVEN** 사용자가 고친 `openspec/config.yaml`에 `lifecycle:`이 없다
- **WHEN** `orai setup`을 두 번 실행한다
- **THEN** 끝에 Orai 블록이 한 번 생기고 블록 밖 내용은 그대로이며, 두 번째 실행은 파일을 바꾸지 않는다. `openspec lifecycle actions`가 두 동작을 보인다

#### Scenario: 프로젝트가 자기 lifecycle을 가진다
- **GIVEN** `openspec/config.yaml`에 최상위 `lifecycle:`이 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** 파일이 그대로이고 setup 출력이 두 동작을 직접 더하는 법을 알린다
