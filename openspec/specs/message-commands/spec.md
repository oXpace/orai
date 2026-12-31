# message-commands Specification

## Purpose

역할과 사용자가 메시지를 받고, 보내고, 회신하는 CLI 명령의 이름, 입력, 신원, 출력 계약을 정한다.

## Requirements

### Requirement: 역할 세션의 보내는 사람은 그 역할로 고정된다
역할 세션 안에서 메시지 명령의 신원은 그 역할이어야 하며(SHALL), `--as`로 바꾸려 하면 거부해야 한다(MUST). 역할 세션 밖에서는 `--as user`가 있어야 한다. 환경의 역할 신원이 서로 맞지 않거나 형식이 틀리면 거부한다.

#### Scenario: 역할 세션에서 --as를 쓴다
- **GIVEN** `lead` 역할 세션
- **WHEN** `orai msg inbox --as user`를 실행한다
- **THEN** "cannot override" 오류와 종료 코드 1로 끝난다

#### Scenario: 세션 밖에서 --as 없이 쓴다
- **WHEN** 역할 세션 밖에서 `orai msg inbox`를 실행한다
- **THEN** `--as user`를 안내하며 종료 코드 1로 끝난다

#### Scenario: 환경 신원이 어긋난다
- **GIVEN** `ORAI_ROLE=lead`이고 `AM_ME=dev`다
- **WHEN** `orai msg inbox`를 실행한다
- **THEN** 신원이 불완전하다는 오류로 끝난다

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

### Requirement: ID로 받으면 그 메시지만 받는다
`orai msg inbox <ID>`는 그 메시지만 `cur/`로 옮기고 receipt를 남겨야 한다(SHALL). 다른 대기 메시지는 그대로 둔다.

#### Scenario: 두 메시지 중 하나를 받는다
- **GIVEN** `inbox/new`에 A와 B
- **WHEN** `orai msg inbox A`를 실행한다
- **THEN** A만 반환되고 B는 `inbox/new`에 남는다

### Requirement: 이미 받은 메시지는 다시 처리하게 하지 않는다
이미 받은 메시지를 ID로 다시 받으면 본문 없이 머리말과 `already received`, 받은 시각만 출력해야 한다(SHALL). `--json`이면 `"already_received": true`로 낸다. `--again`을 주면 본문을 다시 보여 준다.

#### Scenario: 알림이 늦게 도착했다
- **GIVEN** 전체 수신으로 이미 받은 메시지 A
- **WHEN** `orai msg inbox A`를 실행한다
- **THEN** 출력에 `already received`가 있고 본문이 없다

### Requirement: 짧은 명령은 msg 명령과 같다
`orai inbox|send|reply`는 같은 인자에 대해 `orai msg inbox|send|reply`와 같은 출력과 종료 코드를 내야 한다(SHALL).

#### Scenario: 두 이름의 출력이 같다
- **WHEN** 같은 메일함 상태에서 `orai inbox --peek`와 `orai msg inbox --peek`를 실행한다
- **THEN** 두 출력과 종료 코드가 같다

### Requirement: 에이전트 명령 이름은 역할 이름이 될 수 없다
`search`, `read`, `code`, `inbox`, `send`, `reply`, `job`, `todo`, `review`, `role`, `board`는 예약어여야 하며 `orai.toml`의 역할 이름으로 쓰면 거부해야 한다(MUST).

#### Scenario: 예약어 역할
- **GIVEN** `[roles.search]`가 있는 `orai.toml`
- **WHEN** 설정을 읽는다
- **THEN** 예약어라는 오류로 거부된다

#### Scenario: job 역할
- **GIVEN** `[roles.job]`이 있는 `orai.toml`
- **WHEN** 설정을 읽는다
- **THEN** 예약어라는 오류로 거부된다

#### Scenario: todo 역할
- **GIVEN** `[roles.todo]`가 있는 `orai.toml`
- **WHEN** 설정을 읽는다
- **THEN** 예약어라는 오류로 거부된다

