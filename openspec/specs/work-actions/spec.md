# work-actions Specification

## Purpose

작업을 맡기고 답하는 형식과 검토 요청·판정의 형식을 명령이 쓰게 해, 에이전트가 형식을 기억하지 않아도 되게 한다.

## Requirements

### Requirement: todo로 change의 작업을 맡긴다
`orai todo <역할> <change>[:<task>]`는 kind `todo`, thread `change/<change>`, 본문 첫 줄 `change: <change> task: <task>`로 보내야 한다(SHALL). 호출한 worktree에 그 change가 없으면 보내지 않아야 한다(MUST). `--name <짧은 이름>`이면 thread `todo/<짧은 이름>`, 첫 줄 `todo: <짧은 이름>`이다.

#### Scenario: change의 task 맡기기
- **WHEN** `orai todo engineer add-x:1.2 --body "시나리오: ..."`를 실행한다
- **THEN** engineer가 받은 메시지는 kind `todo`, thread `change/add-x`, 첫 줄 `change: add-x task: 1.2`다

#### Scenario: 없는 change
- **WHEN** 호출한 worktree에 `openspec/changes/add-y`가 없을 때 `orai todo engineer add-y`를 실행한다
- **THEN** 아무 메시지도 보내지 않고 0이 아닌 코드로 끝난다

### Requirement: 받은 todo에 상태로 회신한다
`orai todo accept|reject|block|done <ID>`는 자기가 받은 kind `todo` 메시지에만, 원본의 첫 줄과 `상태: 수락|반려|막힘|완료` 줄로 kind `status` 회신을 보내야 한다(SHALL). `reject`, `block`, `done`은 본문(이유, 필요한 것, 보고)이 없으면 거부해야 한다(MUST).

#### Scenario: 완료 회신
- **GIVEN** 받은 todo의 첫 줄이 `change: add-x task: 1.2`다
- **WHEN** `orai todo done <ID> --file report.md`를 실행한다
- **THEN** 회신의 첫 줄은 `change: add-x task: 1.2`, 둘째 줄은 `상태: 완료`, kind는 `status`다

#### Scenario: 이유 없는 반려
- **WHEN** 본문 없이 `orai todo reject <ID>`를 실행한다
- **THEN** 보내지 않고 이유가 필요하다고 알린다

#### Scenario: todo가 아닌 메시지
- **GIVEN** kind가 question인 받은 메시지
- **WHEN** `orai todo done <그 ID>`를 실행한다
- **THEN** 보내지 않고 todo가 아니라고 알린다

### Requirement: todo 목록은 자기 메일함만 본다
`orai todo list`는 자기 메일함의 받은 todo와 보낸 todo 가운데 `orai todo`가 쓰는 첫 줄 형식의 것을 마지막 상태와 함께 보여 줘야 하고, 완료·반려된 것은 `--all`일 때만 보여 줘야 한다(SHALL). 다른 역할의 메일함을 읽거나 메시지를 받음 처리하지 않아야 한다(MUST).

#### Scenario: 보낸 todo의 상태
- **GIVEN** 보낸 todo에 받는 쪽이 `상태: 수락`으로 회신했다
- **WHEN** 보낸 쪽이 `orai todo list`를 실행한다
- **THEN** 그 todo의 상태는 수락이고, 회신은 받지 않은 메시지로 남는다

### Requirement: 검토 요청은 커밋을 고정한다
`orai review <역할> <change>`는 kind `review_request`, thread `change/<change>`, 첫 줄 `change: <change> commit: <HEAD SHA>`로 보내야 한다(SHALL). 호출한 worktree에 커밋하지 않은 변경이 있으면 보내지 않아야 한다(MUST).

#### Scenario: 커밋하지 않은 변경
- **GIVEN** 추적 파일 하나를 고치고 커밋하지 않았다
- **WHEN** `orai review manager add-x`를 실행한다
- **THEN** 보내지 않고 커밋이 필요하다고 알린다

### Requirement: 회신과 검토 요청은 job 결과를 인용한다
`orai todo done`, `orai review <역할> <change>`, `orai review approve|changes`는 `--job <ID>`(여러 번)를 받아, 상태·판정 줄 다음에 job마다 `job: <ID> <task> <상태> (<지금 코드와 같은지>)` 줄을 써야 한다(SHALL). 없는 job ID면 보내지 않아야 한다(MUST).

#### Scenario: 완료 보고에 검사 결과
- **GIVEN** 통과한 job `J`가 있다
- **WHEN** `orai todo done <ID> --job J --file report.md`를 실행한다
- **THEN** 회신의 셋째 줄은 `job: J check passed (code: same as now)` 꼴이다

### Requirement: 판정은 두 가지로 회신한다
`orai review approve|changes <ID>`는 자기가 받은 `review_request`에만, 원본의 첫 줄과 `판정: 승인|수정 요청` 줄로 kind `review_response` 회신을 보내야 한다(SHALL). `changes`는 본문이 없으면 거부해야 한다(MUST).

#### Scenario: 수정 요청
- **WHEN** `orai review changes <ID> --body "시나리오 2의 테스트가 없다"`를 실행한다
- **THEN** 회신의 둘째 줄은 `판정: 수정 요청`, kind는 `review_response`다

### Requirement: 수락 회신은 받는 쪽을 깨우지 않는다
`orai todo accept <ID>`의 회신은 머리말에 `notify: passive`를 넣어 보내야 한다(SHALL). `reject`, `block`, `done` 회신에는 넣지 않아야 한다(MUST).

#### Scenario: 수락과 완료
- **WHEN** 받은 todo에 `orai todo accept <ID>`로, 다른 todo에 `orai todo done <ID> --body 보고`로 회신한다
- **THEN** 수락 회신의 머리말에는 `notify: passive`가 있고 완료 회신에는 없다

### Requirement: 여러 todo를 한 번에 맡긴다
`orai todo --batch <파일|->`는 JSON 배열의 항목마다 단건 `orai todo`와 같은 kind·thread·첫 줄로 보내고, 항목마다 받는 사람, thread, 메시지 ID, 결과(sent, skipped, failed)를 보여 줘야 한다(SHALL). 보내기 전에 모든 항목을 검사해 하나라도 잘못되면 아무것도 보내지 않아야 한다(MUST). 같은 받는 사람·thread·첫 줄의 todo를 자기가 이미 보냈으면 그 항목은 보내지 않고 skipped와 기존 ID를 보여야 한다(SHALL).

#### Scenario: 두 역할에 서로 다른 과제
- **GIVEN** 역할 `engineer`, `reviewer`와 change `add-x`
- **WHEN** `[{"to":"engineer","change":"add-x","task":"1.1"},{"to":"reviewer","name":"check-a","body":"…"}]`로 `orai todo --batch -`를 실행한다
- **THEN** engineer는 thread `change/add-x`, 첫 줄 `change: add-x task: 1.1`인 todo를, reviewer는 thread `todo/check-a`인 todo를 받고 두 항목 모두 sent다

#### Scenario: 잘못된 항목이 하나 있다
- **GIVEN** 세 항목 가운데 하나의 `to`가 선언되지 않은 역할이다
- **WHEN** `orai todo --batch list.json`을 실행한다
- **THEN** 아무에게도 보내지 않고 그 항목 번호와 이유를 알리며 종료 코드 2로 끝난다

#### Scenario: 다시 실행한다
- **GIVEN** 같은 목록으로 한 번 실행해 첫 항목만 배달됐다
- **WHEN** 같은 목록으로 다시 실행한다
- **THEN** 첫 항목은 skipped와 처음 ID로 나오고 나머지만 보내진다
