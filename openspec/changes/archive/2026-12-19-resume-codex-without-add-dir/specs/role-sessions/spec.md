## MODIFIED Requirements

### Requirement: 저장된 세션은 정확한 ID로만 재개한다
역할에 저장된 세션이 있으면 Orai는 캡처한 세션 ID로 재개해야 한다(SHALL). provider, 작업 폴더, 기록된 transcript 파일이 모두 일치할 때만 재개하고, 하나라도 다르면 시작을 거부해야 한다(MUST). "가장 최근 대화"를 추측하거나 provider의 writer lock을 지워 복구하지 않는다. Codex 재개에는 `--add-dir`를 넘기지 않아야 한다(MUST). 새 대화에 넘긴 프로젝트 폴더는 Codex가 저장했다가 재개 때 되살린다.

#### Scenario: 저장된 ID로 재개한다
- **GIVEN** 세션 ID와 transcript가 기록된 역할
- **WHEN** `orai run <역할>`을 실행한다
- **THEN** provider 인자에 그 ID의 재개(Codex `resume <ID>`, Claude `--resume <ID>`)가 들어간다

#### Scenario: Codex 재개에는 `--add-dir`가 없다
- **GIVEN** 세션 ID가 기록된 Codex 역할
- **WHEN** `orai run <역할>`을 실행한다
- **THEN** provider 인자에 `resume <ID>`가 있고 `--add-dir`는 없다
- **AND** 새 대화로 시작한 Codex 역할의 인자에는 `--add-dir <프로젝트 폴더>`가 있다

#### Scenario: transcript가 기록과 다르다
- **GIVEN** 기록된 transcript 파일이 없거나 다른 파일이다
- **WHEN** `orai run <역할>`을 실행한다
- **THEN** provider를 실행하지 않고 오류로 끝나며 `--fresh`를 안내한다