#### Scenario: role 역할
- **GIVEN** `[roles.role]`이 있는 `orai.toml`
- **WHEN** 설정을 읽는다
- **THEN** 예약어라는 오류로 거부된다

#### Scenario: board 역할
- **GIVEN** `[roles.board]`가 있는 `orai.toml`
- **WHEN** 설정을 읽는다
- **THEN** 예약어라는 오류로 거부된다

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

### Requirement: reply는 thread로 대상을 고를 수 있다
`orai reply --thread <thread>`는 자기 받은편지함에서 그 thread의, 자기가 보내지 않은 가장 최근 메시지에 답해야 한다(SHALL). 그런 메시지가 없으면 보내지 않아야 한다(MUST).

#### Scenario: 같은 thread에 다시 답하기
- **GIVEN** thread `change/add-x`에서 메시지 두 개를 받았다
- **WHEN** `orai reply --thread change/add-x '확인했다'`를 실행한다
- **THEN** 답장의 refs는 나중에 받은 메시지의 ID다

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

### Requirement: 메시지 ID는 끝 8자리로 줄여 쓸 수 있다
메시지 ID를 받는 명령(`orai inbox <ID>`, `orai read`, `orai reply`, `orai todo`와 `orai review`의 회신, `--again`)은 ID 끝의 16진수 8자리만 받아도 자기 메일함에서 그것으로 끝나는 메시지 하나를 찾아야 한다(SHALL). 둘 이상이 맞으면 아무것도 하지 않고 후보 ID를 알려야 한다(MUST). 전체 ID는 그대로 받는다.

#### Scenario: 짧은 ID로 받기
- **GIVEN** ID가 `…_pid21786_6f12ab34`인 받지 않은 메시지
- **WHEN** `orai inbox 6f12ab34`를 실행한다
- **THEN** 그 메시지가 전문으로 나오고 받은 것이 된다

#### Scenario: 겹치는 짧은 ID
- **GIVEN** 자기 메일함에 끝 8자리가 같은 메시지가 둘 있다
- **WHEN** 그 8자리로 `orai reply`를 실행한다
- **THEN** 보내지 않고 두 전체 ID를 알린다

### Requirement: 여러 받는 사람에게 한 번에 보낸다
`orai send`의 받는 사람 자리에 쉼표로 여럿을 주면 한 메시지를 모두에게 배달해야 한다(SHALL). 하나라도 선언되지 않은 받는 사람이면 아무에게도 보내지 않고, 둘 이상인데 `--thread`가 없으면 거부해야 한다(MUST). 일부만 배달됐으면 성공으로 보고하지 않는다. 그때 결과에는 메시지 ID와 `delivery`(배달된 받는 사람 `delivered`, 실패한 받는 사람 `failed`, 시도하지 않은 받는 사람 `pending`, 오류 `error`)를 내고 종료 코드 1로 끝나야 하며(MUST), 다시 보내지 않는다. `orai todo`와 `orai reply`도 같은 결과를 낸다.

#### Scenario: 두 역할에게 보내기
- **GIVEN** 역할 `manager`와 `engineer`가 선언돼 있다
- **WHEN** `orai send manager,engineer --thread change/add-x '결과'`를 실행한다
- **THEN** 두 메일함에 같은 ID의 메시지가 하나씩 들어가고 `to`에 둘이 있다

#### Scenario: thread 없이 여럿
- **WHEN** `orai send manager,engineer '결과'`를 실행한다
- **THEN** 아무에게도 보내지 않고 종료 코드 2로 끝난다

#### Scenario: 일부만 배달됐다
- **GIVEN** `manager,engineer,reviewer` 가운데 engineer의 메일함에 쓸 수 없다
- **WHEN** `orai send manager,engineer,reviewer --thread t '…' --json`을 실행한다
- **THEN** 결과의 `delivery`가 delivered `manager`, failed `engineer`, pending `reviewer`이고 종료 코드는 1이며, 보낸 쪽 사본이 남는다

