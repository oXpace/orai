## MODIFIED Requirements

### Requirement: 역할 사이 인계는 변경 이름으로 한다
안내는 작업을 맡길 때 `orai todo <역할> <이름>:<tasks.md의 번호>`로 보내게 하고(명령이 kind `todo`, thread `change/<이름>`, 첫 줄 `change: <이름> task: <번호>`를 쓴다), 본문에는 만족시킬 시나리오만 적고 스펙 내용을 옮겨 쓰지 않게 해야 한다(SHALL). 답장은 같은 첫 줄로 시작하게 하고, 메일 검색 결과는 thread가 `change/<이름>`인 메시지만 그 작업으로 보게 해야 한다(MUST).

#### Scenario: todo 인계 지침
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절을 읽는다
- **THEN** `orai todo <역할> <이름>:<번호>`로 맡기고 본문에 시나리오만 적으라는 지침이 있다
- **AND** `change/<이름>` thread, 첫 줄 형식, `openspec instructions apply`의 순서 id를 쓰지 말라는 지침이 있다

#### Scenario: 지난 맥락 찾기
- **WHEN** 생성된 `workflow.md`에서 지난 맥락을 찾는 방법을 읽는다
- **THEN** thread가 `change/<이름>`인 메시지만 그 작업으로 보라는 지침이 있다

### Requirement: 기본 역할 흐름을 안내한다
안내는 리더, 매니저, 엔지니어의 기본 흐름을 정해야 한다(SHALL). 리더는 change에 흐름·기능·확인할 사항을 정하고, 매니저는 엔지니어에게 `orai todo`로 배정한다. 엔지니어는 기술 설계와 테스트 설계, 실패하는 테스트를 커밋해 `orai review`로 매니저에게 검토받은 뒤 구현하고, 독립된 task는 서브에이전트에 나눠 맡길 수 있다. 매니저는 완료 회신을 시나리오와 확인 사항마다 검수하고, 검수가 끝나면 직접 병합하고 보관한 뒤 리더에게 회신한다.

#### Scenario: 기본 흐름
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절을 읽는다
- **THEN** 리더·매니저·엔지니어의 단계, `orai review` 검토, 서브에이전트, 검수가 있다

#### Scenario: 병합·보관
- **WHEN** 생성된 `workflow.md`의 "역할 사이에서" 절과 manager 지침을 읽는다
- **THEN** 매니저가 병합하고 보관하는 단계가 있고, 리더에게 병합을 넘기는 지시가 없다
