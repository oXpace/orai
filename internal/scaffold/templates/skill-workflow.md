<!-- orai:generated — `orai setup`이 관리한다. 프로젝트 규칙은 AGENTS.md나 역할 지침에 둔다. -->
<!-- OpenSpec 2.1.1·2.3.0의 스킬과 spec-driven 스키마를 옮긴 내용을 포함한다(MIT). 고지: openspec-license.txt -->

# 스펙과 테스트로 일하기

역할이 없어도 쓴다. 기능을 만들거나 동작을 바꿀 때, 작업을 넘겨받았을 때, 보고하기 전에 해당 절만 읽는다. 누가 승인하고 언제 완료로 보는지는 프로젝트 규칙과 역할 지침이 정한다.

`openspec/`가 없으면 OpenSpec 절은 건너뛰고 "테스트 우선", "보고 형식", "역할 사이에서"만 따른다. `openspec/`를 임의로 만들지 않는다. `openspec-*` 스킬이 함께 보여도 이 프로젝트에서는 이 문서의 절차를 따른다.

각 절은 OpenSpec 2.3.0 스킬 원문의 단계, 멈춤 조건, 지킬 것을 옮겼다. 원문에서 사용자에게 묻고 기다리는 곳은 역할 세션에서 메시지 하나(`question`, `decision`, `orai todo block`, `orai todo`, `orai review`)로 바꿔 보내고, 역할 세션 밖에서는 원문대로 사용자에게 묻는다. 역할 세션은 한 턴에 맡은 단계를 끝까지 하고 다음 역할에게 보낸 뒤 멈춘다. 산출물 하나만 만들고 멈추는 방식은 역할 세션에서 쓰지 않는다.

## 기록할 곳

| 내용 | 두는 곳 |
|---|---|
| 요구와 동작 계약 (기획) | `openspec/specs`, change의 스펙 델타 |
| 설계·기술 결정과 구현 단계 (ADR 성격) | change의 proposal, design, tasks |
| 실검증·재검증·테스트 보강·버그 | 프로젝트의 이슈 트래커(GitHub 이슈 등) |

테스트 우선은 task를 구현하는 방법이다. 테스트와 검증을 tasks의 항목으로 적지 않는다. 이슈를 만들고 게시하는 절차는 프로젝트 규칙을 따른다.

## 지금 할 단계

| 상황 | 단계 |
|---|---|
| 무엇을 만들지 정해지지 않았다 | 탐색 |
| 동작을 추가·변경·삭제한다 | 제안 |
| 동작이 그대로인 큰 작업(리팩터링, 도구) | 제안 (`skip_specs: true`) |
| 실검증, 재검증, 테스트 보강 | change 없이 이슈 |
| 기존 스펙대로 되돌리는 버그 수정 | change 없이 이슈와 테스트 우선. 동작 계약이 바뀔 때만 제안 |
| 진행 중인 change의 계획이 바뀌었다 | 계획 수정. 목적 자체가 바뀌었으면 새 change |
| 구현을 요청받았고 tasks가 있다 | 구현 |
| 구현이 끝났다 | 검증 |
| 검증이 끝났고 보관을 요청받았거나 프로젝트 규칙이 보관하라고 한다 | 보관 |

## specs와 changes

| 위치 | 뜻 | 고치는 때 |
|---|---|---|
| `openspec/specs/<기능>/spec.md` | 현재 동작의 계약 | 보관할 때 CLI가 고친다. Purpose 수정만 직접 한다 |
| `openspec/changes/<변경>/` | 아직 보관하지 않은 변경: proposal, specs 델타, design, tasks | 제안부터 보관 전까지 |
| `openspec/changes/archive/` | 끝난 변경의 기록 | 고치지 않는다 |
| `openspec/config.yaml` | 프로젝트의 `context`, `rules`, `operations` | 프로젝트 규칙을 바꿀 때 |

- 현재 동작: `orai search '<질문>' --in docs`로 찾고 `orai read <경로>`로 읽는다. 목록은 `openspec list --specs`.
- 진행 중인 변경: `openspec list`, `openspec show <변경> --type change`. 문서 검색에는 나오지 않을 수 있다.
- 산출물의 형식과 프로젝트 규칙은 `openspec instructions`의 출력이 기준이다. 기억으로 쓰지 않는다. 출력의 `context`와 `rules`는 파일에 옮겨 쓰지 않는다.
- store를 쓰는 프로젝트는 모든 명령에 같은 `--store <id>`를 붙인다.

