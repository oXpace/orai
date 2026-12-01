# Design

## Context

- 실측(2026-12-01, Pockets 복제본 파일 1,339개, CodeGraph 1.6.2): 처음부터 `codegraph init` 3.6초·57MB, 이웃 색인 복사 뒤 `codegraph sync` 1.3초. 색인에 절대경로가 없어 다른 경로에서 그대로 열렸다.
- `codegraph sync`는 파일 내용으로 비교한다. 수정 시각을 2020년으로 돌린 변경도 반영했다. 그래서 어느 색인을 복사해도 결과는 같고, 원본 선택은 sync가 다시 읽을 양만 바꾼다.
- Pockets는 `.codegraph/.gitignore`를 커밋해, 새 checkout에도 그 폴더가 생긴다. 0.7.x는 폴더만 보고 색인이 있다고 판단해 역할 worktree에 빈 경로의 서버를 붙였다.

## 벤치마킹

| 도구 | 방식 | 출처 |
|---|---|---|
| JetBrains shared indexes | 한 번 만든 색인을 다른 곳에서 재사용하고 나머지만 색인한다 | jetbrains.com/help/idea/shared-indexes.html |
| clangd | 파일별 캐시(`.cache/clangd/index`)가 있으면 바뀌지 않은 파일은 다시 색인하지 않는다 | clangd.llvm.org/design/indexing |
| ccache `base_dir` | 절대경로를 상대경로로 바꿔 다른 폴더끼리 캐시를 나눈다 | ccache.dev/manual/latest.html |
| zoekt | 비슷한 브랜치끼리 파일 데이터를 함께 쓴다 | github.com/sourcegraph/zoekt doc/design.md |

## Decisions

### D1. 색인 판정
`.codegraph/codegraph.db`가 일반 파일로 있어야 색인이 있다.

### D2. 복사할 원본
1. 후보는 `git worktree list`에 나오는 같은 저장소의 checkout 가운데 색인이 있는 것이다. 상위 폴더를 거슬러 찾지 않는다.
2. 후보마다 "대상 HEAD와 후보 HEAD 사이 바뀐 파일 수 + 후보의 커밋하지 않은 파일 수"를 세고 가장 작은 것을 고른다.
3. 같으면 메인 checkout이다(git이 처음에 나열한다).
4. 후보가 없거나 복사본을 `codegraph status`가 열지 못하면(쓰는 중에 복사됐을 수 있다) 복사한 파일만 지우고 `codegraph init`으로 만든다. 대상에 이미 있던 파일(커밋된 `.gitignore`)은 건드리지 않는다.

### D3. 언제 실행하나
`orai code init`이 프로젝트 폴더, 역할 worktree, 그리고 현재 폴더가 속한 같은 저장소의 worktree를 맡는다. 하위 세션이 만든 worktree는 스킬 안내대로 그 세션이 한 번 실행한다.
