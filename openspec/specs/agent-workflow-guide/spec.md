# agent-workflow-guide Specification

## Purpose

setup이 생성하고 최신으로 유지하는 안내가 어느 역할에게나 같은 스펙·테스트 우선 순서, 리더·매니저·엔지니어의 기본 흐름, 메시지 형식과 보고 형식을 주되, 승인과 완료 기준은 프로젝트 규칙에 남긴다.

## Requirements

### Requirement: 스킬이 작업 순서 참조 문서를 갖는다
`orai setup`은 Orai 스킬에 `references/workflow.md`를 생성해야 한다(SHALL). 문서는 시나리오 확인, 실패 테스트 먼저, 최소 구현, 전체 검사, 스펙과 맞추기, 보고 순서를 담고, 승인권자와 완료 기준은 프로젝트 규칙과 역할 지침에 맡긴다.

#### Scenario: setup 뒤 참조 문서
- **WHEN** `orai setup --no-tools`를 실행한다
- **THEN** `.agents/skills/orai/references/workflow.md`가 생기고 `SKILL.md` 목차와 AGENTS 블록이 그 문서를 가리킨다

### Requirement: 보고는 검증 종류를 나눈다
안내의 보고 형식은 시나리오별로 테스트 이름과 종류(fixture·fake, 실제 동작)를 나누고, 실행한 명령과 결과, 검증하지 못한 범위를 따로 적게 해야 한다(SHALL).

#### Scenario: 보고 형식 표
- **WHEN** 생성된 `workflow.md`를 읽는다
- **THEN** "시나리오별 검증", "실행한 명령", "검증하지 못한 범위" 항목이 있다

### Requirement: 역할 사이 인계는 변경 이름으로 한다
안내는 작업을 맡길 때 `orai todo <역할> <이름>:<tasks.md의 번호>`로 보내게 하고(명령이 kind `todo`, thread `change/<이름>`, 첫 줄 `change: <이름> task: <번호>`를 쓴다), 본문에는 만족시킬 시나리오만 적고 스펙 내용을 옮겨 쓰지 않게 해야 한다(SHALL). 답장은 같은 첫 줄로 시작하게 하고, 메일 검색 결과는 thread가 `change/<이름>`인 메시지만 그 작업으로 보게 해야 한다(MUST).

#### Scenario: todo 인계 지침
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절을 읽는다
- **THEN** `orai todo <역할> <이름>:<번호>`로 맡기고 본문에 시나리오만 적으라는 지침이 있다
- **AND** `change/<이름>` thread, 첫 줄 형식, `openspec instructions apply`의 순서 id를 쓰지 말라는 지침이 있다

#### Scenario: 지난 맥락 찾기
- **WHEN** 생성된 `workflow.md`에서 지난 맥락을 찾는 방법을 읽는다
- **THEN** thread가 `change/<이름>`인 메시지만 그 작업으로 보라는 지침이 있다

### Requirement: 옮겨 온 내용의 고지를 함께 배포한다
`orai setup`은 OpenSpec에서 옮겨 온 내용의 저작권과 MIT 허가 문구를 Orai 스킬과 함께 생성해야 한다(SHALL).

#### Scenario: setup 뒤 고지
- **WHEN** `orai setup --no-tools`를 실행한다
- **THEN** `.agents/skills/orai/references/openspec-license.txt`에 저작권자와 MIT 허가 문구가 있다

### Requirement: change 사이의 순서를 적는다
안내는 change 사이의 선후를 `.openspec.yaml`의 `x-after`에 적고, 선행 change가 보관된 뒤에 맡기게 해야 한다(SHALL). Orai와 OpenSpec은 이 순서를 강제하지 않는다.

#### Scenario: 선행 change
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절을 읽는다
- **THEN** `x-after`와 보관된 뒤에 맡긴다는 규칙이 있다

### Requirement: 맡길 권한은 역할 지침에 둔다
change를 누가 맡기는지는 Orai 스킬이 아니라 생성되는 역할 지침 템플릿에 적어야 한다(SHALL).

