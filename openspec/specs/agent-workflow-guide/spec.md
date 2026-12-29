# agent-workflow-guide Specification

## Purpose

setup이 생성하고 최신으로 유지하는 안내가 어느 역할에게나 같은 스펙·테스트 우선 순서, 리더·매니저·엔지니어의 예시 흐름, 메시지 형식과 보고 형식을 주되, 승인과 완료 기준은 프로젝트 규칙에 남긴다.

## Requirements

### Requirement: 보고는 검증 종류를 나눈다
안내의 보고 형식은 시나리오별로 테스트 이름과 종류(fixture·fake, 실제 동작)를 나누고, 실행한 명령과 결과, 검증하지 못한 범위를 따로 적게 해야 한다(SHALL).

#### Scenario: 보고 형식 표
- **WHEN** 생성된 `references/roles.md`를 읽는다
- **THEN** "시나리오별 검증", "실행한 명령", "검증하지 못한 범위" 항목이 있다

### Requirement: 역할 사이 인계는 변경 이름으로 한다
안내는 작업을 맡길 때 `orai todo <역할> <change>:<tasks.md의 번호>`로 보내게 하고(명령이 kind `todo`, thread `change/<이름>`, 첫 줄 `change: <이름> task: <번호>`를 쓴다), 본문에는 만족시킬 시나리오를 적게 해야 한다(SHALL). 메일 검색 결과는 thread가 `change/<이름>`인 메시지만 그 작업으로 보게 하고, `openspec instructions apply`의 순서 id를 번호로 쓰지 않게 해야 한다(MUST).

#### Scenario: todo 인계 지침
- **WHEN** 생성된 `SKILL.md`의 "보내기"와 `references/messages.md`를 읽는다
- **THEN** `orai todo <역할> <change>:<번호>`와 시나리오를 적으라는 지침, `change/<이름>` thread, 첫 줄 형식, 순서 id를 쓰지 말라는 지침이 있다

#### Scenario: 지난 맥락 찾기
- **WHEN** 생성된 `references/messages.md`를 읽는다
- **THEN** thread가 `change/<이름>`인 메시지만 그 작업으로 보라는 지침이 있다

### Requirement: change 사이의 순서를 적는다
안내는 change 사이의 선후를 `.openspec.yaml`의 `x-after`에 적고, 선행 change가 보관된 뒤에 맡기게 해야 한다(SHALL). Orai와 OpenSpec은 이 순서를 강제하지 않는다.

#### Scenario: 선행 change
- **WHEN** 생성된 `references/messages.md`를 읽는다
- **THEN** `x-after`와 보관된 뒤에 맡긴다는 규칙이 있다

### Requirement: 맡길 권한은 역할 지침에 둔다
change를 누가 맡기는지는 Orai 스킬이 아니라 프로젝트의 역할 지침에 적어야 한다(SHALL). 프리셋 예시 지침은 그 자리를 보여 준다.

#### Scenario: 역할 지침
- **WHEN** manager, engineer 예시 지침 템플릿을 읽는다
- **THEN** 각각 change를 맡기는지, 누구에게서 받는지가 있다

### Requirement: 기획, 설계, 검증의 기록 위치를 나눈다
안내는 스펙에 요구와 동작 계약만, change에 설계·기술 결정과 구현 단계만 적고, 실검증·재검증·테스트 보강·버그는 프로젝트의 이슈 트래커에 두게 해야 한다(SHALL). 생성되는 OpenSpec 시작 규칙은 검증과 테스트를 tasks의 항목으로 요구하지 않아야 한다(MUST).

#### Scenario: 작업 흐름과 AGENTS 블록
- **WHEN** 생성된 `references/roles.md`와 AGENTS 블록을 읽는다
- **THEN** 스펙, change, 이슈 트래커에 각각 무엇을 적는지 나와 있다

#### Scenario: 새 프로젝트의 시작 규칙
- **WHEN** 생성된 `openspec/config.yaml`의 tasks 규칙을 읽는다
- **THEN** 설계와 구현 단계만 적고 검증은 이슈로 보내라는 규칙이 있다

