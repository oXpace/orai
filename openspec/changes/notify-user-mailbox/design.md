# Design

## Context

벤치마킹(AMQ v0.230.0 `internal/desktopnotice`, upstream): macOS `osascript -e 'display notification … with title …'`, Linux는 `notify-send`가 PATH에 있을 때만(`--` 뒤 인자로). 자식 프로세스 하나, 2초 제한, 끝까지 회수. 제목·본문에서 C0·DEL·C1 제어 문자와 U+2028·U+2029를 공백으로 바꾸고 240자로 자른다. AppleScript 문자열 안에서는 역슬래시와 큰따옴표만 이스케이프한다.

## Decisions

- 띄우는 곳은 notifier 프로세스다. `orai send`에서 띄우지 않는다: 보내는 역할이 샌드박스 안이면 `osascript`가 막힐 수 있고, 사람 터미널이 아닌 곳에서 실행된다.
- 중복 방지: 모든 notifier가 매 패스마다 `user.notice.lock`을 비차단 flock으로 잡아 본다. 잡은 쪽만 `user` 메일함의 받지 않은 ID를 읽고, 공유 기록(`user.notice.json`의 `announced`)에 없는 ID만 띄운 뒤 기록한다. 기록은 받지 않은 ID만 유지한다. 잠금을 패스마다 잡고 놓으므로 한 역할이 끝나도 다른 역할이 이어받는다.
- 알림이 실패하면 보인 것으로 기록하지 않고, 공유 기록에 `retry_after`(1분 뒤)와 오류를 남긴다. 그때까지 어느 notifier도 다시 띄우지 않는다. 패스(약 2초)마다 2초짜리 자식 프로세스를 띄우지 않기 위해서다.
- 내용은 "알림은 ID만" 계약을 사람 쪽으로 옮긴 것이다: 건수와 보낸 역할 이름만. 보낸 이름은 헤더만 읽고, 역할 이름 규칙에 맞지 않으면(다른 도구가 쓴 헤더) `?`로 보인다. 제목은 `오라이`.
- passive 메시지는 역할 알림과 같이 혼자 알리지 않는다.
- Claude 채널은 알림을 맡은 채널(잠금을 가진 등록된 실행)만, 준비된 뒤에 돌린다. Codex notifier는 캡처된 뒤 매 단계에 돌린다.
- 실제 알림 함수는 `channel.FromEnv`와 실행기에서만 넣는다. 테스트는 `Show`를 바꿔 끼우고, nil이면 아무것도 하지 않는다. 지원하지 않는 플랫폼도 nil이다.
- 끄는 설정은 두지 않는다(요청 범위 밖). 역할이 하나도 실행 중이 아니면 알림도 없다.
