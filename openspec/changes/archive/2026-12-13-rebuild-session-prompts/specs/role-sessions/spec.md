## REMOVED Requirements

### Requirement: 시작 프롬프트는 턴을 끝낼 조건을 알린다
**Reason**: 턴 끝 확인과 수락 규칙은 매 세션 읽는 역할 블록과 스킬이 담는다. 프롬프트에 되풀이하면 토큰만 쓰고 지켜지지 않았다(사용자, 2026-12-13).
**Migration**: 역할 블록과 스킬의 "요청 닫기"를 따른다. 프롬프트는 "세션 시작 문구는 사실과 명령만 담는다"를 따른다.

## ADDED Requirements

### Requirement: 세션 시작 문구는 사실과 명령만 담는다
역할 세션을 새로 열 때의 프롬프트는 역할·프로젝트 제목 줄, 프로젝트 폴더의 절대 경로, 프로젝트 폴더 기준 지침 경로, 조치가 필요한 사실 줄(열린 인계, 답할 요청, 뒤처진 역할 지침), 번호 붙은 명령(지침을 읽는다, 역할 지침의 "세션 시작" 또는 Claude 역할의 `channel_ready`, `orai inbox`)만 담아야 한다(SHALL). 다시 열 때의 프롬프트는 제목 줄, 사실 줄, 명령만 담아야 한다(SHALL). 두 프롬프트는 턴 끝 규칙, 수락 규칙, 지켜지는지 확인할 수 없는 조건문을 담지 않아야 한다(MUST NOT). SessionStart hook은 startup·resume에 문맥을 넣지 않고, compact에는 제목·프로젝트 폴더·지침 경로·사실 줄을, clear에는 새로 열 때의 프롬프트와 같은 내용을 넣는다.

#### Scenario: 새로 연 세션
- **WHEN** Codex 역할과 Claude 역할을 새로 연다
- **THEN** 프롬프트에 제목 줄, 프로젝트 폴더, 지침 목록, `1. 지침을 읽는다`가 있고 마지막 명령이 `orai inbox`이며, "턴을 끝내기 전"과 "수락 회신만"이 없다. Claude 역할에만 `channel_ready`가 있다

#### Scenario: 다시 연 세션
- **WHEN** 저장된 역할 세션을 다시 연다
- **THEN** 프롬프트에 프로젝트 폴더, 지침 목록, "기억나지 않을 때"가 없고 명령은 `orai inbox`로 끝난다

#### Scenario: hook 문맥
- **WHEN** SessionStart hook이 startup, resume, compact로 온다
- **THEN** startup과 resume은 문맥을 넣지 않고, compact는 제목과 지침 경로를 넣는다

## MODIFIED Requirements

### Requirement: 재개 문맥은 받지 않은 메시지 수를 알린다
compact 뒤 SessionStart hook이 넣는 역할 문맥은 받지 않은 메시지가 있으면 그 수와 `orai inbox`를 알려야 한다(SHALL). 메시지를 받지 않아야 한다(MUST).

#### Scenario: 받지 않은 메시지가 있는 재개
- **GIVEN** 역할의 받은편지함에 받지 않은 메시지가 두 개 있다
- **WHEN** compact 문맥을 만든다
- **THEN** 문맥에 `받지 않은 메시지 2건`과 `orai inbox`가 있고 두 메시지는 그대로 남는다
