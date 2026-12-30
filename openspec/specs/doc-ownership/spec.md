# doc-ownership Specification

## Purpose

코드가 바뀌었는데 그것을 설명하는 문서가 그대로 남은 것을, 프로젝트가 적은 경로와 문서의 대응표로 doctor가 찾아 알린다.

## Requirements

### Requirement: 경로를 설명하는 문서가 낡았을 수 있음을 알린다
`orai.toml`의 `[docs.owners]`가 경로 패턴마다 문서를 적으면, doctor는 `docs.stale`로 문서의 마지막 커밋이나 확인 기록 이후 그 경로를 바꾼 커밋이나 커밋하지 않은 변경이 있는 문서를 알려야 한다(SHALL). 비교는 커밋 조상 관계로 하고, 브랜치를 합친 merge 커밋은 문서 갱신으로도 경로 변경으로도 세지 않으며, 문서 자신에 커밋하지 않은 수정이 있으면 알리지 않는다. 이 항목은 종료 코드를 바꾸지 않아야 한다(MUST). 문서를 고치지 않는다.

#### Scenario: 경로가 문서보다 나중에 바뀌었다
- **GIVEN** `"src/cli/**" = ["docs/cli.md"]`이고 문서를 커밋한 뒤 `src/cli/`를 바꾼 커밋이 둘 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `docs.stale`이 healthy로 `docs/cli.md`와 커밋 2개를 알리고 종료 코드는 그대로다

#### Scenario: 한 커밋이 경로와 문서를 함께 바꿨다
- **GIVEN** 마지막 커밋이 `src/cli/`와 `docs/cli.md`를 함께 바꿨다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 낡은 문서가 없다

#### Scenario: 커밋하지 않은 변경
- **GIVEN** `src/cli/`에 커밋하지 않은 파일이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 문서를 알린다. `docs/cli.md`도 수정 중이면 알리지 않는다

#### Scenario: 비교할 수 없다
- **GIVEN** 저장소가 아니거나 얕은 clone이다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `docs.stale`은 not-checked이고 이유를 적는다

#### Scenario: 양쪽에서 문서를 고친 브랜치를 합쳤다
- **GIVEN** 두 브랜치가 문서를 각각 고쳤고, 한 브랜치는 그 뒤에 `src/cli/`를 한 번 더 바꿨다
- **WHEN** 두 브랜치를 합치고 `orai doctor`를 실행한다
- **THEN** `docs/cli.md`와 커밋 1개를 알린다

#### Scenario: 표가 없다
- **GIVEN** `orai.toml`에 `[docs.owners]`가 없다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `docs.stale`은 not-checked이고 표를 적는 법을 안내한다

### Requirement: 대응표는 프로젝트가 공유한다
`[docs]`는 `orai.toml`에만 둘 수 있어야 한다(MUST). 키는 프로젝트 폴더 기준 상대 경로 패턴, 값은 프로젝트 안 문서의 비지 않은 목록이다.

#### Scenario: 잘못된 표
- **GIVEN** 값이 목록이 아니거나 비었거나, 경로가 프로젝트 밖을 가리킨다
- **WHEN** 설정을 읽는다
- **THEN** 키를 이름 대는 오류가 난다

#### Scenario: 로컬 파일
- **GIVEN** `orai.local.toml`에 `[docs.owners]`가 있다
- **WHEN** 설정을 읽는다
- **THEN** 오류가 난다

### Requirement: 틀린 대응표를 정상으로 답하지 않는다
맞는 파일이 없는 패턴, 없는 문서, 커밋되지 않은 문서가 표에 있으면 `docs.stale`은 그 이름과 이유를 적은 not-checked여야 하고(MUST), 다음 단계에도 이름을 보여야 한다(SHALL). 나머지 문서는 비교해 함께 알려야 한다(SHALL). 종료 코드는 바꾸지 않는다(MUST NOT).

#### Scenario: 패턴에 맞는 파일이 없다
- **GIVEN** `"src/gone/**" = ["docs/cli.md"]`이고 `src/gone/`에 파일이 없다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `docs.stale`이 not-checked로 `src/gone/**`을 이름 대고 종료 코드는 그대로다

#### Scenario: 문서를 옮겼거나 지웠다
- **GIVEN** 표의 `docs/cli.md`를 `git mv`로 옮겨 커밋했거나, 커밋하지 않고 지웠다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `docs.stale`이 not-checked로 `docs/cli.md`가 없다고 알린다

#### Scenario: 문서 하나를 비교할 수 없다
- **GIVEN** 표에 커밋되지 않은 문서 하나와, 경로가 나중에 바뀐 `docs/cli.md`가 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 비교하지 못한 문서와 낡았을 수 있는 `docs/cli.md`를 모두 알린다

