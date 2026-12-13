## MODIFIED Requirements

### Requirement: 역할 지침 사본이 추적 브랜치와 다르면 알린다
`orai doctor`는 역할 지침 파일을 추적 브랜치(`@{u}`)의 같은 경로와 마지막 fetch 기준으로 비교해, 추적 브랜치가 바뀐 경우(뒤처짐), 작업 파일이 HEAD와 다른 경우(커밋하지 않은 수정), HEAD가 공통 조상과 다른 경우(올리지 않은 커밋)를 구분해 보이고 각각 `git pull`, `git commit`, `git push`를 안내해야 한다(SHALL). 커밋하지 않은 차이가 Orai 블록 안뿐이면 healthy로 두고 커밋할 파일만 안내해야 한다(MUST). 그 밖에 뒤처지거나 수정이 있으면 `orai status`의 `지침` 칸과 SessionStart 안내(재개·clear 문맥)에 한 줄을 보인다. fetch·pull은 하지 않는다. 비교할 수 없으면(저장소 아님, 추적 브랜치 없음, git이 추적하지 않는 파일) 최신으로 보이지 않아야 한다(MUST): doctor는 비교하지 못했다고 보이고, status와 세션 안내에는 아무것도 붙이지 않는다.

#### Scenario: worktree에서 고쳐 올렸다
- **GIVEN** 역할 지침을 다른 체크아웃에서 고쳐 추적 브랜치에 올렸고, 프로젝트 폴더는 fetch만 했다
- **WHEN** `orai doctor`, `orai status <역할>`, 역할 세션 재개
- **THEN** doctor는 degraded "is behind origin/trunk (as of the last fetch)"와 `git pull` 안내를, status는 `지침` 칸 "origin/trunk보다 뒤처짐 (마지막 fetch 기준)"을, 세션 문맥은 같은 한 줄을 보인다

#### Scenario: 프로젝트 폴더를 갱신했다
- **WHEN** 프로젝트 폴더를 추적 브랜치로 갱신한 뒤 다시 본다
- **THEN** 표시가 사라진다

#### Scenario: 프로젝트 폴더에서 고쳤다
- **GIVEN** 프로젝트 폴더의 지침을 고치고 커밋하지 않았다
- **WHEN** `orai doctor`
- **THEN** degraded "has uncommitted changes"와 `git commit` 안내를 보이고 뒤처짐으로 보이지 않는다
- **AND** 커밋한 뒤에는 "has commits not pushed to origin/trunk"와 `git push` 안내를 보인다

#### Scenario: setup이 Orai 블록만 고쳤다
- **GIVEN** `orai setup`이 지침의 Orai 블록을 갱신했고 블록 밖은 그대로다
- **WHEN** `orai doctor`와 역할 세션 재개
- **THEN** doctor는 healthy와 그 파일을 커밋하라는 안내를 보이고 push를 말하지 않으며, 세션 문맥에는 지침 줄이 없다

#### Scenario: 비교할 수 없다
- **GIVEN** 프로젝트가 git 저장소가 아니다
- **WHEN** `orai doctor`와 역할 세션 재개
- **THEN** doctor는 not-checked(was not compared)이고, 세션 문맥에는 지침 줄이 없다
