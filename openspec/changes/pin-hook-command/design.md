# Design

## Context

- `HookCommand`는 `<Executable()> --project <루트> _capture`를 셸 인용해 Codex(`-c hooks.SessionStart`)와 Claude(설정 인자)에 넘긴다.
- Codex 0.171.0 실측(2026-11-22): `-c`로 넘긴 hook의 신뢰 키는 컴퓨터에 하나이고 hash에 hook 명령(실행 파일·프로젝트 경로)이 들어가, 바뀌면 `modified`로 다시 묻는다.
- 0.8 계획은 "경로 고정은 신뢰 보장을 약하게 해서 보류"했다. 사용자 결정(2026-12-02): 신뢰가 PATH의 `orai`에 묶이는 대가를 받아들이고 고정 명령으로 간다.

## 벤치마킹

| 도구 | 방식 | 출처 |
|---|---|---|
| AMQ `coop install-hooks` (upstream) | 명령 앞의 셸 게이트가 참여하지 않는 세션에서 바로 끝낸다. 실행 파일은 `os.Executable()` 절대 경로다 | `internal/cli/coop_hook_install.go` |
| AMQ 0.181.0 (upstream) | hook이 부르는 실행 파일이 없으면(패키지 업그레이드 중 포함) 아무것도 출력하지 않고 0으로 끝낸다 | upstream CHANGELOG |

## Decisions

### D1. 명령 문자열
`command -v orai >/dev/null 2>&1 || exit 0; exec orai _capture`. 버전·프로젝트·사용자 경로가 들어가지 않아 모든 프로젝트와 버전에서 같다. AMQ 0.181처럼 실행 파일이 없으면 조용히 성공한다(그 경우 그 hook의 캡처는 일어나지 않고, `orai status`의 알림 항목이 준비 안 됨으로 보인다).

### D2. 프로젝트는 환경으로 정한다
hook의 cwd는 세션의 `cd`를 따라가므로 cwd로 프로젝트를 찾지 않는다. `_capture`는 `--project`가 없으면 `ORAI_PROJECT`를 쓰고, 그것도 없으면(역할 세션 밖) 지금처럼 아무것도 하지 않는다. 신원은 여전히 `ORAI_RUN_NONCE`로 확인한다.

### D3. 실행 전에 PATH를 확인한다
역할을 시작할 때 자식 환경의 PATH로 `orai`를 찾는다. 없으면 시작하지 않고 "PATH에 orai가 없어 hook이 신원을 기록할 수 없다, mise activate나 PATH를 확인하라"를 알린다. 찾은 `orai`가 지금 실행 중인 파일과 다르면 경고만 한다(다른 버전이 hook을 처리한다).

### D4. Claude에도 같은 명령을 쓴다
Claude는 신뢰 hash가 없지만 명령을 하나로 두는 편이 단순하고, 업그레이드 중 없는 파일 문제가 같다.

### D5. 대가
신뢰가 특정 실행 파일에 묶이지 않는다. PATH의 `orai`가 바뀌어도 Codex가 다시 묻지 않는다. 0.10.0으로 올린 뒤 한 번은 다시 신뢰해야 한다(명령이 바뀌므로).

## Open Questions

없음.
