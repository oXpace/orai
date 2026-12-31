# work-actions Specification

## Purpose

작업을 맡기고 답하는 형식과 검토 요청·판정의 형식을 명령이 쓰게 해, 에이전트가 형식을 기억하지 않아도 되게 한다.

## Requirements

### Requirement: todo로 change의 작업을 맡긴다
`orai todo <역할> <change>[:<task>]`는 kind `todo`, thread `change/<change>`, 본문 첫 줄 `change: <change> task: <task>`로 보내야 한다(SHALL). 호출한 worktree에 그 change가 없으면 보내지 않아야 한다(MUST). `--name <짧은 이름>`이면 thread `todo/<짧은 이름>`, 첫 줄 `todo: <짧은 이름>`이다. 받는 사람 자리에 쉼표로 여럿(`a,b`)을 주면 같은 형식의 메시지 하나를 모두에게 보내고, 하나라도 선언되지 않은 받는 사람이면 아무에게도 보내지 않아야 한다(MUST).

#### Scenario: change의 task 맡기기
- **WHEN** `orai todo engineer add-x:1.2 --body "시나리오: ..."`를 실행한다
- **THEN** engineer가 받은 메시지는 kind `todo`, thread `change/add-x`, 첫 줄 `change: add-x task: 1.2`다

#### Scenario: 없는 change
- **WHEN** 호출한 worktree에 `openspec/changes/add-y`가 없을 때 `orai todo engineer add-y`를 실행한다
- **THEN** 아무 메시지도 보내지 않고 0이 아닌 코드로 끝난다

#### Scenario: 두 역할에 같은 todo
- **WHEN** `orai todo engineer,reviewer add-x:1.2`를 실행한다
- **THEN** 두 메일함에 같은 ID의 todo가 하나씩 들어가고, `to`에 둘이 있으며 thread와 첫 줄은 한 수신자일 때와 같다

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
`orai todo list`는 자기 메일함의 받은 todo와 보낸 todo 가운데 `orai todo`가 쓰는 첫 줄 형식의 것을 마지막 상태와 함께 보여 줘야 하고, 닫힌 것은 `--all`일 때만 보여 줘야 한다(SHALL). 완료·반려된 것, 요청자가 정리하거나 대체한 것, 이 컴퓨터에서 `--close`로 표시한 것이 닫힌 것이다. `--all`은 이를 상태(`대체됨 → <새 ID>`, `정리됨`, `닫음`)로 구분하되 답으로 끝난 것은 그 상태를 유지한다. 다른 역할의 메일함을 읽거나 메시지를 받음 처리하지 않아야 한다(MUST).

#### Scenario: 보낸 todo의 상태
- **GIVEN** 보낸 todo에 받는 쪽이 `상태: 수락`으로 회신했다
- **WHEN** 보낸 쪽이 `orai todo list`를 실행한다
- **THEN** 그 todo의 상태는 수락이고, 회신은 받지 않은 메시지로 남는다

#### Scenario: 대체한 todo
- **GIVEN** 요청자가 todo A를 `orai inbox --settle A --superseded-by B`로 대체했다
- **WHEN** 요청자와 받은 쪽이 각각 `orai todo list`와 `orai todo list --all`을 실행한다
- **THEN** 기본 목록에는 A가 없고, `--all`에는 A가 `대체됨 → B`로 나온다

#### Scenario: 이 컴퓨터에서 닫은 todo
- **GIVEN** 보낸 쪽이 답이 없는 todo를 `orai inbox --close --sent <ID>`로 닫았다
- **WHEN** 보낸 쪽이 `orai todo list --all`을 실행한다
- **THEN** 그 todo의 상태는 `닫음`이고, 기본 목록에는 나오지 않는다

#### Scenario: 두 역할 중 하나만 정리했다
- **GIVEN** 두 역할에 보낸 todo를 한 역할에 대해서만 정리했고 다른 역할은 답하지 않았다
- **WHEN** 보낸 쪽이 `orai todo list`를 실행한다
- **THEN** 그 todo가 역할마다의 상태와 함께 나온다