### Requirement: 낡은 생성 파일을 알린다
`orai doctor`는 AGENTS 블록과 스킬 파일이 없거나 실행 중인 Orai가 생성할 내용과 다르거나, 역할 지침에 이전 버전의 Orai 블록이 남아 있으면 degraded와 `orai setup`을 알려야 한다(SHALL). doctor는 파일을 고치지 않아야 한다(MUST).

#### Scenario: Orai를 올린 뒤
- **GIVEN** 이전 버전이 만든 스킬 파일이 있다
- **WHEN** 새 버전으로 `orai doctor`를 실행한다
- **THEN** 낡은 파일과 `orai setup`이 나오고 파일은 그대로다

#### Scenario: 최신
- **GIVEN** 방금 `orai setup`을 실행했다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 그 항목이 healthy다

### Requirement: 기본 역할 흐름을 안내한다
안내는 리더, 매니저, 엔지니어의 예시 흐름을 정해야 한다(SHALL). 역할 구성이 다르면 역할 지침을 따른다고 적는다. 리더는 change에 흐름·기능·확인할 사항을 정하고, 매니저는 엔지니어에게 `orai todo`로 배정한다. 엔지니어는 기술 설계와 테스트 설계, 실패하는 테스트를 커밋해 `orai review`로 매니저에게 검토받은 뒤 구현하고, 독립된 task는 서브에이전트에 나눠 맡길 수 있다. 매니저는 완료 회신을 시나리오와 확인 사항마다 검수하고, 검수가 끝나면 직접 병합하고 보관한 뒤 리더에게 회신한다.

#### Scenario: 예시 흐름
- **WHEN** 생성된 `references/roles.md`의 "예시 흐름" 절을 읽는다
- **THEN** 리더·매니저·엔지니어의 단계, `orai review` 검토, 서브에이전트, 검수가 있다

#### Scenario: 병합·보관
- **WHEN** 생성된 `references/roles.md`와 manager 지침을 읽는다
- **THEN** 매니저가 병합하고 보관하는 단계가 있고, 리더에게 병합을 넘기는 지시가 없다

### Requirement: todo는 정해진 순서로 주고받는다
안내는 받은 쪽이 막히면 막힘을, 끝나면 보고 형식의 완료를, 맡을 수 없으면 반려를 회신하게 해야 한다(SHALL). 수락 회신은 선택이고, 첫 진행 메시지가 수락을 겸한다고 알려야 한다(SHALL). 회신은 첫 줄 다음에 `상태: 수락|반려|막힘|완료` 중 하나를 적는다(MUST).

#### Scenario: todo 흐름 지침
- **WHEN** 생성된 `references/messages.md`를 읽는다
- **THEN** `상태:` 줄의 네 값과 수락 회신이 선택이라는 지침이 있다

### Requirement: change 없는 todo도 thread로 묶는다
안내는 change 없이 맡기는 todo를 `todo/<짧은 이름>` thread로 보내고 첫 줄에 `todo: <짧은 이름>`, 둘째 줄부터 완료 조건을 적게 해야 한다(SHALL).

#### Scenario: change 없는 todo
- **WHEN** 생성된 `references/messages.md`를 읽는다
- **THEN** `todo/<짧은 이름>` thread와 `todo: <짧은 이름>` 첫 줄이 있다

### Requirement: 정하기 어려운 것은 리더에게 decision으로 올린다
안내는 되돌릴 수 있는 선택은 스스로 정하고 보고에 적게 하고, 되돌릴 수 없거나 범위·방향·스펙을 바꾸는 선택만 리더에게 `--kind decision --thread decision/<주제>`로 보내게 해야 한다(SHALL). 결정 요청은 하나에 메시지 하나로 질문, 선택지, 추천, 기본값, 되돌릴 수 있는지를 담고, 되돌릴 수 없는 일에는 기본값을 두지 않는다(MUST). 답을 받기 전에는 그 부분을 하지 않게 해야 한다(MUST).

#### Scenario: 의사결정 요청
- **WHEN** 생성된 `SKILL.md`의 "묻지 않고 계속하기"를 읽는다
- **THEN** `decision` kind, `decision/<주제>` thread, 질문·선택지·추천·기본값·되돌릴 수 있나 틀이 있다

