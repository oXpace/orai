## MODIFIED Requirements

### Requirement: 본문 입력
`orai send`와 `orai reply`(그리고 `orai msg send|reply`)는 본문을 위치 인자, `--body`, `--file`, 파이프된 표준 입력 가운데 하나로 받아야 한다(SHALL). 본문 없이 표준 입력이 대화형 터미널이면 입력을 읽기 전에 종료 코드 1로 거부해야 한다(MUST). 본문 위치 인자가 정확히 `-`이면 `send`, `reply`, `handoff`, `todo`와 그 회신, `review`와 그 판정은 표준 입력에서 본문을 읽어야 한다(SHALL). 이때 표준 입력이 대화형 터미널이면 읽기 전에 거부하고, `--body`나 `--file`과 함께 주면 보내지 않아야 한다(MUST).

#### Scenario: 본문을 인자로 보낸다
- **WHEN** `orai send dev "확인 부탁"`을 실행한다
- **THEN** dev의 `inbox/new`에 본문이 "확인 부탁"인 메시지가 생긴다

#### Scenario: 대화형 터미널에서 본문이 없다
- **WHEN** 표준 입력이 터미널인 상태에서 본문 없이 `orai msg send dev`를 실행한다
- **THEN** 입력을 기다리지 않고 종료 코드 1로 끝나며, 오류가 `--body, --file, or piped stdin`을 안내한다
- **AND** 메시지가 보내지지 않는다

#### Scenario: 본문 자리의 `-`와 heredoc
- **WHEN** `orai todo pm --name some-task - <<'EOF'`로 여러 줄 본문을 넘긴다
- **THEN** pm이 받은 todo의 본문은 그 여러 줄이고 글자 `-`가 아니다

#### Scenario: 터미널에서 `-`
- **WHEN** 표준 입력이 터미널인 상태에서 `orai send dev -`를 실행한다
- **THEN** 입력을 기다리지 않고 0이 아닌 종료 코드로 끝나며 메시지가 보내지지 않는다

### Requirement: 메시지 명령의 기본 출력은 글이다
`orai inbox`, `send`, `reply`는 기본으로 글을 출력해야 한다(SHALL). 메시지는 `orai read`와 같은 머리말 줄과 본문으로, 보내기와 회신은 ID·받는 쪽·thread·kind를 담은 한 줄로 낸다. `--json`이면 이전과 같은 JSON을 내야 한다(MUST).

#### Scenario: 텍스트가 기본이다
- **WHEN** `orai inbox <ID>`를 실행한다
- **THEN** `== message <ID>`, `from:`, `kind:` 줄과 본문이 그대로 나온다

#### Scenario: --json은 전체 기록이다
- **WHEN** `orai send <역할> '본문' --json`을 실행한다
- **THEN** JSON 객체가 나온다

#### Scenario: 한도만큼 받았다
- **GIVEN** 받지 않은 메시지가 한도보다 많다
- **WHEN** `orai inbox --all --limit 1`을 실행한다
- **THEN** 더 있을 수 있으니 `orai inbox --all`을 다시 실행하라는 줄이 나온다

### Requirement: 받지 않고 머리말만 본다
인자 없는 `orai inbox`(같은 뜻의 `--headers`, `--peek`)는 받지 않은 메시지마다 ID, 보낸 쪽, kind, thread, 제목만 보여 줘야 한다(SHALL). 본문을 보여 주거나 메시지를 받지 않아야 하고, 한 건씩 `orai inbox <ID>`로 열라고 알려야 한다(MUST). 받지 않은 메시지를 본문과 함께 한꺼번에 받는 것은 `orai inbox --all`(`--limit N`, 기본 20)뿐이어야 한다(SHALL). `--limit`은 `--all`이나 `--open`과만 쓴다.

#### Scenario: 받지 않고 머리말 보기
- **GIVEN** 제목이 `todo: add-x`인 받지 않은 todo
- **WHEN** `orai inbox --headers`를 실행한다
- **THEN** 출력에 그 제목이 있고 본문은 없으며 메시지는 받지 않은 채로 남는다

#### Scenario: 긴 보고와 짧은 승인 회신
- **GIVEN** 받지 않은 긴 진행 보고와 짧은 승인 회신
- **WHEN** 인자 없는 `orai inbox`를 두 번 실행한 뒤 보고만 `orai inbox <ID>`로 연다
- **THEN** 두 목록에는 둘 다 있고 메일함은 바뀌지 않으며, 그다음 목록에는 승인 회신만 남는다

#### Scenario: 한꺼번에 받기
- **GIVEN** 받지 않은 메시지 둘
- **WHEN** `orai inbox --all`을 실행한다
- **THEN** 둘 다 본문과 함께 나오고 받은 것이 된다

### Requirement: 받은 편지 목록은 답하지 않은 요청을 알린다
`orai inbox`(목록)와 `orai inbox --all`의 글 출력은 자기가 받고 아직 닫히지 않은 요청(`orai inbox --open`과 같은 판정)이 있으면 kind별 수와 `orai inbox --open` 안내를 끝에 알려야 한다(SHALL). 형식과 상관없이 kind로 센다. 자기 메일함만 읽는다. 그 수가 10건 이상이면 같은 줄에 조건으로 일괄 정리하는 명령(`orai inbox --close --before 14d --dry-run`)도 알려야 한다(SHALL).

#### Scenario: 답하지 않은 요청
- **GIVEN** 받은 todo 두 개 가운데 하나에만 `상태: 완료` 줄로 답했다
- **WHEN** `orai inbox`를 실행한다
- **THEN** 출력 끝에 닫히지 않은 todo 1건과 `orai inbox --open`이 나온다

#### Scenario: 자유 형식 질문
- **GIVEN** `orai send`로 받은, 답하지 않은 question 하나
- **WHEN** `orai inbox`를 실행한다
- **THEN** 출력 끝에 닫히지 않은 question 1건이 나온다

#### Scenario: 열린 요청이 많다
- **GIVEN** 답하지 않은 받은 question 10건
- **WHEN** `orai inbox`를 실행한다
- **THEN** 출력 끝 줄에 question 10건과 `orai inbox --close --before 14d --dry-run`이 나온다

### Requirement: 받은 요청마다 닫는 명령을 보인다
`orai inbox --all`과 `orai inbox <ID>`는 받은 질문·todo·검토 요청을 보일 때 그 요청을 닫는 명령을 `닫기:` 줄로 함께 보여야 한다(SHALL): 질문은 `orai reply`, todo는 `orai todo done`과 `reject`, 형식 있는 검토 요청은 `orai review approve`와 `changes`. 요청이 아닌 메시지와 자기에게 보낸 메시지에는 붙이지 않는다.

#### Scenario: 받은 질문과 todo
- **GIVEN** 받지 않은 question, todo, status가 하나씩 있다
- **WHEN** `orai inbox --all`을 실행한다
- **THEN** question 아래 `닫기: orai reply <ID>`, todo 아래 `닫기: orai todo done <ID>`가 있고 `닫기:` 줄은 둘뿐이다
