# Design

## Context

- 0.7.0 지침의 형식: 맡길 때 `--kind todo --thread change/<이름>`, 첫 줄 `change: <이름> task: <번호>`(change가 없으면 `todo/<짧은 이름>`과 `todo: <짧은 이름>`). 회신은 첫 줄 다음에 `상태: 수락|반려|막힘|완료`이고 kind는 자동으로 `status`다.
- 메일 검색과 수신은 자기 메일함만 본다(신원 경계). 이 원칙은 유지한다(사용자, 2026-11-30).
- 근거 자료는 Pockets 한 프로젝트의 기록이고 0.7.0 형식 이전이다. 0.7.0 형식이 지켜지는지는 미확인이다.

## 벤치마킹

| 도구 | 확인한 것 | 출처 | 우리 선택 |
|---|---|---|---|
| AMQ 0.177.0 `handoff` | 커밋 SHA(40·64자리) 필수. 리뷰어에게 `review_request`, 요청자에게 `status`(라벨 `handed-off`, 우선순위 low, `notify: passive`)를 보낸다. 상태는 `labels`와 `context.handoff`(commit, review, reviewer)에 싣는다. 검토 요청은 원래 thread가 아니라 `p2p/<쌍>` thread로 간다 | 설치본 `--help`와 임시 root 실측(2026-11-30) | 커밋 SHA를 받는 것은 따른다. 상태는 본문 줄에 싣고(D3), thread는 change thread를 쓴다 |
| AMQ 0.177.0 `swarm` | 작업 상태 `pending`, `in_progress`, `completed`, `failed`, `blocked`. 담당자만 fail·block할 수 있다. `complete`에 `--evidence` JSON | 설치본 `--help` | 상태 넷(수락·반려·막힘·완료)은 0.7.0 그대로 둔다. 회신은 받은 사람만 할 수 있다(D2) |
| GitHub PR review | `APPROVE`, `REQUEST_CHANGES`, `COMMENT`. 본문은 `REQUEST_CHANGES`와 `COMMENT`에 필수 | docs.github.com/en/rest/pulls/reviews | 판정 둘(승인·수정 요청). 수정 요청은 이유 필수. 의견만 남기는 것은 `orai reply` |
| Gerrit Code-Review | -2(제출 불가)부터 +2(승인)까지 다섯 값. +1은 다른 사람의 +2가 필요 | gerrit-review.googlesource.com/Documentation/config-labels.html | 단계 투표는 두지 않는다. 검토자가 하나라서 둘로 충분하다 |
| A2A TaskState | submitted, working, completed, failed, canceled, input-required, rejected, auth-required | a2a-protocol.org 명세. 요약으로만 읽어 미확인 | `rejected`가 있다는 점이 0.7.0의 반려와 맞는다. 원문 확인 뒤 표를 고친다 |

조사 대상(미확인): Claude Code Agent Teams 작업 목록의 상태 파일 형식, AMQ에서 요청을 "닫는" 방법(`--follow-up` 설명에 나온다).

## Decisions

### D1. 최상위 명령 둘

`orai todo ...`, `orai review ...`. 사용자 결정(2026-11-30)이다. 두 이름은 예약어가 되고, `setup`과 설정 읽기가 그 이름의 역할을 거부한다. Pockets의 역할(pm, staff, senior, po, manager, design, user)과는 겹치지 않는다.

### D2. 회신은 받은 사람만 한다

`accept|reject|block|done`과 `approve|changes`는 자기 받은편지함에 있는 메시지 ID만 받는다. kind가 맞지 않으면(todo가 아닌 메시지에 `todo done`) 거부한다. 같은 todo에 여러 번 회신할 수 있다(수락 뒤 막힘, 다시 완료). `reject`, `block`, `done`과 `changes`는 본문이 없으면 거부한다(완료는 보고 형식이 본문이다). 회신은 원본을 받음 처리하지 않는다.

### D3. 상태는 본문 줄에 싣는다

| 대안 | 판단 |
|---|---|
| 본문 줄(`상태:`, `판정:`) | 0.7.0 계약과 같다. 검색과 사람이 읽기 쉽다. 명령이 쓰므로 형식이 흔들리지 않는다. 고른다 |
| `labels` | AMQ `handoff`가 쓴다. Pockets에서는 13건만 쓰였다. 함께 쓸지는 구현 때 AMQ 호환 테스트로 정한다 |
| `context` | AMQ `handoff`가 구조화된 값을 싣는다. Orai `Header`에 이미 있다. 본문과 이중 기록이 되므로 쓰지 않는다 |

### D4. 검토는 커밋을 고정한다

`orai review`는 호출한 worktree의 HEAD를 첫 줄에 쓴다(`change: <이름> commit: <SHA>`). 커밋하지 않은 변경이 있으면 거부한다. 재검토 요청은 이전 판정 메시지를 `--again <ID>`로 refs에 잇는다. 판정 회신은 같은 첫 줄을 되풀이한다.

### D5. `todo list`는 자기 메일함만 읽는다

받은 todo는 받은편지함과 자기가 보낸 회신으로, 보낸 todo는 보낸편지함과 받은 회신으로 마지막 상태를 정한다. 받는 쪽이 회신하지 않았으면 `대기`다. 메시지를 받음 처리하지 않는다(peek).

### D7. job 결과 인용

이슈 #35의 "인계 메시지 구조화"(검토 요청마다 head SHA, 빌드·시험 작업 ID와 결과를 같은 형식으로 썼다)를 받는다. `--job <ID>`는 job 기록에서 task, 상태, 지금 코드와 같은지를 읽어 한 줄씩 쓴다. PR 번호처럼 GitHub에 묶인 필드는 넣지 않는다(원칙 2).

### D6. decision은 이번 범위에 넣지 않는다

계획의 조건(같은 틀로 싸게 붙으면 넣음)을 따라 구현을 시작할 때 다시 본다. 지금은 `orai send --kind decision --thread decision/<주제>` 지침을 유지한다.

## Risks / Trade-offs

- 지침과 명령이 함께 남는 동안 에이전트가 옛 방식(`send --kind todo`)을 섞어 쓸 수 있다. 지침은 명령만 안내한다.
- 본문 줄은 사람이 직접 쓴 메시지와 구별되지 않는다. `todo list`는 회신의 첫 두 줄만 본다.
- 검토 요청의 커밋이 다른 역할 worktree에서 보이려면 같은 저장소의 객체여야 한다. worktree는 저장소를 공유하므로 push 없이 보인다.
