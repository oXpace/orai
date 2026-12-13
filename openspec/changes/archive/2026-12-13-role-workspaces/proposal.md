# Proposal

## Why

`orai setup --role dev=claude`는 `worktree = ".worktrees/dev"`만 적고 `git worktree add`는 사람이 컴퓨터마다 했다. 잊거나 경로를 틀리면 `orai dev`가 막힌다. 역할마다 다른 환경 변수·도구·task를 줄 자리가 없어 셸 스크립트나 지침 글로 우회했고, 같은 worktree에서 사람 셸·`orai job`(mise task)·Claude Bash 도구·Codex 셸 명령이 서로 다른 환경을 봤다. 결정(2026-12-13): R-1 역할 = mise 환경 `mise.<역할>.toml` + 역할 worktree의 `.miserc.local.toml`, 환경 이름은 역할 이름 그대로이고 겹침은 알리기만 한다. R-2 브랜치는 `orai/<역할>`. R-3 비대화형도 worktree를 만든다.

## What Changes

- setup(두 모드 같음)이 작업 폴더가 없는 역할마다 `git worktree add`: 로컬 `orai/<역할>` → `origin/orai/<역할>` 추적 → HEAD에서 새 브랜치. 첫 커밋 전이면 알리고 다음 setup이 만든다. 백업 실행에 기록하고 `--restore`는 깨끗한 worktree만 지운다(브랜치는 남김).
- 역할 worktree에 `.miserc.local.toml`(`env = [..., "<역할>"]`, Orai 소유, `.gitignore`), 프로젝트가 mise를 쓰면 없는 `mise.<역할>.toml`을 틀로 만든다(커밋 대상). 도구 단계는 프로젝트 mise 설정이 신뢰되지 않았으면 `mise trust`를 한 번, 역할 worktree마다 `mise install`.
- 역할 세션: `MISE_ENV`를 사용자 목록(다른 역할 이름 뺌) + 역할로 다시 쓰고, worktree의 `mise env --json` 값을 provider 환경에 넣는다. `ORAI_*`·`AM_*`·`AMQ_*`는 Orai 값이 이긴다. 읽지 못하면 경고하고 시작한다. Claude 역할은 SessionStart hook이 `$CLAUDE_ENV_FILE`에 `eval "$(mise hook-env -s bash)"`를 한 번 적는다.
- doctor `role.<역할>.env`: 선택 파일, 신원 키, mise가 그 환경을 읽는지(신뢰·paranoid), 같은 이름으로 읽히는 다른 파일과 플랫폼 이름(알리기만).
- `orai role rename|remove`가 `mise.<옛 이름>.toml`·`.local.toml`을 옮기거나 보관한다.

## Capabilities

### Modified Capabilities

- `guided-setup`: 역할 worktree·환경 파일을 만든다
- `role-sessions`: 역할 세션이 역할 mise 환경을 받고 doctor가 진단한다

## Impact

- 코드: `internal/roleenv`(새), `internal/scaffold/scaffold.go`, `internal/backup`, `internal/runtime/{runtime,diagnose,migrate}.go`, `internal/cli/cli.go`
- 문서: README, architecture, operations, compatibility, `orai setup --help`, `docs/cli.md`
