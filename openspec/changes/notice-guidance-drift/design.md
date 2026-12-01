# Design

## 벤치마킹

- OpenSpec CLI는 명령을 실행할 때 새 버전이 있으면 알리고 `openspec update`를 안내한다(설치본 `cli/index.js`의 update 확인, 계획서 표 3번). 낡은 지침 알림도 실행 시점에 한 줄로 알리고 고치는 명령을 안내한다.
- Docker Compose는 orphan 컨테이너를 경고하고 `--remove-orphans`로만 지운다. 겹치는 지침도 알리기만 하고 지우는 방법을 안내한다.

## Decisions

### D1. 낡은 지침 판정
`orai doctor`의 `guidance` 항목과 같은 판정(`orai setup`이 쓸 내용과 다른 생성 파일·블록)을 쓴다. 실행 경로에서는 결과만 보고 아무것도 쓰지 않는다.

### D2. 겹침 판정 대상
| 대상 | 찾는 곳 | 근거 |
|---|---|---|
| CodeGraph 지시 블록 | 프로젝트 `AGENTS.md`·`CLAUDE.md`, `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`의 `<!-- CODEGRAPH_START -->`~`END` | 역할 세션은 codegraph MCP와 Orai 스킬로 같은 안내를 받는다 |
| CodeGraph 프롬프트 훅 | 프로젝트·사용자 `.claude/settings.json`의 UserPromptSubmit 명령에 `codegraph` | 입력마다 맥락을 붙인다(#35) |
| OpenSpec 스킬 | `.claude/skills`, `.codex/skills`, `.agents/skills`의 `openspec*` | Orai 스킬 하나가 OpenSpec 전 단계를 안내한다 |
| AMQ 스킬 | 같은 폴더의 `amq-*` | 역할 세션은 amq를 쓰지 않는다 |

### D3. 상태
겹침이 있으면 degraded로 보인다. 알림을 무시할 수 있게 낮추면 계속 토큰을 쓰는 상태가 눈에 띄지 않는다. 지우는 것은 사용자가 한다(AGENTS.md 원칙 5·7).