### Requirement: 고칠 것이 없는 문서의 확인을 커밋에 기록한다
커밋 메시지의 git trailer `Docs-Checked: <문서>`나 `Docs-Checked: <문서>#<제목>`(여러 줄 가능)은 그 커밋까지의 변경에 대해 문서나 절을 확인한 것으로 봐야 한다(SHALL). 문서의 기록은 그 문서의 모든 절을 덮고, 절의 기록은 그 절만 덮는다. 기록 커밋과 문서 커밋이 서로 조상이 아니면 각자의 이력에 든 변경만 덮는다. trailer가 아닌 본문의 같은 줄과 커밋하지 않은 변경은 덮지 않아야 한다(MUST NOT). Orai는 확인 기록을 만들지 않는다.

#### Scenario: 고칠 것이 없었다
- **GIVEN** `src/cli/`를 바꾼 뒤 `Docs-Checked: docs/cli.md`가 있는 커밋을 남겼다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `docs/cli.md`를 알리지 않는다
- **AND** 그 뒤 `src/cli/`를 바꾼 커밋이 생기면 그 커밋만 센다

#### Scenario: 절 하나만 확인했다
- **GIVEN** 표가 `docs/guide.md#Run`과 `docs/guide.md#Check`를 가리키고 `Docs-Checked: docs/guide.md#Run`을 남겼다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `docs/guide.md#Check`만 알린다. `Docs-Checked: docs/guide.md`를 남기면 둘 다 알리지 않는다

#### Scenario: 기록과 문서 커밋이 다른 브랜치에 있다
- **GIVEN** 한 브랜치는 경로를 바꾸며 확인을 기록했고, 다른 브랜치는 경로와 문서를 함께 바꿨다
- **WHEN** 두 브랜치를 합친다
- **THEN** 문서를 알리지 않는다. 기록도 문서 갱신도 없는 세 번째 브랜치를 합치면 그 커밋만 센다

#### Scenario: 마지막 문단이 아니다
- **GIVEN** `Docs-Checked: docs/cli.md` 뒤에 빈 줄과 다른 trailer 문단이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 기록으로 보지 않는다

### Requirement: 문서의 절 하나를 대응시킨다
대응표의 문서는 `문서#제목`으로 절 하나를 가리킬 수 있어야 한다(SHALL). 절은 그 제목부터 같거나 높은 단계의 다음 제목 앞까지다. 그 절의 글이 바뀐 커밋만 갱신으로 봐야 하고(MUST), 다른 절만 바꾸거나 절을 옮기기만 한 커밋은 갱신으로 보지 않는다. 제목은 GitHub 앵커가 같으면 맞는다. 코드 블록 안의 줄은 제목이 아니다.

#### Scenario: 다른 절만 고쳤다
- **GIVEN** `"src/cli/**" = ["docs/guide.md#Run"]`이고, `src/cli/`를 바꾼 뒤 `docs/guide.md`의 `## Check` 절만 고쳐 커밋했다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `docs/guide.md#Run`을 알린다

#### Scenario: 하위 절을 고쳤다
- **GIVEN** `src/cli/`를 바꾼 뒤 `## Run` 아래 `### Options`를 고쳐 커밋했다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `docs/guide.md#Run`을 알리지 않는다

#### Scenario: 다른 절을 고치는 중이다
- **GIVEN** `src/cli/`를 바꾼 커밋 뒤에 `docs/guide.md`의 다른 절에만 커밋하지 않은 수정이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `docs/guide.md#Run`을 알린다

#### Scenario: 제목이 없거나 둘 이상이다
- **GIVEN** 표가 문서에 없는 제목이나 두 번 나오는 제목을 가리킨다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `docs.stale`이 not-checked로 그 이름과 이유를 알리고 종료 코드는 그대로다

### Requirement: 문서가 설명하지 않는 경로를 뺀다
`orai.toml`의 `[docs] ignore`에 적은 경로 패턴에 맞는 파일은 커밋된 변경이든 커밋하지 않은 변경이든 세지 않아야 한다(SHALL).

#### Scenario: 테스트만 바꿨다
- **GIVEN** `ignore = ["**/*_test.go"]`이고 `src/cli/main_test.go`만 바꿨다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `src/cli/**`의 문서를 알리지 않는다

### Requirement: 부른 쪽의 checkout을 비교한다
프로젝트의 역할 worktree에서 실행하면 `docs.stale`은 그 worktree의 `orai.toml`, 문서, 이력, 커밋하지 않은 변경을 비교하고 폴더를 적어야 한다(SHALL). 그 밖에는 프로젝트 폴더를 비교한다.

#### Scenario: 역할이 자기 worktree에서 확인한다
- **GIVEN** 역할이 자기 worktree의 브랜치에서 `src/a.go`를 바꿔 커밋했고 main checkout에는 그 커밋이 없다
- **WHEN** 그 worktree에서 `orai doctor`를 실행한다
- **THEN** `src/**`의 문서를 알린다. main checkout에서 실행하면 알리지 않는다
