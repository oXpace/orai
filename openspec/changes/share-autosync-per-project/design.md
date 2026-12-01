# Design

## Context

- `AutoSync`는 `orai <역할>` 호스트마다 고루틴으로 돌고, 3초마다 묶음의 문서 목록과 수정 시각을 비교한다(`internal/shelf/autosync.go`). sync는 shelf 잠금으로 하나씩 돌고, 표식(`SyncedFile`)으로 다른 역할이 이미 한 sync를 건너뛴다.
- 이슈 #44의 측정은 감시 시절(0.7.1)의 파일 핸들이다. 지금의 비용은 확인 한 번(Pockets 45만 항목 트리에서 53ms, 0.8.0 실측)을 역할 수만큼 3초마다 하는 것이다.

## 벤치마킹

| 도구 | 방식 | 출처 |
|---|---|---|
| Watchman (문서, 검색으로 찾고 요지 확인) | 사용자당 서버 하나가 감시를 맡고 클라이언트들이 나눠 쓴다 | facebook.github.io/watchman/docs/socket-interface.html |
| CodeGraph 1.6.2 (설치본 소스) | `writer.pid`를 잡은 프로세스 하나만 auto-sync를 맡고, 나머지는 읽기만 한다 | 설치본 `lib/dist/mcp/writer-lock.js` |

## Decisions

### D1. 확인 담당은 잠금 하나로 정한다
`.orai/shelf/autosync.lock`을 비차단 flock으로 잡은 호스트만 문서를 확인한다. 못 잡은 호스트는 확인 주기마다 다시 시도한다. 잡은 호스트가 끝나면 커널이 잠금을 풀어 다음 시도에서 넘어간다. 잠금 파일에는 잡은 역할과 pid를 적는다(상태 표시용). 상주 프로세스를 따로 두지 않는다(원칙 2). `orai job`의 `run.lock`과 같은 방식이다.

### D2. 끄는 설정
`[integrations.shelf] autosync`(bool, 기본 true). 끄면 세션 시작 때 따라잡기도 하지 않는다. `orai shelf sync`는 그대로 쓴다.

떠 있는 호스트도 확인 주기마다 `orai.toml`과 `orai.local.toml`의 이 값을 다시 읽어, 바꾼 뒤 다음 주기(3초) 안에 멈추거나 다시 시작한다. #47의 문제는 호스트가 대화 초기화와 상관없이 살아 있다는 것이라, 재시작을 요구하면 같은 문제가 남는다. 파일 두 개를 읽는 비용은 문서 목록 확인보다 작다. 읽기에 실패하면 직전 값을 유지하고 로그에 남긴다.

### D2a. 설정 키 호환
`internal/config`는 모르는 키를 오류로 거부한다. 이 키가 든 `orai.toml`은 0.8.x가 읽지 못한다(프로젝트마다 버전을 고정하므로 내려갈 때만 문제다). 선택 키를 더할 때 schema 번호를 올릴지는 `keep-leader-line-current`의 `leader`와 함께 정한다(사용자 결정, 추천: 올리지 않고 릴리스 노트 호환 절에 적는다). 이 키는 `orai.local.toml`에 두는 경우가 많아 영향이 작다.

### D3. 상태 표시
`orai doctor`에 `shelf.autosync` 항목: QMD를 쓰지 않으면 나오지 않는다. 꺼짐은 info, 켜짐이면 확인하는 역할(잠금 파일)과 마지막 sync 시각(표식의 수정 시각)을 적는다. 역할이 하나도 없으면 "역할 세션이 없어 확인하지 않는다"다. `orai status --json`에 같은 값을 필드로 더한다(호환 계약은 필드 추가만).

## Open Questions

없음.