#### Scenario: 역할 지침
- **WHEN** manager, engineer, 일반 역할의 지침 템플릿을 읽는다
- **THEN** 각각 change를 맡기는지, 누구에게서 받는지, 또는 프로젝트가 정할 자리가 있다

### Requirement: 기획, 설계, 검증의 기록 위치를 나눈다
안내는 스펙에 요구와 동작 계약만, change에 설계·기술 결정과 구현 단계만 적고, 실검증·재검증·테스트 보강·버그는 프로젝트의 이슈 트래커에 두게 해야 한다(SHALL). 생성되는 OpenSpec 시작 규칙은 검증과 테스트를 tasks의 항목으로 요구하지 않아야 한다(MUST).

#### Scenario: 작업 흐름과 AGENTS 블록
- **WHEN** 생성된 `workflow.md`와 AGENTS 블록을 읽는다
- **THEN** 스펙, change, 이슈 트래커에 각각 무엇을 적는지 나와 있다

#### Scenario: 새 프로젝트의 시작 규칙
- **WHEN** 생성된 `openspec/config.yaml`의 tasks 규칙을 읽는다
- **THEN** 설계와 구현 단계만 적고 검증은 이슈로 보내라는 규칙이 있다

### Requirement: 낡은 생성 파일을 알린다
`orai doctor`는 AGENTS 블록, 스킬 파일, 역할 지침의 Orai 블록이 없거나 실행 중인 Orai가 생성할 내용과 다르면 degraded와 `orai setup`을 알려야 한다(SHALL). doctor는 파일을 고치지 않아야 한다(MUST).

#### Scenario: Orai를 올린 뒤
- **GIVEN** 이전 버전이 만든 스킬 파일이 있다
- **WHEN** 새 버전으로 `orai doctor`를 실행한다
- **THEN** 낡은 파일과 `orai setup`이 나오고 파일은 그대로다

#### Scenario: 최신
- **GIVEN** 방금 `orai setup`을 실행했다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 그 항목이 healthy다

### Requirement: 역할 지침의 Orai 블록만 갱신한다
`orai setup`은 역할 지침의 Orai 관리 블록을 만들거나 최신 내용으로 바꾸고, 블록 밖의 내용은 바꾸지 않아야 한다(SHALL). 블록 표식이 깨졌거나 중복되면 그 파일을 고치지 않고 충돌로 알려야 한다(MUST).

#### Scenario: 블록이 없는 기존 지침
- **GIVEN** 블록 없는 역할 지침이 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** 기존 내용은 그대로이고 끝에 블록이 더해지며 백업이 남는다

#### Scenario: 블록이 낡았다
- **GIVEN** 이전 버전의 블록과 프로젝트가 쓴 책임 절이 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** 블록만 바뀌고 책임 절은 그대로다

### Requirement: 기본 역할 흐름을 안내한다
안내는 리더, 매니저, 엔지니어의 기본 흐름을 정해야 한다(SHALL). 리더는 change에 흐름·기능·확인할 사항을 정하고, 매니저는 엔지니어에게 `orai todo`로 배정한다. 엔지니어는 기술 설계와 테스트 설계, 실패하는 테스트를 커밋해 `orai review`로 매니저에게 검토받은 뒤 구현하고, 독립된 task는 서브에이전트에 나눠 맡길 수 있다. 매니저는 완료 회신을 시나리오와 확인 사항마다 검수하고, 검수가 끝나면 직접 병합하고 보관한 뒤 리더에게 회신한다.

#### Scenario: 기본 흐름
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절을 읽는다
- **THEN** 리더·매니저·엔지니어의 단계, `orai review` 검토, 서브에이전트, 검수가 있다

#### Scenario: 병합·보관
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절과 manager 지침을 읽는다
- **THEN** 매니저가 병합하고 보관하는 단계가 있고, 리더에게 병합을 넘기는 지시가 없다

