## ADDED Requirements

### Requirement: 문서 없는 색인을 남의 것으로 부르지 않는다
포트의 색인에 문서가 하나도 없어 식별할 수 없으면 Orai는 그 서버를 거부하되, 다른 index라고 단정하지 않고 색인 문서가 없다는 이유와 `orai shelf stop && orai shelf refresh`를 안내해야 한다(SHALL).

#### Scenario: 색인 문서가 0개
- **GIVEN** status의 묶음 목록이 비어 있고 문서 수가 0이다
- **WHEN** 진단, 검색, 수명주기 명령이 서버를 식별한다
- **THEN** 서버를 건드리지 않고 `no indexed documents`와 빠져나오는 명령을 알린다

### Requirement: 엔진이 색인하지 않는 경로를 구분한다
QMD가 색인하지 않는 경로(`node_modules`, `.git`, `.cache`, `vendor`, `dist`, `build` 폴더와 점으로 시작하는 이름)의 문서는 색인 누락과 색인 지연으로 세지 않아야 한다(SHALL). QMD로 답한 검색은 그 문서를 찾지 않았음을 `note:`로 알려야 한다(MUST).

#### Scenario: 엔진이 건너뛰는 경로
- **GIVEN** 한 묶음의 문서가 `build/` 아래에만 있고, 다른 묶음은 색인되어 있다
- **WHEN** 진단한다
- **THEN** 색인에서 빠진 묶음으로 보고하지 않는다

#### Scenario: 건너뛴 문서를 알린다
- **GIVEN** QMD가 건너뛰는 경로에 문서가 있다
- **WHEN** QMD로 검색한다
- **THEN** 찾지 않은 문서 수가 `note:`로 나온다