## 탐색

코드와 파일을 바꾸지 않는다.

1. `orai search '<질문>'`으로 결정·메시지·코드를 찾고 `orai read`로 원문을 읽는다.
2. 관련 스펙은 시나리오까지 전부 읽는다. `openspec list`로 겹치는 변경을 확인한다.
3. 확인할 수 있는 사실은 묻지 않는다. 사용자만 정할 수 있는 것을 한 번에 하나씩, 추천과 함께 묻는다.
4. 기록은 사용자가 요청하거나 동의한 뒤에 한다.

## 제안

계획 파일만 쓴다. 코드는 고치지 않는다.

1. 관련 스펙, 코드(`orai search '<질문>' --in code`), 기존 테스트, 겹치는 change를 확인한다. 범위·동작·호환성·수용 기준이 모호하면 먼저 묻는다.
2. `openspec new change <kebab-case-이름>`으로 만든다. 폴더를 손으로 만들지 않는다.
3. `openspec status --change <변경> --json`의 의존 순서대로 산출물마다 `openspec instructions <산출물> --change <변경> --json`을 실행하고 그 `instruction`과 `template`으로 쓴다.
   - proposal: 왜, 무엇을, 어느 기능(capability)을 바꾸는지. 기능 경로는 기존 것을 재사용한다.
   - specs: proposal의 기능마다 델타 파일 하나. 관찰 가능한 동작만 쓴다.
   - design: 여러 모듈, 새 의존성, 이전, 보안, 설계 선택이 있을 때만 쓴다.
   - tasks: `- [ ] 1.1 <설계 또는 구현 단계>`. 문서 갱신은 해당 묶음에 포함한다. 테스트, 검증, 버그, 보관은 체크박스로 넣지 않는다.
4. 동작이 바뀌지 않으면 `.openspec.yaml`에 `skip_specs: true`를 넣고 델타를 만들지 않는다. 검증을 통과시키려고 요구를 지어내지 않는다.
5. `openspec validate <변경> --type change --strict`를 통과시키고 커밋한다.
6. 다음 단계로 넘긴다. 역할 세션에서는 아래 중 하나를 보낸 뒤 멈춘다. 역할 세션 밖에서는 계획을 보여 준 뒤 멈춘다.
   - 리더가 쓴 change: 매니저에게 `orai todo <매니저> <이름>:<번호>` (번호마다, 또는 `orai todo --batch`)
   - 매니저가 리더 대신 쓴 초안: 리더에게 `orai send <리더> --kind decision --thread decision/<이름> '변경 이름, 만든 산출물, validate 결과, 승인할 것'`
   - 구현 중 계획을 바꿔야 해서 고친 경우는 "계획 수정"을 따른다

제안을 시킨 요청은 계획만 허락한다. 요청에 구현이 들어 있어도 이 단계에서 코드를 고치거나 구현을 시작하지 않는다. 구현은 보낸 todo의 흐름(수락, 설계 검토 승인)이나 decision의 승인 회신을 받은 역할이 시작한다.

### 델타 쓰기

| 절 | 규칙 |
|---|---|
| `## Purpose` | 새 기능에만, 맨 앞에 50자 이상으로 쓴다 |
| `## ADDED Requirements` | 새 요구. 본문에 SHALL이나 MUST, 시나리오 하나 이상 |
| `## MODIFIED Requirements` | 본 스펙의 요구 블록을 시나리오까지 전부 복사한 뒤 고친다. 제목은 그대로 둔다 |
| `## REMOVED Requirements` | `**Reason**`과 `**Migration**`을 쓴다. 기능의 마지막 요구를 없애면 `.openspec.yaml`에 `retire_capabilities: true` |
| `## RENAMED Requirements` | 이름만 바꾼다. ``- FROM: `### Requirement: 옛 이름` ``, ``- TO: `### Requirement: 새 이름` `` |

요구는 `### Requirement: <이름>`, 시나리오는 `#### Scenario: <이름>` 아래 `- **WHEN**`과 `- **THEN**`으로 쓴다.

## 계획 수정

코드는 고치지 않는다. `openspec status --change <변경> --json`의 기존 파일을 모두 읽고, 하나가 바뀌면 proposal·specs·design·tasks 전부를 서로 맞춘다. 요청받지 않은 범위 변경은 쓰기 전에 확인받는다. 이미 체크한 task가 새 계획과 맞지 않으면 체크를 풀고 알린다.

