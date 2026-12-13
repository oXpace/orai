# Design

## Context

맥 실험(2026-12-13, mise 2026.12.6): main checkout에서 `mise trust` 한 번이면 중첩(`.worktrees/x`)·형제(`../app-x`) worktree 모두 신뢰된다. worktree의 `.miserc.local.toml`(`env = ["engineer"]`)이 그 안과 하위 폴더에서 역할 값·역할 task를 고르고, main에서는 고르지 않는다. 비대화형 `bash`에서 `eval "$(mise hook-env -s bash)"`가 cd를 따라 값을 넣고 뺀다. 신뢰가 없거나 `MISE_PARANOID=1`이면 `mise env`가 오류로 멈춘다. `MISE_YES=1`이면 신뢰를 자동 승인한다. Claude Code `-p`에서 SessionStart hook이 `$CLAUDE_ENV_FILE`에 쓴 hook-env 줄로 Bash 도구가 역할 값을 받았다. Codex 0.177.4 `exec`는 부모 환경(이름에 KEY·TOKEN이 든 것 포함)을 셸 명령에 넘겼다. 방법 12가지 비교는 연구 문서 `research/role-mise-env-20261213.md`.

## Decisions

- **원천은 mise 파일.** `orai.toml`에 env·도구·task 표를 만들지 않는다. 팀은 `mise set|use --env <역할>`로 고친다(주석 보존).
- **선택 파일은 역할 자신의 worktree에만.** 프로젝트 폴더를 쓰는 역할(`worktree = "."`)에 두면 main의 모든 셸이 역할 값을 받는다. 그 역할은 역할 세션의 `MISE_ENV`로만 받는다.
- **역할 env 틀은 프로젝트가 mise를 쓸 때만**(`mise.toml` 등이 있을 때). mise를 쓰지 않는 프로젝트에 빈 파일을 늘리지 않는다.
- **MISE_YES를 뺀다.** Orai가 부르는 `mise env`·`mise install`은 사용자 대신 신뢰하지 않는다. 신뢰는 setup 도구 단계가 프로젝트 폴더에서 `mise trust`로 한 번(사람이 이 프로젝트를 준비하는 명령이라서), 그 밖에는 doctor가 안내한다.
- **실패해도 역할은 시작한다.** 신뢰 오류 등은 시작 화면 경고와 doctor로 알린다.
- **worktree 되돌리기.** 새 백업 op `worktree`: restore는 변경·추적 안 된 파일이 없을 때만 `git worktree remove`, 브랜치는 남긴다.
- **겹침은 알리기만.** 사용자·시스템의 `config.<역할>.toml`, 프로젝트 위 폴더의 `mise.<역할>.toml`, 플랫폼 이름(auto_env)을 doctor Optional로 보인다.
- **최소 mise 버전은 그대로**(2026.9.0): `.miserc.toml`은 2026.4 이전부터 있다.
