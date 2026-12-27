## ADDED Requirements

### Requirement: 알림을 받지 못하는 까닭을 보인다
실행 중인 역할의 알림이 준비되지 않았으면 `orai status`는 알림 항목에 까닭을 보이고 `--json`의 `not_ready`에 `reason`, `detail`, `since`를 넣어야 한다(SHALL). 까닭은 hook이 돌지 않음(`hook_not_run`), 이번 실행에서 hook이 거부함(`hook_refused`), 마지막 알림 실패(`delivery_failed`), 알림 연결 대기(`notifier_waiting`)다. `orai doctor`는 그 상태가 1분 이상 이어진 역할을 degraded로 알리고 그 역할 터미널에서 할 일을 적어야 한다(SHALL). 일시정지와 대기 채널은 각자의 안내를 따른다.

#### Scenario: hook이 돌지 않은 Codex 역할
- **GIVEN** 연 지 2분이 지났고 SessionStart hook이 돌지 않은 Codex 역할
- **WHEN** `orai status <역할>`과 `orai doctor`를 실행한다
- **THEN** 알림 항목은 `준비 안 됨 · hook이 아직 돌지 않음`이고, doctor는 `role.<역할>`을 degraded로 알리며 `/hooks` 신뢰와 첫 입력을 안내한다

#### Scenario: hook이 거부했다
- **GIVEN** 이번 실행이 시작된 뒤 hook이 신원 기록을 거부한 역할
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 알림 항목에 거부한 까닭이 나온다

#### Scenario: 막 연 역할
- **GIVEN** 연 지 1분이 지나지 않은, 알림이 준비되지 않은 역할
- **WHEN** `orai doctor`를 실행한다
- **THEN** 알림이 준비되지 않았다는 이유로 degraded가 되지 않는다

## MODIFIED Requirements

### Requirement: hook 실행을 실행과 따로 기록한다
SessionStart hook이 역할을 캡처하면 그 시각과 처리한 orai 버전을 역할별 기록(`.orai/roles/<역할>.hook.json`)에 남겨야 한다(SHALL). 신원 기록을 거부하면 거부한 시각과 까닭을 같은 기록에 남기고, 다음 캡처가 그것을 지워야 한다(SHALL). 이 기록은 새 실행과 `--fresh`에 지워지지 않는다. `orai status`는 멈춘 Codex 역할에 마지막 hook 실행 시각을 보인다.

#### Scenario: 캡처한 뒤 멈춘 Codex 역할
- **GIVEN** Codex 역할 lead의 hook이 2시간 전에 캡처했고 지금은 멈춰 있다
- **WHEN** `orai status lead`
- **THEN** 알림 칸에 `마지막 hook 실행 2시간 전 (신뢰 상태: orai doctor)`가 보인다

#### Scenario: hook이 신원 기록을 거부했다
- **GIVEN** 실행 중인 역할에 다른 실행의 nonce를 가진 SessionStart hook이 돌았다
- **WHEN** hook이 신원 기록을 거부한다
- **THEN** hook은 실패로 끝나고, 거부한 시각과 까닭이 역할별 hook 기록에 남는다
