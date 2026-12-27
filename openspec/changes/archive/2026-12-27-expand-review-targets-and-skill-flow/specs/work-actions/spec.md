## MODIFIED Requirements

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

## ADDED Requirements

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
