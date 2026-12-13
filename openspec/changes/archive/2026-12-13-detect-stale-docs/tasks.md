## 1. 구현

- [x] 1.1 `orai.toml` `[docs.owners]` 읽기와 검증(상대 경로, 프로젝트 밖 금지, 빈 목록 금지)
- [x] 1.2 `internal/docowners`: git 조상 관계로 비교, 커밋하지 않은 변경 포함, 문서 자신이 수정 중이면 제외
- [x] 1.3 doctor `docs.stale`: healthy + Optional, 비교 불가는 not-checked, 표가 없으면 안내
- [x] 1.4 lifecycle 동작 `orai-docs`(`change.archive.before`, `auto`), 자기 lifecycle을 가진 파일의 안내 문구
- [x] 1.5 `setup --help`·`doctor --help`, operations·architecture·README·compatibility, 스킬 진단 표
- [x] 1.6 이 저장소 `orai.toml`에 표, `setup --no-tools`
