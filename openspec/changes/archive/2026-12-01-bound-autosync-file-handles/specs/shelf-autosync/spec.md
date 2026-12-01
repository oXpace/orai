## ADDED Requirements

### Requirement: 문서 수만큼 파일 핸들을 쥐지 않는다
자동 sync는 묶음의 문서나 폴더 수에 비례하는 파일 핸들을 세션 내내 열어 두지 않아야 한다(MUST). 지운 문서도 변경으로 알아채야 한다(SHALL).

#### Scenario: 큰 묶음
- **GIVEN** 역할 세션이 떠 있고 묶음에 문서가 500개 있다
- **WHEN** 묶음 안에서 폴더를 만들고 지우기를 반복한다
- **THEN** 프로세스가 연 파일 수가 문서 수만큼 늘지 않는다

#### Scenario: 문서를 지웠다
- **WHEN** 묶음의 문서를 지우고 3초가 지난다
- **THEN** sync가 한 번 실행된다

### Requirement: git이 무시하는 경로의 변경에 반응하지 않는다
묶음이 git 작업 트리 안에 있으면 자동 sync는 git이 무시하는 경로(.gitignore, `.git/info/exclude`, 전역 excludes)의 문서 변경만으로는 sync를 실행하지 않아야 한다(SHALL).

#### Scenario: 무시된 경로의 문서를 고쳤다
- **GIVEN** `.gitignore`에 `docs/generated/`가 있다
- **WHEN** `docs/generated/` 아래 문서만 고치고 3초가 지난다
- **THEN** sync가 실행되지 않는다