### Requirement: 여러 ID를 한 번에 받는다
`orai inbox`에 ID를 여럿 주면 ID마다 받거나, 이미 받았다고 하거나, 찾을 수 없다고 알려야 한다(SHALL). 찾지 못한 ID가 있어도 나머지는 처리하고 종료 코드 1로 끝나야 한다(MUST). ID가 하나일 때의 출력은 바뀌지 않는다.

#### Scenario: 알림 하나의 세 ID
- **GIVEN** 받지 않은 A, 이미 받은 B, 없는 ID C
- **WHEN** `orai inbox A B C`를 실행한다
- **THEN** A는 전문으로 나와 받은 것이 되고, B는 `already received`, C는 찾을 수 없다고 나오며 종료 코드는 1이다

### Requirement: 닫히지 않은 요청을 다시 찾는다
`orai inbox --open`은 자기 메일함에서 받은 요청(kind question, todo, review_request와 결정 요청) 가운데 닫히지 않은 것을, `--open --sent`는 자기가 보낸 요청 가운데 닫히지 않은 것을 보여 줘야 한다(SHALL). 메시지를 받음 처리하거나 본문을 보여 주거나 다른 역할의 메일함을 읽지 않아야 한다(MUST). 요청은 기대한 답(question에는 answer, review_request에는 판정 줄이나 review_response, todo에는 원본 형식과 상관없이 마지막 상태 줄이 `상태: 완료`·`상태: 반려`인 회신)이나 처리 표시로만 닫힌다. 진행 상황 회신(`상태: 수락`, `상태: 막힘`)으로는 닫히지 않고, 그 상태가 목록의 상태로 보여야 한다(SHALL). 받은 쪽이 요청자에게 닫지 않는 회신(진행 상황, 되묻기, 이탈 이유, 판정 줄 없는 회신)만 보냈으면 답이 없다고 하지 않고, 답했다는 것과 아직 기다리는 것을 함께 보여야 한다(MUST): question은 `답함, 최종 답 대기`, 결정 요청은 `답함, 결정 대기`, review_request는 `답함, 판정 대기`, 상태 줄 없는 todo는 `답 있음, 상태 미확인`. `답 없음`은 받은 쪽이 아무 회신도 하지 않은 요청에만 쓴다. 글과 `--json`, 보낸 쪽과 받은 쪽이 같은 말을 쓴다.

#### Scenario: 읽은 질문 뒤에 참고 메시지가 왔다
- **GIVEN** 받은 question 하나를 `orai inbox <ID>`로 읽었고, 같은 thread의 참고 메시지도 받았으며, 질문에는 답하지 않았다
- **WHEN** `orai inbox`를 실행한 뒤 `orai inbox --open`을 실행한다
- **THEN** `orai inbox`는 새 메시지가 없다고 하고, `--open`은 그 질문 1건을 보이며 메시지의 수신 상태는 바뀌지 않는다

#### Scenario: 질문에 답했다
- **GIVEN** 받은 question에 `orai reply`로 답했다
- **WHEN** `orai inbox --open`을 실행한다
- **THEN** 그 질문은 목록에 없다

#### Scenario: 자유 형식 todo를 보냈다
- **GIVEN** `orai send engineer --kind todo --thread task/a '…'`로 보냈고, engineer가 상태 줄 없는 status로 답했다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo가 `답 있음, 상태 미확인`으로 나온다

#### Scenario: 자유 형식 todo에 todo done으로 답했다
- **GIVEN** `orai send engineer --kind todo`로 보낸 todo에 engineer가 `orai todo done <ID>`로 답했다
- **WHEN** 양쪽이 `orai inbox --open`과 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo는 어느 목록에도 없다

#### Scenario: 수락만 받은 todo
- **GIVEN** 보낸 형식 있는 todo에 `상태: 수락` 회신만 왔다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo가 목록에 `수락`으로 있다

#### Scenario: 막힘을 받은 todo
- **GIVEN** 보낸 todo에 `상태: 막힘` 회신만 왔다
- **WHEN** 양쪽이 `orai inbox --open`과 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo가 두 목록에 `막힘`으로 있다