### Requirement: 검토 요청은 커밋을 고정한다
`orai review <역할> <change>`는 kind `review_request`, thread `change/<change>`, 첫 줄 `change: <change> commit: <HEAD SHA>`로 보내야 한다(SHALL). 호출한 worktree에 커밋하지 않은 변경이 있으면 보내지 않아야 한다(MUST). `--commit <rev>`를 주면 worktree의 변경과 무관하게 그 커밋의 전체 SHA를 적고, change가 그 커밋 안에 없으면 보내지 않아야 한다(MUST).

#### Scenario: 커밋하지 않은 변경
- **GIVEN** 추적 파일 하나를 고치고 커밋하지 않았다
- **WHEN** `orai review manager add-x`를 실행한다
- **THEN** 보내지 않고 커밋이 필요하다고 알린다

#### Scenario: 넘어간 뒤 앞 커밋의 검토
- **GIVEN** 지금 브랜치에는 `openspec/changes/add-x`가 없고 커밋하지 않은 변경이 있으며, 커밋 A에는 그 change가 있다
- **WHEN** `orai review manager add-x --commit A`를 실행한다
- **THEN** 첫 줄이 `change: add-x commit: <A의 전체 SHA>`인 요청을 보낸다

#### Scenario: 없는 커밋
- **WHEN** `orai review manager add-x --commit <없는 커밋>`을 실행한다
- **THEN** HEAD로 대신하지 않고 보내지 않으며 종료 코드 2로 끝난다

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
`orai todo --batch <파일|->`는 JSON 배열의 항목마다 단건 `orai todo`와 같은 kind·thread·첫 줄로 보내고, 항목마다 받는 사람, thread, 메시지 ID, 결과(sent, skipped, failed, partial)를 보여 줘야 한다(SHALL). 항목의 `to`는 쉼표로 여럿을 받는다. 보내기 전에 모든 항목을 검사해 하나라도 잘못되면 아무것도 보내지 않아야 한다(MUST). 같은 thread·첫 줄의 todo를 그 받는 사람이 자기에게서 이미 받았으면 그 받는 사람에게는 보내지 않고, 항목의 받는 사람이 모두 받았으면 skipped와 기존 ID를 보여야 한다(SHALL). 일부 받는 사람에게만 배달된 항목은 partial로 보이고, 다시 실행하면 배달되지 않은 받는 사람에게만 보낸다.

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

#### Scenario: 여러 수신자 항목이 일부만 배달됐다
- **GIVEN** `{"to":"engineer,reviewer","change":"add-x"}` 항목이 engineer에게만 배달되고 reviewer에게는 실패했다
- **WHEN** 같은 목록으로 다시 실행한다
- **THEN** 첫 실행은 그 항목을 partial로 보이고 종료 코드 1로 끝나며, 다시 실행하면 reviewer에게만 보내고 engineer는 두 번 받지 않는다

### Requirement: 맡긴 요청에 시한을 건다
`orai todo`와 `orai review`의 `--follow-up <기간>`은 받는 사람이 하나인 요청에 시한 타이머를 보낸 쪽 메일함의 `follow-ups/<요청-ID>.json`(AMQ와 같은 schema 1)에 남겨야 한다(SHALL). 받는 사람이 둘 이상이면 거부한다. 시한이 지났을 때 그 요청이 아직 열려 있으면 보낸 쪽 메일함에 kind `status`, label `follow-up`, refs에 요청 ID를 단 알림 메시지를 한 번 넣어 깨우고 타이머를 지워야 한다(MUST). 닫혔으면 알리지 않고 타이머만 지운다. 역할 세션의 알림기와 `orai inbox`가 시한 지난 타이머를 처리하고, 같은 타이머의 알림은 여러 번 생기지 않는다.

#### Scenario: 시한까지 닫히지 않았다
- **GIVEN** `orai todo engineer add-x --follow-up 1h`로 보낸 todo가 1시간 뒤에도 수락만 받았다
- **WHEN** 시한이 지난 뒤 보낸 쪽 알림기가 메일함을 본다
- **THEN** 보낸 쪽에 label `follow-up`인 알림 메시지 하나가 새 메시지로 들어오고 타이머는 사라진다

#### Scenario: 시한 전에 닫혔다
- **GIVEN** `--follow-up 1h`로 보낸 todo에 30분 뒤 `상태: 완료`가 왔다
- **WHEN** 시한이 지난 뒤 처리한다
- **THEN** 알림 메시지는 생기지 않고 타이머는 사라진다

