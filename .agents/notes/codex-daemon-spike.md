# Codex 공용 데몬 · app-server 실험 계획 (스파이크)

작성: 2026-12-27 (0.17.0 계획과 분리된 별도 실험 트랙). 이 문서는 코드를 수정하지 않고, `openai/codex`의 `app-server` / `--remote` / `remote-control` / JSON-RPC 구조가 Orai의 `--no-daemon` 방식을 대체할 만한 실익이 있는지 확인하기 위한 실험 체크리스트다.

참고: `docs/history.md` (0.15.4 절), `docs/architecture.md` (Codex 공유 daemon 절), `openspec/changes/archive/2026-12-19-run-codex-roles-without-daemon/`.

---

## 1. 배경

- **0.15.4 문제**: Codex TUI가 기본으로 붙는 공유 `app-server-daemon`은 서버를 처음 띄운 실행의 환경변수를 그대로 유지한다. 역할·프로젝트가 달라도 같은 데몬을 쓰면 SessionStart hook과 셸 명령이 첫 실행의 `ORAI_RUN_NONCE`·`ORAI_ROLE`·`ORAI_PROJECT`로 돌아 `stale launch hook`(`Hook failed`) 및 메일함 오인 문제가 발생했다.
- **0.15.4 우회**: 현재 Orai는 새 대화와 재개 모두 `--no-daemon`으로 실행해 역할마다 독립된 서버와 환경을 유지하고 있다. `codex queue --thread`는 `--no-daemon` TUI에도 정상 전달된다(Codex 0.179.0 확인).
- **데스크톱 앱 한계**: 기존 조사 결과 ChatGPT 데스크톱 앱의 Codex는 자체 `stdio` `app-server`를 사용하므로, CLI가 공용 데몬에 붙더라도 데스크톱 앱이 역할 대화를 실시간으로 자동 공유하지는 못한다.

---

## 2. 사전 조사 요약 (확인할 기능 축)

`openai/codex`의 백엔드-클라이언트 분리 구조에서 실험 대상이 되는 4가지 축은 다음과 같다.

1. **전용 `app-server` 분리 실행**: `codex app-server --listen unix://<경로>` (또는 `ws://127.0.0.1:<포트>`)로 역할별 서버를 Orai가 직접 띄우고, TUI는 `codex --remote <주소>`로 붙인다.
2. **JSON-RPC 스레드 이벤트 및 메시지 주입**: `app-server`가 노출하는 JSON-RPC 프로토콜(`thread/start`, `thread/resume`, 이벤트 스트림 등)로 세션 ID 캡처, `/clear`, 턴 중단/실패 감지, 메시지 주입(`codex queue` 대체)을 직접 처리한다.
3. **모바일/데스크톱 원격 제어 (`remote-control`)**: `codex remote-control start` / `pair`로 ChatGPT 모바일·데스크톱 컴패니언 앱에서 역할 세션을 조회·승인·조향한다.
4. **단일 writer 제약 (`409 Conflict`)**: 활성 스레드에는 single-writer lock이 걸려 다른 클라이언트가 동시에 쓰기 접속을 시도하면 `409 Conflict: Remote app server already online` 등의 충돌이 발생할 수 있다.

---

## 3. 실험 환경 원칙 (`AGENTS.md` 원칙 5 준수)

- 실제 역할 세션, 실제 프로젝트(Pockets 등), 사용자의 전역 `~/.codex` 설정을 건드리지 않는다.
- 반드시 **임시 스크래치 디렉터리**와 **격리된 `CODEX_HOME`**(`CODEX_HOME=/tmp/...`)에서 실행한다.
- 이 실험의 목적은 **가능성·제약 확인**이며, 스파이크 단계에서 Orai 본체 코드나 스펙을 바꾸지 않는다.

---

## 4. 실험 항목 (체크리스트)

### 실험 1. 역할별 전용 `app-server --listen` + `codex --remote` 환경 격리
- **가설**: 역할마다 고유 Unix 소켓(`.orai/roles/<role>.codex.sock`)으로 `codex app-server --listen`을 띄우면, 역할의 `ORAI_*`·`mise` 환경이 hook과 셸 도구에 격리되면서 TUI(`--remote`)와 Orai 제어 클라이언트가 동시에 연결될 수 있다.
- **확인 절차**:
  1. 격리 `CODEX_HOME`에서 서로 다른 `ORAI_ROLE`(`pm`, `staff`) 환경변수로 두 개의 `codex app-server --listen unix://...` 프로세스를 띄운다.
  2. 각 소켓에 `codex --remote unix://...`로 TUI(또는 비대화형 클라이언트)를 연결해 SessionStart hook과 셸 명령(`env | grep ORAI_`)의 환경변수를 확인한다.
  3. TUI 종료 후 `app-server` 프로세스 정리·재연결(`resume`) 동작과 소켓 파일 권한(`0600`)을 확인한다.