#### Scenario: 진행 상황만 보낸 결정 요청
- **GIVEN** lead가 받은 결정 요청에 `orai reply <ID> --kind status '비용을 알아본다'`로만 답했다
- **WHEN** lead가 `orai inbox --open`을, 보낸 dev가 `orai inbox --open --sent`를 실행한다
- **THEN** 두 목록에 그 요청이 `답함, 결정 대기`로 있다

#### Scenario: 되물은 질문
- **GIVEN** 받은 question에 `orai reply <ID> --kind question`으로 되물었다
- **WHEN** `orai inbox --open --json`을 실행한다
- **THEN** 그 요청의 `status`가 `답함, 최종 답 대기`다

#### Scenario: 다른 사람이 가리켰다
- **GIVEN** 요청을 받지 않은 역할이 그 요청을 `refs`로 가리키는 메시지를 요청자에게 보냈다
- **WHEN** 요청자가 `orai inbox --open --sent`를 실행한다
- **THEN** 그 요청은 `답 없음`이다

### Requirement: 답 없이 처리한 요청을 목록에서 뺀다
`orai inbox --close <ID>...`는 주어진 요청을 닫힌 것으로 이 컴퓨터의 로컬 상태에 기록해야 하고, 아무에게도 메시지를 보내지 않아야 한다(MUST). 기본은 받은 요청이고 `--sent`면 보낸 요청이다. 그 방향의 요청이 아닌 ID는 거부한다. 같은 ID를 다시 닫아도 기록은 하나다. ID 대신 조건(`--before`, `--since`, `--kind`, `--thread`)을 주면 그 조건에 맞는 열린 요청을 모두 닫아야 하고, `--dry-run`이면 대상과 건수만 보이고 아무것도 바꾸지 않아야 한다(MUST). ID와 조건을 함께 주거나 둘 다 없으면 거부한다. 0.10.0의 `--close=<ID>`도 받는다.

#### Scenario: 처리 표시
- **GIVEN** 받은 question에 답하지 않고 다른 경로로 처리했다
- **WHEN** `orai inbox --close <그 ID>`를 실행한 뒤 `orai inbox --open`을 실행한다
- **THEN** 그 질문은 목록에 없고 메일함에 새 메시지가 생기지 않았다

#### Scenario: 여러 ID
- **WHEN** `orai inbox --close <ID1> <ID2>`를 실행한다
- **THEN** 두 요청이 목록에서 빠지고 닫은 건수 2가 나온다

#### Scenario: 날짜로 한 번에 닫기
- **GIVEN** 다른 경로로 처리한 지난 요청 여럿
- **WHEN** `orai inbox --close --before 2026-12-01 --dry-run`을 실행한 뒤 `--dry-run` 없이 다시 실행한다
- **THEN** 미리 보기의 건수와 닫은 건수가 같고, 미리 보기는 아무것도 바꾸지 않았으며 보낸 메시지는 0건이다

#### Scenario: 보낸 요청 닫기
- **WHEN** 보낸 쪽이 `orai inbox --close --sent --before 2999-01-01`을 실행한다
- **THEN** `orai inbox --open --sent`에 남은 요청이 없다

### Requirement: 여러 수신자에게 보낸 요청은 수신자마다 판정한다
둘 이상에게 보낸 todo·review_request는 수신자마다 그 수신자가 보낸 답으로 판정해 모두 닫았을 때만 닫혀야 하고, 그 전에는 닫은 수와 수신자마다의 상태(닫은 수신자는 닫은 답의 상태)를 보여야 한다(MUST). `orai inbox --open --sent`와 `orai todo list`가 같은 판정을 쓴다. `--open --sent --json`은 보낸 요청마다 `recipients`(이름 `name`, 상태 `status`, 닫힘 `closed`, 최근 회신 시각 `answered_at`)를 내야 한다(SHALL). 이 컴퓨터에 배달되지 않았다고 기록된 수신자는 `배달 안 됨`으로 보이고 닫힘 판정에서 빠진다. 여럿에게 보낸 question은 답 하나로 닫힌다.

