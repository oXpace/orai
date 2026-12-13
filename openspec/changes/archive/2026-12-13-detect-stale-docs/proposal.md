## Why

기능이 바뀌어도 그 기능을 설명하는 문서가 따라 바뀌었는지 알 길이 없다. AGENTS.md의 갱신 표는 사람이 읽는 규칙이라 빠뜨려도 아무것도 알리지 않는다. 0.13.0 작업 중에도 `docs/compatibility.md`가 "Orai는 프로젝트 `mise.toml`에 고정"이라는 낡은 문장을 그대로 안고 있었다.

## What Changes

- `orai.toml`에 `[docs.owners]`: 경로 패턴(git glob) → 그것을 설명하는 문서 목록. GitHub CODEOWNERS가 경로 패턴으로 검토자를 정하는 모양을 따른다.
- `orai doctor`의 `docs.stale`: 문서의 마지막 커밋 이후 그 경로를 바꾼 커밋과 커밋하지 않은 변경이 있으면 문서를 알린다. 참고 등급(healthy + Optional)이라 종료 코드를 바꾸지 않는다. 비교할 수 없으면 not-checked.
- OpenSpec lifecycle 동작 `orai-docs`(`change.archive.before`, `auto`): 보관하기 전에 `docs.stale`이 이름 댄 문서를 그 change에서 고친다.
- 이 저장소의 `orai.toml`에 표를 둔다.

## Impact

- 스펙: 새 `doc-ownership`, `openspec-integration` 수정.
- 코드: `internal/config`, 새 `internal/docowners`, `internal/cli`(doctor·help), 템플릿 `openspec-lifecycle.yaml`·`skill-diagnosis.md`.
- `orai.local.toml`은 `[docs]`를 둘 수 없다(프로젝트가 공유하는 대응표).
