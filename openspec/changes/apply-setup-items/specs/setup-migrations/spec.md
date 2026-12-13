## MODIFIED Requirements

### Requirement: 비대화형 setup은 적용하지 않는다
`--apply` 없는 비대화형 setup은 흔적을 적용하지 않고, 감지된 흔적을 `!` 참고 줄로 알려야 한다(SHALL).

#### Scenario: 에이전트가 부른 setup
- **GIVEN** 감지되는 흔적이 있다
- **WHEN** 터미널이 아닌 곳에서 `orai setup`을 실행한다
- **THEN** 흔적의 파일이 그대로이고 출력에 그 흔적의 참고 줄이 있다

## ADDED Requirements

### Requirement: 고른 항목만 비대화형으로 적용한다
`orai setup --apply <ID>[,<ID>...]`는 묻지 않고 이름 붙은 항목만 적용해야 한다(SHALL): 적용할 수 있는 흔적은 그 ID로, 다른 도구의 지침은 `overlap:<경로>`로 고른다. 원본은 대화형 setup과 같은 백업 실행에 두어 `orai setup --restore`로 되돌릴 수 있어야 하고(MUST), 나머지 setup 단계는 실행하지 않는다. 사용자 폴더의 항목은 `--user-scope`가 있을 때만 적용해야 한다(MUST). 모르는 ID, 선택을 묻는 흔적, `--user-scope` 없는 사용자 폴더 항목이 하나라도 있으면 아무것도 적용하지 않고 종료 코드 2로 끝나야 한다(MUST). `--dry-run`은 적용할 내용만 보인다. doctor는 적용할 수 있는 항목의 정확한 `--apply` 명령을 다음 단계에 보여야 한다(SHALL).

#### Scenario: 역할 세션의 정리
- **GIVEN** 프로젝트의 `.agents/skills/amq-cli`가 `guidance.overlap`으로 보이고 흔적 `codegraph-pid-copied`가 있다
- **WHEN** 역할 세션에서 `orai setup --apply codegraph-pid-copied,overlap:.agents/skills/amq-cli`를 실행한다
- **THEN** 두 항목만 백업으로 옮겨지고, 출력에 되돌리는 `orai setup --restore <시각>`이 있다

#### Scenario: 사용자 폴더 항목
- **GIVEN** `~/.agents/skills/amq-cli`가 겹침으로 보인다
- **WHEN** `--user-scope` 없이 `orai setup --apply overlap:~/.agents/skills/amq-cli`를 실행한다
- **THEN** 아무것도 바뀌지 않고 종료 코드 2이며 `--user-scope`를 안내한다

#### Scenario: 미리 보기
- **WHEN** `orai setup --apply <ID> --dry-run`을 실행한다
- **THEN** 적용할 내용만 보이고 아무것도 바뀌지 않는다

#### Scenario: doctor 안내
- **GIVEN** 적용할 수 있는 흔적이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 그 흔적을 알리는 줄의 다음 단계에 `orai setup --apply <그 ID>`가 있다
