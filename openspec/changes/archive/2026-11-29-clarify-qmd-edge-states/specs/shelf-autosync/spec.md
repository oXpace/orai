## ADDED Requirements

### Requirement: 엔진이 색인하지 않는 경로의 변경에 반응하지 않는다
자동 sync는 QMD가 색인하지 않는 경로(`node_modules`, `.git`, `.cache`, `vendor`, `dist`, `build` 폴더와 점으로 시작하는 이름)의 문서 변경만으로는 sync를 실행하지 않아야 한다(SHALL).

#### Scenario: 건너뛰는 경로의 문서를 고쳤다
- **GIVEN** 역할 세션이 떠 있고 묶음 폴더에 `build/` 하위 폴더가 있다
- **WHEN** `build/` 아래 문서만 고치고 3초가 지난다
- **THEN** sync가 실행되지 않는다