### Requirement: todo는 정해진 순서로 주고받는다
안내는 받은 쪽이 받은 뒤 바로 수락이나 반려를, 막히면 막힘을, 끝나면 보고 형식의 완료를 회신하게 해야 한다(SHALL). 회신은 첫 줄 다음에 `상태: 수락|반려|막힘|완료` 중 하나를 적는다(MUST).

#### Scenario: todo 흐름 지침
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절을 읽는다
- **THEN** 네 가지 `상태:` 줄과 언제 보내는지가 있다

### Requirement: change 없는 todo도 thread로 묶는다
안내는 change 없이 맡기는 todo를 `todo/<짧은 이름>` thread로 보내고 첫 줄에 `todo: <짧은 이름>`, 둘째 줄부터 완료 조건을 적게 해야 한다(SHALL).

#### Scenario: change 없는 todo
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절을 읽는다
- **THEN** `todo/<짧은 이름>` thread와 `todo: <짧은 이름>` 첫 줄이 있다

### Requirement: 정하기 어려운 것은 리더에게 decision으로 올린다
안내는 매니저와 엔지니어가 정하지 못하거나 충돌하거나 상위 방향·스펙을 바꿔야 하는 것을 리더에게 `--kind decision --thread decision/<주제>`로, 질문·선택지·추천과 근거를 담아 보내게 해야 한다(SHALL). 답을 받기 전에는 그 부분을 구현하지 않게 해야 한다(MUST).

#### Scenario: 의사결정 요청
- **WHEN** 생성된 `workflow.md`와 `SKILL.md`를 읽는다
- **THEN** `decision` kind, `decision/<주제>` thread, 선택지와 추천을 적으라는 지침이 있다

### Requirement: 리더는 기본으로 사용자다
`manager-engineer` 프리셋은 리더 자리를 사용자 메일함 `user`로 두고, `--preset manager-engineer:leader=<역할>`이면 그 이름으로 두어야 한다(SHALL). 그 역할은 따로 선언한다. 리더 이름은 프리셋의 다른 역할과 같을 수 없다(MUST). setup은 그 값을 `orai.toml`의 `leader`에 적고, `leader`가 있으면 모든 역할 지침의 Orai 블록에 리더 줄을 두어 `orai setup`마다 그 값으로 갱신해야 한다(SHALL). `leader`가 없으면 블록에 리더 줄을 넣지 않는다.

#### Scenario: 리더는 기본으로 사용자다
- **WHEN** `orai setup --preset manager-engineer`를 실행한다
- **THEN** `orai.toml`의 `leader`가 `user`이고 manager 지침 블록의 리더가 `user`다

#### Scenario: 리더를 역할로 바꾼다
- **GIVEN** `lead` 역할을 따로 선언한다
- **WHEN** `orai setup --preset manager-engineer:leader=lead`를 실행한다
- **THEN** manager 지침 블록의 리더가 `lead`다

#### Scenario: 리더를 바꾼다
- **GIVEN** `leader = "lead"`로 만든 프로젝트에서 `orai.toml`의 `leader`를 `user`로 고쳤다
- **WHEN** `orai setup`을 실행한다
- **THEN** 역할 지침 블록의 리더가 `user`이고 블록 밖 내용은 그대로다

#### Scenario: leader가 없는 기존 프로젝트
- **GIVEN** 0.8로 만든 manager 지침이 있고 `orai.toml`에 `leader`가 없다
- **WHEN** `orai setup`을 실행한다
- **THEN** 블록에 리더 줄이 생기지 않는다

### Requirement: 겹치는 외부 지침을 알린다
`orai doctor`와 `orai setup`의 진단은 프로젝트와 사용자 폴더에서 Orai의 안내와 겹치는 다른 도구의 지침(CodeGraph 지시 블록, CodeGraph를 부르는 UserPromptSubmit 훅, AMQ 스킬)을 찾아 위치와 지우는 방법을 알려야 한다(SHALL). OpenSpec 스킬은 OpenSpec의 것이므로 겹침으로 알리지 않아야 한다(MUST NOT). 그 파일은 대화형 `orai setup`에서 사용자가 항목별로 고르고 진행을 확인했을 때, 또는 `orai setup --apply`로 이름 붙여 골랐을 때만 백업한 뒤 바꿔야 한다(MUST). doctor와 `--apply` 없는 비대화형 setup은 바꾸지 않는다. doctor의 안내는 터미널에서 `orai setup`을 실행하면 정리할 수 있다고 알려야 한다(SHALL).

