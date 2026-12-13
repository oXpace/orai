# Tasks

## 1. detach

- [x] 1.1 job이 task에 `ORAI_JOB_ID`, `ORAI_JOB_SLOT`을 넘긴다
- [x] 1.2 `orai job detach`: 자리 파일 fd 닫기(dev/inode), 새 세션, 로그, `detached.json`
- [x] 1.3 대기·show·cancel 안내에 자리를 쥔 pid·명령, `orai job show`의 detach 프로세스
- [x] 1.4 취소·시간 초과가 detach 프로세스를 남긴다

## 2. 문서

- [x] 2.1 `--help`, 명령 표, `docs/cli.md`, operations(job 절·마이그레이션 표), README, architecture, 스킬 템플릿
