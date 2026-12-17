# Tasks

## 1. 계약 테스트

- [x] 1.1 크기·budget·collect 파싱과 오류
- [x] 1.2 예산을 넘으면 함께 시작하지 않음, memory 없는 job은 진행, 예산보다 큰 요청은 바로 오류
- [x] 1.3 압력 보류·재개(가짜 입력), 읽지 못하면 예산만, 꺼져 있으면 무시, PSI 단계
- [x] 1.4 대기 취소·대기 제한·출처 불일치 뒤 예약이 남지 않음, 죽은 runner의 예약은 세지 않음
- [x] 1.5 실행 중 취소 뒤 예약이 풀리고 detach한 프로세스는 남음
- [x] 1.6 모은 파일이 다음 job의 덮어쓰기 뒤에도 남음, 요약 환경 변수, 상한
- [x] 1.7 핸들을 닫은 자식은 leftover와 경고, 다음 job은 기다리지 않음
- [x] 1.8 PGID 기록 전에 Orai가 죽은 task: 다음 job은 기다리고 cancel이 lsof로 정리, 깨진 기록은 빈 큐가 아님

## 2. 구현

- [x] 2.1 `config` 크기·budget·collect
- [x] 2.2 `job` 예산·압력 판정(admit 잠금 안), 압력 읽기(darwin, linux, 그 밖), running 표시
- [x] 2.3 모으기, 남은 자손, 깨진 기록 목록, `job show` 표시

## 3. 문서

- [x] 3.1 `job --help`, `mise run gen`, operations job 절, architecture, compatibility, 스킬과 `setup --no-tools`