#### Scenario: 전역 CodeGraph 블록
- **GIVEN** `~/.claude/CLAUDE.md`에 `<!-- CODEGRAPH_START -->` 블록이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `guidance.overlap`이 그 파일과 지우는 방법, 대화형 `orai setup`을 알리고 파일은 그대로다

#### Scenario: OpenSpec 스킬
- **GIVEN** `~/.claude/skills/openspec-propose`가 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `guidance.overlap`에 그 폴더가 없다

#### Scenario: 비대화형 setup
- **GIVEN** `~/.claude/skills/amq-cli`가 있다
- **WHEN** 터미널이 아닌 곳에서 `--apply` 없이 `orai setup`을 실행한다
- **THEN** 그 폴더는 그대로다

### Requirement: 역할 지침은 저장소로 공유한다
`orai setup`은 공유 설정(`orai.toml`)에 선언된 역할의 지침을 git에서 빼지 않아야 하고(MUST), 이 컴퓨터의 설정(`orai.local.toml`)에만 선언된 역할의 지침은 저장소의 로컬 exclude로 빼야 한다(SHALL). 추적되지 않은 공유 역할 지침이 있으면 경로와 커밋 방법을 알리되 커밋하지 않아야 한다(MUST).

#### Scenario: 새 프로젝트
- **GIVEN** `orai.toml`에 역할 `engineer`가 선언된 git 저장소
- **WHEN** `orai setup`을 실행한다
- **THEN** `.agents/roles/engineer.md`가 git에서 무시되지 않고, setup 출력이 그 경로를 커밋하라고 알린다

#### Scenario: 이 컴퓨터에만 있는 역할
- **GIVEN** `orai.local.toml`에만 역할 `scratch`가 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** `.agents/roles/scratch.md`는 `.git/info/exclude`의 Orai 블록으로 무시되고 `.agents/.gitignore`에는 없다

#### Scenario: 0.9로 만든 프로젝트
- **GIVEN** `.agents/.gitignore` 블록에 `/roles/`가 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** 블록이 비고 블록 밖의 내용은 그대로다

### Requirement: 받은 메시지마다 턴을 끝낼 지점을 안내한다
안내는 역할과 받은 메시지마다 그 턴에 어디까지 하고 어떤 메시지를 보낸 뒤 턴을 끝내는지 표로 정해야 한다(SHALL). 표는 적어도 매니저가 리더의 todo를, 엔지니어가 todo를, 매니저가 검토 요청을, 엔지니어가 검토 승인과 수정 요청을, 매니저가 완료 회신을 받은 경우를 담는다. 받은 todo를 수락한 엔지니어는 같은 턴에 설계와 실패하는 테스트를 커밋하고 검토 요청을 보낸 뒤에 턴을 끝내야 한다(MUST). 산출물 하나를 만들고 멈추는 방식은 역할 세션에서 쓰지 않는다고 적어야 한다(MUST).

#### Scenario: 받은 메시지별 턴 끝 표
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절을 읽는다
- **THEN** 역할, 받은 메시지, 이 턴에 할 일, 보낸 뒤 턴을 끝낼 메시지 칸이 있는 표가 있다
- **AND** 엔지니어가 todo를 받은 줄은 수락, 설계와 실패하는 테스트 커밋, `orai review`를 한 턴에 담는다

#### Scenario: 한 단계씩 멈추지 않는다
- **WHEN** 생성된 `workflow.md`를 읽는다
- **THEN** 산출물 하나를 만들고 멈추는 방식을 역할 세션에서 쓰지 않는다는 지침이 있다

