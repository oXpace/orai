# Tasks

## 1. 계약 테스트

- [x] 1.1 종류별 수와 `inbox --open` 일치, 보낸 요청 제외, 시한 지남
- [x] 1.2 판정으로 닫힌 검수는 빠지고 재검수는 다시 센다
- [x] 1.3 조회 뒤 받지 않은 메시지와 열린 요청이 그대로이고 본문이 보이지 않는다
- [x] 1.4 집계 실패는 `확인 못 함`과 `open_requests_error`

## 2. 구현

- [x] 2.1 `openRequests`와 `owedCount`, `RoleStatus.OpenRequests`·`OpenRequestsError`, 상태 표 `미결` 항목

## 3. 문서

- [x] 3.1 README 시나리오 표, operations 역할 실행 절, 진단 안내 템플릿과 `setup --no-tools`
