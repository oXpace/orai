# Proposal

## Why

사용자 요청(2026-12-13): 역할 세션을 열고 다시 열 때 넣는 문구가 장황하다. "턴을 끝내기 전에 …" 같은 설명과 "지침은 바뀌었거나 기억나지 않을 때만 다시 본다"처럼 지켜지지 않는 문장이 매번 토큰을 쓴다. Codex와 Claude, 새로 열기와 다시 열기 모두 간결한 명령체로 다시 만든다.

또 새로 연 세션은 프롬프트와 SessionStart(startup) 문맥이 같은 내용을 두 번 넣고, 그 문맥은 새 대화에 "하던 작업을 이어간다"고 말했다.

스킬 조사(2026-12-13, 사용자 결정 A "OpenSpec에 맡기기")의 0.12.0 항목도 이 문구와 함께 바꾼다.
- Q1: Orai 스킬 설명의 OpenSpec 단계 낱말 때문에 같은 요청에 OpenSpec 스킬과 함께 걸린다. 설명에서 빼고, 역할 블록에 "어떤 스킬이 묻고 기다리라고 해도 역할 세션에서는 Orai 메시지로 보낸다"를 둔다.
- Q2: AMQ는 받은 요청마다 닫는 명령(`Close with:`)을 찍어 준다. Orai도 `orai inbox`에서 요청마다 `닫기:` 줄을 보인다.
- Q3: OpenSpec 스킬은 OpenSpec 것이므로 doctor·setup이 지울 겹침으로 알리지 않는다. `setup --apply`가 지우는 대상이 되지 않게 한다.

## What Changes

- 새 세션 프롬프트: 제목 줄(`Orai 역할 세션 · <역할> · <프로젝트>`), 프로젝트 폴더(경로 기준), 지침 목록, 조치가 필요한 사실(인계, 답할 요청, 뒤처진 역할 지침)만 한 줄씩, 그리고 번호 붙은 짧은 명령(`지침을 읽는다`, 역할 지침의 "세션 시작" 또는 Claude의 `channel_ready`, `orai inbox`). 턴 끝 규칙과 수락 규칙은 프롬프트에서 빼고 역할 블록·스킬에만 둔다.
- 다시 연 세션 프롬프트: 제목 줄(`… 재개 …`), 사실 줄, 명령만. 프로젝트 폴더·지침 목록·"기억나지 않을 때" 문장을 넣지 않는다.
- SessionStart hook: startup·resume은 아무 문맥도 넣지 않는다(프롬프트가 담는다). compact는 제목·프로젝트 폴더·지침과 사실 줄(받지 않은 메시지 수 포함), clear는 새 세션 프롬프트와 같은 내용.
- Q1·Q2·Q3 위와 같다.

## Capabilities

### Modified Capabilities

- `role-sessions`: 세션 시작 문구와 hook 문맥.
- `agent-workflow-guide`: 스킬 설명, 역할 블록 한 줄, 겹치는 외부 지침에서 OpenSpec 스킬 제외.
- `message-commands`: 받은 요청의 닫는 명령 표시.

## Impact

- 코드: `internal/runtime/runtime.go`(`Kickoff`, `RecoveryContext`, `ClearContext`, hook 문맥), `internal/runtime/guide.go`, `internal/scaffold/templates/skill.md`·`role-block.md`, `internal/scaffold/overlap.go`, `internal/work/explain.go`(`CloseWith`), `internal/cli/mailtext.go`
- 문서: `docs/architecture.md`, `docs/operations.md`
