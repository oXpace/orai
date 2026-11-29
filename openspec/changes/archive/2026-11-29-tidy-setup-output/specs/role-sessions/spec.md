## MODIFIED Requirements

### Requirement: 선언에서 빠진 역할의 흔적을 알린다
`orai doctor`는 `orai.toml`에 없는 역할의 메일함, 저장된 대화, `.agents/roles/`의 지침이 남아 있으면 `roles.leftover`로 알려야 한다(SHALL). 받지 않은 메시지, 따로 둔 메시지, 저장된 대화가 있으면 degraded이고, 없으면 healthy다. 메일함에는 받지 않은 메시지 수와 그 폴더를 적고, 다음 조치에는 지울 경로를 담은 `rm -r` 명령을 적는다. doctor는 아무것도 지우지 않아야 한다(MUST).

#### Scenario: 선언에서 빠진 역할의 흔적
- **GIVEN** 지운 역할 `old`의 메일함에 받지 않은 메시지 1건, 저장된 대화, 지침이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `roles.leftover`가 degraded이고 `old`, `1 unread`, `inbox/new` 폴더, 지침 경로가 나온다
- **AND** 파일은 그대로다

#### Scenario: 빈 흔적은 정보로 알린다
- **GIVEN** 지운 역할의 메일함이 비어 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `roles.leftover`가 healthy이고 다음 조치에 `rm -r`과 그 경로가 나온다

#### Scenario: 흔적이 없다
- **GIVEN** 선언한 역할의 메일함만 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `roles.leftover` 항목이 없다
