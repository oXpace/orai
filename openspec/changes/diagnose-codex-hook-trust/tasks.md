# Tasks

## 1. hook 실행 기록

- [x] 1.1 캡처할 때 `<역할>.hook.json`에 시각·provider·orai 버전을 남기고 테스트한다

## 2. 신뢰 진단

- [x] 2.1 설치된 Codex의 `hooks/list` 지원을 실측한다(0.177.3, trusted)
- [x] 2.2 app-server probe와 Orai hook만 읽는 판정, 계약 테스트(상태 넷, 다른 hook 무시, 실패는 알 수 없음)
- [x] 2.3 doctor `hook.codex`와 status 알림 칸, 테스트에서 실제 Codex를 막는 `TestMain`
- [x] 2.4 문서(`architecture`, `operations`, `compatibility`, `history`)와 생성 스킬 진단 표
