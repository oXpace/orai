# Tasks

## 1. 계약 테스트

- [x] 1.1 설정 파싱: resources(slots, values), tasks.requires, yield_after와 오류
- [x] 1.2 자원을 모두 잡아야 시작, 대기 중 자원을 쥐지 않음(빈 기기의 설치는 진행), 대기 사유와 쥔 job·pid
- [x] 1.3 양보: 오래 기다린 job에게 양보, 죽은·젊은 대기자와 겹치지 않는 자원은 양보하지 않음
- [x] 1.4 대기 취소·대기 제한·획득 직후 재확인 뒤 자원이 남지 않음
- [x] 1.5 남은 자식이 자원을 쥐는 동안 다시 배정하지 않음, detach는 놓음, cancel이 자원 쥔 쪽을 끝냄
- [x] 1.6 기다린 시간은 실행 제한에 들지 않음, job 출력의 대기 사유 문구

## 2. 구현

- [x] 2.1 `config.Jobs` Resources·Tasks·YieldAfter
- [x] 2.2 `job` 획득(admit 잠금, 그룹, 양보), 기록 필드, `ORAI_JOB_SLOT` 목록, `SlotPaths`·`HeldSlot`과 취소
- [x] 2.3 `job show`·`list` 대기 사유

## 3. 문서

- [x] 3.1 `job --help`·`setup --help`, `mise run gen`, operations job 절(자원·잠금 범위), architecture 상태 파일, 스킬과 `setup --no-tools`
