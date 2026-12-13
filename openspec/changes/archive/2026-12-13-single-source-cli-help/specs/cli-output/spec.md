## ADDED Requirements

### Requirement: 명령 도움말은 한 원천에서 만든다
최상위 `orai --help`의 명령 줄은 각 명령 `--help`의 usage 블록에서 만들어야 한다(SHALL). 명령 `--help` 본문이 옵션 줄로 정의한 옵션은 그 명령의 usage 블록에 있어야 한다(MUST). 저장소의 `docs/cli.md`는 같은 원천에서 생성한 최상위 도움말과 명령별 도움말이어야 한다(SHALL).

#### Scenario: 명령에 옵션을 더한다
- **GIVEN** `orai setup --help`의 usage 블록에 `--apply`가 있다
- **WHEN** `orai --help`
- **THEN** setup 줄에 `--apply`가 보인다

#### Scenario: usage 블록에 빠진 옵션
- **GIVEN** 명령 도움말 본문이 `--follow-up D` 옵션 줄을 정의하고 usage 블록에는 없다
- **WHEN** 테스트를 실행한다
- **THEN** 그 명령과 옵션을 이름으로 대며 실패한다

#### Scenario: 생성 문서가 낡았다
- **GIVEN** 명령 도움말을 고치고 `docs/cli.md`를 다시 만들지 않았다
- **WHEN** 테스트를 실행한다
- **THEN** 실패하고 다시 만드는 명령(`mise run gen`)을 알린다
