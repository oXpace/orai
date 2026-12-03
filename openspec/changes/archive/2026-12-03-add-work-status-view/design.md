# Design

## Context

- `orai status [역할]`은 역할마다 상태·실행·대화·폴더·알림·메일을 항목표로 낸다(`role-sessions` 스펙). 인자 없는 `--json`은 역할마다의 JSON이다.
- 역할 worktree의 task 체크는 그 checkout에만 있다(2026-11-22 실측). Orai에는 YAML 파서가 없다(의존성은 toml, fsnotify).
- OpenSpec 2.2.0의 `openspec list --json`은 change마다 `name`, `completedTasks`, `totalTasks`, `status`, `lastModified`를 낸다(이 저장소에서 실측).

## 벤치마킹

| 도구 | 방식 | 출처 |
|---|---|---|
| AMQ `amq-board` (upstream v0.206.0, 설치본 0.177.0에는 일부만) | 별도 명령이 한 화면에 Floor(자리마다 관찰한 상태), Flow(단계별 개수), 기다리는 요청을 보인다. `--view`로 일부, `--json`으로 전체. "실행 중이라고 단정하지 않고 상태 낱말은 근거를 가리킨다" | `cmd/amq-board/README.md` |
| OpenSpec 2.2.0 | `openspec list --json`이 change별 진행률을, `openspec view`가 대화형 대시보드를 낸다 | 설치본 실행 |

AMQ board는 모든 thread를 읽어 요청 목록을 만든다. Orai는 메일을 자기 메일함만 읽으므로(0.8 결정) 그 부분은 가져오지 않는다.

## Decisions

### D1. 새 명령 대신 `orai status`에 항목을 더한다
역할마다의 항목표가 이미 있고, 진행률은 그 역할의 상태 가운데 하나다. 새 명령을 만들면 사용자가 두 곳을 보게 된다. AMQ처럼 별도 명령으로 나누는 것은 볼 것이 많아질 때 다시 정한다.

### D2. 진행률은 역할 worktree에서 `openspec list --json`을 실행해 얻는다
YAML·tasks.md를 직접 파싱하지 않고 OpenSpec의 판정을 그대로 쓴다. 역할 worktree를 작업 폴더로, `OPENSPEC_TELEMETRY=0`(프로젝트 설정을 따름)으로 실행하고 제한 시간(5초)을 둔다. 같은 worktree를 쓰는 역할(`worktree = "."`)은 한 번만 실행한다. `[integrations.openspec]`이 없거나 worktree에 `openspec/`가 없으면 항목을 내지 않는다.

### D3. 실패는 빈 목록과 구분한다
OpenSpec이 없거나, 실패하거나, 제한 시간을 넘으면 `작업: 확인 못 함 (<이유>)`으로 보이고 JSON에는 `changes_error`를 넣는다. 진행 중인 change가 없을 때만 `작업: -`다(원칙 4).

### D4. 표시 형식
글: `작업  add-x 2/5 · fix-y 0/3`(완료된 change는 뺀다). JSON: `changes: [{"name","completed","total"}]`. 완료 여부는 OpenSpec의 `status`를 따른다.

### D5. `x-after`는 넣지 않는다
`list --json`에 나오지 않고, 읽으려면 YAML 파서가 필요하다. 필요가 드러나면 따로 다룬다.

## Open Questions

없음.
