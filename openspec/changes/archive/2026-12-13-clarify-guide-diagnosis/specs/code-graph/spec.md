## MODIFIED Requirements

### Requirement: 재색인 권고를 알린다
`orai doctor`와 `orai code check`는 checkout의 `codegraph status --json`이 `reindexRecommended: true`를 내면 그 checkout을 degraded로 알리고 `codegraph index`를 안내해야 한다(SHALL). 이유는 status가 낸 것(색인 뒤 바뀐 프레임워크, 추출 버전, CodeGraph 버전)만 적고, 같은 버전을 버전 차이로 적지 않아야 한다(MUST). 값이 없으면 판단하지 않는다.

#### Scenario: CodeGraph를 올린 뒤
- **GIVEN** 역할 worktree의 `codegraph status --json`이 `reindexRecommended: true`다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 그 폴더가 degraded로 나오고 다음 조치에 `codegraph index`가 있다

#### Scenario: 프레임워크가 새로 감지됐다
- **GIVEN** status가 `reindexRecommended: true`, 같은 `builtWithVersion`과 `version`, `frameworksChangedSinceIndex.added: ["go"]`를 낸다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 이유가 "frameworks added since the index was built (go)"이고 버전 차이를 말하지 않는다
