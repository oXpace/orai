# message-trace Specification

## Purpose

`orai trace <ID>`로 메시지 하나가 적재·배달·알림·수신·회신 가운데 어디까지 갔는지를 메일함 헤더와 알린 기록만으로 보여, 메시지가 멈춘 단계를 추측 없이 찾게 한다. 근거가 없는 단계는 성공으로 보이지 않고, 다른 메일함의 본문은 읽지 않는다.

## Requirements

### Requirement: 메시지 하나의 전달 경로를 근거로 보인다
`orai trace <ID>`는 이 프로젝트 메일함과 알린 기록에 이미 있는 근거만으로 적재(보낸 편지함 사본), 배달(수신자마다 받지 않음·받음·dlq), 알림(수신자 기록), 수신(drained 영수증), 회신(refs로 이 ID를 가리키는 메시지)을 보여야 한다(SHALL). 단계마다 `evidence`·`no_evidence`·`error`를 보이고, 근거가 없으면 이유와 다음 단계를 붙여야 한다(MUST). 근거가 없는 알림을 성공으로 추정하지 않는다. 아무것도 바꾸지 않는다.

#### Scenario: 알리기 전
- **GIVEN** lead가 dev에게 question을 보냈고 아직 알리지 않았다
- **WHEN** `orai trace <ID>`
- **THEN** 적재와 배달은 evidence(dev: 받지 않음), 알림은 no_evidence와 "알림 기록 파일 없음"이고, 다음 단계는 알림을 추정하지 않는다는 것과 `orai status dev`다

#### Scenario: 알렸고 받았고 회신했다
- **GIVEN** dev의 채널이 그 ID를 알렸고, dev가 받아 회신했다
- **WHEN** 짧은 ID로 `orai trace`
- **THEN** 알림에 provider·pid·실행 nonce가, 수신에 영수증 시각이, 회신에 dev의 회신 ID가 보인다

#### Scenario: 헤더를 읽지 못한 사본
- **GIVEN** 수신자의 사본이 손상돼 헤더를 읽지 못하거나 dlq로 옮겨졌다
- **WHEN** `orai trace <ID>`
- **THEN** 배달 단계는 그 수신자의 사본이 있는 자리(받지 않음 또는 dlq)를 보이고, 사본이 없다고 보이지 않는다. 읽지 못한 이유를 적재 단계에 적는다

#### Scenario: 깨우지 않는 메시지
- **GIVEN** passive 메시지라 알린 기록이 없다
- **WHEN** `orai trace <ID>`
- **THEN** 알림 단계는 passive라 혼자 알리지 않는다는 이유를 보인다

### Requirement: 다른 메일함의 본문은 보이지 않는다
`orai trace`는 메일함의 헤더만 읽어야 하며(MUST), 텍스트와 `--json` 어느 출력에도 메시지 본문을 담지 않는다.

#### Scenario: 본문이 있는 요청과 회신
- **WHEN** 본문이 있는 요청과 그 회신을 trace한다
- **THEN** 텍스트와 JSON 출력 어디에도 두 본문이 없다

### Requirement: 찾지 못하면 종료 코드 3
메시지를 어느 메일함에서도 찾지 못하면 결과(단계와 다음 단계)를 모두 보인 뒤 종료 코드 3으로 끝나야 한다(SHALL). 찾지 못했거나 일부 경로를 확인하지 못한 결과는 찾아본 메일함 루트, 메일함 목록, 폴더를 함께 보여야 한다(SHALL). `--json`은 스키마 `orai/trace/v1`이고 찾아본 곳은 `searched`에 담는다.

#### Scenario: 없는 메시지
- **WHEN** 없는 ID로 `orai trace`
- **THEN** "찾지 못함"과 ID를 확인하라는 다음 단계를 보이고 종료 코드는 3이다

#### Scenario: 찾아본 곳
- **GIVEN** 메일함 `lead`, `dev`, `user`가 있다
- **WHEN** 없는 ID로 `orai trace --json`
- **THEN** `searched`에 메일함 루트, 세 메일함, 각 메일함에서 본 폴더가 있고 종료 코드는 3이다
