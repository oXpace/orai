## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: 맡길 권한은 역할 지침에 둔다
change를 누가 맡기는지는 Orai 스킬이 아니라 프로젝트의 역할 지침에 적어야 한다(SHALL). 프리셋 예시 지침은 그 자리를 보여 준다.

#### Scenario: 역할 지침
- **WHEN** manager, engineer 예시 지침 템플릿을 읽는다
- **THEN** 각각 change를 맡기는지, 누구에게서 받는지가 있다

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

### Requirement: 턴을 끝내기 전에 받은 요청마다 다음 메시지를 확인한다
안내는 역할이 턴을 끝내기 전에 `orai inbox --open`으로 받은 요청마다 다음 메시지(검토 요청, 완료, 반려, 막힘, 질문, 결정 요청)를 보냈는지 확인하게 해야 한다(SHALL). 수락은 요청을 닫지도 상대를 깨우지도 않으므로 수락 회신만 보내고 턴을 끝내지 않게 해야 한다(MUST). 세션을 다시 열었거나 어디까지 했는지 모를 때는 열린 요청과 인계로 위치를 보고 역할 지침의 권한 안이면 다음 단계를 바로 하게 한다.

#### Scenario: 스킬의 요청 닫기
- **WHEN** 생성된 `SKILL.md`의 "턴 끝 점검"을 읽는다
- **THEN** 받은 요청마다 다음 메시지를 `orai inbox --open`으로 확인하라는 항목과 보낸 것이 수락뿐인 요청이 없어야 한다는 항목이 있다

#### Scenario: 역할 지침 블록
- **WHEN** `orai setup`이 쓴 AGENTS.md의 Orai 블록을 읽는다
- **THEN** `references/roles.md`를 따르라는 지시와 수락 회신만 보내고 턴을 끝내지 말라는 지시가 있다

### Requirement: Orai 스킬은 OpenSpec 단계 요청을 가로채지 않는다
Orai 스킬은 OpenSpec 단계의 절차를 담지 않고 OpenSpec 스킬과 `openspec instructions` 출력을 따르게 해야 한다(SHALL). Orai 스킬의 description은 OpenSpec과 그 단계 이름을 담지 않아야 한다(MUST). 스킬은 OpenSpec 스킬이 사용자에게 묻거나 기다리라고 하는 곳(고를 change, 막힘, 계획 승인, 보관 확인)마다 역할 세션에서 보낼 Orai 메시지를 표로 정해야 한다(SHALL). AGENTS.md의 Orai 블록은 어떤 스킬이 사용자에게 묻고 기다리라고 해도 역할 세션에서는 Orai 메시지(`question`, `decision`)로 보내고 기다리지 않는다고 알려야 한다(SHALL).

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
- **THEN** 네 경우마다 보낼 메시지가 있는 표가 있고, 블록에 스킬이 묻고 기다리라고 해도 묻지 않고 Orai 메시지로 보낸다는 줄이 있다

## REMOVED Requirements

### Requirement: 역할 지침의 Orai 블록만 갱신한다
**Reason**: 역할 지침은 프로젝트 소유다(2026-12-13 결정 A). Orai는 역할 지침에 쓰지 않는다.
**Migration**: 다음 `orai setup`이 남은 블록을 백업한 뒤 걷어낸다. 블록의 규칙은 AGENTS.md 블록과 세션 시작 문구로 옮겨졌다.