### Requirement: 구현은 끝나거나 막힐 때까지 이어간다
안내의 구현 절은 남은 task를 끝나거나 막힐 때까지 이어서 구현하게 해야 한다(SHALL). task마다 체크 위치 확인, 테스트 우선 구현, 체크, `openspec instructions apply` 재실행으로 진행률 확인을 반복한다. 멈춤 조건은 불명확한 task, 구현 중 발견한 설계 문제, 스펙과 tasks 밖의 범위(동작을 줄이거나 미루거나 예외를 두고 싶을 때 포함), 오류나 막힘, 사람의 중단 다섯 가지이고, 역할 세션에서는 각 조건에 보낼 메시지(question, decision, `orai todo block`)를 정해 메시지 없이 멈추지 않게 해야 한다(MUST). 구현 절은 지킬 것 목록과 완료·멈춤 보고 틀을 담는다.

#### Scenario: 구현 반복
- **WHEN** 생성된 `workflow.md`의 구현 절을 읽는다
- **THEN** "끝나거나 막힐 때까지" 이어서 하라는 지시와 task마다 apply 지시를 다시 실행해 진행률을 확인하는 단계가 있다

#### Scenario: 멈춤 조건과 메시지
- **WHEN** 생성된 `workflow.md`의 구현 절을 읽는다
- **THEN** 다섯 가지 멈춤 조건마다 역할 세션에서 보낼 메시지가 있고, 메시지 없이 멈추지 말라는 지시가 있다

#### Scenario: 지킬 것과 보고 틀
- **WHEN** 생성된 `workflow.md`의 구현 절을 읽는다
- **THEN** 스펙의 동작을 조용히 줄이거나 미루지 말라는 것과 다 구현된 task만 체크하라는 것이 지킬 것에 있고, 완료 보고 틀과 멈춤 보고 틀(선택지와 추천)이 있다

### Requirement: 역할 세션의 제안은 다음 역할에게 보낸 뒤 멈춘다
안내의 제안 절은 계획 산출물만 쓰고 구현하지 않게 해야 한다(SHALL). 역할 세션에서는 검증을 통과한 계획을 다음 역할에게 `orai todo`로 보내거나 승인이 필요하면 리더에게 `decision`으로 보낸 뒤 멈추고, 그 메시지에 대한 승인 회신을 구현의 시작 신호로 삼아야 한다(MUST). 역할 세션 밖에서는 계획을 보여 준 뒤 멈춘다.

#### Scenario: 제안 끝
- **WHEN** 생성된 `workflow.md`의 제안 절을 읽는다
- **THEN** 역할 세션에서 `orai todo`나 `decision`을 보낸 뒤 멈추라는 지시가 있고, 보내지 않고 멈추는 지시만 있지 않다

### Requirement: 턴을 끝내기 전에 받은 요청마다 다음 메시지를 확인한다
안내는 역할이 턴을 끝내기 전에 `orai inbox --open`으로 받은 요청마다 다음 메시지(검토 요청, 완료, 반려, 막힘, 질문, 결정 요청)를 보냈는지 확인하게 해야 한다(SHALL). 수락은 요청을 닫지도 상대를 깨우지도 않으므로 수락 회신만 보내고 턴을 끝내지 않게 해야 한다(MUST). 세션을 다시 열었거나 어디까지 했는지 모를 때는 열린 요청과 진행 중인 change로 위치를 보고 역할 지침의 권한 안이면 다음 단계를 바로 하게 한다.

#### Scenario: 스킬의 요청 닫기
- **WHEN** 생성된 `SKILL.md`의 "요청 닫기" 절을 읽는다
- **THEN** 턴을 끝내기 전에 받은 요청마다 다음 메시지를 보냈는지 `orai inbox --open`으로 확인하라는 지시와, 수락만 보내고 턴을 끝내지 말라는 지시가 있다