### Requirement: 리더는 기본으로 사용자다
`manager-engineer` 프리셋은 리더 자리를 사용자 메일함 `user`로 두고, `--preset manager-engineer:leader=<역할>`이면 그 이름으로 두어야 한다(SHALL). 그 역할은 따로 선언한다. 리더 이름은 프리셋의 다른 역할과 같을 수 없다(MUST). setup은 그 값을 `orai.toml`의 `leader`에 적고, 역할 세션은 세션 시작 문구로 리더를 안다. `leader`가 없으면 리더를 알리지 않는다.

#### Scenario: 리더는 기본으로 사용자다
- **WHEN** `orai setup --preset manager-engineer`를 실행한다
- **THEN** `orai.toml`의 `leader`가 `user`다

#### Scenario: 리더를 역할로 바꾼다
- **GIVEN** `lead` 역할을 따로 선언한다
- **WHEN** `orai setup --preset manager-engineer:leader=lead`를 실행한다
- **THEN** `orai.toml`의 `leader`가 `lead`다

#### Scenario: 리더를 바꾼다
- **GIVEN** `orai.toml`의 `leader`를 `user`로 고쳤다
- **WHEN** 역할의 새 대화를 시작한다
- **THEN** 세션 시작 문구의 리더가 `user`다

#### Scenario: leader가 없는 기존 프로젝트
- **GIVEN** 0.8로 만든 manager 지침이 리더를 본문에 적었고 `orai.toml`에 `leader`가 없다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `leader` 키를 더하라는 선택 안내가 있다

### Requirement: 겹치는 외부 지침을 알린다
`orai doctor`와 `orai setup`의 진단은 프로젝트와 사용자 폴더에서 Orai의 안내와 겹치는 다른 도구의 지침(CodeGraph 지시 블록, CodeGraph를 부르는 UserPromptSubmit 훅, AMQ 스킬)을 찾아 위치와 지우는 방법을 알려야 한다(SHALL). OpenSpec 스킬은 OpenSpec의 것이므로 겹침으로 알리지 않아야 한다(MUST NOT). 프로젝트 안의 항목은 `orai setup`이 백업한 뒤 걷어내고(대화형에서는 항목마다 묻는다), 사용자 폴더의 항목은 대화형에서 사용자가 고르거나 `orai setup --apply ... --user-scope`로 이름 붙였을 때만 바꿔야 한다(MUST). doctor는 바꾸지 않는다.

#### Scenario: 전역 CodeGraph 블록
- **GIVEN** `~/.claude/CLAUDE.md`에 `<!-- CODEGRAPH_START -->` 블록이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `guidance.overlap`이 그 파일과 지우는 방법, `orai setup`을 알리고 파일은 그대로다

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
- **GIVEN** git 저장소
- **WHEN** `orai setup --preset manager-engineer`를 실행한다
- **THEN** `.agents/roles/engineer.md`가 git에서 무시되지 않고, setup 출력이 그 경로를 커밋하라고 알린다

#### Scenario: 이 컴퓨터에만 있는 역할
- **GIVEN** `orai.local.toml`에만 역할 `scratch`가 있고 `guide = ".agents/roles/scratch.md"`다
- **WHEN** `orai setup`을 실행한다
- **THEN** `.agents/roles/scratch.md`는 `.git/info/exclude`의 Orai 블록으로 무시되고 `.agents/.gitignore`에는 없다

#### Scenario: 0.9로 만든 프로젝트
- **GIVEN** `.agents/.gitignore` 블록에 `/roles/`가 있다
- **WHEN** `orai setup`을 실행한다
- **THEN** 블록이 비고 블록 밖의 내용은 그대로다

### Requirement: 받은 메시지마다 턴을 끝낼 지점을 안내한다
안내는 역할과 받은 메시지마다 그 턴에 어디까지 하고 어떤 메시지를 보낸 뒤 턴을 끝내는지 표로 정해야 한다(SHALL). 표는 적어도 매니저가 리더의 todo를, 엔지니어가 todo를, 매니저가 검토 요청을, 엔지니어가 검토 승인과 수정 요청을, 매니저가 완료 회신을 받은 경우를 담는다. todo를 받은 엔지니어는 같은 턴에 설계와 실패하는 테스트를 커밋하고 검토 요청을 보낸 뒤에 턴을 끝내야 한다(MUST). 산출물 하나를 만들고 멈추는 방식은 역할 세션에서 쓰지 않는다고 적어야 한다(MUST).

