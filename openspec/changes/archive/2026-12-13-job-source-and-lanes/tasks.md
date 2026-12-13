## 1. 구현

- [x] 1.1 요청·시작 때의 소스 기록, `changed_while_waiting`, `--require-same-source`와 `source_mismatch`
- [x] 1.2 `[jobs.lanes]` 설정(자리 1~64, task는 한 레인), 레인별 자리 잠금, 여러 자리 레인의 worktree 잠금
- [x] 1.3 프로세스 그룹 실행과 그룹 정리, `cancel` 표시와 `orai job cancel`
- [x] 1.4 `[jobs] summary` 요약 task
- [x] 1.5 `orai job --help`, 운영·아키텍처·README, 스킬 템플릿, `--job` 인용
