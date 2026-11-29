## ADDED Requirements

### Requirement: todo는 정해진 순서로 주고받는다
안내는 todo를 맡기고 닫는 순서를 정해야 한다(SHALL). 받은 쪽은 받은 뒤 바로 수락이나 반려를, 기준이 모호하면 질문을, 끝나면 보고 형식의 완료 회신을 보낸다. 맡긴 쪽은 완료 회신을 확인한 결과를 회신한다. 회신은 첫 줄 다음에 `상태: 수락|반려|막힘|완료` 중 하나를 적는다(MUST).

#### Scenario: todo 흐름 지침
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절을 읽는다
- **THEN** 수락·반려, 질문, 완료 회신, 맡긴 쪽의 확인 순서와 `상태:` 줄 형식이 있다

### Requirement: change 없는 todo도 thread로 묶는다
안내는 change 없이 맡기는 todo를 `--thread todo/<짧은 이름>`으로 보내고 첫 줄에 `todo: <짧은 이름>`과 완료 조건을 적게 해야 한다(SHALL).

#### Scenario: change 없는 todo
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절을 읽는다
- **THEN** `todo/<짧은 이름>` thread와 첫 줄 형식, 완료 조건을 적으라는 지침이 있다