- **판정 기준**:
  - `pm`과 `staff`의 hook·셸 환경변수가 섞이지 않고, `--remote` 종료/재접속 시 소켓 고아 프로세스나 잔여 잠금이 남지 않는가?

### 실험 2. JSON-RPC 스레드 이벤트 직접 구독·주입 가능성
- **가설**: `app-server`의 JSON-RPC 스트림으로 `session_id` 캡처, `/clear` 시 ID 변경, 턴 중단/실패 상태(Claude의 `Interrupt`/`StopFailure` 수준), 대기 메시지 주입까지 처리하면 hook + `codex queue` 우회보다 더 정확하고 단순한 제어가 가능하다.
- **확인 절차**:
  1. `codex app-server --help` 및 실제 소켓 핸드셰이크로 사용 가능한 JSON-RPC 메서드·알림 이벤트 목록을 기록한다.
  2. 스레드 시작·재개·`/clear` 시 어떤 이벤트가 어떤 필드로 나오는지 캡처한다.
  3. `Esc` 중단 및 API 실패 시 이벤트가 발생해 Orai가 `turn_cut`에 준하는 상태를 판별할 수 있는지 확인한다.
  4. JSON-RPC를 통한 메시지 주입이 현재 `codex queue --thread`와 동등하게 다음 모델 턴으로 들어가는지, 실행 중 TUI와 충돌 없이 동작하는지 확인한다.
- **판정 기준**:
  - Codex 버전 업그레이드에 민감한 비공식 내부 JSON-RPC 필드에 과도하게 의존하지 않고도, 현재 hook + `codex queue`보다 명확히 안정적인가?

### 실험 3. `codex remote-control` 연동 및 단일 writer lock(`409 Conflict`) 동작
- **가설**: `codex remote-control`을 함께 쓰면 자리 비움 시 ChatGPT 모바일/데스크톱 앱에서 Orai 역할 세션을 모니터링·승인할 수 있다. 단, TUI·Orai·원격 클라이언트가 동시 접근할 때 single-writer lock 충돌이 발생할 수 있다.
- **확인 절차**:
  1. 설치된 Codex 버전에서 `codex remote-control --help` 지원 플래그(`start`, `pair`, `--no-daemon`, `--remote` 연동 여부)를 확인한다.
  2. 로컬 TUI가 붙어 있는 활성 스레드에 원격 클라이언트 또는 두 번째 `--remote` TUI가 붙을 때 `409 Conflict` 또는 읽기 전용/프록시 라우팅 중 어떻게 동작하는지 관찰한다.
  3. 원격으로 도구 승인을 수행했을 때 Orai의 `role.lock` 및 메일함 알림(`codex queue` 또는 JSON-RPC 주입)이 끊기지 않고 유지되는지 본다.
- **판정 기준**:
  - 데스크톱/모바일 연동 시 기존 역할 잠금과 알림 전달이 깨지지 않는가, 아니면 원격 연결 자체가 single-writer 제약으로 TUI와 양립하기 어려운가?

### 실험 4. 현행 `--no-daemon` 대비 유지보수 복잡도 · 실익 비교 (Go / No-Go)
- **비교 항목**:
  - **안정성**: 소켓·데몬 수명주기 관리(비정상 종료 시 stale socket, 좀비 `app-server` 정리) vs 현행 `--no-daemon`(OS 프로세스 종료로 자동 정리)
  - **취약성**: Codex upstream의 `app-server` JSON-RPC 변경 빈도 vs `codex queue` + `SessionStart` hook
  - **사용자 가치**: 원격 제어/턴 중단 감지가 실제로 사용자 워크플로에 주는 이득
- **결론 도출 기준**:
  - **Go (0.18.0 채택)**: 환경 격리가 확실하고, 소켓 수명주기가 단순하며, 원격 제어 또는 턴 상태 관측에서 `--no-daemon` 대비 분명한 실익이 확인될 때.
  - **No-Go (현행 유지)**: 프로토콜이 불안정하거나 single-writer lock 충돌·좀비 서버 관리 비용이 더 크면 `--no-daemon`을 Orai의 정식 아키텍처로 확정한다.

---

## 5. 실험 결과 기록 (실행 후 채움)

| 항목 | 날짜 / Codex 버전 | 결과 요약 | 비고 |
|---|---|---|---|
| 실험 1 (전용 `app-server --listen` + `--remote`) | 미실행 | | |
| 실험 2 (JSON-RPC 이벤트·주입) | 미실행 | | |
| 실험 3 (`remote-control`·writer lock) | 미실행 | | |
| 실험 4 (Go / No-Go 최종 판정) | 미실행 | | |