#### Scenario: 받은 메시지별 턴 끝 표
- **WHEN** 생성된 `references/roles.md`의 "받은 메시지별 턴 끝" 절을 읽는다
- **THEN** 역할, 받은 메시지, 이 턴에 할 일, 보낸 뒤 턴을 끝낼 메시지 칸이 있는 표가 있다
- **AND** 엔지니어가 todo를 받은 줄은 설계와 실패하는 테스트 커밋, `orai review`를 한 턴에 담는다

#### Scenario: 한 단계씩 멈추지 않는다
- **WHEN** 생성된 `references/roles.md`를 읽는다
- **THEN** 산출물 하나만 만들고 멈추지 않는다는 지침이 있다

### Requirement: 구현은 끝나거나 막힐 때까지 이어간다
안내는 역할 세션에서 구현을 끝나거나 막힐 때까지 이어가게 해야 한다(SHALL). 멈춤 조건은 불명확한 task, 구현 중 발견한 설계 문제, 스펙과 tasks 밖의 범위(동작을 줄이거나 미루고 싶을 때 포함), 오류나 막힘, 사람의 중단 다섯 가지이고, 각 조건에 보낼 메시지(question, decision, `orai todo block`)를 정해 메시지 없이 멈추지 않게 해야 한다(MUST). 멈춤 보고 틀(진행, 문제, 선택지, 추천)을 담는다.

#### Scenario: 구현 반복
- **WHEN** 생성된 `SKILL.md`의 "OpenSpec과 함께"와 `references/roles.md`를 읽는다
- **THEN** 끝나거나 막힐 때까지 이어서 구현하라는 지시가 있다

#### Scenario: 멈춤 조건과 메시지
- **WHEN** 생성된 `references/roles.md`의 "멈출 때" 절을 읽는다
- **THEN** 다섯 가지 멈춤 조건마다 보낼 메시지가 있고, 메시지 없이 멈추지 말라는 지시가 있다

#### Scenario: 지킬 것과 보고 틀
- **WHEN** 생성된 `references/roles.md`를 읽는다
- **THEN** 동작을 조용히 줄이거나 미루지 말라는 지시와 멈춤 보고 틀(진행, 문제, 선택지, 추천)이 있다

### Requirement: 역할 세션의 제안은 다음 역할에게 보낸 뒤 멈춘다
안내는 역할 세션이 계획(change)을 만들면 구현하지 않고 다음 역할에게 `orai todo`를, 승인이 필요하면 리더에게 `decision`을 보낸 뒤 멈추고, 그 승인 회신을 구현의 시작 신호로 삼게 해야 한다(SHALL).

#### Scenario: 제안 끝
- **WHEN** 생성된 `references/roles.md`의 "예시 흐름" 절을 읽는다
- **THEN** 계획을 만든 역할 세션이 `orai todo`나 `decision`을 보낸 뒤 멈추라는 지시가 있다

### Requirement: 턴을 끝내기 전에 받은 요청마다 다음 메시지를 확인한다
안내는 역할이 턴을 끝내기 전에 `orai inbox --open`으로 받은 요청마다 다음 메시지(검토 요청, 완료, 반려, 막힘, 질문, 결정 요청)를 보냈는지 확인하게 해야 한다(SHALL). 수락은 요청을 닫지도 상대를 깨우지도 않으므로 수락 회신만 보내고 턴을 끝내지 않게 해야 한다(MUST). 세션을 다시 열었거나 어디까지 했는지 모를 때는 열린 요청과 인계로 위치를 보고 역할 지침의 권한 안이면 다음 단계를 바로 하게 한다.

#### Scenario: 스킬의 요청 닫기
- **WHEN** 생성된 `SKILL.md`의 "턴 끝 점검"을 읽는다
- **THEN** 받은 요청마다 다음 메시지를 `orai inbox --open`으로 확인하라는 항목과 보낸 것이 수락뿐인 요청이 없어야 한다는 항목이 있다

