## ADDED Requirements

### Requirement: 고정 지시와 인계 기록은 일괄 정리에서 빠진다
라벨 `pinned`, `standing-order`, `standing-order-withdrawn`, `handoff` 가운데 하나가 붙은 요청은 조건으로 고르는 `orai inbox --close`와 `orai inbox --settle`의 대상이 아니어야 하고, 요청자의 `settled-through` 표식으로도 닫히지 않아야 한다(MUST). 미리 보기와 결과는 빠진 건수를 알려야 한다(SHALL). ID를 직접 준 `orai inbox --close <ID>`는 이 요청도 닫는다. 메시지 원문은 바꾸지 않는다.

#### Scenario: 오래된 요청 일괄 정리
- **GIVEN** 20일 전에 받은 todo 둘 가운데 하나에 라벨 `standing-order`가 있다
- **WHEN** `orai inbox --close --before 14d`를 실행한다
- **THEN** 라벨 없는 todo만 닫히고, 출력은 고정 지시 1건을 뺐다고 알리며, 라벨 붙은 todo는 `--open`에 남는다

#### Scenario: 보낸 쪽 정리 표식
- **GIVEN** 요청자가 같은 thread로 보낸 todo 둘 가운데 먼저 보낸 것에 라벨 `pinned`가 있다
- **WHEN** 요청자가 `orai inbox --settle --before 14d`를 실행한다
- **THEN** 표식은 라벨 없는 todo만 닫고, 양쪽 `--open`에 라벨 붙은 todo가 남는다

#### Scenario: ID로 직접 닫기
- **GIVEN** 라벨 `pinned`가 붙은 받은 todo
- **WHEN** `orai inbox --close <그 ID>`를 실행한다
- **THEN** 그 todo는 닫힌다
