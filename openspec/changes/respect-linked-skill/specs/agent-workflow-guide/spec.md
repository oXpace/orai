## ADDED Requirements

### Requirement: 링크된 스킬 폴더에 쓰지 않는다
`.agents/skills/orai`가 심볼릭 링크면 `orai setup`은 그 안의 스킬 파일을 만들거나 고치거나 옮기지 않아야 하고(MUST NOT), `orai doctor`의 `guidance`는 그 폴더를 낡은 생성 파일로 세지 않고 링크 대상과 Orai가 관리하지 않는다는 것을 이유에 보여야 한다(SHALL).

#### Scenario: mise skills가 건 링크
- **GIVEN** `.agents/skills/orai`가 공유 캐시의 이전 버전 스킬을 가리키는 링크다
- **WHEN** `orai setup`과 `orai doctor`를 실행한다
- **THEN** 캐시의 파일은 그대로이고, `guidance`는 healthy이며 이유에 링크 대상이 있다
