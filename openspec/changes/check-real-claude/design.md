# Design

## Context

Claude Code 2.1.358을 macOS에서 가짜 Messages API로 띄워 확인했다.

- channel은 인터넷에서 받는 기능 플래그가 있어야 켜진다. 꺼지면 화면에만 `Channels are not currently available`이 나오고 MCP 연결과 `channel_ready`는 그대로 된다.
- MCP `initialize`의 내용은 channel이 켜졌을 때와 꺼졌을 때가 같다. 서버는 알림이 버려지는 것을 알 수 없다.
- 플래그를 끄는 변수는 다섯이다. `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC`과 `DISABLE_TELEMETRY`는 `0`이어도 끄고, 나머지 셋은 참일 때만 끈다. 공식 환경변수 문서와 같다.
- Claude Code는 설정 파일의 `env`를 자기 환경에 합친 뒤 MCP 서버를 띄운다.

## Decisions

- **환경변수로 판정한다.** Claude Code가 알려 주지 않으므로 다른 신호가 없다. 화면 글자를 읽는 방법은 실행 중인 세션에 쓸 수 없다.
- **판정은 두 곳에서 같은 함수로 한다.** 시작 화면은 역할에 줄 환경으로, 실행 중 상태는 채널이 자기 환경으로 본다. 채널은 설정 파일의 `env`까지 보고, 상태는 다른 셸에서 읽어도 맞도록 채널 상태 파일의 `off_by`에 남긴다.
- **버려질 알림은 보내지 않는다.** 보내면 `알렸지만 받지 않음`과 trace에 알린 것으로 남는다. 시한 알림 전환과 `user` 데스크톱 알림은 Claude Code와 상관없으므로 계속한다.
- **검사는 Codex 검사와 틀을 나눈다.** 가짜 터미널, 격리한 프로젝트, 신원·알림·종료 확인을 함께 쓰고 모델 서버와 시작 화면만 따로 둔다.
- **키체인은 대역으로 막는다.** Claude Code는 시작할 때 PATH의 `security`를 부른다. 검사의 PATH 맨 앞에 기록만 하고 거절하는 대역을 두고, `CLAUDE_CONFIG_DIR`도 따로 준다. macOS에서 대역이 불리지 않으면 다른 길로 키체인에 닿았을 수 있으므로 멈춘다.
- **배포는 `NOT CHECKED`가 하나라도 있으면 멈춘다.** 도구가 없는 것과 네트워크가 없는 것을 한 규칙으로 다룬다.

## Risks / Trade-offs

- 외부 provider(Bedrock 등)나 조직 정책 때문에 channel이 꺼지는 것은 잡지 않는다. 확인하지 못했다.
- Claude Code가 변수의 뜻을 바꾸면 Orai의 판정이 틀린다 → 계약 검사가 다섯 변수를 모두 켜 보고 알림이 버려지는지 확인한다.
