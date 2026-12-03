# Design

## Context

- 올릴 때 할 일은 `docs/operations.md`의 버전별 절(0.6.0→0.7.0 표, 0.7.x→0.8.0, 0.8.0→0.8.1, 0.8.x→0.9.0)에만 있다. doctor는 일부 증상(`project`의 schema 1, `shelf.registration`, `shelf.server`, `shelf.engine`)을 알리지만 고치는 것은 사용자 몫이다.
- `.orai/project.json`은 처음 setup한 버전(`initialized_by`)만 기록하고 마지막 setup 버전은 기록하지 않는다. `.orai/`는 컴퓨터마다 따로이고 저장소는 여러 컴퓨터가 공유한다.
- 실제 사례(Pockets, 0.9.1, 2026-12-03): 내장 검색인데 `.codex/config.toml`에 shelf MCP 등록이 남아 `shelf.registration`이 degraded다.
- 질문·요약·확인·백업·되돌리기는 `add-guided-setup`이 만든다(D2, D7, D9). 이 change는 그 위에 흔적 단계를 더하고, 적용한 흔적도 같은 `manifest.json`에 적어 `orai setup --restore`로 되돌릴 수 있게 한다.
- 버전: `add-guided-setup`과 함께 0.10.0(사용자 결정, 2026-12-03).

## 벤치마킹

| 도구 | 방식 | 확인 수준 |
|---|---|---|
| Angular `ng update` | 패키지의 migrations 목록 항목마다 `version`이 있고, 설치된 버전에서 목표 버전 사이의 항목만 돈다. `--migrate-only --from --to`로 다시 돌린다 | angular.dev CLI 문서와 커뮤니티 글의 검색 요약. 원문 미확인 |
| Nx `nx migrate` | 1단계가 `migrations.json`을 만들고 2단계(`--run-migrations`)가 적용한다. 목록을 고쳐 여러 번 돌릴 수 있고, 변경은 스테이징하지 않은 채 남는다 | nx.dev 문서 검색 요약. 원문 미확인 |
| OpenSpec init·update | 버전이 아니라 낡은 파일의 존재로 감지하고, 대화형이면 묻고(기본 예) 비대화형이면 자동 정리한다. `update --dry-run`이 정리할 것을 보인다 | upstream main `src/core/init.ts` 원문, 설치본 2.2.0 `update --help` |

## Decisions

### D1. 버전 범위가 아니라 상태로 감지한다
Angular와 Nx는 "어느 버전에서 어느 버전으로"로 돌릴 항목을 고른다. 그 방식은 마지막으로 적용한 버전을 믿을 수 있어야 하는데, Orai에는 그 기록이 없고, 기록을 `.orai/`에 두면 컴퓨터마다 다르고 저장소에 두면 커밋 충돌과 "기록은 됐는데 파일은 낡은" 어긋남이 생긴다. OpenSpec처럼 흔적 자체를 감지하면 몇 버전을 건너뛰었든, 어느 컴퓨터든 같은 답이 나오고, 적용한 뒤에는 다시 감지되지 않는다. 항목의 `since`는 고르는 데 쓰지 않고 설명에만 쓴다.

### D2. 목록은 코드의 평범한 slice다
```go
type Migration struct {
    ID, Since, Summary string
    Detect  func(*Context) []Finding // 읽기만
    Apply   func(*Context, Finding) error // nil이면 안내만
    Owner   string // 같은 증상을 이미 알리는 doctor 검사, 없으면 ""
}
```
플러그인이나 등록 구조를 두지 않는다(AGENTS.md 원칙 2). 감지는 `orai doctor`와 setup이 같은 함수를 쓴다.

### D3. 같은 흔적을 두 번 알리지 않는다
`Owner`가 있는 흔적은 그 검사의 다음 단계에 "터미널에서 `orai setup`"을 더하는 것으로 끝내고, 없는 흔적만 `setup.migrations`에 모은다.

