## ADDED Requirements

### Requirement: hook 실행을 실행과 따로 기록한다
SessionStart hook이 역할을 캡처하면 그 시각과 처리한 orai 버전을 역할별 기록(`.orai/roles/<역할>.hook.json`)에 남겨야 한다(SHALL). 이 기록은 새 실행과 `--fresh`에 지워지지 않는다. `orai status`는 멈춘 Codex 역할에 마지막 hook 실행 시각을 보인다.

#### Scenario: 캡처한 뒤 멈춘 Codex 역할
- **GIVEN** Codex 역할 lead의 hook이 2시간 전에 캡처했고 지금은 멈춰 있다
- **WHEN** `orai status lead`
- **THEN** 알림 칸에 `마지막 hook 실행 2시간 전 (신뢰 상태: orai doctor)`가 보인다

### Requirement: Codex hook 신뢰 상태를 진단한다
`orai doctor`는 이 컴퓨터에서 실행한 Codex 역할이 있으면 Codex app-server의 `hooks/list`로 Orai SessionStart hook의 신뢰 상태를 물어 `hook.codex`로 보여야 한다(SHALL). 판정은 Orai hook 명령과 같은 항목만 본다. trusted·managed는 healthy, untrusted·modified는 degraded와 "다음에 Codex 역할을 열 때 `/hooks`에서 신뢰"를 다음 단계로 보인다. 묻지 못하거나 답을 읽지 못하면 신뢰됨으로 보이지 않고 "알 수 없음"과 기록된 마지막 hook 실행 시각을 보여야 한다(MUST).

#### Scenario: 신뢰가 필요하다
- **GIVEN** Codex가 Orai hook을 modified로 답한다
- **WHEN** `orai doctor`
- **THEN** `hook.codex`는 degraded이고 다음 단계에 `/hooks`가 있다

#### Scenario: 묻지 못했다
- **GIVEN** app-server가 5초 안에 답하지 않는다
- **WHEN** `orai doctor`
- **THEN** `hook.codex`는 not-checked "알 수 없음"이고 마지막 hook 실행 시각을 함께 보인다

#### Scenario: 실행한 Codex 역할이 없다
- **GIVEN** Codex 역할을 선언만 하고 이 컴퓨터에서 실행하지 않았다
- **WHEN** `orai doctor`
- **THEN** app-server를 띄우지 않고 `hook.codex`는 not-checked다

#### Scenario: 사람의 다른 hook
- **GIVEN** 같은 폴더에 신뢰하지 않은 사람의 SessionStart hook이 있고 Orai hook은 trusted다
- **WHEN** 신뢰 상태를 판정한다
- **THEN** 결과는 trusted다
