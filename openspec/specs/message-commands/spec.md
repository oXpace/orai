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
`orai send`와 `orai reply`(그리고 `orai msg send|reply`)는 본문을 위치 인자, `--body`, `--file`, 파이프된 표준 입력 가운데 하나로 받아야 한다(SHALL). 본문 없이 표준 입력이 대화형 터미널이면 입력을 읽기 전에 종료 코드 1로 거부해야 한다(MUST).

#### Scenario: 본문을 인자로 보낸다
- **WHEN** `orai send dev "확인 부탁"`을 실행한다
- **THEN** dev의 `inbox/new`에 본문이 "확인 부탁"인 메시지가 생긴다

#### Scenario: 대화형 터미널에서 본문이 없다
- **WHEN** 표준 입력이 터미널인 상태에서 본문 없이 `orai msg send dev`를 실행한다
- **THEN** 입력을 기다리지 않고 종료 코드 1로 끝나며, 오류가 `--body, --file, or piped stdin`을 안내한다
- **AND** 메시지가 보내지지 않는다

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
`search`, `read`, `code`, `inbox`, `send`, `reply`, `job`, `todo`, `review`, `role`은 예약어여야 하며 `orai.toml`의 역할 이름으로 쓰면 거부해야 한다(MUST).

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
- **WHEN** `orai inbox --limit 1`을 실행한다
- **THEN** 더 있을 수 있으니 다시 받으라는 줄이 나온다

### Requirement: reply는 thread로 대상을 고를 수 있다
`orai reply --thread <thread>`는 자기 받은편지함에서 그 thread의, 자기가 보내지 않은 가장 최근 메시지에 답해야 한다(SHALL). 그런 메시지가 없으면 보내지 않아야 한다(MUST).

#### Scenario: 같은 thread에 다시 답하기
- **GIVEN** thread `change/add-x`에서 메시지 두 개를 받았다
- **WHEN** `orai reply --thread change/add-x '확인했다'`를 실행한다
- **THEN** 답장의 refs는 나중에 받은 메시지의 ID다

### Requirement: 받지 않고 머리말만 본다
`orai inbox --headers`(같은 뜻의 `--peek`)는 받지 않은 메시지마다 보낸 쪽, kind, thread, 제목만 보여 줘야 한다(SHALL). 본문을 보여 주거나 메시지를 받지 않아야 하고, 내용은 `orai inbox <ID>`로 받아야 전문으로 나온다고 알려야 한다(MUST).

#### Scenario: 받지 않고 머리말 보기
- **GIVEN** 제목이 `todo: add-x`인 받지 않은 todo
- **WHEN** `orai inbox --headers`를 실행한다
- **THEN** 출력에 그 제목이 있고 본문은 없으며 메시지는 받지 않은 채로 남는다

### Requirement: 받은 편지 목록은 답하지 않은 요청을 알린다
`orai inbox`와 `orai inbox --headers`의 글 출력은 자기가 받고 아직 답하지 않은 todo(`상태:` 줄 회신이 없는 것)와 검토 요청(`판정:` 줄 회신이 없는 것)이 있으면 그 수를 끝에 알려야 한다(SHALL). `orai todo`·`orai review`가 쓰는 첫 줄 형식의 요청만 센다(0.8 이전 메일과 자유 형식은 세지 않는다). 자기 메일함만 읽는다.

#### Scenario: 답하지 않은 요청
- **GIVEN** 받은 todo 두 개 가운데 하나에만 `상태:` 줄로 답했다
- **WHEN** `orai inbox`를 실행한다
- **THEN** 출력 끝에 답하지 않은 todo 1건이 나온다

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
`orai send`의 받는 사람 자리에 쉼표로 여럿을 주면 한 메시지를 모두에게 배달해야 한다(SHALL). 하나라도 선언되지 않은 받는 사람이면 아무에게도 보내지 않고, 둘 이상인데 `--thread`가 없으면 거부해야 한다(MUST). 일부만 배달됐으면 성공으로 보고하지 않는다.

#### Scenario: 두 역할에게 보내기
- **GIVEN** 역할 `manager`와 `engineer`가 선언돼 있다
- **WHEN** `orai send manager,engineer --thread change/add-x '결과'`를 실행한다
- **THEN** 두 메일함에 같은 ID의 메시지가 하나씩 들어가고 `to`에 둘이 있다

#### Scenario: thread 없이 여럿
- **WHEN** `orai send manager,engineer '결과'`를 실행한다
- **THEN** 아무에게도 보내지 않고 종료 코드 2로 끝난다

### Requirement: 여러 ID를 한 번에 받는다
`orai inbox`에 ID를 여럿 주면 ID마다 받거나, 이미 받았다고 하거나, 찾을 수 없다고 알려야 한다(SHALL). 찾지 못한 ID가 있어도 나머지는 처리하고 종료 코드 1로 끝나야 한다(MUST). ID가 하나일 때의 출력은 바뀌지 않는다.

#### Scenario: 알림 하나의 세 ID
- **GIVEN** 받지 않은 A, 이미 받은 B, 없는 ID C
- **WHEN** `orai inbox A B C`를 실행한다
- **THEN** A는 전문으로 나와 받은 것이 되고, B는 `already received`, C는 찾을 수 없다고 나오며 종료 코드는 1이다