#### Scenario: 여러 수신자에게 보낸 todo
- **GIVEN** `engineer,user`에게 보낸 todo에 engineer만 `상태: 완료`로 답했다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent`와 `orai todo list`를 실행한다
- **THEN** 그 todo가 `2명 중 1명 닫힘 · engineer 완료 · user 답 없음`으로 남고, user도 완료나 반려로 답하면 목록에서 빠진다

#### Scenario: 수신자별 JSON
- **GIVEN** `engineer,user`에게 보낸 todo에 engineer만 `상태: 완료`로 답했다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent --json`을 실행한다
- **THEN** 그 요청의 `recipients`에 engineer(`완료`, closed true, 회신 시각)와 user(`답 없음`, closed false)가 있다

#### Scenario: 배달되지 않은 수신자
- **GIVEN** `engineer,reviewer`에게 보낸 todo가 reviewer에게 배달되지 않았고, engineer가 완료로 답했다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo는 목록에 없다

### Requirement: 열린 요청을 조건으로 좁혀 본다
`orai inbox --open`은 `--kind`, `--thread`, `--before`·`--since`(날짜 `2026-12-01`이나 `14d` 같은 나이), `--stale <기간>`(`3d`, `12h`, `30m`), `--limit N`(가장 오래 머문 것부터 N개)으로 목록을 좁혀야 한다(SHALL). 요청이 아닌 kind는 거부한다.

#### Scenario: 조건으로 좁혀 보기
- **GIVEN** 받은 열린 question 여럿과 todo 하나
- **WHEN** `orai inbox --open --kind todo`를 실행한다
- **THEN** 그 todo만 나온다

#### Scenario: 오래 머문 요청만
- **GIVEN** 보낸 todo 둘 가운데 하나는 4일 전에 수락 회신을 받았고 하나는 오늘 보냈다
- **WHEN** `orai inbox --open --sent --stale 3d`를 실행한다
- **THEN** 4일 전에 수락한 todo만 나온다

### Requirement: AMQ 닫는 label도 닫는 답이다
열린 요청 판정은 받는 쪽이 보낸 회신에 AMQ가 쓰는 닫는 label이 있으면 그 요청을 그 받는 쪽에 대해 닫힌 것으로 봐야 한다(SHALL). todo는 `done`·`merged`·`closed`·`wontfix`, review_request는 `done`·`merged`·`closed`, question과 결정 요청은 `done`·`closed`다.

#### Scenario: AMQ done label로 닫았다
- **GIVEN** 보낸 todo에 받은 쪽이 label `done`을 단 status로 답했다(AMQ에서 보낸 답)
- **WHEN** 양쪽이 `orai inbox --open`과 `orai inbox --open --sent`를 실행한다
- **THEN** 그 todo는 어느 목록에도 없다

### Requirement: 열린 요청은 머문 시간을 보인다
`orai inbox --open`은 요청마다 마지막 회신(답이 없으면 보낸 때)부터 지난 시간을 상태와 함께 보이고, 가장 오래 머문 요청부터 정렬해야 한다(SHALL). `--json`은 그 기준 시각을 `since`로 낸다.

#### Scenario: 수락 뒤 머문 todo
- **GIVEN** 보낸 todo에 3일 전 `상태: 수락` 회신만 왔다
- **WHEN** 보낸 쪽이 `orai inbox --open --sent`를 실행한다
- **THEN** 그 줄의 상태가 `수락 · 3일`이고, JSON의 `since`가 수락 회신의 시각이다

### Requirement: 요청자는 보낸 요청을 메일 표식으로 정리한다
`orai inbox --settle --before <날짜|나이>`는 자기가 보낸 열린 요청 가운데 그보다 먼저 보낸 것을 (thread, 받는 사람)마다 묶어, 받는 사람에게 kind `decision`, label `settled-through`, `notify: passive`, refs에 그 묶음의 가장 늦은 요청을 단 메시지 하나를 보내야 한다(SHALL). `--to`, `--thread`로 좁히고, `--dry-run`이면 묶음과 건수만 보이고 보내지 않는다. 요청자에게서 같은 thread로 온 `settled-through` 표식은 그 표식이 가리킨 요청과 그보다 먼저 보낸 같은 쌍의 요청을 양쪽 `--open`에서 닫아야 한다(MUST). 다른 받는 사람의 요청은 그대로다.

