# doc-ownership Specification

## Purpose

TBD - created by archiving change detect-stale-docs. Update Purpose after archive.

## Requirements

### Requirement: 경로를 설명하는 문서가 낡았을 수 있음을 알린다
`orai.toml`의 `[docs.owners]`가 경로 패턴마다 문서를 적으면, doctor는 `docs.stale`로 문서의 마지막 커밋 이후 그 경로를 바꾼 커밋이나 커밋하지 않은 변경이 있는 문서를 알려야 한다(SHALL). 비교는 커밋 조상 관계로 하고, 문서 자신에 커밋하지 않은 수정이 있으면 알리지 않는다. 이 항목은 종료 코드를 바꾸지 않아야 한다(MUST). 문서를 고치지 않는다.

#### Scenario: 경로가 문서보다 나중에 바뀌었다
- **GIVEN** `"src/cli/**" = ["docs/cli.md"]`이고 문서를 커밋한 뒤 `src/cli/`를 바꾼 커밋이 둘 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `docs.stale`이 healthy로 `docs/cli.md`와 커밋 2개를 알리고 종료 코드는 그대로다

#### Scenario: 한 커밋이 경로와 문서를 함께 바꿨다
- **GIVEN** 마지막 커밋이 `src/cli/`와 `docs/cli.md`를 함께 바꿨다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 낡은 문서가 없다

#### Scenario: 커밋하지 않은 변경
- **GIVEN** `src/cli/`에 커밋하지 않은 파일이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 문서를 알린다. `docs/cli.md`도 수정 중이면 알리지 않는다

#### Scenario: 비교할 수 없다
- **GIVEN** 저장소가 아니거나, 얕은 clone이거나, 문서가 커밋되지 않았다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `docs.stale`은 not-checked이고 이유를 적는다

#### Scenario: 표가 없다
- **GIVEN** `orai.toml`에 `[docs.owners]`가 없다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `docs.stale`은 not-checked이고 표를 적는 법을 안내한다

### Requirement: 대응표는 프로젝트가 공유한다
`[docs]`는 `orai.toml`에만 둘 수 있어야 한다(MUST). 키는 프로젝트 폴더 기준 상대 경로 패턴, 값은 프로젝트 안 문서의 비지 않은 목록이다.

#### Scenario: 잘못된 표
- **GIVEN** 값이 목록이 아니거나 비었거나, 경로가 프로젝트 밖을 가리킨다
- **WHEN** 설정을 읽는다
- **THEN** 키를 이름 대는 오류가 난다

#### Scenario: 로컬 파일
- **GIVEN** `orai.local.toml`에 `[docs.owners]`가 있다
- **WHEN** 설정을 읽는다
- **THEN** 오류가 난다
