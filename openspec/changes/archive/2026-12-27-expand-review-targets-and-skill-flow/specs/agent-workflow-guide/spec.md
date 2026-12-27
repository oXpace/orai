## ADDED Requirements

### Requirement: 요청을 닫는 회신을 구분한다
안내는 요청 유형(`todo`, `review_request`, `question`, `status`)을 고르는 예와, 유형마다 요청을 닫는 회신과 계속 열어 두는 회신을 보여 줘야 한다(SHALL). todo는 완료·반려만, 검토는 판정만 닫고, 수락·막힘·진행 공유와 읽음은 닫지 않는다고 적어야 한다(MUST).

#### Scenario: 닫힘 기준 표
- **WHEN** 생성된 `references/messages.md`를 읽는다
- **THEN** 유형마다 닫힘과 계속 열림을 나눈 표와, `inbox --open --sent`·`--why`로 확인하는 예가 있다

### Requirement: 판정 뒤에 이어질 일을 확인한다
안내는 판정을 보내거나 받은 뒤 이어진 todo의 막힘이 풀렸는지 확인해 이어 하고, 수정 요청은 `--again`으로 다시 검토받고, 후속 요청이 빠졌는지 보낸 요청으로 확인하고, 턴을 끝내기 전에 받은 요청과 보낸 요청을 함께 보게 해야 한다(SHALL). 추가 수신 확인이나 같은 일의 새 todo를 요구하지 않아야 한다(MUST).

#### Scenario: 판정 뒤 확인
- **WHEN** 생성된 `references/roles.md`를 읽는다
- **THEN** 판정 뒤 todo 재개, 재검토, 후속 요청 확인, 턴을 끝내기 전 확인이 있다
