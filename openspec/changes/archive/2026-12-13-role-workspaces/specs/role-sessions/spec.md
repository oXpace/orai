## ADDED Requirements

### Requirement: 역할 세션은 역할 mise 환경을 받는다
`orai <역할>`은 mise가 있으면 provider 환경의 `MISE_ENV`를 호출 셸의 목록(역할 이름은 뺌)과 역할 이름으로 다시 쓰고, 역할 작업 폴더의 `mise env --json` 값을 넣어야 한다(SHALL). `ORAI_*`·`AM_*`·`AMQ_*`는 Orai 값이 이겨야 한다(MUST). mise가 환경을 읽지 못하면(신뢰 없음 등) 경고와 함께 역할을 시작한다. Claude 역할의 SessionStart hook은 `$CLAUDE_ENV_FILE`에 `eval "$(mise hook-env -s bash)"`를 한 번 적어야 한다(SHALL).

#### Scenario: 역할 값과 신원
- **GIVEN** 호출 셸의 `MISE_ENV=ci,dev`, 역할 lead, mise가 `API_URL`과 `ORAI_ROLE`을 낸다
- **WHEN** lead 세션의 환경을 만든다
- **THEN** `MISE_ENV=ci,lead`, `API_URL`이 있고 `ORAI_ROLE`은 lead다

#### Scenario: 신뢰되지 않은 설정
- **WHEN** mise가 설정을 신뢰하지 않아 실패한다
- **THEN** 역할은 시작되고 `orai doctor`를 가리키는 경고가 나온다

### Requirement: doctor가 역할 mise 환경을 진단한다
`orai doctor`는 mise가 있으면 역할마다 `role.<역할>.env`로 선택 파일이 그 환경을 고르는지, `mise.<역할>.toml`이 Orai의 신원 변수를 정의하는지, mise가 그 환경을 읽는지를 보여야 한다(SHALL). 같은 환경 이름으로 읽히는 다른 파일(사용자·시스템 설정, 프로젝트 위 폴더)과 플랫폼 이름 역할은 막지 않고 알리기만 해야 한다(MUST).

#### Scenario: 신원 키
- **GIVEN** `mise.dev.toml`의 `[env]`에 `ORAI_ROLE`이 있다
- **WHEN** `orai doctor`
- **THEN** `role.dev.env`가 degraded이고 그 키를 지우라고 한다

#### Scenario: 겹치는 파일
- **GIVEN** `~/.config/mise/config.dev.toml`이 있다
- **WHEN** `orai doctor`
- **THEN** `role.dev.env`는 healthy이고 그 파일을 알리는 선택 안내가 있다
