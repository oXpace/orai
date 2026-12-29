## MODIFIED Requirements

### Requirement: config.yaml에 Orai lifecycle 동작을 둔다
`[integrations.openspec]`이 있으면 setup은 `openspec/config.yaml`의 Orai 표식 블록에 lifecycle 동작 두 개를 두어야 한다(SHALL): `orai-report`(`change.apply.completed`, `auto`: Orai 역할 세션일 때만 받은 todo에 완료를 보고)와 `orai-docs`(`change.archive.before`, `auto`: 보관하기 전에 `docs.stale`이 이름 댄 문서를 그 change에서 고치고, 고칠 것이 없으면 `Docs-Checked` 기록을, 틀린 대응표는 수정을 하게 하며, 사용자에게 묻지 않는다). 파일이 없으면 테스트 우선 시작 규칙과 블록으로 만든다. 블록이 없으면 파일 끝에 더한다. 연결한 preset이 이 동작을 주거나 읽히지 않으면 더하지 않는다. 블록 밖의 내용은 바꾸지 않아야 한다(MUST). 블록 밖에 최상위 `lifecycle:`이 있으면 블록을 더하지 않고 그 사실을 알려야 한다(MUST).

#### Scenario: 이미 있는 config.yaml
- **GIVEN** 사용자가 고친 `openspec/config.yaml`에 `lifecycle:`이 없다
- **WHEN** `orai setup`을 두 번 실행한다
- **THEN** 끝에 Orai 블록이 한 번 생기고 블록 밖 내용은 그대로이며, 두 번째 실행은 파일을 바꾸지 않는다. `openspec lifecycle actions`가 두 동작을 보인다

#### Scenario: 프로젝트가 자기 lifecycle을 가진다
- **GIVEN** `openspec/config.yaml`에 최상위 `lifecycle:`이 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** 파일이 그대로이고 setup 출력이 두 동작을 직접 더하는 법을 알린다