#### Scenario: 오래된 보낸 요청 정리
- **GIVEN** engineer에게 thread `change/a`로 보낸 열린 todo 둘과 reviewer에게 보낸 열린 question 하나가 모두 20일 전 것이다
- **WHEN** `orai inbox --settle --before 14d --dry-run`을 실행한 뒤 `--dry-run` 없이 다시 실행한다
- **THEN** 미리 보기는 묶음 둘과 요청 셋을 보이고 아무것도 보내지 않으며, 실행하면 표식 메시지 두 개가 가고 보낸 쪽 `--open --sent`와 engineer·reviewer의 `--open`에서 그 요청들이 빠진다

#### Scenario: 받는 사람으로 좁힌다
- **GIVEN** engineer와 reviewer에게 보낸 오래된 열린 요청이 있다
- **WHEN** `orai inbox --settle --before 14d --to engineer`를 실행한다
- **THEN** engineer에게만 표식이 가고 reviewer에게 보낸 요청은 열려 있다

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

### Requirement: 열린 요청의 회신 근거를 보인다
`orai inbox --open --why`와 `orai inbox --close … --dry-run --why`는 요청마다 그 요청을 refs로 직접 가리키는 메시지를 근거로, 같은 스레드에서 요청 뒤에 오간 다른 메시지를 참고로 구분해 ID, 보낸 쪽, kind, 시각, label과 함께 보여야 한다(SHALL). 같은 스레드에 있다는 것만으로 근거로 보이지 않아야 하고(MUST), 본문을 보이거나 메시지를 받거나 요청을 닫지 않아야 한다(MUST). `--json`은 요청마다 `evidence`와 `related`를 싣는다.

#### Scenario: 직접 회신과 참고 후속
- **GIVEN** 같은 스레드로 받은 todo 둘 가운데 첫 todo에만 수락 회신을 보냈다
- **WHEN** `orai inbox --open --why`를 실행한다
- **THEN** 첫 todo의 근거에 그 수락 회신이 있고, 둘째 todo의 근거는 비어 있으며 그 회신은 참고로만 보인다

#### Scenario: 읽기 전용
- **WHEN** `orai inbox --open --why --json`을 실행한다
- **THEN** 받지 않은 메시지, 열린 요청, 처리 표시가 그대로다

### Requirement: 요청자는 요청을 새 요청으로 대체한다
`orai inbox --settle <옛-ID> --superseded-by <새-ID> --reason <이유>`는 내가 보낸 열린 요청을 내가 보낸 더 새 요청으로 대체해야 한다(SHALL). 옛 요청의 열린 수신자에게 kind `decision`, label `settled-through`, `notify: passive`, refs에 옛 요청, context에 `superseded_by`(새 ID)와 `settlement_reason`(이유)을 단 표식을 보내고, 양쪽 `--open`에서 옛 요청을 닫아야 한다(SHALL). 새 요청이 내가 보낸 요청이 아니거나 옛 요청보다 먼저이거나, 이유가 비었거나, 같은 스레드·수신자에 옛 요청보다 먼저 보낸 열린 요청이 있으면 아무것도 보내지 않고 거부해야 한다(MUST). `--dry-run`은 보낼 표식만 보인다. `orai trace`는 그 표식의 후속 요청과 이유를 보인다.

#### Scenario: 요청 대체
- **GIVEN** lead가 dev에게 todo A를 보낸 뒤 다른 스레드로 todo B를 보냈다
- **WHEN** lead가 `orai inbox --settle A --superseded-by B --reason '범위 변경'`을 실행한다
- **THEN** A는 lead의 `--open --sent`와 dev의 `--open`에서 빠지고 B는 남으며, `orai trace A`는 B와 "범위 변경"을 보인다

