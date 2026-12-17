# Design

- 집계는 세션 문구의 `owedCount`를 종류별로 나눈 `openRequests` 하나로 한다. `owedCount`는 그 합이다. 같은 함수라 `inbox --open`·세션 문구·status가 어긋나지 않는다.
- 종류 이름은 `work.RequestKinds`의 kind를 그대로 JSON 키로 쓰고, 글 출력만 검수·질문·작업으로 옮긴다. 순서는 이슈의 예시(검수 · 질문 · 작업)를 따른다.
- 실패와 0을 구별한다: 닫기 표시 파일이나 메일함을 읽지 못하면 `open_requests`를 비우고 `open_requests_error`를 채운다. 메일함이 아직 없으면 0이다(새 메시지 수와 같은 규칙).
- 시한 지남은 종류 합계에 대한 수로 한 번만 보인다(받은편지함 줄과 같은 표기).