### D4. 적용은 대화형에서만, 기본은 아니오
`add-guided-setup` D3·D4와 같다. OpenSpec은 비대화형이면 자동 정리하지만 Orai의 흔적에는 공유 파일(`.codex/config.toml`, `orai.toml`)과 프로세스가 섞여 있어, 에이전트가 부른 setup이 바꾸지 않게 한다.

### D5. 첫 목록

| ID | since | 감지 | 적용 | Owner |
|---|---|---|---|---|
| `config-schema-1` | 0.7.0 | `orai.toml`의 `schema = 1` | `schema` 값과 `[integrations.wiki]` 표 이름만 바꾼다. 설정을 읽기 전에 돈다 | `project` |
| `shelf-registration-left` | 0.7.0 | 내장 검색인데 `.mcp.json`의 `mcpServers.shelf` 또는 `.codex/config.toml`의 `[mcp_servers.shelf]`(이 프로젝트 주소로 등록된 다른 이름 포함) | TOML은 그 표의 헤더부터 다음 표 헤더 전까지 줄을 지운다. JSON은 그 키만 지우고 2칸 들여쓰기로 다시 쓴다. 공유 파일이라 커밋하라고 알린다 | `shelf.registration` |
| `shelf-server-left` | 0.7.0 | 내장 검색인데 이 프로젝트의 QMD PID 파일이 살아 있는 프로세스를 가리킨다 | `orai shelf stop`과 같은 정지 | `shelf.server` |
| `shelf-engine-unset` | 0.7.1 | 어느 설정에도 `engine`이 없는데 `.orai/shelf`가 있다 | 엔진과 쓸 파일을 묻고 키 한 줄을 쓴다(`add-guided-setup` D6). 내장을 고르면 남은 서버도 멈춘다 | `shelf.engine` |
| `shelf-index-left` | 0.7.0 | 쓰이는 엔진이 내장 검색인데 `.orai/shelf`가 있다 | 백업으로 옮긴다(지우지 않는다) | 없음 |
| `role-name-reserved` | 0.7.0, 0.8.0 | 선언된 역할 이름이 예약어다(설정이 거부된다) | 안내만: 새 이름을 정해 `orai.toml`을 고치고 `orai role rename` | `project` |
| `codegraph-pid-copied` | 0.8.0 | 역할 worktree의 `.codegraph/writer.pid`·`daemon.pid`가 프로젝트 폴더의 같은 파일과 내용이 같다 | 그 worktree의 역할이 실행 중이면 적용하지 않고 끝내라고 알린다. 아니면 두 파일을 백업으로 옮긴다 | 없음 |

넣지 않은 것과 이유:
- 0.10.0 Codex hook 재신뢰: 신뢰 상태를 읽지 않기로 했다(`pin-hook-command`의 "하지 않는 것"). 감지할 수 없어 릴리스 노트와 운영 안내에 둔다.
- 0.9.0 `leader` 키: 흔적이 아니라 선택 기능이다. 지금처럼 `guidance`가 안내한다.
- 0.10.0 역할 지침 공유: `share-role-guides`가 setup의 관리 블록으로 처리한다.

### D6. 앞으로 항목을 더하는 법
릴리스 절차에 "올릴 때 사용자가 할 일이 생기면, 감지할 수 있는 것은 목록에 항목을 더하고, 감지할 수 없는 것만 운영 안내의 버전별 절에 적는다"를 넣는다. 운영 안내의 기존 버전별 절 중 목록이 맡은 내용은 "`orai setup`이 안내한다"로 줄인다.

## Risks

- `.codex/config.toml`은 사용자가 손으로 고친 파일일 수 있다. 줄 단위로 표 하나만 지우고, 쓴 뒤 다시 읽어 검증하고, 실패하면 백업으로 되돌린다.
- 상태 감지는 흔적이 사라진 뒤의 일(예: 이미 지운 파일에 기대던 다른 설정)을 알 수 없다. 그런 항목은 안내만 한다.

## Open Questions

없음.