#### Scenario: 역할 지침 블록
- **WHEN** `orai setup`이 쓴 AGENTS.md의 Orai 블록을 읽는다
- **THEN** `references/roles.md`를 따르라는 지시와 수락 회신만 보내고 턴을 끝내지 말라는 지시가 있다

### Requirement: 실행하지 않은 확인은 통과로 세지 않는다
안내의 보고 형식은 실행하지 않았거나 근거가 없는 확인을 통과로 세지 않고 `미검증(<이유>)`으로 적게 해야 한다(SHALL). 건너뛴 확인이 있으면 보관할 준비가 됐다고 보고하지 않는다(MUST).

#### Scenario: 건너뛴 확인
- **WHEN** 생성된 `references/roles.md`의 "보고 형식"을 읽는다
- **THEN** 건너뛴 확인을 통과로 세지 말고 `미검증(<이유>)`으로 적으라는 지시가 있다

### Requirement: Orai 스킬은 OpenSpec 단계 요청을 가로채지 않는다
Orai 스킬은 OpenSpec 단계의 절차를 담지 않고 OpenSpec 스킬과 `openspec instructions` 출력을 따르게 해야 한다(SHALL). Orai 스킬의 description은 OpenSpec과 그 단계 이름을 담지 않아야 한다(MUST). 스킬은 OpenSpec 스킬이 사용자에게 묻거나 기다리라고 하는 곳(고를 change, 제안 전 불명확한 점, 막힘, 계획 승인, 보관 확인)마다 역할 세션에서 보낼 Orai 메시지를 표로 정해야 한다(SHALL). AGENTS.md의 Orai 블록은 어떤 스킬이 사용자에게 묻고 기다리라고 해도 역할 세션에서는 Orai 메시지(`question`, `decision`)로 보내고 기다리지 않는다고 알려야 한다(SHALL).

#### Scenario: 단계 요청은 OpenSpec 스킬로 간다
- **WHEN** 생성된 `SKILL.md`의 description을 읽는다
- **THEN** OpenSpec, propose, apply, verify, sync, archive가 없다

#### Scenario: 단계별 절
- **WHEN** 생성된 Orai 스킬 파일을 읽는다
- **THEN** 탐색·제안·구현·검증·보관의 절차 절이 없고, 스펙 단계는 OpenSpec 스킬을 따르라는 지시가 있다

#### Scenario: 안전한 보관
- **WHEN** 생성된 Orai 스킬 파일을 읽는다
- **THEN** `openspec archive`를 `--yes`로 실행하라는 지시가 없다(보관 절차는 OpenSpec 스킬이 정한다)

#### Scenario: 묻기는 메시지로
- **WHEN** 생성된 `SKILL.md`의 "OpenSpec과 함께"와 AGENTS.md의 Orai 블록을 읽는다
- **THEN** 다섯 경우마다 보낼 메시지가 있는 표가 있고, 블록에 스킬이 묻고 기다리라고 해도 묻지 않고 Orai 메시지로 보낸다는 줄이 있다

### Requirement: 스킬은 메시지·찾기·job·진단을 담는다
`orai setup`은 Orai 스킬로 `SKILL.md`, `references/messages.md`, `references/roles.md`, `references/search.md`, `references/diagnosis.md`, `agents/openai.yaml`을 생성해야 한다(SHALL). `SKILL.md`는 200줄 이하이고, "지금 어떤 경우인가"로 시작해 "턴 끝 점검"으로 끝나야 한다(SHALL). frontmatter의 description은 1,024자 이하이고 `license`·`compatibility`를 담아야 한다(MUST). OpenSpec 단계의 절차는 담지 않는다.

#### Scenario: setup 뒤 스킬
- **WHEN** `orai setup --no-tools`를 실행한다
- **THEN** 여섯 파일이 생기고 `references/workflow.md`는 생기지 않는다

#### Scenario: 짧은 입구
- **WHEN** 생성된 `SKILL.md`를 읽는다
- **THEN** 200줄 이하이고 첫 절이 "지금 어떤 경우인가", 마지막 절이 "턴 끝 점검"이다

### Requirement: 거둔 스킬 문서를 백업으로 옮긴다
`orai setup`은 이전 버전이 생성한 `references/workflow.md`와 `references/openspec-license.txt`가 생성 표식을 가지면 백업 실행으로 옮겨야 한다(SHALL). 표식이 없으면 건드리지 않아야 한다(MUST). `orai doctor`의 guidance 항목은 그 파일을 낡은 생성 파일로 알린다.

