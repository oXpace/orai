## ADDED Requirements

### Requirement: 기본 역할 흐름을 안내한다
안내는 리더, 매니저, 엔지니어의 기본 흐름을 정해야 한다(SHALL). 리더는 change에 흐름·기능·확인할 사항을 정하고, 매니저는 엔지니어에게 `todo`로 배정한다. 엔지니어는 기술 설계와 테스트 설계, 실패하는 테스트를 `review_request`로 매니저에게 검토받은 뒤 구현하고, 독립된 task는 서브에이전트에 나눠 맡길 수 있다. 매니저는 완료 회신을 시나리오와 확인 사항마다 검수한다.

#### Scenario: 기본 흐름
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절을 읽는다
- **THEN** 리더·매니저·엔지니어의 단계, `review_request` 검토, 서브에이전트, 검수가 있다

### Requirement: todo는 정해진 순서로 주고받는다
안내는 받은 쪽이 받은 뒤 바로 수락이나 반려를, 막히면 막힘을, 끝나면 보고 형식의 완료를 회신하게 해야 한다(SHALL). 회신은 첫 줄 다음에 `상태: 수락|반려|막힘|완료` 중 하나를 적는다(MUST).

#### Scenario: todo 흐름 지침
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절을 읽는다
- **THEN** 네 가지 `상태:` 줄과 언제 보내는지가 있다

### Requirement: change 없는 todo도 thread로 묶는다
안내는 change 없이 맡기는 todo를 `todo/<짧은 이름>` thread로 보내고 첫 줄에 `todo: <짧은 이름>`, 둘째 줄부터 완료 조건을 적게 해야 한다(SHALL).

#### Scenario: change 없는 todo
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절을 읽는다
- **THEN** `todo/<짧은 이름>` thread와 `todo: <짧은 이름>` 첫 줄이 있다

### Requirement: 정하기 어려운 것은 리더에게 decision으로 올린다
안내는 매니저와 엔지니어가 정하지 못하거나 충돌하거나 상위 방향·스펙을 바꿔야 하는 것을 리더에게 `--kind decision --thread decision/<주제>`로, 질문·선택지·추천과 근거를 담아 보내게 해야 한다(SHALL). 답을 받기 전에는 그 부분을 구현하지 않게 해야 한다(MUST).

#### Scenario: 의사결정 요청
- **WHEN** 생성된 `workflow.md`와 `SKILL.md`를 읽는다
- **THEN** `decision` kind, `decision/<주제>` thread, 선택지와 추천을 적으라는 지침이 있다

### Requirement: 리더는 기본으로 사용자다
`manager-engineer` 프리셋은 리더 자리를 사용자 메일함 `user`로 두고, `--preset manager-engineer:leader=<역할>`이면 그 이름으로 두어야 한다(SHALL). 그 역할은 따로 선언한다. 리더 이름은 프리셋의 다른 역할과 같을 수 없다(MUST).

#### Scenario: 리더는 기본으로 사용자다
- **WHEN** `orai setup --preset manager-engineer`를 실행한다
- **THEN** manager 지침의 리더가 `user`다

#### Scenario: 리더를 역할로 바꾼다
- **GIVEN** `lead` 역할을 따로 선언한다
- **WHEN** `orai setup --preset manager-engineer:leader=lead`를 실행한다
- **THEN** manager 지침의 리더가 `lead`다
