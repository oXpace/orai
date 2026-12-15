# Design

- 위치: `mail.Root.Send`가 본문 검사 직후 `mail.SecretWarnings`(io.Writer, nil이면 끔)에 쓴다. 모든 보내기·답이 `Send`를 지나므로 명령마다 넣지 않는다. CLI `Main`이 stderr로 둔다. 라이브러리로 쓰거나 테스트에서는 nil이라 조용하다.
- 형식: `orai: warning: the message body may hold a secret: <종류> (line N), …; sent as written`. 값은 싣지 않는다.
- 대입 패턴의 오탐 줄이기: 값이 8자 이상이고 `$`, `<`, `{`, `*`로 시작하지 않을 때만 건다(`TOKEN=$GITHUB_TOKEN`, `KEY=<값>` 같은 안내문은 빼려고). UUID·커밋 해시·일반 16진수는 어떤 패턴에도 걸리지 않는다.
- 외부 의존성 없음(regexp).
