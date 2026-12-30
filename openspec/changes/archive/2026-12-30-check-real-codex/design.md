# Design

## Context

macOS에서 Codex CLI 0.180.0으로 확인했다.

| 확인한 것 | 결과 |
|---|---|
| 빈 `CODEX_HOME`, `model_providers`의 `base_url`, `wire_api = "responses"` | 로그인 없이 TUI가 뜬다 |
| 새 hook | `Hooks need review` 화면이 뜬다. `Trust all and continue`를 고르면 `config.toml`에 신뢰가 남고 이어가기 때 다시 묻지 않는다 |
| 시스템 임시 폴더 아래의 `CODEX_HOME` | 경고만 하고 이 검사의 동작은 같다 |
| `/clear` | SessionStart hook은 새 대화의 첫 턴에 돈다 |

## Decisions

- **빌드한 `orai lead`를 띄운다.** `providers.CodexArgs`의 인자, `.codex/config.toml`의 hook, 역할 환경, 알림이 실제 경로 그대로 쓰인다. 인자를 테스트에 베껴 두면 둘이 어긋난다.
- **신원은 모델이 실행한 명령으로 본다.** 가짜 모델이 `exec_command`를 부르고 그 출력의 `ORAI_ROLE`·`ORAI_PROJECT`·`ORAI_RUN_NONCE`를 역할 기록과 비교한다. 0.15.4는 명령과 hook이 다른 실행의 환경으로 돈 장애였다.
- **pseudo terminal은 테스트에 직접 만든다.** 표준 라이브러리에 없고 외부 의존성을 늘리지 않는다. macOS만 지원하고 다른 플랫폼은 건너뛴다.
- **화면은 세 곳에서만 읽는다.** hook 신뢰 화면, `/clear` 뒤의 새 시작 화면, 실패했을 때의 보고다. 나머지는 역할 기록 파일과 모델이 받은 요청으로 판단해 Codex의 화면 문구에 덜 기댄다.
- **조건을 기다리고 30초에 끝낸다.** 키 입력만 짧은 간격을 둔다. Codex는 한꺼번에 들어온 글자를 붙여넣기로 보고 그 안의 Enter를 줄바꿈으로 다룬다.
- **끝난 뒤 남은 프로세스는 실패다.** 이 검사의 임시 폴더 경로를 인자나 환경에 가진 프로세스만 찾는다. daemon에 붙으면 여기서 드러난다. 찾은 것은 끝낸다.
- **`mise run test`에서는 돌지 않는다.** 사용자의 Codex 버전에 따라 매일의 테스트가 달라지지 않게 `ORAI_REAL_CODEX=1`일 때만 돈다.
- **없으면 실패가 아니라 `NOT CHECKED`다.** Codex를 쓰지 않는 사람도 AMQ 검사를 돌릴 수 있다. 릴리스는 Codex가 없으면 멈춘다.

## Risks / Trade-offs

- Codex가 hook 신뢰 화면의 문구나 순서를 바꾸면 검사가 실패한다. 사용자도 그 화면을 보므로 알아야 할 변화다.
- 가짜 모델은 진짜 모델의 판단과 서버의 응답 형식 변화를 보지 못한다.
