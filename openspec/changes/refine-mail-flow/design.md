# Design

## 이슈 #35 항목별 판단 (2026-12-01, 코드 확인)

| 항목 | 확인한 사실 | 판단 |
|---|---|---|
| 알림에 내용이 없다 | 알림은 파일 이름에서 ID만 얻는다(`mailbox` 스펙 "알림은 메시지를 파싱하지 않는다", AGENTS.md 원칙 3의 계약). 깨진 파일 하나가 알림을 막지 않게 하려는 계약이다 | 이번에는 바꾸지 않는다. peek에 첫 줄을 더해 한 번에 확인하게 한다. 미리보기는 계약 변경이라 사용자 결정 대기 |
| 자기에게 보낸 todo 알림 | `Send`가 받는 사람 목록에 자기를 넣으면 `inbox/new`로 배달해 알림이 간다 | 받은 것으로 둔다(D2). `orai todo <나> ...`가 대기 목록이 된다 |
| 알림이 하나씩 끼어든다 | Codex notifier와 Claude 채널은 새 ID를 찾는 즉시 알린다 | 1초 묶는다(D3) |
| `Re: (no subject)` | `Reply`가 원본 제목이 없으면 그 문자열을 쓴다 | 원본 첫 줄로 단다(D1) |
| 회신에 긴 ID가 필요 | `reply`는 ID만 받는다 | `--thread`(D4) |
| 대리 발신이 `from: user` | 역할 세션 안에서는 `--as`를 거부한다. 역할 신원 없이 실행된 명령(환경을 지운 하위 프로세스, 다른 세션)만 user로 보낼 수 있다 | 재현 경로를 이슈로 조사한다(신원 경계). 이번 범위 밖 |
| 역할 worktree가 메인 색인을 씀 | Orai는 역할 worktree에 그래프가 있을 때만 그 경로로 `codegraph` MCP를 붙인다. 경고 문구는 CodeGraph 자체 것이고, 전역 `codegraph install`이 붙인 같은 이름의 서버가 답했을 가능성이 있다(미확인) | 실제 세션으로 확인할 이슈 후보. 겹치는 외부 지침 알림(0.8 범위)이 전역 CodeGraph 설정을 알릴 때 함께 다룬다 |
| UserPromptSubmit 훅의 codegraph 맥락 | Orai는 그런 훅을 넣지 않는다. `codegraph install`의 전역 설정이다 | 겹치는 외부 지침 알림에 포함한다(알리기만) |
| 설정 갱신 커밋에 `mise.toml` 변경 | Orai는 mise 파일을 읽기만 한다(`scaffold.miseFiles`, 고정 버전 확인) | 계약으로 고정하고 테스트한다(D6) |
| 인계 메시지 구조화 | `orai review`가 커밋을, `orai todo`가 change와 task를 쓴다 | job 결과 인용(`--job`)을 `add-work-actions`에 더한다. PR 번호처럼 GitHub에 묶인 필드는 넣지 않는다 |
| 같은 내용 여러 곳에 | `Send`는 여러 받는 사람을 지원하지만 CLI는 하나만 받는다 | 0.9 이후. GitHub 댓글은 범위 밖(원칙 2) |
| 긴 본문 | stdin과 `--file`이 있다 | 도움말에 heredoc 예시를 싣는다 |
| 대기 항목 추적 | 위 D2와 `orai todo list` | 포함 |
| 재개 뒤 고정 절차 | 재개 문맥은 신원과 지침만 알린다. `channel_ready`는 모델이 불러야 준비가 된다(준비 전 알림 금지 계약) | 받지 않은 메시지 수를 재개 문맥에 넣는다(D5). 자동 `channel_ready`는 계약 변경이라 넣지 않는다 |
| 근거 묶음, 병합 뒤 정리, 변이 시험 되돌리기 | - | 범위 밖. job 기록이 근거의 일부를 대신한다 |

## Decisions

### D1. 빈 제목 답장
원본 제목이 비면 `Re: <원본 본문 첫 줄>`이다. 첫 줄은 60자에서 자르고 `…`를 붙인다. 첫 줄도 비면 지금처럼 `Re: (no subject)`다. AMQ의 `reply`도 원본 제목에 `Re:`를 붙인다(설치본 0.177.0 `--subject` 설명). `orai todo`와 `orai review`는 첫 줄을 제목으로 보낸다.

### D2. 자기에게 보낸 메시지
받는 사람이 보내는 사람과 같으면 배달한 뒤 바로 받은 것으로 옮긴다(`inbox/cur`, drained receipt). 알림과 `pending`에 나오지 않는다. `orai todo list`는 같은 todo를 받은 것과 보낸 것으로 두 번 세지 않는다.

### D3. 알림 묶기
새 ID를 찾으면 1초(`providers.Settle`) 기다린 뒤 다시 목록을 읽어 그사이 온 ID까지 한 알림에 담는다. 알림 문구와 ID만 담는 계약은 그대로다.

### D4. `reply --thread`
자기 받은편지함(받은 것과 받지 않은 것)에서 그 thread의 메시지 가운데 자기가 보내지 않은 가장 최근 것에 답한다. 없으면 오류다. ID와 함께 줄 수 없다.

### D5. 재개 문맥의 받지 않은 메시지
재개 문맥 끝에 `받지 않은 메시지 N건: orai inbox`를 붙인다. 0건이면 붙이지 않는다. 문맥은 메시지를 받지 않는다.

### D6. setup과 mise 설정
`orai setup`은 `mise.toml`, `.mise.toml`, `mise.local.toml`을 읽기만 한다.
