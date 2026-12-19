## MODIFIED Requirements

### Requirement: 재색인 권고를 알린다
`orai doctor`와 `orai code check`는 checkout의 `codegraph status --json`이 `reindexRecommended: true`를 내면 그 checkout을 degraded로 알리고 `orai code init`을 안내해야 한다(SHALL). 문장에 실행 파일 경로를 넣지 않는다. 이유는 status가 낸 것(색인 뒤 바뀐 프레임워크, 추출 버전, CodeGraph 버전)만 적고, 같은 버전을 버전 차이로 적지 않아야 한다(MUST). 값이 없으면 판단하지 않는다.

#### Scenario: CodeGraph를 올린 뒤
- **GIVEN** 역할 worktree의 `codegraph status --json`이 `reindexRecommended: true`다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 그 폴더가 degraded로 나오고 다음 조치가 `orai code init`이다

#### Scenario: 프레임워크가 새로 감지됐다
- **GIVEN** status가 `reindexRecommended: true`, 같은 `builtWithVersion`과 `version`, `frameworksChangedSinceIndex.added: ["go"]`를 낸다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 이유가 "frameworks added since the index was built (go)"이고 버전 차이를 말하지 않는다

## ADDED Requirements

### Requirement: CodeGraph가 권하면 다시 짓는다
`orai setup`과 `orai code init`은 checkout의 `codegraph status --json`이 `reindexRecommended: true`를 내거나 `index.state`가 `complete`가 아니면 status를 물은 실행 파일의 `index --quiet <폴더>`로 다시 지어야 한다(SHALL). setup에서 실패하면 그 단계에만 알리고 setup 전체를 실패시키지 않아야 한다(MUST). status가 실패하거나 값이 없으면 판단하지 않는다.

#### Scenario: setup이 다시 짓는다
- **GIVEN** 역할 worktree의 `codegraph status --json`이 `reindexRecommended: true`다
- **WHEN** `orai setup`(또는 `orai upgrade`)을 실행한다
- **THEN** 그 폴더에 `codegraph index --quiet <폴더>`가 실행되고 단계 줄이 "rebuilt <폴더> (CodeGraph asked for it)"이다
- **AND** 이어지는 진단에 `codegraph.worktrees`가 없다

#### Scenario: 다시 짓기가 실패한다
- **GIVEN** `codegraph index`가 실패한다
- **WHEN** `orai setup`을 실행한다
- **THEN** 단계 줄이 "rebuild failed:"와 출력 꼬리를 알리고 setup은 진단까지 이어간다
