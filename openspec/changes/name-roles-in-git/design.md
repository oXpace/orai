# Design

## Context

역할 세션의 환경은 호출 셸의 환경, Orai 신원 변수, 역할 mise 환경 순으로 쌓인다. Claude와 Codex(0.180.0, 격리 실행으로 확인)는 이 환경을 셸 명령에 넘긴다.

## Decisions

- **환경 변수로 준다.** git 설정 파일을 고치면 역할 worktree와 main checkout이 함께 쓰는 설정이 바뀐다.
- **이름만 바꾼다.** email이 같아 GitHub 계정 연결이 유지된다. 역할마다 다른 계정이 필요하면 `mise.<역할>.toml`에 `GIT_AUTHOR_NAME`·`GIT_AUTHOR_EMAIL` 등을 둔다.
- **원래 이름은 git이 고르는 순서를 따른다.** 호출 셸의 `GIT_*_NAME`, `author.name`·`committer.name`, `user.name`.
- **mise 환경 아래에 둔다.** 역할이 정한 값이 이긴다.
- **GPG가 이름으로 키를 찾는 설정에서는 커미터 이름을 두지 않는다.** `user.signingkey` 없이 커밋이나 태그를 항상 서명하면 git은 `<커미터 이름> <email>`로 키를 찾는다. 이름이 바뀌면 키를 못 찾아 커밋이 실패한다. 이때는 작성자 이름만 바꾼다.
- **서명은 스킬 한 줄로 안내한다.** `gh`를 감싸거나 본문을 고치지 않는다.

## Risks / Trade-offs

- 평소에는 서명하지 않다가 `git commit -S`로만 서명하고 `user.signingkey`도 없으면 키를 못 찾는다 → 운영 안내에 `user.signingkey`를 정하라고 적는다.
- 작성자 이름으로 세는 통계에서 역할이 따로 보인다. 의도한 것이다.
