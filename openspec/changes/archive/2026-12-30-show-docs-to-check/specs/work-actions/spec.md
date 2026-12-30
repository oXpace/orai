## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: 회신 뒤 남은 일을 보인다
`orai todo done|reject|block`과 `orai review approve|changes`는 보낸 결과 뒤에 자기가 받아 닫지 않은 요청(종류, 짧은 ID, 보낸 쪽, 상태)과 자기의 열린 인계(작업 이름, 첫 줄, 읽고 끝내는 명령)를 오래된 것부터 각각 셋까지, 나머지는 건수와 볼 명령으로 붙여야 한다(SHALL). 둘 다 없으면 아무것도 붙이지 않는다. 읽지 못하면 `확인 못 함`과 이유를 적고 종료 코드는 0이어야 한다(MUST). `--json` 출력에는 넣지 않는다.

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