#### Scenario: 함께 닫힐 요청이 있다
- **GIVEN** lead가 같은 스레드로 dev에게 todo A0, A를 차례로 보냈다
- **WHEN** lead가 `orai inbox --settle A --superseded-by B --reason x`를 실행한다
- **THEN** 아무것도 보내지 않고 A0가 함께 닫힌다는 이유로 거부된다

### Requirement: 받은 쪽은 요청대로 하지 않는 이유를 남긴다
`orai reply <ID> --deviation <이유>`는 받은 요청을 보낸 쪽에게 kind `status`, label `deviation`, 이유를 제목과 본문으로 한 회신을 보내야 하고(SHALL), 그 회신으로 요청을 닫지 않아야 한다(MUST).

#### Scenario: 이탈 이유
- **GIVEN** dev가 받은 todo
- **WHEN** dev가 `orai reply <그 ID> --deviation '기존 API 유지'`를 실행한다
- **THEN** lead가 label `deviation`인 status 회신을 받고, 그 todo는 양쪽 `--open`에 남으며 `--why`의 근거에 이유가 보인다

### Requirement: 받은 요청마다 닫는 명령을 보인다
`orai inbox --all`과 `orai inbox <ID>`는 받은 질문·결정 요청·todo·검토 요청을 보일 때 그 요청을 닫는 명령을 `닫기:` 줄로 함께 보여야 한다(SHALL): 질문과 결정 요청은 `orai reply`, todo는 `orai todo done`과 `reject`, 형식 있는 검토 요청은 `orai review approve`와 `changes`. 요청이 아닌 메시지와 자기에게 보낸 메시지에는 붙이지 않는다.

#### Scenario: 받은 질문과 todo
- **GIVEN** 받지 않은 question, todo, status가 하나씩 있다
- **WHEN** `orai inbox --all`을 실행한다
- **THEN** question 아래 `닫기: orai reply <ID>`, todo 아래 `닫기: orai todo done <ID>`가 있고 `닫기:` 줄은 둘뿐이다

### Requirement: 보내는 본문의 비밀값을 경고한다
메시지를 쓰는 모든 명령은 본문을 저장하기 전에 비밀값 패턴(PEM 개인 키 블록, `sk-` API 키, GitHub 토큰 `ghp_`·`gho_`·`ghu_`·`ghs_`·`ghr_`·`github_pat_`, Slack `xox?-` 토큰, AWS `AKIA` 키, 이름이 `TOKEN`·`SECRET`·`KEY`·`PASSWORD`로 끝나는 변수에 값을 대입한 줄)을 찾아야 한다(SHALL). 걸리면 stderr에 종류와 줄 번호만 한 줄로 알려야 하고, 값을 싣지 않아야 하며(MUST NOT), 본문을 바꾸거나 보내기를 막지 않아야 한다(MUST NOT).

#### Scenario: 토큰을 붙여 보낸다
- **GIVEN** 역할 dev
- **WHEN** dev가 3번째 줄에 `ghp_`로 시작하는 토큰이 있는 본문을 `orai send lead`로 보낸다
- **THEN** 메시지는 본문 그대로 저장되고 종료 코드는 0이며, stderr에 `github token (line 3)`이 있고 토큰 값은 없다

#### Scenario: 안내문의 변수 이름
- **GIVEN** 역할 dev
- **WHEN** 본문에 `GITHUB_TOKEN=$GITHUB_TOKEN`과 커밋 해시, UUID만 있다
- **THEN** 경고가 없다

### Requirement: 결정 요청은 답할 때까지 열린 요청이다
kind가 `decision`이고 thread가 `decision/`로 시작하며 `refs`가 없는 메시지는 결정 요청으로, 질문·todo·검토 요청과 같이 열린 요청으로 세어야 한다(SHALL). `orai inbox --open`(`--sent` 포함), `orai inbox`의 답하지 않은 요청 줄, 세션 문구의 받은편지함 줄, `orai board`가 같은 판정을 써야 한다(MUST). 받은 쪽이 그 메시지를 `refs`로 가리키는 `decision`이나 `answer`로 답하면 닫힌다(`orai reply`의 기본 kind는 `decision`이다). 되묻는 질문과 이탈 이유는 닫지 않는다. 답인 `decision`과 `settled-through` 표식은 요청으로 세지 않아야 한다(MUST NOT). `--kind decision`, `--close`, `--settle`도 결정 요청에 쓸 수 있다.

