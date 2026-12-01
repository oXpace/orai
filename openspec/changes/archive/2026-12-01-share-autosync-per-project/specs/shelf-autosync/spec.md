## ADDED Requirements

### Requirement: 프로젝트마다 한 역할만 문서를 확인한다
역할 세션이 여러 개 떠 있어도 자동 sync의 문서 확인은 프로젝트마다 역할 호스트 하나만 해야 한다(SHALL). 그 호스트가 끝나면 남은 호스트 하나가 다음 확인 주기 안에 넘겨받아야 한다(MUST).

#### Scenario: 두 역할이 떠 있다
- **GIVEN** 같은 프로젝트에서 역할 세션 두 개가 떠 있다
- **WHEN** 묶음의 문서를 고치고 3초가 지난다
- **THEN** 문서 확인은 한 호스트만 하고, sync는 한 번 실행된다

#### Scenario: 확인하던 역할이 끝났다
- **GIVEN** 문서를 확인하던 역할 세션이 끝났고 다른 역할 세션이 떠 있다
- **WHEN** 묶음의 문서를 고친다
- **THEN** 남은 역할의 호스트가 sync를 실행한다

### Requirement: 자동 sync만 끌 수 있다
`[integrations.shelf] autosync = false`이면 역할 세션 중 자동 sync와 시작 때 따라잡기를 하지 않아야 한다(SHALL). 떠 있는 세션도 설정을 바꾼 뒤 다음 확인 주기 안에 따라야 한다(MUST). QMD 검색과 `orai shelf sync`는 그대로 동작해야 한다(MUST). 설정이 없으면 켜짐이다.

#### Scenario: 자동 sync를 껐다
- **GIVEN** QMD를 쓰는 프로젝트의 `orai.local.toml`에 `autosync = false`가 있다
- **WHEN** 역할 세션 중 묶음의 문서를 고치고 3초가 지난다
- **THEN** sync가 실행되지 않고 `orai search`는 QMD로 답한다

#### Scenario: 세션 중에 껐다
- **GIVEN** 역할 세션이 떠 있고 자동 sync가 켜져 있다
- **WHEN** `orai.local.toml`에 `autosync = false`를 넣고 3초 뒤 묶음의 문서를 고친다
- **THEN** 역할 세션을 다시 시작하지 않아도 sync가 실행되지 않는다

### Requirement: 자동 sync의 상태를 보인다
QMD를 쓰는 프로젝트에서 `orai doctor`와 `orai status`는 자동 sync가 꺼졌는지, 켜졌다면 어느 역할이 확인하는지와 마지막 sync 시각을 보여야 한다(SHALL).

#### Scenario: 확인하는 역할
- **GIVEN** 역할 `staff`의 호스트가 문서를 확인하고 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `shelf.autosync` 항목에 `staff`와 마지막 sync 시각이 나온다