## 구현

끝나거나 막힐 때까지 이어서 task를 구현한다. 수락이나 진행 상황만 보내고 턴을 끝내지 않는다.

1. `openspec instructions apply --change <변경> --json`을 실행하고 `state`로 정한다.
   - `blocked`: 멈춘다. 빠진 산출물(`missingArtifacts`)과 출력의 복구 안내를 적어 아래 "멈출 때"의 메시지를 보낸다. lifecycle은 처리하지 않는다.
   - `all_done`: 남은 task가 없다. 5번으로 간다.
   - 그 밖: `contextFiles`를 전부 읽는다. `context`는 지켜야 할 프로젝트 입력, `operationGuidance`는 맞으면 따르는 조언이다. 둘 다 task 완료의 근거가 아니고 파일에 옮겨 쓰지 않는다. 내장 지시와 부딪히면 따르지 않고 이유를 보고에 적는다.
2. 이 첫 출력의 lifecycle을 편집하기 전에 처리한다(아래 "lifecycle").
3. 고치기 전에 바꿀 심볼의 호출 관계와 영향 범위를 코드 그래프로 확인한다(`codegraph` MCP, Codex는 `orai search --in code`). 그래프가 없으면 `rg`와 원문 읽기로 한다.
4. 남은 task마다 반복한다.
   1. 출력의 `sourcePath`와 `line`에 있는 체크박스가 그 task인지 확인한다. 다르면 apply 지시를 다시 실행해 새 위치를 쓴다.
   2. 아래 "테스트 우선"으로 구현한다. 바꾸는 범위는 그 task에 필요한 만큼만 둔다.
   3. 그 동작이 다 구현됐을 때만 그 위치의 `- [ ]`를 `- [x]`로 바꾼다.
   4. `openspec instructions apply --change <변경> --json`을 다시 실행해 진행률이 바뀌었는지 확인하고 다음 task로 간다.
5. 마지막 출력이 `all_done`이면 `lifecycle.completed`를 처리하고 "검증"을 한 뒤 아래 "보고 틀"의 완료로 회신한다. 무엇을 보내고 턴을 끝내는지는 "받은 메시지별 턴 끝" 표를 따른다.

### 멈출 때

아래 중 하나면 멈춘다. 역할 세션에서는 메시지 없이 멈추지 않는다. 오른쪽 메시지를 아래 "보고 틀"의 멈춤 본문으로 보낸 뒤 턴을 끝낸다. 역할 세션 밖에서는 같은 내용을 사용자에게 묻는다.

| 멈춤 조건 | 역할 세션에서 보내는 것 |
|---|---|
| task가 불명확하다 | 맡긴 역할에 `orai send <역할> --kind question --thread change/<이름>` |
| 구현 중 설계 문제를 찾았다 | 계획 수정안을 적어 맡긴 역할에 `--kind question`. 스펙의 동작이나 방향을 바꿔야 하면 리더에게 `--kind decision --thread decision/<주제>`. 승인되면 "계획 수정"부터 한다 |
| 스펙과 tasks 밖의 일이 필요하거나, 맞추려고 동작을 빼거나 줄이거나 미루거나 예외를 두고 싶다 | 늘어난 범위를 적어 맡긴 역할에 `--kind question`. 조용히 흡수하지 않는다 |
| 오류나 막힘(`blocked`, `lifecycleError` 포함) | `orai todo block <받은-ID> '이유와 필요한 것'` |
| 사람이 멈추라고 한다 | 따르고, 받은 todo에 `orai todo block <받은-ID> '멈춘 이유와 진행률'` |

답을 받으면 1번부터 다시 한다.

### lifecycle

apply 출력에 `lifecycle`(`before`, `completed`, `handling`)이나 `lifecycleError`가 있으면 프로젝트가 `openspec/config.yaml`에 선언한 동작이다. 둘 다 없으면 lifecycle 단계를 건너뛴다(OpenSpec 2.2 이하도 같다).

