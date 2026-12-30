# Design

## Decisions

- **이번 작업은 기준 커밋의 이력을 빼서 정한다.** 기준은 `refs/remotes/origin/HEAD`와, 부른 곳이 worktree면 main checkout의 `HEAD`다. 둘 다 있으면 둘 다 뺀다. 역할 브랜치가 원격보다 앞선 로컬 trunk에서 갈라졌어도, 원격이 먼저 나갔어도 남의 커밋이 섞이지 않는다. `git rev-list HEAD --not …`에 기준을 더하기만 하면 되어 문서 비교와 같은 계산을 쓴다.
- **기준이 없으면 말하지 않는다.** 원격 없는 저장소의 main checkout에서는 어디까지가 이번 작업인지 알 수 없다. 전부터 낡은 문서까지 보이면 무시하게 된다. 전체는 doctor가 보인다.
- **`--commit`과 `--target`에는 붙이지 않는다.** 다음 일로 넘어간 worktree의 상태로 앞 커밋을 말하게 된다.
- **틀린 표나 비교 실패는 여기서 말하지 않는다.** 보내기의 결과가 진단으로 길어진다. doctor가 이름을 댄다.
- **받는 쪽 메시지에는 적지 않는다.** 메시지 형식은 AMQ와 함께 쓰고, 고칠 사람은 보내는 쪽이다.
- **셋까지만 이름을 댄다.** `남은 일`과 같다. JSON은 모두 싣는다.
- **이번 작업이 건드린 패턴만 문서와 비교한다.** 보낼 때마다 도는 일이라 먼저 패턴을 거른다.
- **`docs.stale`은 부른 쪽 checkout을 본다.** 표도 그 checkout의 `orai.toml`에서 읽는다. 제목을 바꾸며 표를 고친 change가 main의 옛 표와 비교되지 않는다. doctor의 다른 항목은 프로젝트 하나의 상태라 그대로 둔다.

## Risks / Trade-offs

- squash로 합친 뒤 브랜치를 다시 만들지 않으면 이미 합친 커밋도 이번 작업으로 센다.
- `git remote add`로 만든 저장소에는 `origin/HEAD`가 없을 수 있다. worktree에서는 main checkout이 기준이 되고, main checkout에서는 보이지 않는다(`git remote set-head origin -a`로 만든다).
