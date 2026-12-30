## ADDED Requirements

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

## MODIFIED Requirements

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
