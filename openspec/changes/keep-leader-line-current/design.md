# Design

## Context

- 템플릿은 다른 자리를 `{{slot}}`으로 부르고, 프리셋의 `Names`가 지침을 만들 때 채운다(`internal/scaffold/scaffold.go`). 이 값은 어디에도 저장되지 않는다.
- 역할 지침의 Orai 블록(`role-block.md`)은 `orai setup`이 갱신하고, 블록 밖은 고치지 않는다(`agent-workflow-guide` "역할 지침의 Orai 블록만 갱신한다").

## 벤치마킹

미조사. 생성 파일 안의 관리 블록을 설정 값으로 갱신하는 방식은 Orai 블록 자체(`agent-workflow-guide`)가 선례다.

## Decisions

### D1. 리더는 `orai.toml`의 `leader`
최상위 선택 키 `leader = "<역할|user>"`. 선언된 역할이거나 `user`여야 한다. 프리셋으로 만들 때 setup이 적는다. `internal/config`는 모르는 키를 거부하므로 이 키가 든 `orai.toml`은 0.8.x가 읽지 못한다. schema 번호를 올릴지는 사용자 결정이다(추천: 올리지 않고 릴리스 노트 호환 절에 적는다. 프로젝트마다 버전을 고정해 내려갈 때만 문제다). 대안으로 지침 본문에서 이름을 읽는 방법은 사람이 고친 글을 해석해야 해서 고르지 않았다.

### D2. 블록의 리더 줄
`leader`가 있으면 모든 역할 지침의 블록에 "리더: `<이름>`. 정하기 어려운 것은 리더에게 `decision`으로 보낸다." 한 줄을 둔다. 매니저 템플릿 본문의 "리더(`{{leader}}`)"는 "리더"로 바꾼다.

### D3. 기존 프로젝트
`leader`가 없으면 리더 줄을 넣지 않는다. 0.7.0~0.8.x로 만든 매니저 지침 본문에는 리더 이름이 이미 있으므로, 덮어서 둘이 어긋나지 않게 한다. `orai doctor`는 프리셋 지침이 있고 `leader`가 없으면 info로 키를 안내한다.

### D4. rename과 함께
리더 역할을 `orai role rename`하면 사람이 `orai.toml`의 역할 표와 함께 `leader`도 고친다(`orai.toml`은 사람이 고친다는 원칙). `leader`가 선언되지 않은 이름이면 setup과 doctor가 오류로 알린다.

## Open Questions

- 새 선택 키에 schema 번호를 올릴지(D1, `share-autosync-per-project` D2a와 함께 정한다).
