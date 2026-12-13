## REMOVED Requirements

### Requirement: 세션 시작 문구는 사실과 명령만 담는다
**Reason**: 사용자 피드백(2026-12-13): 명령과 파라미터는 문구가 아니라 스킬에 둔다. 정보를 더 줄인다.
**Migration**: "세션 문구는 받은편지함 한 줄과 스킬 안내만 담는다"를 따른다.

### Requirement: 세션 문맥은 답할 요청 수를 알린다
**Reason**: 답할 요청의 ID 목록은 문구에서 빼고 수와 시한 지남 수만 받은편지함 줄에 보인다.
**Migration**: "세션 문구는 받은편지함 한 줄과 스킬 안내만 담는다". 목록은 `orai inbox --open`.

### Requirement: 새 세션은 인계를 이어받는다
**Reason**: 인계는 받은편지함 줄의 수로 알리고, 읽는 법은 스킬의 "세션 시작" 절이 안내한다.
**Migration**: "세션 문구는 받은편지함 한 줄과 스킬 안내만 담는다".

## ADDED Requirements

### Requirement: 세션 문구는 받은편지함 한 줄과 스킬 안내만 담는다
새로 열거나 다시 열 때의 프롬프트와 clear 뒤 문맥은 제목 줄, 받은편지함 줄, 뒤처진 역할 지침 줄(있으면), `` `$orai` 스킬의 "세션 시작"을 따른다. `` 줄만 담아야 한다(SHALL). 새 대화는 프로젝트 폴더와 역할 지침 경로를 한 줄 더 담는다. Orai 명령, 옵션, 턴 끝 규칙, 인계 제목과 본문은 담지 않아야 한다(MUST NOT). hook은 startup·resume에 문맥을 넣지 않고, compact에는 제목, 경로, 받은편지함 줄을 넣는다.

#### Scenario: 다시 연 세션
- **GIVEN** 역할이 받은 todo 하나의 follow-up 시한이 지났고 question 하나가 열려 있으며 새 메시지가 하나 있다
- **WHEN** 저장된 역할 세션을 다시 연다
- **THEN** 프롬프트는 제목 줄, `받은편지함: 새 메시지 1 · 답할 요청 2 (시한 지남 1)`, `` `$orai` 스킬의 "세션 시작"을 따른다. `` 세 줄이고 `orai`로 시작하는 명령이 없다

#### Scenario: 새로 연 세션
- **GIVEN** 역할이 남긴 열린 인계가 하나 있다
- **WHEN** Codex 역할과 Claude 역할을 새로 연다
- **THEN** 프롬프트에 프로젝트 폴더와 역할 지침 경로, `인계 1`이 있고 인계 제목과 `channel_ready`는 없다

#### Scenario: 다른 역할의 인계
- **GIVEN** lead만 인계를 남겼다
- **WHEN** dev 역할을 새로 연다
- **THEN** 받은편지함 줄에 인계가 없다

#### Scenario: hook 문맥
- **WHEN** SessionStart hook이 startup, resume, compact로 온다
- **THEN** startup과 resume은 문맥을 넣지 않고, compact는 제목과 역할 지침 경로, 받은편지함 줄을 넣는다

### Requirement: 받은편지함 줄은 수만 보인다
받은편지함 줄은 받지 않은 메시지 수, 받은 열린 요청 수와 그 가운데 follow-up 시한이 지난 수, 새 대화에서는 그 역할의 열린 인계 수를 0이 아닌 것만 보여야 하고(SHALL), 모두 0이면 `비어 있음`이다. 확인하지 못한 수는 `확인 못 함`이라고 알려야 한다(MUST). 메시지를 받지 않는다.

#### Scenario: 확인 못 한 수
- **GIVEN** 처리 표시 파일이 깨져 열린 요청을 판정할 수 없다
- **WHEN** compact 문맥을 만든다
- **THEN** 받은편지함 줄에 `답할 요청 확인 못 함`이 있다

### Requirement: 스킬이 세션 시작 절차를 소유한다
생성된 Orai 스킬은 "세션 시작" 절에서 새 대화의 지침 읽기, 역할 지침의 "세션 시작"과 Claude 역할의 `channel_ready`, 인계 읽기(`orai handoff`), `orai inbox`와 `orai inbox --open`을 안내해야 한다(SHALL).

#### Scenario: 스킬의 세션 시작
- **WHEN** 생성된 `SKILL.md`의 "세션 시작" 절을 읽는다
- **THEN** 지침 읽기, `channel_ready`, `orai handoff --show`, `orai inbox`, `orai inbox --open`이 있다

## MODIFIED Requirements

### Requirement: clear 뒤에는 역할 문맥을 다시 안내한다
clear로 신원을 교체한 hook은 새로 연 세션과 같은 문구(역할, 프로젝트 폴더, 역할 지침 경로, 받은편지함 줄, 스킬의 "세션 시작" 안내)를 넣어야 한다(SHALL). 지침 본문과 메시지 본문은 담지 않고(MUST NOT), 하던 작업을 이어가라고 안내하지 않는다(MUST NOT).

#### Scenario: clear 뒤 첫 응답 전
- **WHEN** clear로 신원이 교체된다
- **THEN** hook의 추가 문맥에 역할 지침 경로, 받은편지함 줄, 스킬의 "세션 시작" 안내가 있고 "하던 작업을 이어간다"가 없다

### Requirement: 재개 문맥은 받지 않은 메시지 수를 알린다
compact 뒤 SessionStart hook이 넣는 역할 문맥의 받은편지함 줄은 받지 않은 메시지가 있으면 그 수를 알려야 한다(SHALL). 메시지를 받지 않아야 한다(MUST).

#### Scenario: 받지 않은 메시지가 있는 재개
- **GIVEN** 역할의 받은편지함에 받지 않은 메시지가 두 개 있다
- **WHEN** compact 문맥을 만든다
- **THEN** 문맥에 `받은편지함: 새 메시지 2`가 있고 두 메시지는 그대로 남는다
