## ADDED Requirements

### Requirement: 역할 지침은 저장소로 공유한다
`orai setup`은 공유 설정(`orai.toml`)에 선언된 역할의 지침을 git에서 빼지 않아야 하고(MUST), 이 컴퓨터의 설정(`orai.local.toml`)에만 선언된 역할의 지침은 저장소의 로컬 exclude로 빼야 한다(SHALL). 추적되지 않은 공유 역할 지침이 있으면 경로와 커밋 방법을 알리되 커밋하지 않아야 한다(MUST).

#### Scenario: 새 프로젝트
- **GIVEN** `orai.toml`에 역할 `engineer`가 선언된 git 저장소
- **WHEN** `orai setup`을 실행한다
- **THEN** `.agents/roles/engineer.md`가 git에서 무시되지 않고, setup 출력이 그 경로를 커밋하라고 알린다

#### Scenario: 이 컴퓨터에만 있는 역할
- **GIVEN** `orai.local.toml`에만 역할 `scratch`가 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** `.agents/roles/scratch.md`는 `.git/info/exclude`의 Orai 블록으로 무시되고 `.agents/.gitignore`에는 없다

#### Scenario: 0.9로 만든 프로젝트
- **GIVEN** `.agents/.gitignore` 블록에 `/roles/`가 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** 블록이 비고 블록 밖의 내용은 그대로다
