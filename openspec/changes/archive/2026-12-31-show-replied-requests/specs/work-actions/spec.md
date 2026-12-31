## MODIFIED Requirements

### Requirement: 회신 뒤 남은 일을 보인다
`orai todo done|reject|block`, `orai review approve|changes`, `orai reply`(`--thread`, `--deviation`, `--as user` 포함)는 보낸 결과 뒤에 자기가 받아 닫지 않은 요청(종류, 짧은 ID, 보낸 쪽, 상태)과 자기의 열린 인계(작업 이름, 첫 줄, 읽고 끝내는 명령)를 오래된 것부터 각각 셋까지, 나머지는 건수와 볼 명령으로 붙여야 한다(SHALL). 둘 다 없으면 아무것도 붙이지 않는다. 읽지 못하면 `확인 못 함`과 이유를 적고 종료 코드는 0이어야 한다(MUST). `--json` 출력에는 넣지 않는다.

#### Scenario: 하던 todo로 돌아간다
- **GIVEN** 역할이 todo A를 수락하고 A의 인계를 남긴 뒤 검토 요청 B를 받았다
- **WHEN** `orai review approve B`를 실행한다
- **THEN** 새 메시지가 없어도 출력에 A와 인계의 첫 줄이 있고 B는 없다

#### Scenario: 거듭 전환
- **GIVEN** A와 검토 요청 B를 두고 요청 C를 먼저 처리한다
- **WHEN** C에 판정을 보낸다
- **THEN** A와 B가 모두 나온다

#### Scenario: 남은 일이 없다
- **GIVEN** 다른 열린 요청과 인계가 없다
- **WHEN** `orai todo done <ID> <보고>`를 실행한다
- **THEN** 보낸 결과만 나온다

#### Scenario: 읽지 못한다
- **GIVEN** 닫기 표시 파일이 깨졌다
- **WHEN** 검토 요청에 판정을 보낸다
- **THEN** 회신은 보내지고 `남은 일: 확인 못 함`이 나오며 종료 코드는 0이다

#### Scenario: 회신 뒤 남은 일
- **GIVEN** 사용자가 받은 질문 A와 B가 열려 있다
- **WHEN** `orai reply A '답' --as user`를 실행한다
- **THEN** 보낸 결과 뒤에 B가 있고 A는 없다. 안내하는 명령에는 `--as user`가 있다

#### Scenario: 답했지만 닫지 않았다
- **GIVEN** 받은 결정 요청 A가 하나 있다
- **WHEN** `orai reply A --kind question '비용은?'`으로 되묻는다
- **THEN** 남은 일에 A가 `답함, 결정 대기`로 있다
