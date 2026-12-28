# Design

## Context

`_capture`는 hook 이름과 세션 ID로 기록하므로 provider를 가리지 않는다. 남은 것은 Codex에 hook을 거는 것과, 신뢰를 진단하는 것이다.

## Decisions

- **같은 명령을 `Interrupt`와 `Stop`에 건다.** 명령이 고정 문자열이라 버전과 프로젝트가 바뀌어도 신뢰가 유지된다. Codex는 신뢰를 hook마다(파일, 이벤트, 순서) 저장하므로 기존 SessionStart의 신뢰는 남는다.
- **SessionEnd와 SubagentStop은 걸지 않는다.** 끊긴 턴 표시에 쓰지 않는다. Codex는 서브에이전트의 끝을 `SubagentStop`으로 보내고 서브에이전트의 끊김에는 hook을 돌리지 않아(0.180.0 소스) 역할의 기록이 섞이지 않는다.
- **API 오류로 끝난 턴은 추측하지 않는다.** Codex는 이때 아무 hook도 돌리지 않는다. 로그를 읽어 판정하면 비공식 형식에 묶인다. 알 수 없다고 문서에 적는다.
- **버전 검사를 더하지 않는다.** `Interrupt` hook은 0.170.0 소스에도 있고 doctor의 최소 버전은 0.178.0이다.
- **신뢰 상태는 둘로 나눈다.** SessionStart를 신뢰하지 않으면 알림이 끊기고, Interrupt·Stop을 신뢰하지 않으면 끊긴 턴만 보이지 않는다. 다음 단계와 영향이 달라 문구를 나눈다.

## Risks / Trade-offs

- 올린 뒤 Codex 역할을 다시 열기 전에는 doctor가 degraded다 → 다시 열라고 안내한다.
- 사용자가 `[hooks]` 아래에 `Stop = [...]`처럼 인라인으로 적은 설정과는 합칠 수 없어 실행을 멈추고 알린다. SessionStart와 같은 규칙이다.
