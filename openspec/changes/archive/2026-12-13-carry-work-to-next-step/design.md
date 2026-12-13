# Design

## Context

0.7.0에서 OpenSpec 2.1.1 스킬을 통합 스킬 하나(`references/workflow.md`)로 줄여 옮길 때 반복 지시("loop until done or blocked"), 멈춤 조건, 단계 끝 handoff, 보고 틀이 빠졌다. OpenSpec에서는 사람이 다음 단계를 불러 주므로 스킬이 "멈추고 묻는다"고 해도 흐름이 이어지지만, Orai 역할 세션은 다른 역할의 메시지가 와야 다음 턴이 시작된다. 그래서 "멈추고 묻는다"가 메시지 없이 실행되면 흐름이 끊긴다. 0.10.0부터 수락 회신은 상대를 깨우지 않아(`notify: passive`) 수락만 보내고 끝내도 같은 결과가 된다. 원인 분석: `.agents/notes/handoff-stall-analysis.md`.

이번 change는 문구만 바꾼다. 원천은 npm `@fission-ai/openspec@2.3.0`의 `dist/core/templates/workflows/`(apply-change.js, propose.js, continue-change.js, verify-change.js, router.js, archive-change.js, create-checkpoint.js)와 `dist/core/lifecycle.js`의 `describeHandling`이다(MIT).

## Goals / Non-Goals

**Goals:**
- 역할이 받은 메시지마다 그 턴의 끝(보낼 메시지)을 안다.
- OpenSpec 원문의 "묻고 기다린다"가 역할 세션에서는 늘 메시지 하나로 바뀐다.
- 턴을 끝내기 전 확인이 "받은 요청마다 다음 메시지를 보냈나"가 된다.
- 프로젝트가 `openspec/config.yaml`에 선언한 lifecycle 동작이 역할 세션에서 돈다.

**Non-Goals:**
- 기대한 메시지가 오지 않을 때 다시 깨우는 타이머(0.11.0 14번), `user` 메일함 알림(15번), 세션 시작 문맥의 답할 요청 수(8번).
- setup이 기본 `lifecycle:` 블록을 만드는 것(흐름은 소비 프로젝트 몫, AGENTS.md 원칙 1).
- 실제 역할 세션에서 멈춤이 사라졌는지 확인하는 것(검증 이슈로 둔다).

## Decisions

### D1. OpenSpec 원문 구조를 옮기는 방식

통합 스킬 하나라는 구조는 유지하고, 각 절 안을 OpenSpec 절 구조로 맞춘다. 원문 문장은 번역해 옮기고, 원문이 사람에게 묻거나 기다리는 곳은 아래 표대로 바꾼다. 원천 skill id(`openspec-apply-change` 등)는 문서에 쓰지 않는다(독자를 다른 스킬로 보내지 않는다는 기존 요구).

