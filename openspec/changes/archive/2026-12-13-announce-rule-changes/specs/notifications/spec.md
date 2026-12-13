## ADDED Requirements

### Requirement: Orai나 지침이 바뀌면 실행 중 역할에 한 번 알린다
`orai setup`이 끝난 뒤, 역할을 실행할 때, SessionStart hook이 돌 때 Orai는 실행 중인 역할마다 규칙 버전(orai 버전과 Orai 스킬·그 역할 지침 내용의 해시)을 그 역할에 기록된 것과 비교해야 한다(SHALL). 다르면 그 역할의 메일함에 kind `status`, label `rules-changed`, `notify: passive`인 메시지 하나를 넣고 새 버전을 기록해야 한다(SHALL). 처음 보는 역할과 새 대화로 여는 역할은 기록만 한다. 같은 버전은 동시에 여러 번 판정해도 한 번만 알려야 하고(MUST), 배달에 실패하면 기록하지 않아 다음 판정에서 다시 보낸다. 개발 빌드는 알리지 않는다. 이 판정의 실패로 setup, 실행, hook이 실패하지 않는다.

#### Scenario: 스킬이 바뀌었다
- **GIVEN** lead가 실행 중이고 규칙 버전이 기록돼 있다
- **WHEN** `orai setup`이 Orai 스킬을 바꾼다
- **THEN** lead의 `inbox/new`에 label `rules-changed`인 passive status 하나가 있고, 다시 판정해도 더 생기지 않는다

#### Scenario: 실행 중이 아닌 역할
- **GIVEN** dev는 실행 중이 아니다
- **WHEN** 규칙 버전이 바뀐 뒤 판정한다
- **THEN** dev에게는 아무것도 가지 않는다

#### Scenario: 배달 실패
- **GIVEN** lead의 메일함에 쓸 수 없다
- **WHEN** 바뀐 규칙을 판정한 뒤 쓸 수 있게 되어 다시 판정한다
- **THEN** 첫 판정은 오류를 남기고 기록하지 않으며, 두 번째 판정이 알림을 배달한다