- 처음 읽은 출력의 것만 쓴다. 진행률을 보려고 다시 실행한 출력의 `lifecycle`은 무시한다. `openspec lifecycle actions`로 따로 찾지 않는다.
- `lifecycleError`: `issues`와 `fix`를 알리고 파일을 바꾸기 전에 멈춘다(위 표의 오류).
- `lifecycle.before`: 편집하기 전에 한 번, `handling`대로 처리한다.
- `lifecycle.completed`: task가 모두 끝나 `all_done`일 때 한 번 처리한다. 멈췄거나 `blocked`이면 lifecycle을 처리하지 않는다.
- `mode`: `auto`는 지시대로 바로 한다. `suggest`는 원문이 "제안하고 답을 기다린다"다. 역할 세션에서는 동작의 제목과 설명을 맡긴 역할(없으면 리더)에게 `--kind question`으로 보내고, 답을 받을 때까지 그 동작과 뒤의 동작을 하지 않는다.
- 동작이 하는 일은 그 동작의 `instructions`가 정한다. `completed` 동작이 "받은 메시지별 턴 끝" 표의 메시지와 같은 일(예: 매니저에게 검토 요청)이면 lifecycle을 따르고 한 번만 보낸다.

### 지킬 것

- 끝나거나 막힐 때까지 이어서 한다. 수락이나 중간 보고만 보내고 턴을 끝내지 않는다.
- 시작하기 전에 `contextFiles`를 모두 읽는다. 파일 이름을 짐작하지 않는다.
- 모호한 task는 구현하기 전에 멈추고 묻는다.
- 오류, 막힘, 불명확한 요구에서 멈춘다. 추측하지 않는다.
- 스펙보다 많은 일이 필요하면 늘어난 범위를 알리고 멈춘다. 스펙의 동작을 조용히 줄이거나 미루거나 단순화해 없애지 않는다.
- 그 동작이 다 구현됐을 때만 `[x]`로 바꾼다. 일부만 했거나 미룬 task는 체크하지 않는다.
- task를 끝내면 바로 `sourcePath`·`line`의 체크박스를 바꾼다.
- `context`와 `operationGuidance`를 완료의 근거로 쓰지 않는다. CLI가 정한 `blocked`·`all_done` 판정을 넘기지 않는다.

### 보고 틀

`orai todo`가 첫 줄과 `상태:` 줄을 붙인다. `orai send`로 보내는 question·decision에는 첫 줄 `change: <이름> task: <번호>`를 직접 적는다.

완료(`orai todo done <받은-ID> --file <보고>`)는 이 머리 뒤에 아래 "보고 형식"의 항목을 잇는다.

```
진행: 7/7
이번에 끝낸 task: 1.1, 1.2, 2.1
```

멈춤(`orai todo block`, question, decision):

```
진행: 4/7
문제: <무엇이 막혔고 왜>
선택지: 1. <안> 2. <안> 3. 다른 방법
추천: <번호와 근거>
```

### 테스트 우선

1. 이번에 만족시킬 시나리오를 정한다. 없거나 모호하면 구현하지 않는다.
2. 시나리오마다 테스트를 쓰고 실패하는 것을 본다. 테스트 이름이나 주석에 시나리오 이름을 남긴다.
3. 그 테스트가 통과할 만큼만 구현한 뒤 정리한다.
4. 프로젝트의 전체 검사 명령(AGENTS.md나 `mise tasks`)을 실행한다.

## 검증

`validate`는 형식 검사다. 구현이 맞는지는 따로 확인한다.

1. `openspec validate <변경> --type change --strict`
2. 델타의 시나리오마다 구현 위치와 통과한 테스트를 댄다. REMOVED는 동작이 사라졌는지, RENAMED는 동작이 그대로인지 확인한다.
3. design의 결정과 구현을 대조한다.
4. 전체 검사와 `orai doctor`를 실행한다.

실행하지 않았거나 근거가 없는 확인은 통과로 세지 않는다. 그 칸에는 `미검증(<이유>)`을 적고 이슈로 남긴다. 건너뛴 확인이 하나라도 있으면 보관할 준비가 됐다고 하지 않고, 건너뛴 확인과 이유를 모두 적는다. 검증이 끝나면 "받은 메시지별 턴 끝" 표의 다음 메시지를 보낸다.

## 보관

`openspec archive`로만 한다. 본 스펙에 손으로 합치거나 change 폴더를 `mv`로 옮기지 않는다.