#### Scenario: 여러 받는 사람
- **WHEN** `orai todo engineer,reviewer add-x --follow-up 1h`를 실행한다
- **THEN** 보내지 않고 종료 코드 2로 끝난다

### Requirement: 저장소 밖의 산출물을 검토 요청한다
`orai review <역할> <change> --target <URL|경로> [--revision <판본>]`은 worktree를 검사하지 않고 첫 줄 `change: <change> target: <대상>[ rev: <판본>]`로 검토 요청을 보내야 한다(SHALL). change 대신 `--name <이름>`이면 thread는 `review/<이름>`, 첫 줄은 `review: <이름> target: …`이다. `--commit`과 `--target`을 함께 쓰거나, `--target` 없이 `--revision`이나 `--name`을 쓰거나, 값이 비었거나 공백이 있으면 보내지 않고 종료 코드 2로 끝나야 한다(MUST). 판정, `--again`, 열린 요청 추적은 커밋 검토와 같다.

#### Scenario: change 없는 이슈의 검토
- **GIVEN** 커밋하지 않은 변경이 있는 worktree
- **WHEN** `orai review manager --name plan --target https://example.com/7 --revision v2`를 실행한다
- **THEN** thread `review/plan`, 첫 줄 `review: plan target: https://example.com/7 rev: v2`인 요청을 보낸다

#### Scenario: 외부 대상의 재검토
- **GIVEN** 판본 1의 검토에 수정 요청 판정을 받았다
- **WHEN** 같은 대상을 `--revision 2 --again <판정-ID>`로 요청한다
- **THEN** 앞 회차는 닫혀 있고, 새 요청은 판본 2를 적고 그 판정을 가리키며 열려 있다

#### Scenario: 함께 쓸 수 없는 옵션
- **WHEN** `--commit`과 `--target`을 함께 준다
- **THEN** 아무것도 보내지 않고 종료 코드 2로 끝난다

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

### Requirement: 이번 작업에서 확인하지 않은 문서를 보인다
HEAD를 검토해 달라는 `orai review`와 `orai todo done`은 보낸 결과 뒤에, 이번 작업이 바꾼 경로를 설명하는데 고치지도 확인을 기록하지도 않은 문서를 한 줄로 이름 대야 한다(SHALL). `--json`은 `docs_to_check`에 모두 싣는다. 이번 작업은 원격 기본 브랜치에도, 역할 worktree면 main checkout이 체크아웃한 커밋에도 없는 커밋과 커밋하지 않은 변경이다. 보내기를 막거나 종료 코드를 바꾸지 않아야 하고(MUST NOT), 기준을 정하지 못하거나 비교에 실패하면 아무것도 보이지 않는다.

#### Scenario: 문서를 두고 검토를 요청했다
- **GIVEN** 역할이 자기 worktree에서 `src/a.go`를 바꿔 커밋했고 표의 `"src/**" = ["docs/guide.md#Run"]`은 그대로다
- **WHEN** `orai review <역할> <change>`를 실행한다
- **THEN** 요청이 가고 `문서 확인:` 줄이 `docs/guide.md#Run`을 이름 대며 종료 코드는 0이다

#### Scenario: 이번 작업 전부터 낡았다
- **GIVEN** 기준 브랜치에서 이미 `docs/lib.md`가 낡았고 이번 작업은 `lib/`를 바꾸지 않았다
- **WHEN** 검토를 요청한다
- **THEN** `docs/lib.md`를 보이지 않는다

#### Scenario: 고쳤거나 확인했다
- **GIVEN** 경로를 바꾼 뒤 문서를 고쳐 커밋했거나 `Docs-Checked`를 남겼다
- **WHEN** 검토를 요청한다
- **THEN** 그 문서를 보이지 않고 `--json`에 `docs_to_check`가 없다

#### Scenario: 기준이 없다
- **GIVEN** 원격이 없는 저장소의 main checkout에서 일했다
- **WHEN** `orai todo done <ID> <보고>`를 실행한다
- **THEN** 회신만 나온다

#### Scenario: 지금 worktree를 검토하는 것이 아니다
- **GIVEN** `--commit`이나 `--target`을 줬다
- **WHEN** 검토를 요청한다
- **THEN** 문서를 보이지 않는다
