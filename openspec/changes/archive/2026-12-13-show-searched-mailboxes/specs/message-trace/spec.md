## MODIFIED Requirements

### Requirement: 찾지 못하면 종료 코드 3
메시지를 어느 메일함에서도 찾지 못하면 결과(단계와 다음 단계)를 모두 보인 뒤 종료 코드 3으로 끝나야 한다(SHALL). 찾지 못했거나 일부 경로를 확인하지 못한 결과는 찾아본 메일함 루트, 메일함 목록, 폴더를 함께 보여야 한다(SHALL). `--json`은 스키마 `orai/trace/v1`이고 찾아본 곳은 `searched`에 담는다.

#### Scenario: 없는 메시지
- **WHEN** 없는 ID로 `orai trace`
- **THEN** "찾지 못함"과 ID를 확인하라는 다음 단계를 보이고 종료 코드는 3이다

#### Scenario: 찾아본 곳
- **GIVEN** 메일함 `lead`, `dev`, `user`가 있다
- **WHEN** 없는 ID로 `orai trace --json`
- **THEN** `searched`에 메일함 루트, 세 메일함, 각 메일함에서 본 폴더가 있고 종료 코드는 3이다
