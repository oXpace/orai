# Tasks

## 1. 외부 명령과 실행

- [x] 1.1 `internal/proc`를 만들고 `CodexQueue`, `doctor.Output`, `listContexts`, `claudeServer`가 쓴다
- [x] 1.2 `WriteCodexConfig`를 잠금과 원자적 교체로 바꾼다
- [x] 1.3 신호를 넘기는 고루틴을 실행이 끝날 때 끝낸다

## 2. job

- [x] 2.1 시작 직전 파일 상태를 적고 `collect`가 달라진 파일만 모은다
- [x] 2.2 `ps`·`lsof` 실패를 구분해 `process_note`, 경고, `job show`, 자리 안내에 보인다

## 3. 도구

- [x] 3.1 `tools.Wanted`가 `shelf.UsesQMD`를 따른다
- [x] 3.2 `upgrade --tools`의 정확 매칭, 찾지 못한 도구·`mise ls`·`openspec update` 실패 알림

## 4. 문서

- [x] 4.1 `orai job`·`orai upgrade`의 `--help`, `docs/cli.md`, 운영 안내, 아키텍처의 상태 파일과 패키지 지도
