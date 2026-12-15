## RENAMED Requirements

- FROM: `### Requirement: 알림은 메시지 ID만 담는다`
- TO: `### Requirement: 알림은 메시지 ID와 묶음별 개수만 담는다`

## ADDED Requirements

### Requirement: 알림은 머리말의 kind로 묶음을 나눈다
머리말에 `notify: passive`가 있는 메시지는 `상태·답`이어야 한다(SHALL). 나머지는 kind로 나눈다: todo, review_request, question, decision, brainstorm은 `요청`, status, answer, review_response는 `상태·답`, 그 밖의 kind, kind 없음, 머리말을 읽지 못한 메시지는 `기타`다. kind와 notify는 머리말(파일 앞 4KB)에서만 읽고 본문은 읽지 않아야 한다(MUST). 같은 ID의 머리말은 한 연결에 한 번만 읽는다.

#### Scenario: 머리말이 깨진 메시지
- **GIVEN** 알림이 준비된 역할
- **WHEN** 머리말을 읽을 수 없는 메시지 B가 배달된다
- **THEN** 알림은 기다리지 않고 `기타 IDs: B` 줄로 B를 알린다

#### Scenario: 수락 회신
- **GIVEN** 받지 않은 passive status P와 question W가 있다
- **WHEN** notifier가 W를 알린다
- **THEN** P는 `상태·답 IDs:` 줄에 있다

## MODIFIED Requirements

### Requirement: 알림은 메시지 ID와 묶음별 개수만 담는다
알림 문구는 `오라이: 새 메시지 N건 (<묶음> <수>, …)` 줄과, 비지 않은 묶음마다 `<묶음> IDs: <짧은 id,…>` 줄로 이뤄져야 한다(SHALL). 묶음은 `요청`, `기타`, `상태·답` 순서이고 묶음 안은 도착 순서다. 짧은 ID는 메시지 ID 끝의 무작위 16진수 8자리이고, 그렇게 끝나지 않는 ID는 전체를 싣는다. Claude 채널에서는 첫 줄의 `오라이: `를 뺀다(Claude가 `orai:`를 붙인다). 메시지 본문, 보낸 사람, 제목을 담지 않는다(MUST).

#### Scenario: 메시지 하나가 도착한다
- **GIVEN** 알림이 준비된 Codex 역할 세션
- **WHEN** 그 역할에게 todo 하나가 배달된다
- **THEN** 세션이 받는 알림은 `오라이: 새 메시지 1건 (요청 1)\n요청 IDs: <그 ID의 끝 8자리>`이고 본문이 없다

#### Scenario: Claude 채널의 알림
- **GIVEN** 알림이 준비된 Claude 역할 세션
- **WHEN** 그 역할에게 question 하나가 배달된다
- **THEN** 채널 알림의 내용은 `새 메시지 1건 (요청 1)\n요청 IDs: <그 ID의 끝 8자리>`다

#### Scenario: 요청과 상태가 섞여 온다
- **GIVEN** 알림이 준비된 역할
- **WHEN** status S1, todo T, answer S2가 이 순서로 함께 배달된다
- **THEN** 알림은 `오라이: 새 메시지 3건 (요청 1, 상태·답 2)\n요청 IDs: T\n상태·답 IDs: S1, S2`다

### Requirement: 잇달아 온 메시지는 한 번에 알린다
notifier는 새 메시지를 찾으면 잠시(1초) 기다린 뒤 그사이 도착한 메시지까지 한 알림에 담아야 한다(SHALL). 새로 알릴 깨우는 메시지가 모두 `상태·답`이면 처음 찾은 때부터 10초가 지날 때까지 알리지 않고 모아야 하며(SHALL), 그사이 `요청`이나 `기타`가 오면 기다리지 않고 함께 알려야 한다(SHALL). 기다리는 동안에도 다시 알림, 연결 확인, user 알림은 멈추지 않는다.

#### Scenario: 거의 동시에 온 세 메시지
- **GIVEN** 준비된 역할에게 메시지 세 개가 0.5초 안에 도착한다
- **WHEN** notifier가 알린다
- **THEN** 세 ID가 담긴 알림 하나가 간다

#### Scenario: 상태만 온다
- **GIVEN** 준비된 역할
- **WHEN** status 하나가 배달되고 4초 뒤 answer 하나가 배달된다
- **THEN** 첫 status를 찾은 뒤 10초가 지나기 전에는 알리지 않고, 그 뒤 두 ID를 담은 알림 하나가 간다

#### Scenario: 기다리는 중에 요청이 온다
- **GIVEN** status S를 찾아 기다리는 중이다
- **WHEN** todo T가 배달된다
- **THEN** 10초를 채우지 않고 `요청 IDs: T`와 `상태·답 IDs: S`를 담은 알림 하나가 간다

### Requirement: 깨울 필요 없는 메시지는 혼자 알리지 않는다
notifier는 머리말에 `notify: passive`가 있는 메시지만 새로 온 동안에는 알림을 보내지 않아야 하고(MUST), 다른 메시지를 알릴 때 아직 받지 않은 passive 메시지의 ID를 같은 알림에 실어야 한다(SHALL). `notify`가 없거나 다른 값이면 지금처럼 알린다.

#### Scenario: 수락 회신만 왔다
- **GIVEN** 알림이 준비된 역할
- **WHEN** `notify: passive`인 메시지 하나가 배달된다
- **THEN** 알림이 가지 않고 메시지는 `inbox/new`에 남는다

#### Scenario: 뒤이어 깨우는 메시지가 왔다
- **GIVEN** 받지 않은 passive 메시지 P가 있다
- **WHEN** `notify`가 없는 question W가 배달된다
- **THEN** 알림 하나에 `요청 IDs: W`와 `상태·답 IDs: P`가 함께 있다