| OpenSpec 2.3.0 원문 | 원문 (요지) | Orai `workflow.md`에 옮긴 것 |
|---|---|---|
| apply 6단계 "Implement tasks (loop until done or blocked)" | task마다 체크 위치 확인 → 구현 → `[x]` → apply 지시 재실행으로 진행률 확인 → 다음 task | 구현 절 첫 줄 "끝나거나 막힐 때까지 이어서", 같은 반복 단계 |
| apply "Pause if" 5개 | 불명확 → 묻는다, 설계 문제 → 산출물 수정 제안, 범위 밖·줄이고 싶음 → 알리고 묻는다, 오류·막힘 → 보고하고 기다린다, 사용자 중단 | 같은 5개를 표로. 역할 세션에서는 불명확·범위 → 맡긴 역할에 `question`, 설계 문제 → 계획 수정안을 맡긴 역할에 `question`(스펙·방향이 바뀌면 리더에게 `decision`), 오류·막힘 → `orai todo block`, 사람의 중단 → 따르고 `orai todo block`으로 남김. 역할 세션 밖에서는 원문대로 사용자에게 묻는다 |
| apply Guardrails | Keep going until done or blocked, Pause on errors … don't guess, never silently narrow/defer/simplify away, Only mark `[x]` when fully implemented, sourcePath·line, context는 완료 근거가 아님, lifecycle은 3단계 출력에서만 | 구현 절 끝 "지킬 것" 목록. 첫 줄은 "끝나거나 막힐 때까지 이어서 한다. 수락이나 중간 보고만 보내고 턴을 끝내지 않는다" |
| apply 출력 틀 (Implementing / Complete / Paused + Options 1·2·3) | 완료: 진행률과 끝낸 task. 멈춤: 문제, 선택지, "What would you like to do?" | 완료 틀 → `orai todo done --file` 보고 머리(변경, 진행률, 이번에 끝낸 task)에 기존 보고 형식을 잇는다. 멈춤 틀 → `todo block`·`question` 본문(진행률, 문제, 선택지, 추천). 질문 문장 대신 추천을 적는다(decision 규칙과 같다) |
| apply `state` 처리 | blocked → 멈추고 lifecycle 건너뜀, all_done → 검증 제안, lifecycle.completed | 같은 분기. blocked는 역할 세션에서 `orai todo block`으로 남긴다 |
| propose "Planning boundary" | 계획만 허락된다, 산출물을 다 쓰면 멈추고 새 사용자 요청을 기다린다 | 경계는 유지. "새 사용자 요청"을 "승인 회신"으로: 역할 세션은 다음 역할에게 `orai todo`(리더 → 매니저) 또는 승인이 필요하면 리더에게 `decision`(매니저가 리더 대신 쓴 초안)을 보낸 뒤 멈춘다. 그 todo의 수락·완료 흐름이나 decision의 답이 구현의 시작 신호다 |
| propose handoff "The plan is ready for review. When you're ready, ask me to apply it." | 사람에게 다음 명령을 말한다 | 다음 역할에게 보낼 명령 하나. 제안 끝 → `orai todo`/`decision`, 설계 검토 끝 → `orai review`, 구현 끝 → `orai todo done`, 검수 끝 → 병합·보관 뒤 리더에게 `orai todo done` |
| apply 완료 handoff "Review the completed work, then ask to archive this change." | 사람에게 검토와 보관을 부탁한다 | 받은 메시지별 턴 끝 표의 "보낸 뒤 턴을 끝낼 메시지" 칸 |
| continue "Create ONE artifact per invocation … STOP", "Want to continue? Just ask me" | 한 번에 산출물 하나 만들고 멈춘다 | 역할 세션에서는 쓰지 않는다고 적는다(문서 머리). 한 턴에 맡은 단계 끝까지 간다 |
| router "Where things stand" | `openspec list --json`·`status`로 보고 다음 단계와 스킬을 말하고 해도 되는지 묻는다 | 세션을 다시 열었거나 위치를 모를 때 `orai inbox --open`, `orai todo list`, `openspec list --json`으로 보고, 역할 지침의 권한 안이면 묻지 않고 다음 단계를 한다 |
| verify "Never score a skipped check as passing", `Not verified (<reason>)`, "do not claim readiness" | 건너뛴 확인은 통과가 아니다 | 검증 절에 같은 문장. `미검증(<이유>)`, 건너뛴 확인이 있으면 보관 준비됨이라 하지 않는다 |
| apply·archive lifecycle 처리, `describeHandling` | before는 편집 전 한 번, completed는 끝났을 때 한 번, blocked·paused에서는 안 함, 재실행 출력의 lifecycle 무시, lifecycleError면 편집 전에 멈춤. `suggest`는 묻고 답을 기다린다, `auto`는 바로 따른다 | 같은 규칙(D3) |

### D2. 턴 종료 조건은 "열린 요청 0건"이 아니다