1. 최신 기준 브랜치에서 한다. `openspec instructions archive --change <변경> --json`의 안내를 따른다. 출력에 `lifecycleError`가 있으면 `issues`와 `fix`를 알리고 보관하지 않는다. `lifecycle.before`는 보관하기 전에 한 번, `lifecycle.completed`는 보관이 끝난 뒤 한 번 처리한다(규칙은 구현 절의 "lifecycle"과 같다).
2. MODIFIED 요구마다 `openspec show <변경> --type change --diff`로 현재 본 스펙과 대조한다. 이 변경과 무관한 문장이 되돌아가면 현재 본 스펙을 기준으로 델타를 다시 쓴다.
3. 먼저 `--yes` 없이 `openspec archive <변경> --json`을 실행하고 `status`의 `code`로 정한다.
   - 오류 없음: 보관이 끝났다.
   - `archive_confirmation_required`: task가 모두 끝났고 스펙 갱신 확인만 남았다. `openspec archive <변경> --json --yes`로 다시 실행한다.
   - `archive_tasks_incomplete`: 열린 task를 보여 주고 멈춘다(역할 세션은 맡긴 역할이나 리더에게 `question`으로 알린다). 사용자가 그대로 보관하라고 할 때만 `--yes`를 붙인다.
   - 그 밖: 원인을 고친다.
4. `openspec validate --specs --strict`와 `git diff -- openspec/`로 결과를 확인한다.

- change 여러 개는 하나씩 보관하고, 매번 다음 change에 2번을 다시 한다.
- 보관하지 않고 본 스펙에만 반영(sync)하는 것은 사용자가 요청했을 때만 한다. 델타를 요구 단위로 합치고(델타 파일을 복사하지 않는다) `openspec validate --specs --strict`로 확인한다.

## 하지 않는 것

| 실수 | 올바른 처리 |
|---|---|
| 파일이 있으니 계획이 끝났다고 본다 (`status`는 존재만 본다) | 내용을 읽고 `validate --strict` |
| `validate` 통과를 구현 완료로 보고한다 | 시나리오별 테스트로 검증 |
| MODIFIED에 바뀐 줄만 쓴다 | 요구 블록 전체 |
| 같은 요구를 고친 다른 change 뒤에 그대로 보관한다 | 보관 2번. `validate`는 이 덮어쓰기를 잡지 못한다 |
| 처음부터 `--yes`를 붙이거나, 거부되자 `--no-validate`·`--skip-specs`로 넘긴다 | 원인을 고친다 |
| 구현 중 본 스펙을 먼저 고친다 | change의 델타를 고친다 |
| 검증·테스트 보강·버그를 tasks나 스펙에 적는다 | 이슈로 남기고 "미검증"으로 보고 |
| OpenSpec 스킬을 설치하려고 `init`·`update`를 실행한다 | `orai setup` |

## 보고 형식

| 항목 | 내용 |
|---|---|
| 대상 | 커밋, 변경 이름(OpenSpec) |
| 시나리오별 검증 | 시나리오 → 테스트 이름 → 종류(fixture·fake, 실제 동작) → 결과 |
| 실행한 명령 | 전체 검사 명령과 결과 |
| 검증하지 못한 범위 | 실행하지 않은 시나리오와 그 이유 |

- fixture·fake 통과와 실제 동작을 섞어 쓰지 않는다.
- 실패한 검사를 성공으로 적지 않는다. 테스트를 건너뛰거나 지워서 통과시키지 않는다.

## 역할 사이에서

메시지 명령은 [../SKILL.md](../SKILL.md)에 있다. 누가 무엇을 맡는지는 역할 지침이 정한다. 기본 구성은 리더(스펙과 최종 결정, 기본은 사용자 메일함 `user`), 매니저(배정·검토·검수), 엔지니어(설계·테스트·구현)다.

### 기본 흐름

