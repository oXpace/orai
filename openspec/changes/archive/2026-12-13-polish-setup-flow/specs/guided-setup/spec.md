## MODIFIED Requirements

### Requirement: 터미널에서만 묻는다
`orai setup`은 표준 입력과 표준 출력이 모두 대화형 터미널이고, `CI` 환경변수가 없고, 역할 세션 밖(`ORAI_ROLE`이 없음)이고, `--dry-run`과 `--no-interactive`가 없을 때만 질문해야 한다(SHALL). 그 밖에는 질문을 출력하지 않고 입력을 읽지 않으며, 모든 질문의 기본값으로 같은 흐름을 적용해야 한다(MUST). `--dry-run`은 바뀔 파일만 보인다. `--interactive`는 조건과 상관없이 질문하게 하되, 표준 입력이 터미널이 아니면 입력을 읽기 전에 종료 코드 2로 거부해야 한다(MUST).

#### Scenario: 에이전트가 실행한 setup
- **GIVEN** 표준 입력이 터미널이 아니다
- **WHEN** `orai setup`을 실행한다
- **THEN** 질문을 출력하지 않고 입력을 읽지 않으며, 대화형에서 모든 질문에 Enter를 누른 것과 같은 파일이 된다

#### Scenario: 역할 세션 안의 터미널
- **GIVEN** `ORAI_ROLE`이 있는 환경의 터미널
- **WHEN** `orai setup`을 실행한다
- **THEN** 질문하지 않는다

#### Scenario: 터미널 없이 강제
- **GIVEN** 표준 입력이 파이프다
- **WHEN** `orai setup --interactive`를 실행한다
- **THEN** 종료 코드 2로 끝나고 아무것도 바꾸지 않는다

### Requirement: 기본값은 지금 상태 유지다
각 질문은 번호 붙은 선택지와 기본값을 보여 주고, 빈 입력(Enter)은 기본값으로 받아야 한다(SHALL). 기본값은 추천 변경이어야 한다(MUST): Orai를 `mise.toml`에 더함, 없는 연동 표를 더함, 프로젝트 안의 겹치는 지침을 걷어냄, 예전 흔적을 적용함. 역할 구성과 검색 엔진의 기본은 지금대로이고, 사용자 폴더의 항목은 다른 프로젝트에 영향이 있어 기본이 남기기다. 모든 질문과 요약에 Enter만 누른 결과는 비대화형 setup과 같아야 한다(MUST). 알 수 없는 입력에는 같은 질문을 다시 해야 한다(SHALL).

#### Scenario: Enter만 누른다
- **GIVEN** 같은 프로젝트의 두 복사본
- **WHEN** 하나는 대화형에서 모든 질문에 Enter를, 다른 하나는 비대화형 `orai setup`을 실행한다
- **THEN** 두 복사본의 파일이 같고, 둘 다 Orai를 `mise.toml`에 더했다

#### Scenario: 잘못된 답
- **WHEN** 선택지가 1~3인 질문에 `7`을 입력한다
- **THEN** 같은 질문이 다시 나온다

### Requirement: 겹치는 외부 지침을 하나씩 묻는다
대화형 setup은 doctor의 `guidance.overlap`이 찾은 항목을 프로젝트 것과 사용자 폴더 것으로 나눠, 항목마다 걷어낼지 물어야 한다(SHALL). 프로젝트 항목의 기본은 걷어냄, 사용자 폴더 항목의 기본은 남김이고, 사용자 폴더 항목은 다른 프로젝트에도 영향이 있음을 질문에 적어야 한다(MUST). 걷어낼 때는 원본을 `.orai/backups/<시각>/`에 먼저 두고, 스킬은 폴더째 옮기고, 지시 블록은 표식 사이만, hook은 그 항목만 지워야 한다(MUST). 스킬이 심볼릭 링크면 링크만 옮기고 가리키는 폴더는 그 폴더의 항목으로 따로 물어야 한다(MUST). 표식 없는 내용과 다른 hook은 바꾸지 않는다.

#### Scenario: 프로젝트의 OpenSpec 스킬
- **GIVEN** 프로젝트에 `.claude/skills/amq-cli`가 있다
- **WHEN** 대화형 setup에서 그 질문에 Enter를 누르고 진행한다
- **THEN** 그 폴더는 `.orai/backups/<시각>/` 아래에 있고 원래 자리에 없다

#### Scenario: 사용자 폴더의 CodeGraph 블록
- **GIVEN** `~/.claude/CLAUDE.md`에 CodeGraph 표식 블록과 그 밖의 손글씨 내용이 있다
- **WHEN** 대화형 setup에서 그 항목을 걷어내고 진행한다
- **THEN** 표식 사이의 줄만 사라지고 나머지 바이트는 같으며, 원본이 백업에 있다

#### Scenario: 다른 폴더를 가리키는 스킬 링크
- **GIVEN** `~/.claude/skills/amq-coop`이 `~/.agents/skills/amq-coop`을 가리키는 링크다
- **WHEN** 대화형 setup에서 `~/.claude/skills`의 항목만 걷어내고 `~/.agents/skills`의 항목은 남긴다
- **THEN** 링크는 백업으로 옮겨지고 `~/.agents/skills/amq-coop`은 그대로다

#### Scenario: 기본은 남긴다
- **WHEN** 사용자 폴더 항목의 질문마다 Enter를 누른다
- **THEN** 사용자 폴더의 파일은 바뀌지 않는다