#### Scenario: 0.12로 만든 프로젝트
- **GIVEN** 생성 표식이 있는 `.agents/skills/orai/references/workflow.md`
- **WHEN** `orai setup`을 실행한다
- **THEN** 그 파일은 `.orai/backups/<시각>/` 아래로 옮겨지고 `orai setup --restore`로 돌아온다

#### Scenario: 사용자가 만든 같은 이름의 파일
- **GIVEN** 생성 표식이 없는 `references/workflow.md`
- **WHEN** `orai setup`을 실행한다
- **THEN** 파일이 그대로다

### Requirement: Orai는 역할 지침에 쓰지 않는다
`orai setup`은 역할 지침을 만들거나 고치지 않아야 한다(MUST). `--role`로 더한 역할에는 지침 파일도 `guide` 키도 만들지 않는다. 예외는 `--preset`이 그 역할을 더할 때 한 번 만드는 예시 지침이다. 이전 버전이 지침 끝에 넣은 Orai 블록은 백업한 뒤 블록만 걷어내야 한다(SHALL). 매 턴 지킬 규칙은 AGENTS.md의 Orai 블록에 둔다.

#### Scenario: 역할만 더한다
- **WHEN** `orai setup --role lead=codex --role dev=claude`
- **THEN** `.agents/roles/`가 생기지 않고 `orai.toml`에 `guide`가 없다

#### Scenario: 프리셋 예시 지침
- **WHEN** `orai setup --preset manager-engineer`
- **THEN** manager·engineer 지침이 생기고 Orai 블록과 `channel_ready` 절이 없다

#### Scenario: 예전 블록을 걷어낸다
- **GIVEN** 지침 끝에 이전 버전의 Orai 블록이 있다
- **WHEN** `orai doctor` 뒤 `orai setup`
- **THEN** doctor는 그 지침을 낡은 생성 파일로 알리고, setup은 원본을 백업한 뒤 블록만 지우며 다음 setup은 그 파일을 계획하지 않는다

### Requirement: 링크된 스킬 폴더에 쓰지 않는다
`.agents/skills/orai`가 심볼릭 링크면 `orai setup`은 그 안의 스킬 파일을 만들거나 고치거나 옮기지 않아야 하고(MUST NOT), 그렇게 했다는 것을 출력의 안내에 적어야 한다(SHALL). `orai doctor`의 `guidance`는 링크를 따라 읽은 스킬이 이 Orai가 만들 내용과 다르면 degraded와 링크를 관리하는 쪽에서 고치라는 조치를, 같으면 healthy와 링크 대상을 보여야 한다(SHALL).

#### Scenario: mise skills가 건 링크
- **GIVEN** `.agents/skills/orai`가 공유 캐시의 이전 버전 스킬을 가리키는 링크다
- **WHEN** `orai setup`과 `orai doctor`를 실행한다
- **THEN** 캐시의 파일은 그대로이고, setup 안내에 링크에 쓰지 않았다는 것이 있으며, `guidance`는 degraded이고 조치에 `mise skills`가 있다

#### Scenario: 링크가 이 버전의 스킬이다
- **GIVEN** 링크를 따라 읽은 스킬 파일이 이 Orai가 만들 내용과 같다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `guidance`는 healthy이고 이유에 링크 대상이 있다

### Requirement: 현황은 board를 보고 답한다
생성된 Orai 스킬은 현재 상황, 진행 현황, 남은 일을 물었을 때의 절차를 "현황" 절로 담아야 한다(SHALL): `orai board`를 보고, 내 차례의 새 메시지를 "받기"대로 열고, 자세히 볼 change만 git과 OpenSpec으로 확인한 뒤, 내 차례·멈춘 것·진행·다음 할 일 순서로 답한다. `확인 못 함`은 없는 것으로 바꾸지 않고 그대로 적게 해야 한다(MUST). 스킬의 description은 이 경우를 담고, AGENTS.md의 Orai 블록은 현황을 답하기 전에 `orai board`를 보라고 해야 한다(SHALL). 안내는 결정 요청이 열린 요청 목록에 나오지 않는다고 하지 않아야 한다(MUST NOT).