| 단계 | 누가 | 하는 일과 보내는 것 |
|---|---|---|
| 1. 스펙 | 리더 | change에 구현할 흐름과 기능, 확인할 사항을 시나리오로 정하고 커밋한다. 매니저에게 `orai todo`로 넘긴다 |
| 2. 배정 | 매니저 | 엔지니어에게 `orai todo`로 맡긴다 |
| 3. 수락 | 엔지니어 | 받은 `todo`에 바로 `orai todo accept <ID>`나 `orai todo reject <ID> '이유'`로 회신한다. 수락했으면 같은 턴에 4단계로 이어간다 |
| 4. 설계 검토 | 엔지니어 → 매니저 | change의 design에 기술 설계와 테스트 설계(시나리오마다 어떤 테스트로 확인하는지)를 쓰고, 실패하는 테스트를 커밋한 뒤 `orai review <매니저> <이름>`으로 보낸다. 매니저는 시나리오와 확인 사항이 빠짐없이 테스트되는지 보고 `orai review approve|changes <ID>`로 회신한다 |
| 5. 구현 | 엔지니어 | 검토가 끝난 뒤 끝나거나 막힐 때까지 이어서 구현한다(구현 절). 서로 다른 파일을 건드리는 독립된 task는 서브에이전트에 나눠 맡기고, 결과는 직접 읽고 전체 검사로 확인한다 |
| 6. 완료 | 엔지니어 | 받은 `todo`에 `orai todo done <ID> --file <보고>`로 보고 형식의 완료를 회신한다 |
| 7. 검수 | 매니저 | 시나리오와 확인 사항마다 구현과 테스트를 대조한다. 빠진 것은 `orai todo`로 다시 맡긴다(같은 thread로 간다) |
| 8. 병합·보관 | 매니저 | 검수가 끝난 브랜치를 기준 브랜치에 병합하고 change를 보관한 뒤, 리더에게 결과를 회신한다(리더가 맡긴 todo에는 `orai todo done`) |

- **상의와 결정**: 미리 정하지 못한 방향은 엔지니어와 매니저가 `question`으로 상의해 정한다. 둘이 충돌하거나, 상위 지침·방향을 바꾸거나, 스펙을 바꿔야 하는 것은 리더에게 `--kind decision --thread decision/<주제>`로 올린다. 본문에는 질문, 선택지, 추천과 근거를 적는다. 답을 받기 전에는 그 부분을 구현하지 않는다.
- **요청은 닫고 넘어간다**: 단계마다 받은 요청에는 닫는 답(질문은 `reply`, todo는 `todo done|reject`, 검토는 `review approve|changes`)을 보내고, 턴을 끝내기 전에 `orai inbox --open`과 `--open --sent`를 본다. 표와 규칙은 [../SKILL.md](../SKILL.md)의 "요청 닫기"에 있다.
- **리더가 사용자일 때**: 역할 세션에서 `orai send user …`로 보낸다. 사용자는 `orai inbox --as user`로 받고 `orai reply <ID> --as user`로 답한다.

### 받은 메시지별 턴 끝

받은 메시지마다 이 턴에 할 일을 끝내고 마지막 칸의 메시지를 보낸 뒤에 턴을 끝낸다. 보내기 전에 막히면 구현 절의 "멈출 때"대로 메시지를 보낸 뒤 끝낸다. 마지막 칸을 보냈으면 답을 기다리며 턴을 쓰지 않는다. 답은 오라이가 알린다.

| 역할 | 받은 메시지 | 이 턴에 할 일 | 보낸 뒤 턴을 끝낼 메시지 |
|---|---|---|---|
| 매니저 | 리더의 todo(change) | 수락하고 change 계획을 읽는다. 시나리오나 확인 사항이 빠졌으면 리더에게 묻는다 | 엔지니어에게 `orai todo <엔지니어> <이름>:<번호>` (리더의 todo는 8단계에서 닫는다) |
| 엔지니어 | 매니저의 todo | 수락하고 원문을 읽은 뒤 design에 기술·테스트 설계를 쓰고 실패하는 테스트를 커밋한다 | `orai review <매니저> <이름>` |
| 매니저 | 검토 요청(설계) | 시나리오와 확인 사항마다 테스트가 있는지 대조한다 | `orai review approve <ID>` 또는 `orai review changes <ID> '고칠 것'` |
| 엔지니어 | 검토 승인 | 구현을 끝나거나 막힐 때까지 하고 검증한다 | `orai todo done <받은-ID> --file <보고>` (막히면 "멈출 때"의 메시지) |
| 엔지니어 | 수정 요청 | 고치고 커밋한다 | `orai review <매니저> <이름> --again <판정-ID>` |
| 매니저 | 완료 회신 | 시나리오와 확인 사항마다 검수한다. 다 됐으면 병합하고 보관한다 | 빠진 것은 엔지니어에게 `orai todo`, 다 됐으면 리더의 todo에 `orai todo done <ID> --file <보고>` |
| 누구나 | 질문(`question`) | 답을 찾는다 | `orai reply <ID> '답'` |
| 맡긴 쪽 | 막힘·질문·결정 요청 | 필요한 것을 주거나 정한다. 혼자 정할 수 없으면 리더에게 올린다 | `orai reply <ID>` 또는 리더에게 `--kind decision` |
| 맡긴 쪽 | 반려 회신 | 이유를 읽고 범위를 고치거나 다른 역할을 찾는다. 혼자 정할 수 없으면 리더에게 올린다 | 다시 `orai todo` 또는 리더에게 `--kind decision` |
| 맡은 쪽 | 질문·막힘·결정 요청의 답 | 멈췄던 단계를 이어서 끝낸다 | 그 단계의 마지막 칸 메시지 |
| 맡긴 쪽 | 수락 회신 | 할 일이 없다 | 없음 |

