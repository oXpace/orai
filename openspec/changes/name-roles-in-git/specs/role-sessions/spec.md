## ADDED Requirements

### Requirement: 역할의 커밋은 역할 이름을 담는다
`orai <역할>`은 provider 환경의 `GIT_AUTHOR_NAME`과 `GIT_COMMITTER_NAME`을 git이 쓸 이름 뒤에 ` (<역할>)`을 붙인 값으로 두어야 한다(SHALL). email은 바꾸지 않아야 하고(MUST NOT), 역할 mise 환경이 정한 값이 이겨야 한다(MUST). git이나 이름이 없으면 두지 않는다. GPG가 커미터 이름으로 서명 키를 찾는 설정이면 커미터 이름은 바꾸지 않아야 한다(MUST NOT).

#### Scenario: 역할이 만든 커밋
- **GIVEN** `user.name`이 Kim Min, `user.email`이 kim@example.com이다
- **WHEN** 역할 dev의 세션에서 커밋한다
- **THEN** 작성자와 커미터는 `Kim Min (dev)`, email은 kim@example.com이다

#### Scenario: 역할 mise 환경이 정한 이름
- **GIVEN** `mise.dev.toml`이 `GIT_AUTHOR_NAME`을 Bot으로 정한다
- **WHEN** dev 세션의 환경을 만든다
- **THEN** 작성자 이름은 Bot이다

#### Scenario: 이름으로 찾는 GPG 키
- **GIVEN** `commit.gpgsign`이 켜져 있고 `user.signingkey`가 없다
- **WHEN** dev 세션의 환경을 만든다
- **THEN** 작성자 이름에만 역할이 붙는다

### Requirement: 역할이 쓰는 이슈와 PR에 역할을 적는다
생성된 `SKILL.md`는 역할 세션에서 이슈·PR·댓글을 쓸 때 본문 끝에 `— <역할> (Orai)`를 적으라고 안내해야 한다(SHALL).

#### Scenario: 스킬의 서명 안내
- **WHEN** 생성된 `SKILL.md`의 "보내기" 절을 읽는다
- **THEN** 이슈·PR·댓글 끝의 서명 형식이 있다