받은 todo는 완료나 반려 전까지 `orai inbox --open`에 `수락`으로 남는다. 그래서 "열린 요청이 없을 때 끝낸다"로 쓰면 설계 검토를 기다리는 엔지니어가 턴을 끝낼 수 없다. 조건은 "받은 요청마다 내 마지막 메시지가 다음 단계의 메시지(검토 요청, 완료, 반려, 막힘, 질문, 결정 요청)인가"로 정한다. 수락만 있고 그 요청으로 보낸 것이 없으면 아직 턴을 끝낼 때가 아니다. 이 조건은 시작 프롬프트와 스킬의 "요청 닫기"에 둔다. 역할 지침 블록에는 표를 따르고 수락만 보내고 끝내지 말라는 문장만 둔다(역할 지침은 공통 단계인 `orai inbox`를 되풀이하지 않는다는 기존 계약). `--open`에는 수락한 todo가 검토 요청을 보냈든 아니든 `수락`으로 보이므로, 스킬에 다음 메시지가 어디에 보이는지(완료·반려는 빠짐, 막힘은 `막힘`, 검토 요청·질문은 `--open --sent`, decision은 목록 밖)를 함께 적는다.

시작 프롬프트의 "처리할 것이 없으면 다른 일을 찾지 말고 턴을 끝낸다"는 유지한다. 맡지 않은 일을 찾아 나서지 말라는 뜻이고, 받은 요청의 단계를 끝까지 하라는 이번 규칙과 부딪히지 않는다. 다시 연 세션의 프롬프트는 기존 테스트가 줄 수를 제한하므로 마지막 단계 문장을 바꾸고 단계를 늘리지 않는다.

`workflow.md`는 역할 없이도 쓴다. 메시지로 바꾸는 규칙은 역할 세션에만 적용하고, 역할 세션 밖에서는 원문대로 사용자에게 묻는다고 적는다.

### D3. lifecycle

- 구현: 처음 읽은 `openspec instructions apply --json`의 `lifecycle`만 쓴다. task마다 다시 실행한 출력의 것은 무시한다. `lifecycleError`면 `issues`와 `fix`를 알리고(역할 세션은 `orai todo block`) 파일을 바꾸기 전에 멈춘다. `before`는 편집 전에 한 번, `completed`는 마지막 재실행이 `all_done`일 때 한 번. blocked나 멈춤에서는 처리하지 않는다.
- 보관: `openspec instructions archive --json`의 `before`는 보관 전에, `completed`는 보관이 끝난 뒤 한 번. `lifecycleError`면 보관하지 않는다.
- `mode: suggest`는 원문이 "사용자에게 제안하고 답을 기다린다"다. 역할 세션에서는 맡긴 역할(없으면 리더)에게 동작의 제목과 설명을 `question`으로 보내고 그 동작과 뒤 동작을 멈춘다. `auto`는 바로 따른다.
- `completed` 동작이 받은 메시지별 표의 다음 메시지와 같은 일(예: 매니저에게 검토 요청)이면 lifecycle을 따르고 한 번만 보낸다.
- 두 필드가 모두 없으면(2.2.0 이하, 또는 선언이 없는 프로젝트) lifecycle 단계를 건너뛴다.

설치본 OpenSpec 2.4.0에서 `instructions apply --json`과 `instructions archive --json`의 `lifecycle.before`·`completed`·`handling` 모양과, apply가 `all_done`일 때도 같은 필드가 실리는 것을 임시 폴더에서 확인했다.

### D4. 문구를 둘 곳

`orai setup`은 역할 지침의 블록 밖을 고치지 않으므로, 동작을 좌우하는 문장은 생성 파일(`skill-workflow.md`, `skill.md`)과 역할 지침 블록(`role-block.md`), 시작 프롬프트(`runtime.go`)에 둔다. `engineer.md`·`manager.md`의 예시는 새 프로젝트를 위해 같은 뜻으로 고친다.

## Risks / Trade-offs

- [문구가 길어져 읽는 비용이 늘어난다] → 구현 절의 표와 목록은 구현할 때만 읽는 절에 두고, 시작 프롬프트에는 두 문장만 더한다.
- [OpenSpec이 판을 올리면 원문이 바뀐다] → D1 표로 차이를 다시 본다. 고지 파일에 옮긴 판(2.1.1, 2.3.0)을 적는다.
- [문구만으로 멈춤이 사라진다는 보장은 없다] → 실제 역할 세션 검증은 이슈로 남긴다. 기대한 메시지가 안 올 때의 재촉은 14번이 맡는다.