세션을 다시 열었거나 어디까지 했는지 모를 때는 `orai inbox --open`, `orai todo list`, `openspec list --json`으로 지금 위치를 보고 이 표의 다음 단계를 정한다. 역할 지침의 권한 안이면 묻지 않고 바로 한다.

### 메시지 형식

`orai todo`와 `orai review`가 아래 형식(kind, thread, 첫 줄, `상태:`·`판정:` 줄)을 쓴다. 본문에는 내용만 적는다. `orai send --kind ...`로 직접 보낼 때도 같은 형식을 지킨다.

- **thread**: change에 관한 메시지는 `change/<이름>` thread로 주고받는다. change 없이 맡기는 일은 `todo/<짧은 이름>`이다. `reply`는 원본의 thread를 따라간다.
- **첫 줄**: 맡길 때와 답할 때 본문 첫 줄에 `change: <이름> task: 1.2`처럼 적는다. 번호는 `tasks.md`에 적힌 것이다. `openspec instructions apply`가 주는 순서 id(1, 2, 3)를 쓰지 않는다. change가 없으면 `todo: <짧은 이름>`이고 둘째 줄부터 완료 조건을 적는다.
- **상태**: `todo`에 대한 회신은 첫 줄 다음 줄에 `상태: 수락`, `상태: 반려`, `상태: 막힘`, `상태: 완료` 중 하나를 적는다. 회신의 kind는 `status`다. 수락 회신은 알림이 가지 않고, 맡긴 쪽이 다음에 알림을 받을 때 함께 실린다. 맡긴 쪽은 수락을 기다리며 턴을 쓰지 않는다. 받은 쪽은 수락만 보내고 턴을 끝내지 않는다(아무도 다시 깨우지 않는다). 내가 받고 보낸 todo의 마지막 상태는 `orai todo list`로 본다.
- **판정**: 검토 요청의 첫 줄은 `change: <이름> commit: <SHA>`이고, 회신은 둘째 줄에 `판정: 승인` 또는 `판정: 수정 요청`을 적는다. 고친 뒤 다시 요청할 때는 `orai review <매니저> <이름> --again <판정-ID>`로 보낸다.
- **순서**: change 안에서는 task 순서를 따른다. change 사이의 선후는 `.openspec.yaml`의 `x-after`에 목록(`[<선행 change>]`)으로 적고, 선행 change가 보관된 뒤에 맡긴다. OpenSpec은 이 값을 강제하지 않으므로 맡기기 전에 `openspec list`로 확인한다.

| 때 | 보내는 것 |
|---|---|
| 작업을 맡길 때 | `orai todo <역할> <이름>:<번호> '만족시킬 시나리오'`. 본문에는 시나리오만 적는다. change가 없으면 `orai todo <역할> --name <짧은 이름> '완료 조건'`. 상대 worktree에서 읽을 수 있게 계획이 커밋돼 있는지 먼저 확인한다 |
| 넘겨받았을 때 | `orai inbox <ID>`로 받고 변경의 원문을 읽은 뒤 수락이나 반려를 회신한다. 수락했으면 같은 턴에 "받은 메시지별 턴 끝" 표의 다음 단계로 이어간다. 지난 맥락은 `orai search '<이름>' --in mail`로 찾되, thread가 `change/<이름>`인 메시지만 그 작업으로 본다(검색은 이름을 낱말로 나눠 다른 change도 낸다) |
| 기준이 모호할 때 | 구현 전에 `orai send <역할> --kind question --thread change/<이름>` |
| 막혔을 때 | `orai todo block <받은-ID> '필요한 것'` |
| 검토·검수를 받을 때 | 커밋한 뒤 `orai review <역할> <이름>` |
| 혼자 정할 수 없을 때 | `orai send <리더> --kind decision --thread decision/<주제>` |
| 끝났을 때 | `orai todo done <받은-ID> --file <보고>`. 보고는 위 형식으로 쓴다 |