#### Scenario: 현황을 묻는다
- **WHEN** 생성된 `SKILL.md`를 읽는다
- **THEN** description에 진행 현황이 있고, "지금 어떤 경우인가"가 "현황" 절을 가리키며, 그 절에 `orai board`, "받기", 답하는 순서, `확인 못 함`이 있다

#### Scenario: AGENTS.md 블록
- **WHEN** `orai setup`이 쓴 AGENTS.md의 Orai 블록을 읽는다
- **THEN** 매 턴 지킬 것에 현황을 답하기 전에 `orai board`를 보라는 줄이 있다

### Requirement: 요청을 닫는 회신을 구분한다
안내는 요청 유형(`todo`, `review_request`, `question`, `status`)을 고르는 예와, 유형마다 요청을 닫는 회신과 계속 열어 두는 회신을 보여 줘야 한다(SHALL). todo는 완료·반려만, 검토는 판정만 닫고, 수락·막힘·진행 공유와 읽음은 닫지 않는다고 적어야 한다(MUST).

#### Scenario: 닫힘 기준 표
- **WHEN** 생성된 `references/messages.md`를 읽는다
- **THEN** 유형마다 닫힘과 계속 열림을 나눈 표와, `inbox --open --sent`·`--why`로 확인하는 예가 있다

### Requirement: 판정 뒤에 이어질 일을 확인한다
안내는 판정을 보내거나 받은 뒤 이어진 todo의 막힘이 풀렸는지 확인해 이어 하고, 수정 요청은 `--again`으로 다시 검토받고, 후속 요청이 빠졌는지 보낸 요청으로 확인하고, 턴을 끝내기 전에 받은 요청과 보낸 요청을 함께 보게 해야 한다(SHALL). 추가 수신 확인이나 같은 일의 새 todo를 요구하지 않아야 한다(MUST).

#### Scenario: 판정 뒤 확인
- **WHEN** 생성된 `references/roles.md`를 읽는다
- **THEN** 판정 뒤 todo 재개, 재검토, 후속 요청 확인, 턴을 끝내기 전 확인이 있다

### Requirement: 멈춘 일을 남기고 돌아온다
안내는 하던 todo를 멈추고 다른 요청을 먼저 처리할 때 `orai handoff --work <이름>`의 첫 줄에 다음 행동을, 본문에 todo ID를 남기고, 회신 뒤 `남은 일`에서 그 일로 돌아가며, 끝나면 인계를 닫게 해야 한다(SHALL).

#### Scenario: 멈춘 일 안내
- **WHEN** 생성된 `references/roles.md`를 읽는다
- **THEN** `orai handoff --work`로 다음 행동을 남기고 `--close`로 끝내는 지침이 있다

### Requirement: 시작 규칙은 범위와 영향을 적게 한다
생성되는 OpenSpec 시작 규칙은 proposal에 change가 하는 것과 하지 않는 것을, design에 있던 동작을 바꿀 때 그것을 쓰는 곳과 유지·변경·제거를 적게 하고, tasks의 항목을 따로 끝났는지 판정할 수 있게 쓰게 해야 한다(SHALL). 이미 있는 `openspec/config.yaml`의 규칙은 바꾸지 않아야 한다(MUST NOT).

#### Scenario: 새 프로젝트의 작성 규칙
- **WHEN** 생성된 `openspec/config.yaml`의 `rules`를 읽는다
- **THEN** proposal, design, tasks에 각각 그 규칙이 있다

#### Scenario: 규칙을 고친 프로젝트
- **GIVEN** `openspec/config.yaml`이 있고 `rules`에 proposal이 없다
- **WHEN** `orai setup`을 실행한다
- **THEN** `rules`가 그대로다

### Requirement: 맡은 과제만 체크한다
안내는 구현하는 역할이 맡은 과제만 체크하고 change의 나머지 과제는 미완료로 남기게 해야 한다(SHALL).

#### Scenario: change의 일부를 맡았다
- **WHEN** 생성된 `references/roles.md`의 "예시 흐름" 절을 읽는다
- **THEN** 맡은 과제만 체크하고 나머지는 미완료로 남기라는 지시가 있다
