# mailbox Specification

## Purpose

역할과 사용자 사이 메시지를 AMQ schema 1과 같은 디스크 형식으로 잃지 않고 한 번만 전달한다.

## Requirements

### Requirement: 깨진 메시지 하나가 수신을 막지 않는다
`inbox/new`의 파일 하나를 파싱할 수 없어도 목록, drain, 알림은 나머지 메시지를 처리해야 한다(SHALL). drain이나 그 ID의 read는 그 파일을 바이트 그대로 `dlq/new/`로 옮기고 결과의 `dead_lettered`에 적어야 한다(SHALL). 옮길 때 복사본을 먼저 flush한 뒤 원본을 지운다.

#### Scenario: 깨진 파일과 정상 메시지가 함께 있다
- **GIVEN** `inbox/new`에 정상 메시지 하나와 머리말이 깨진 `.md` 하나
- **WHEN** drain한다
- **THEN** 정상 메시지가 반환되고 깨진 파일 ID가 `dead_lettered`에 있다
- **AND** 깨진 파일은 원래 바이트 그대로 `dlq/new/`에 있고 `inbox/new`에는 없다

#### Scenario: 깨진 메시지를 ID로 읽는다
- **WHEN** 깨진 파일의 ID로 read한다
- **THEN** 그 파일이 `dlq/new/`로 옮겨지고 결과가 격리를 알린다

#### Scenario: 중간에 멈춘 격리를 마저 끝낸다
- **GIVEN** 깨진 파일이 `dlq/new/`에 링크됐지만 `inbox/new`에서 아직 지워지지 않았다
- **WHEN** 다시 drain한다
- **THEN** drain이 실패하지 않고 `inbox/new`의 사본을 지워 격리를 끝낸다
- **AND** 이름만 같고 다른 파일이 `dlq/new/`에 있으면 덮어쓰지 않는다

#### Scenario: peek는 깨진 파일을 건너뛴다
- **WHEN** `inbox --peek`로 목록을 본다
- **THEN** 정상 메시지만 나오고 오류로 끝나지 않는다

### Requirement: receipt 실패가 메시지를 잃지 않는다
메시지를 `cur/`로 옮긴 뒤 receipt 쓰기가 실패하면 drain은 그 메시지를 `receipt_error`와 함께 돌려줘야 한다(SHALL). 그 메시지를 다음에 ID로 읽을 때 receipt를 써야 한다(SHALL).

#### Scenario: receipt 폴더에 쓸 수 없다
- **GIVEN** receipt 쓰기가 실패하는 상태
- **WHEN** drain한다
- **THEN** 메시지 본문이 반환되고 `receipt_error`가 붙는다
- **AND** 쓰기가 회복된 뒤 그 ID를 read하면 drained receipt가 생긴다

### Requirement: 성공으로 보고한 배달과 이동은 디렉터리까지 flush한다
배달, `cur/` 이동, dlq 이동, 상태 파일 교체는 성공을 보고하기 전에 파일과 그것이 들어간 디렉터리를 모두 fsync해야 한다(MUST). 파일시스템이 디렉터리 fsync를 지원하지 않으면(EINVAL, ENOTSUP) 그 쓰기를 실패로 보고하지 않는다.

#### Scenario: 배달
- **WHEN** 메시지를 보낸다
- **THEN** `inbox/new` 게시 뒤 그 디렉터리의 sync가 성공한 다음에야 보내기 결과가 나온다

#### Scenario: 디렉터리 fsync를 지원하지 않는 마운트
- **GIVEN** 디렉터리 fsync가 EINVAL을 돌려주는 파일시스템
- **WHEN** 상태 파일을 교체한다
- **THEN** 교체는 성공으로 보고된다

### Requirement: 알림은 메시지를 파싱하지 않는다
대기 메시지 확인(알림 경로)은 `inbox/new`의 파일 이름에서 ID를 얻고, 파일에서는 머리말의 `notify` 값만 읽어야 하며 본문을 읽지 않아야 한다(SHALL). 머리말을 읽지 못한 파일은 깨우는 메시지로 본다.

#### Scenario: 깨진 파일이 있어도 알림 ID가 나온다
- **GIVEN** `inbox/new`에 내용이 깨진 `<id>.md`
- **WHEN** 대기 메시지를 확인한다
- **THEN** 그 ID가 깨우는 메시지로 목록에 있다

#### Scenario: passive 머리말
- **GIVEN** `inbox/new`에 머리말이 `notify: passive`인 `<id>.md`
- **WHEN** 대기 메시지를 확인한다
- **THEN** 그 ID가 passive로 목록에 있고 본문은 읽지 않는다

### Requirement: 답장 kind는 원본 kind를 따른다
답장은 원본의 thread를 잇고 refs에 원본 ID를 넣어야 한다(SHALL). question에는 answer, review_request에는 review_response, todo에는 status(우선순위 low) kind를 붙인다.

#### Scenario: todo에 답한다
- **GIVEN** kind가 todo인 받은 메시지
- **WHEN** 그 메시지에 reply한다
- **THEN** 답장의 kind는 status, 우선순위는 low다

### Requirement: 빈 제목 답장은 원본 첫 줄로 제목을 단다
답장은 원본 제목이 비어 있으면 원본 본문의 첫 줄(60자까지)에 `Re: `를 붙인 제목을 가져야 한다(SHALL). 첫 줄도 비어 있으면 `Re: (no subject)`다.

#### Scenario: 제목 없는 todo에 답한다
- **GIVEN** 제목이 없고 본문 첫 줄이 `change: add-x task: 1.2`인 받은 메시지
- **WHEN** 그 메시지에 reply한다
- **THEN** 답장의 제목은 `Re: change: add-x task: 1.2`다

### Requirement: 자기에게 보낸 메시지는 받은 것으로 둔다
보내는 사람이 받는 사람에 들어 있으면 Orai는 그 사람의 사본을 배달한 즉시 받은 메시지로 옮겨야 한다(SHALL). 그 메시지는 대기 목록과 알림에 나오지 않아야 한다(MUST).

#### Scenario: 자기에게 남긴 todo
- **WHEN** 역할 `dev`가 `orai todo dev --name wait-device '기기가 비면 시작'`을 실행한다
- **THEN** `dev`의 대기 메시지는 늘지 않고, `orai todo list`에 그 todo가 한 번 나온다

### Requirement: 한도를 넘는 메시지는 보내지 않는다
`send`와 `reply`는 직렬화한 메시지가 메시지 크기 한도(10MB)를 넘으면 아무에게도 배달하지 않고 실패를 알려야 한다(MUST). 받는 쪽이 읽지 못할 메시지를 배달한 뒤 성공으로 보고하지 않는다.

#### Scenario: 큰 본문
- **WHEN** 10MB를 넘는 본문으로 `orai send dev`를 실행한다
- **THEN** 아무것도 배달되지 않고 실패와 한도가 나온다
