## MODIFIED Requirements

### Requirement: 대화형 setup이 하나씩 묻고 적용한다
대화형 setup은 감지된 흔적마다 설명과 적용할 내용을 보이고 적용할지 물어야 하며(SHALL), 기본값은 적용이어야 한다(MUST). 고른 흔적은 요약의 진행 확인 뒤 원본을 `.orai/backups/<시각>/`에 두고, 그 실행의 `manifest.json`에 적어 `orai setup --restore`로 되돌릴 수 있게 적용해야 한다(MUST). 안내만 가능한 흔적은 묻지 않고 할 일을 요약에 보여야 한다(SHALL). 적용이 실패하면 그 흔적의 파일을 백업으로 되돌리고 실패를 ✗ 줄로 알려야 하며, setup의 종료 코드는 1이어야 한다(MUST).

#### Scenario: shelf 등록을 정리한다
- **GIVEN** 엔진이 내장 검색이고 `.codex/config.toml`에 `[mcp_servers.shelf]`와 다른 서버 표가 있다
- **WHEN** 대화형 setup에서 그 흔적을 적용하고 진행한다
- **THEN** `[mcp_servers.shelf]` 표만 사라지고 다른 줄은 같으며, 원본이 백업에 있다

#### Scenario: 기본은 적용하지 않는다
- **WHEN** 흔적 질문마다 `1`(그대로)을 고른다
- **THEN** 흔적의 파일과 프로세스가 그대로다

### Requirement: 비대화형 setup은 적용하지 않는다
`--dry-run`이 아닌 비대화형 setup은 대화형의 기본값대로 흔적을 적용해야 한다(SHALL). `--dry-run`은 감지된 흔적을 `!` 참고 줄로만 알려야 한다(SHALL).

#### Scenario: 에이전트가 부른 setup
- **GIVEN** 감지되는 흔적이 있다
- **WHEN** 터미널이 아닌 곳에서 `orai setup`을 실행한다
- **THEN** 흔적이 적용되고 원본이 백업에 있다
