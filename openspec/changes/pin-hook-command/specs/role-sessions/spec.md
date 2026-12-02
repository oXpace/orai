## ADDED Requirements

### Requirement: hook 명령은 버전과 프로젝트에 묶이지 않는다
Orai가 provider에 넘기는 SessionStart hook 명령은 실행 파일 경로, 버전, 프로젝트 경로를 담지 않는 고정 문자열이어야 하고, PATH의 `orai`가 없으면 아무것도 하지 않고 성공해야 한다(SHALL). `_capture`는 프로젝트를 역할 세션 환경의 `ORAI_PROJECT`로 정해야 한다(MUST). 역할을 시작할 때 자식 환경의 PATH에서 `orai`를 찾지 못하면 시작하지 않아야 한다(MUST).

#### Scenario: 두 프로젝트의 hook
- **GIVEN** 서로 다른 프로젝트 두 개의 Codex 역할
- **WHEN** 각각 `orai <역할> --dry-run`을 실행한다
- **THEN** 두 provider 명령의 SessionStart hook 명령이 같다

#### Scenario: 폴더를 옮긴 세션의 hook
- **GIVEN** 역할 세션 환경(`ORAI_PROJECT`, nonce)에서 cwd가 프로젝트 밖이다
- **WHEN** hook 명령이 실행된다
- **THEN** `ORAI_PROJECT`의 프로젝트에서 신원 캡처 규칙대로 처리된다

#### Scenario: 업그레이드 중 실행 파일이 없다
- **GIVEN** PATH에 `orai`가 없다
- **WHEN** hook 명령이 실행된다
- **THEN** 출력 없이 종료 코드 0으로 끝난다

#### Scenario: PATH에 orai가 없는 실행
- **GIVEN** 자식 환경의 PATH에서 `orai`를 찾을 수 없다
- **WHEN** `orai <역할>`을 실행한다
- **THEN** provider를 시작하지 않고 PATH를 고치라고 알린다
