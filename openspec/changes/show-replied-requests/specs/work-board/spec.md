## MODIFIED Requirements

### Requirement: board는 읽기만 하고 제목과 본문을 싣지 않는다
board는 메시지를 받거나 닫거나 보내지 않고, 알림 기록과 follow-up 타이머를 바꾸지 않으며, 저장 상태를 두지 않아야 한다(MUST NOT). 요청에서는 머리말의 ID, 보낸 쪽, 받은 쪽, kind, thread, 시각과 판정한 상태만 써야 한다(MUST). 제목과 본문은 글과 JSON 어디에도 싣지 않아야 하고(MUST NOT), 회신의 상태 줄이 Orai가 쓰는 값이 아니면 그 글 대신 `답 있음, 상태 미확인`으로 보여야 한다(MUST).

#### Scenario: 실행 전후의 파일
- **GIVEN** 받지 않은 메시지, 열린 요청, 시한이 지난 타이머가 있는 프로젝트
- **WHEN** `orai board`, `orai board --json`, `orai board --changes`를 실행한다
- **THEN** 메일함과 `.orai/`의 파일이 그대로다

#### Scenario: 본문이 보이지 않는다
- **GIVEN** 제목과 본문이 있는 요청들, 그리고 둘째 줄이 `상태: <임의의 글>`인 회신을 받은 todo
- **WHEN** `orai board`와 `orai board --json`을 실행한다
- **THEN** 제목, 본문, 그 임의의 글이 출력에 없고 todo의 상태는 `답 있음, 상태 미확인`이다

#### Scenario: 되묻기만 한 요청
- **GIVEN** lead가 받은 결정 요청에 되묻는 질문만 보냈다
- **WHEN** lead가 `orai board`와 `orai board --json`을 실행한다
- **THEN** 그 요청의 상태가 `orai inbox --open`과 같은 `답함, 결정 대기`다
