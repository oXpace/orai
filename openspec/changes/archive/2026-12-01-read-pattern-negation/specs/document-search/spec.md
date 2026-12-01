## MODIFIED Requirements

### Requirement: 묶음 패턴을 QMD와 같게 읽는다
Orai는 묶음 패턴을 중괄호와 대괄호 밖의 쉼표로 나눠 앞뒤 공백을 지운 대안 중 하나에 맞으면 대상으로 삼고, `{a,b}`를 대안으로 펼쳐야 한다(SHALL). 경로 조각 `!(a|b)`는 그 대안 어디에도 맞지 않는 조각에 맞고, `!`로 시작하는 항목은 제외 항목이라 포함 항목에 맞더라도 대상에서 빼야 한다(SHALL). 읽지 못하는 extglob(`@(…)`, `+(…)`, `*(…)`, `?(…)`)이 있는 묶음은 doctor가 알려야 한다(MUST). 내장 검색과 QMD는 같은 패턴을 같게 해석해야 한다(MUST). QMD가 색인하지 않는 경로는 내장 검색에서만 찾는다.

#### Scenario: 쉼표로 나눈 패턴
- **GIVEN** 묶음 패턴이 `*.md,*.txt`다
- **WHEN** 내장 검색이 문서를 모은다
- **THEN** `.md`와 `.txt` 문서를 모두 대상으로 삼는다

#### Scenario: 중괄호 대안
- **GIVEN** 묶음 패턴이 `{guides,adr}/**/*.md`다
- **WHEN** 내장 검색이 문서를 모은다
- **THEN** `guides`와 `adr` 아래 문서만 대상으로 삼는다

#### Scenario: 부정 조각
- **GIVEN** 묶음 패턴이 `!(archive|notes)/**/*.md`이고 `archive/x/b.md`, `notes/c.md`, `planning/d.md`가 있다
- **WHEN** 내장 검색이 문서를 모은다
- **THEN** `planning/d.md`만 대상으로 삼는다

#### Scenario: 제외 항목
- **GIVEN** 묶음 패턴이 `**/*.md,!notes/**`다
- **WHEN** 내장 검색이 문서를 모은다
- **THEN** `notes/` 아래 문서는 대상이 아니고 나머지 `.md` 문서는 대상이다

#### Scenario: 읽지 못하는 extglob
- **GIVEN** 묶음 패턴에 `@(guides|adr)/*.md`가 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** 그 묶음을 내장 검색이 읽지 못한다고 알린다
