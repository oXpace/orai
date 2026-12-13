## ADDED Requirements

### Requirement: setup은 자기가 넣은 것을 걷어낸다
`orai setup --uninstall`은 setup이 넣은 것(Orai 스킬과 Claude 링크, 관리 파일들의 Orai 블록, AGENTS.md만 가져오는 CLAUDE.md, 역할 worktree의 선택 파일)을 한 백업 실행으로 걷어내야 하고(SHALL), `orai setup --restore`로 되돌릴 수 있어야 한다(MUST). `orai.toml`, 역할 지침, 역할 worktree, 전역 mise 설정은 바꾸지 않아야 한다(MUST NOT). `--purge`는 메일함과 로컬 상태도 같은 실행으로 옮긴다. 실행 중인 역할이 있으면 아무것도 바꾸지 않고 거부한다.

#### Scenario: 걷어내고 되돌린다
- **GIVEN** `--preset manager-engineer`로 준비한 프로젝트와 사용자가 쓴 AGENTS.md 본문
- **WHEN** `orai setup --uninstall --purge` 뒤 그 실행을 `--restore`한다
- **THEN** 걷어낸 뒤에는 스킬·메일함·Orai 블록이 없고 AGENTS.md 본문·`orai.toml`·역할 지침은 그대로이며, 되돌린 뒤 스킬이 돌아온다
