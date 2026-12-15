## ADDED Requirements

### Requirement: 링크된 스킬 폴더에 쓰지 않는다
`.agents/skills/orai`가 심볼릭 링크면 `orai setup`은 그 안의 스킬 파일을 만들거나 고치거나 옮기지 않아야 하고(MUST NOT), 그렇게 했다는 것을 출력의 안내에 적어야 한다(SHALL). `orai doctor`의 `guidance`는 링크를 따라 읽은 스킬이 이 Orai가 만들 내용과 다르면 degraded와 링크를 관리하는 쪽에서 고치라는 조치를, 같으면 healthy와 링크 대상을 보여야 한다(SHALL).

#### Scenario: mise skills가 건 링크
- **GIVEN** `.agents/skills/orai`가 공유 캐시의 이전 버전 스킬을 가리키는 링크다
- **WHEN** `orai setup`과 `orai doctor`를 실행한다
- **THEN** 캐시의 파일은 그대로이고, setup 안내에 링크에 쓰지 않았다는 것이 있으며, `guidance`는 degraded이고 조치에 `mise skills`가 있다

#### Scenario: 링크가 이 버전의 스킬이다
- **GIVEN** 링크를 따라 읽은 스킬 파일이 이 Orai가 만들 내용과 같다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `guidance`는 healthy이고 이유에 링크 대상이 있다
