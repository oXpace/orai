## MODIFIED Requirements

### Requirement: 신원은 같은 실행의 nonce로만 캡처한다
SessionStart hook이 보낸 세션 신원은 환경의 run nonce가 상태 파일의 nonce와 같을 때만 기록해야 한다(SHALL). 신원을 처음 기록하거나 바꿀 때는 hook의 작업 폴더가 역할 작업 폴더 안(하위 폴더 포함)이어야 한다(MUST). 이미 기록된 ID와 같은 ID로 온 hook(compact, resume)은 세션이 다른 폴더로 옮겼어도 받아 역할 문맥을 다시 넣어야 한다(SHALL) 이때 이미 기록된 transcript는 바꾸지 않는다. 서브에이전트 안에서 온 hook(입력에 `agent_id`가 있다)은 신원을 기록하지 않고 문맥도 내지 않은 채 성공해야 한다(SHALL). 이미 기록된 ID와 다른 ID는 hook의 source가 `clear`이고, transcript 경로가 있을 때만 받아 ID와 transcript를 함께 교체해야 한다(SHALL). 그 밖의 경우는 기록하지 않고 거부해야 한다(MUST). 멈춘 실행으로의 캡처도 거부한다.

#### Scenario: 이전 실행이 남긴 hook
- **GIVEN** 상태 파일의 nonce와 다른 nonce를 가진 hook 입력
- **WHEN** `_capture`가 실행된다
- **THEN** 신원이 기록되지 않고 기존 신원이 그대로다

#### Scenario: 다른 폴더에서 온 hook
- **GIVEN** 세션 ID가 아직 기록되지 않았고, nonce는 같지만 cwd가 역할 작업 폴더 밖이다
- **WHEN** `_capture`가 실행된다
- **THEN** 캡처가 거부된다

#### Scenario: 폴더를 옮긴 뒤 compact한다
- **GIVEN** 신원 캡처가 끝났고 세션이 역할 작업 폴더 밖으로 `cd`했다
- **WHEN** 같은 nonce, 기록된 ID, source `compact`나 `resume`, 다른 cwd로 `_capture`가 실행된다
- **THEN** 기록된 ID가 유지되고 hook의 추가 문맥에 역할 문맥이 있다

#### Scenario: 기록된 ID와 다른 ID
- **GIVEN** 이미 세션 ID가 기록된 실행
- **WHEN** `clear`가 아닌 source와 다른 세션 ID로 `_capture`가 실행된다
- **THEN** 캡처가 거부되고 기록된 ID가 유지된다

#### Scenario: 같은 실행에서 clear한다
- **GIVEN** 신원 캡처가 끝난 실행
- **WHEN** 같은 nonce와 cwd, source `clear`, 새 ID와 transcript 경로로 `_capture`가 실행된다
- **THEN** ID와 transcript가 함께 바뀌고 이전 상태가 `history/`에 남으며 이후 Codex 알림은 새 ID로 간다

#### Scenario: 시작 hook보다 빠른 clear
- **GIVEN** ID가 정해진 채 시작했지만 이번 실행의 첫 캡처가 끝나지 않았다
- **WHEN** 같은 nonce와 cwd, source `clear`, 다른 세션 ID와 transcript 경로로 `_capture`가 실행된다
- **THEN** 새 신원으로 교체되고 캡처가 끝난다

#### Scenario: transcript 경로가 없는 clear
- **GIVEN** 신원 캡처가 끝난 실행
- **WHEN** transcript 경로가 빈 clear hook이 다른 ID로 온다
- **THEN** 캡처가 거부되고 기존 ID와 transcript가 유지된다

#### Scenario: 서브에이전트에서 온 hook
- **GIVEN** 신원 캡처가 끝난 실행
- **WHEN** 같은 nonce로 `agent_id`가 있고 cwd나 세션 ID가 다른 `_capture`가 실행된다
- **THEN** 오류 없이 끝나고 상태가 그대로이며 추가 문맥을 내지 않는다

#### Scenario: 하위 폴더에서 clear한다
- **GIVEN** 신원 캡처가 끝났고 세션이 역할 작업 폴더의 하위 폴더로 `cd`했다
- **WHEN** 같은 nonce, source `clear`, 새 ID와 transcript 경로, 그 하위 폴더 cwd로 `_capture`가 실행된다
- **THEN** ID와 transcript가 함께 바뀌고 추가 문맥에 clear 뒤 역할 문맥이 있다

#### Scenario: 작업 폴더 밖에서 clear한다
- **GIVEN** 신원 캡처가 끝났고 세션이 역할 작업 폴더의 형제 폴더로 `cd`했다
- **WHEN** 같은 nonce, source `clear`, 새 ID와 transcript 경로, 그 폴더 cwd로 `_capture`가 실행된다
- **THEN** 캡처가 거부되고 기록된 ID가 유지된다
