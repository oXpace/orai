## ADDED Requirements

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
