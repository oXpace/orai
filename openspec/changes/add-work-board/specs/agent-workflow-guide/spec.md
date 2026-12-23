## ADDED Requirements

### Requirement: 현황은 board를 보고 답한다
생성된 Orai 스킬은 현재 상황, 진행 현황, 남은 일을 물었을 때의 절차를 "현황" 절로 담아야 한다(SHALL): `orai board`를 보고, 내 차례의 새 메시지를 "받기"대로 열고, 자세히 볼 change만 git과 OpenSpec으로 확인한 뒤, 내 차례·멈춘 것·진행·다음 할 일 순서로 답한다. `확인 못 함`은 없는 것으로 바꾸지 않고 그대로 적게 해야 한다(MUST). 스킬의 description은 이 경우를 담고, AGENTS.md의 Orai 블록은 현황을 답하기 전에 `orai board`를 보라고 해야 한다(SHALL). 안내는 결정 요청이 열린 요청 목록에 나오지 않는다고 하지 않아야 한다(MUST NOT).

#### Scenario: 현황을 묻는다
- **WHEN** 생성된 `SKILL.md`를 읽는다
- **THEN** description에 진행 현황이 있고, "지금 어떤 경우인가"가 "현황" 절을 가리키며, 그 절에 `orai board`, "받기", 답하는 순서, `확인 못 함`이 있다

#### Scenario: AGENTS.md 블록
- **WHEN** `orai setup`이 쓴 AGENTS.md의 Orai 블록을 읽는다
- **THEN** 매 턴 지킬 것에 현황을 답하기 전에 `orai board`를 보라는 줄이 있다
