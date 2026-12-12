# Design

## Context

벤치마킹(AMQ v0.230.0 `internal/cli/coop_exec_codex_hooks.go`, upstream, Codex rust-v0.164.0 인용): 역할 TUI가 쓸 app-server를 같은 바이너리·같은 설정 덮어쓰기·read-only·승인 없음으로 띄워 `initialize` → `initialized` → `hooks/list {cwds:[dir]}`를 보낸다. 5초 안에 답이 없거나 읽지 못하면 "아무것도 증명하지 않는다". `trustStatus`는 trusted·managed·untrusted·modified 넷이고, Codex는 untrusted·modified만 검토 화면에 올린다. AMQ는 모든 hook이 신뢰돼야 통과로 본다.

실측(2026-12-12, Codex 0.177.3, 이 Mac): `codex -c hooks.SessionStart=<Orai hook> -s read-only -a never app-server`에 위 요청을 보내면 `hooks/list`가 `{"data":[{"cwd":…,"hooks":[{"eventName":"sessionStart","command":"command -v orai … exec orai _capture","source":"sessionFlags","trustStatus":"trusted",…}]}]}`로 답했다. untrusted·modified 응답은 이 Mac에서 재현하지 않았다(AMQ 소스 기준).

## Decisions

- 판정은 Orai hook만 본다: `eventName == sessionStart`이고 `command`가 Orai hook 명령과 같은 항목. 사람의 다른 hook이 결과를 바꾸지 않는다(AMQ의 "모두 신뢰" 규칙과 다르다).
- hook 명령은 모든 역할·프로젝트가 같으므로 프로젝트당 한 번(`hook.codex`) 묻는다. 묻는 폴더는 이 컴퓨터에서 상태 파일이 있는 첫 Codex 역할의 작업 폴더(심볼릭 링크를 푼 경로)다.
- 이 컴퓨터에서 실행한 Codex 역할이 없으면 묻지 않는다(not-checked). app-server는 네트워크를 쓰는 프로세스라 doctor에서만, 5초 제한·프로세스 그룹 종료로 띄운다. status는 묻지 않는다.
- 실패·지연·Orai hook 없음·모르는 상태값은 모두 "알 수 없음"(not-checked)이다. 이유와 기록된 마지막 hook 실행 시각(역할, 경과, orai 버전)을 함께 보인다. 실행 기록은 그때 신뢰됐다는 뜻일 뿐이라고 적는다.
- 실행 기록은 역할 상태와 따로 둔다(`<역할>.hook.json`): 상태의 `captured_at`은 실행마다 비워지고 `--fresh`가 상태를 보관하기 때문이다. 처리한 orai 버전을 함께 남겨, hook 명령이 바뀐 버전 전의 기록인지 사람이 알 수 있게 한다.
- hook에 이름을 붙이는 것(AMQ 0.211.0)은 하지 않는다. 명령 정의가 바뀌어 재승인이 한 번 더 생긴다.
- 테스트는 probe를 함수 변수(`runtime.CodexHookTrust`)로 바꿔 끼우고, runtime·cli 패키지의 `TestMain`이 기본값을 막아 실제 Codex와 `~/.codex`에 닿지 않는다. 바이너리 종단 테스트는 역할을 실행한 적이 없어 묻지 않는다.
