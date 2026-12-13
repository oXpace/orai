## ADDED Requirements

### Requirement: 역할은 다음 세션에 인계를 남긴다
역할 세션의 `orai handoff [--work <이름>] <본문>`은 자기 메일함에 kind `status`, label `handoff`, thread `handoff/<역할>` 또는 `handoff/<역할>/<이름>`인 메시지를 자기에게 보내야 하고, 같은 thread의 이전 인계가 있으면 refs로 가리켜야 한다(SHALL). 알림과 대기 메시지를 만들지 않아야 하고, 다른 메시지의 수신 여부나 요청 상태를 바꾸지 않아야 한다(MUST). `orai handoff --close`는 label `handoff-closed`를 더한 메시지로 그 작업의 인계를 끝내야 한다(SHALL). 빈 본문과 16 KiB를 넘는 본문은 거부한다.

#### Scenario: 인계 남기기와 갱신
- **GIVEN** 역할 dev
- **WHEN** `orai handoff --work save '목표: 저장 확인'`을 실행한 뒤 같은 작업으로 다시 실행한다
- **THEN** 두 메시지가 dev의 메일함에 받은 것으로 있고, 둘째가 첫째를 refs로 가리키며, `orai inbox`에 대기 메시지가 없다

#### Scenario: 인계 끝내기
- **GIVEN** 작업 save의 인계가 있다
- **WHEN** `orai handoff --close --work save`를 실행한다
- **THEN** `orai handoff --show --work save`는 끝난 인계라고 알리고, 새 세션 문맥에 그 인계가 나오지 않는다

### Requirement: 새 세션은 인계를 이어받는다
새 역할 세션의 시작 프롬프트와 clear 문맥은 그 역할의 열린 인계가 있으면 최대 3건을 작업 이름, 짧은 ID, 경과 시간, 제목과 함께 보이고 `orai handoff --show`로 읽으라고 알려야 한다(SHALL). 본문은 넣지 않는다. 재개·compact 문맥과 다시 연 세션의 프롬프트에는 넣지 않아야 한다(MUST). 다른 역할의 인계는 보이지 않는다. 인계가 없으면 프롬프트와 문맥은 이 요구 이전과 같다.

#### Scenario: 새 세션
- **GIVEN** dev가 작업 save의 인계를 남겼다
- **WHEN** dev 역할을 새 세션으로 연다
- **THEN** 시작 프롬프트에 `save`, 인계의 짧은 ID와 제목, `orai handoff --show --work save`가 있다

#### Scenario: 같은 세션의 재개
- **GIVEN** dev가 인계를 남겼다
- **WHEN** 같은 dev 세션을 재개하거나 compact한다
- **THEN** 문맥에 인계 안내가 없다

#### Scenario: 다른 역할
- **GIVEN** lead만 인계를 남겼다
- **WHEN** dev 역할을 새 세션으로 연다
- **THEN** 프롬프트에 인계 안내가 없다
