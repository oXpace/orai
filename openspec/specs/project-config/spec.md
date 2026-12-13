# project-config Specification

## Purpose

`orai.toml`과 `orai.local.toml`을 읽고 검증해, 모든 명령이 같은 설정을 보거나 같은 이유로 멈추게 한다.

## Requirements

### Requirement: 현재 schema만 읽는다
Orai는 `orai.toml`의 `schema`가 현재 값(2)일 때만 설정을 읽어야 한다(SHALL). 다른 값이면 모든 명령이 종료 코드 2로 멈추고, `orai doctor`는 `project`를 blocked로 보고해야 한다(MUST). Orai는 대화형 `orai setup`에서 사용자가 고르고 요약에서 진행을 확인한 변경 말고는 `orai.toml`과 `orai.local.toml` 본문을 고치지 않아야 한다(MUST). 그 변경도 키나 표를 더하거나 고른 키의 값만 바꾸고, 다른 줄과 주석은 바이트 단위로 남기며, 바꾸기 전 원본을 `.orai/backups/`에 둬야 한다(MUST).

#### Scenario: schema 1 파일은 고칠 두 줄과 함께 거부된다
- **GIVEN** `schema = 1`과 `[integrations.wiki]`가 있는 `orai.toml`
- **WHEN** `orai status`를 실행한다
- **THEN** 종료 코드는 2이고, 오류에 "set `schema = 2` and rename `[integrations.wiki]` to `[integrations.shelf]`"가 들어 있다
- **AND** `orai.toml`의 바이트는 실행 전과 같다

#### Scenario: doctor는 schema 1을 blocked로 본다
- **GIVEN** schema 1 `orai.toml`
- **WHEN** `orai doctor`를 실행한다
- **THEN** 종료 코드는 0이 아니고 `✗ project` 줄에 같은 두 줄 수정이 나온다

#### Scenario: schema 2에서 예전 표 이름은 모르는 키다
- **GIVEN** `schema = 2`와 `[integrations.wiki]`가 있는 `orai.toml`
- **WHEN** 설정을 읽는다
- **THEN** "unknown key(s) wiki" 오류로 거부된다

#### Scenario: 로컬 파일보다 공유 파일의 schema를 먼저 본다
- **GIVEN** schema 1 `orai.toml`과 비어 있는 `orai.local.toml`
- **WHEN** 두 파일을 합쳐 읽는다
- **THEN** 오류는 로컬 파일이 아니라 schema 1 거부 문구다

#### Scenario: 대화형 setup이 고른 키만 더한다
- **GIVEN** 주석이 있는 `orai.toml`
- **WHEN** 대화형 setup에서 `[integrations.codegraph]`를 더하고 진행한다
- **THEN** 표 하나가 끝에 더해졌고 나머지 바이트와 주석은 같으며, 원본이 `.orai/backups/`에 있다

### Requirement: setup은 mise 설정을 고치지 않는다
`orai setup`은 프로젝트의 `mise.toml`, `.mise.toml`, `mise.local.toml`을 직접 쓰지 않아야 한다(MUST). 대화형 setup에서 사용자가 Orai 더하기를 고르고 진행을 확인했을 때만 `mise use github:oXpace/orai`를 실행해 mise가 자기 파일을 고치게 할 수 있다(MAY). 번호를 박는 `--pin`은 쓰지 않는다(MUST NOT).

#### Scenario: 도구가 적힌 mise.toml
- **GIVEN** `[tools]`가 있는 `mise.toml`
- **WHEN** `orai setup`을 실행한다
- **THEN** `mise.toml`의 내용은 바이트 단위로 같다

#### Scenario: 대화형에서 고정을 고른다
- **GIVEN** Orai가 없는 `mise.toml`
- **WHEN** 대화형 setup에서 더하기를 고르고 진행한다
- **THEN** Orai는 `mise.toml`을 쓰지 않고 `mise use github:oXpace/orai`를 한 번 실행한다