#### Scenario: 읽고 답하지 않은 결정 요청
- **GIVEN** dev가 `orai send lead --kind decision --thread decision/db '…'`로 보냈고 lead가 읽기만 했다
- **WHEN** lead가 `orai inbox --open`을, dev가 `orai inbox --open --sent`를 실행한다
- **THEN** 두 목록에 그 결정 요청이 있고, lead의 `orai inbox` 끝 줄이 decision 1건을 알린다

#### Scenario: 결정했다
- **GIVEN** 같은 결정 요청
- **WHEN** lead가 `orai reply <ID> '2번'`으로 답한다
- **THEN** 두 쪽의 `--open`과 `--open --sent` 어디에도 결정 요청도 그 답도 없다

#### Scenario: 되물었다
- **GIVEN** 같은 결정 요청
- **WHEN** lead가 `orai reply <ID> --kind question '비용은?'`으로 되묻는다
- **THEN** 결정 요청은 lead의 목록에 남고 그 질문은 dev의 목록에 있다

#### Scenario: 정리 표식
- **GIVEN** 같은 결정 요청
- **WHEN** dev가 `orai inbox --settle`로 정리한다
- **THEN** 두 쪽의 목록에 결정 요청도 표식도 없다

#### Scenario: 다른 thread의 decision
- **GIVEN** thread가 `decision/`로 시작하지 않는 `decision` 메시지
- **WHEN** 받은 쪽이 `orai inbox --open`을 실행한다
- **THEN** 그 메시지는 목록에 없다

### Requirement: 한 결정 요청에는 한 번만 답한다
`orai reply`는 보내는 사람이 그 결정 요청에 이미 `decision`이나 `answer`로 답했으면 두 번째 `decision`이나 `answer`를 보내지 않고 종료 코드 2로 끝나야 한다(SHALL). 앞선 답의 ID와 결정을 바꾸는 명령을 알려야 하고(MUST), 그 명령은 요청자에게 배달되어야 한다(MUST). 그 요청의 ID를 직접 가리키는 자기 답만 세고, 되묻는 질문, status, 이탈 이유, 다른 사람의 답은 세지 않아야 한다(MUST NOT). 결정 요청이 아닌 메시지의 회신은 막지 않는다. 앞선 답을 확인하지 못하면 보내야 한다(MUST). 이 컴퓨터에서 동시에 보낸 두 답은 차례로 판정해 하나만 배달해야 한다(SHALL). 5초 안에 차례를 얻지 못하면 확인하지 못한 것으로 보고 보낸다.

#### Scenario: 두 번 답한다
- **GIVEN** lead가 결정 요청에 `orai reply <ID> '1번'`으로 답했다
- **WHEN** lead가 `orai reply <ID> '2번'`을 실행한다
- **THEN** 배달하지 않고 종료 코드 2로 끝나며, 앞선 답의 ID와 바꾸는 명령을 보인다

#### Scenario: 결정을 바꾼다
- **GIVEN** 두 번째 답이 거부됐다
- **WHEN** 안내한 명령을 새 결정으로 고쳐 실행한다
- **THEN** 요청자가 그 요청을 가리키는 status 회신을 받고, 새 열린 요청은 생기지 않는다

#### Scenario: 되물은 뒤 답한다
- **GIVEN** lead가 결정 요청에 question으로 되물었다
- **WHEN** lead가 `orai reply <ID> '2번'`을 실행한다
- **THEN** 답이 배달된다

#### Scenario: 동시에 답한다
- **WHEN** 같은 역할의 두 프로세스가 같은 결정 요청에 동시에 답한다
- **THEN** 하나만 배달된다