#### Scenario: 역할 지침 블록
- **WHEN** `orai setup`이 쓴 역할 지침의 Orai 블록을 읽는다
- **THEN** 받은 메시지별 턴 끝 표를 따르라는 지시와 수락만 보내고 턴을 끝내지 말라는 지시가 있다

### Requirement: OpenSpec lifecycle 동작을 따른다
안내는 `openspec instructions apply|archive --json` 출력에 `lifecycle`이 있으면 `handling`대로 따르게 해야 한다(SHALL). `before`는 파일을 바꾸기 전에 한 번, `completed`는 구현이 모두 끝났을 때(`all_done`)나 보관이 끝난 뒤 한 번 처리하고, 멈췄거나 `blocked`일 때는 처리하지 않는다(MUST). lifecycle은 처음 읽은 출력에서만 가져오고 진행률을 보려고 다시 실행한 출력의 것은 무시한다. `lifecycleError`가 있으면 파일을 바꾸기 전에 멈추고 알린다. `completed` 동작이 받은 메시지별 표의 다음 메시지와 같은 일이면 한 번만 보낸다.

#### Scenario: lifecycle 규칙
- **WHEN** 생성된 `workflow.md`의 구현 절과 보관 절을 읽는다
- **THEN** `lifecycle.before`를 편집 전에 한 번, `lifecycle.completed`를 끝났을 때 한 번 처리하고 멈춤·`blocked`에서는 처리하지 말라는 지시와 `lifecycleError`에서 멈추라는 지시가 있다

#### Scenario: lifecycle이 없는 OpenSpec
- **WHEN** 출력에 `lifecycle`과 `lifecycleError`가 모두 없다
- **THEN** 안내는 lifecycle 단계를 모두 건너뛰라고 한다

### Requirement: 실행하지 않은 확인은 통과로 세지 않는다
안내의 검증 절은 실행하지 않았거나 근거가 없는 확인을 통과로 세지 않고 `미검증(<이유>)`으로 적게 해야 한다(SHALL). 건너뛴 확인이 있으면 보관할 준비가 됐다고 보고하지 않는다(MUST).

#### Scenario: 건너뛴 확인
- **WHEN** 생성된 `workflow.md`의 검증 절을 읽는다
- **THEN** 건너뛴 확인을 통과로 세지 말고 `미검증(<이유>)`으로 적으라는 지시가 있다

### Requirement: Orai 스킬은 OpenSpec 단계 요청을 가로채지 않는다
Orai 스킬은 다른 스킬 없이 OpenSpec의 탐색, 제안, 계획 수정, 구현, 검증, 보관을 수행할 명령과 금지를 담아야 한다(SHALL). Orai 스킬의 description은 OpenSpec과 그 단계 이름을 담지 않아야 한다(MUST): OpenSpec 단계 요청은 OpenSpec 스킬이 받는다. 역할 지침의 Orai 블록은 어떤 스킬이 사용자에게 묻고 기다리라고 해도 역할 세션에서는 Orai 메시지(`question`, `decision`)로 보내고 기다리지 않는다고 알려야 한다(SHALL).

#### Scenario: 단계 요청은 OpenSpec 스킬로 간다
- **WHEN** 생성된 `SKILL.md`의 description을 읽는다
- **THEN** OpenSpec, propose, apply, verify, sync, archive가 없다

#### Scenario: 묻기는 메시지로
- **WHEN** `orai setup`이 쓴 역할 지침의 Orai 블록을 읽는다
- **THEN** 스킬이 묻고 기다리라고 해도 묻지 않고 Orai 메시지로 보낸다는 줄이 있다

#### Scenario: 단계별 절
- **WHEN** 생성된 `workflow.md`를 읽는다
- **THEN** 탐색, 제안, 계획 수정, 구현, 검증, 보관 절이 있고 `openspec-*` 스킬을 읽으라는 지시가 없다

#### Scenario: 안전한 보관
- **WHEN** 생성된 `workflow.md`의 보관 절을 읽는다
- **THEN** 현재 스펙과의 diff 확인과 `--yes` 없는 첫 실행이 `--yes` 실행보다 앞에 있다
