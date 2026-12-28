# Codex 공용 데몬 · app-server 실험 계획 (스파이크)

작성: 2026-12-27 (0.17.0 계획과 분리된 별도 실험 트랙). 이 문서는 코드를 수정하지 않고, `openai/codex`의 `app-server` / `--remote` / `remote-control` / JSON-RPC 구조가 Orai의 `--no-daemon` 방식을 대체할 만한 실익이 있는지 확인하기 위한 실험 체크리스트다.

세 방식을 같은 항목으로 비교해 결론을 낸다.

| 방식 | 내용 |
|---|---|
| **축 A** | 공용 daemon을 그대로 두고, `orai` 명령과 `_capture`가 `ORAI_*` 환경변수 대신 대화 ID로 역할을 찾는다. `docs/history.md` 0.15.4 절에 적은 원래 방향이다 |
| **축 B** | 역할마다 전용 `codex app-server --listen`을 띄우고 TUI를 `codex --remote`로 붙인다. 같은 절의 중간안이다 |
| **기준선** | 현행 `--no-daemon` + `codex queue --thread` |

참고: `docs/history.md` (0.15.4 절), `docs/architecture.md` (Codex 공유 daemon 절), `openspec/changes/archive/2026-12-19-run-codex-roles-without-daemon/`.

---

## 1. 배경

- **0.15.4 문제**: Codex TUI가 기본으로 붙는 공유 `app-server-daemon`은 서버를 처음 띄운 실행의 환경변수를 그대로 유지한다. 역할·프로젝트가 달라도 같은 데몬을 쓰면 SessionStart hook과 셸 명령이 첫 실행의 `ORAI_RUN_NONCE`·`ORAI_ROLE`·`ORAI_PROJECT`로 돌아 `stale launch hook`(`Hook failed`) 및 메일함 오인 문제가 발생했다.
- **0.15.4 우회**: 현재 Orai는 새 대화와 재개 모두 `--no-daemon`으로 실행해 역할마다 독립된 서버와 환경을 유지하고 있다. `codex queue --thread`는 `--no-daemon` TUI에도 정상 전달된다(Codex 0.179.0 확인).
- **데스크톱 앱 한계**: 기존 조사 결과 ChatGPT 데스크톱 앱의 Codex는 자체 `stdio` `app-server`를 사용하므로, CLI가 공용 데몬에 붙더라도 데스크톱 앱이 역할 대화를 실시간으로 자동 공유하지는 못한다.
- **대화 ID가 있는 곳** (Codex 0.179.0 실측은 `docs/history.md` 0.15.4 절, 뜻은 `openai/codex` main `0b24cbb`의 `core/src/exec_env.rs`·`unified_exec/process_manager.rs`·`hook_runtime.rs`):

| 곳 | 값 | 뜻 |
|---|---|---|
| 셸 명령의 `CODEX_SESSION_ID` | 있음 | 루트 대화 ID. 서브에이전트도 부모와 같은 값이라 **역할을 찾는 데는 이것을 쓴다** |
| 셸 명령의 `CODEX_THREAD_ID` | 있음 | 그 스레드의 ID. 서브에이전트에서는 역할의 저장된 ID와 다를 수 있다 |
| hook 프로세스의 환경변수 | 위 두 변수가 없음 (2026-12-20 맥 조사. 실험 1에서 다시 확인) | hook은 **표준 입력 JSON의 `session_id`**(루트 대화 ID)로 판단한다 |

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

### 실험 1. 축 A: 공용 daemon + 대화 ID로 역할 찾기
- **가설**: 공용 daemon의 환경변수가 다른 역할 것이어도, 셸 명령은 `CODEX_SESSION_ID`로, hook은 입력의 `session_id`로 `.orai/roles/`의 저장된 대화 ID와 맞춰 보면 올바른 역할을 찾을 수 있다.
- **확인 절차** (격리 `CODEX_HOME`, 스크래치 프로젝트 둘, 프로젝트마다 역할 둘. 그중 두 역할은 같은 작업 폴더를 쓴다):
  1. 한 역할로 공용 daemon을 띄운 뒤 나머지 역할을 붙이고, 각 대화의 셸과 hook에서 `ORAI_*`, `CODEX_SESSION_ID`, `CODEX_THREAD_ID`와 hook 입력을 기록한다. 서브에이전트 안의 셸에서도 기록한다.
  2. **재개**: 저장된 대화 ID로 네 역할이 모두 맞게 찾아지는지 본다. 환경변수의 역할과 대화 ID의 역할이 다르면 대화 ID를 따르고, 대화 ID가 어느 역할에도 없으면 환경변수로 대신하지 않고 거부하는지 본다.
  3. **새 대화**: 첫 hook 때는 대화 ID가 아직 어느 역할에도 저장돼 있지 않다. 작업 폴더로 찾으면 폴더를 함께 쓰는 두 역할을 가릴 수 없다. JSON-RPC로 스레드를 먼저 만들고(`thread/start`) 그 ID로 여는 방법이 되는지 본다.
  4. **`/clear`**: hook 입력에 이전 대화 ID가 없다(0.15.4 실측). 새 ID를 어느 역할에 이을지 정할 근거(실험 3의 이벤트 등)가 있는지 본다.
  5. **역할 환경의 한계**: `orai` 명령은 역할을 스스로 찾아도, `mise.<역할>.toml`의 환경변수와 `AM_*`는 daemon을 띄운 실행의 값으로 남는다. 역할 작업 폴더의 `.codex/config.toml`에 `shell_environment_policy.set`을 두는 방법으로 고쳐지는지, 작업 폴더를 함께 쓰는 역할에서도 되는지, 값(비밀값 포함)이 파일에 남아도 되는지 확인한다.
  6. daemon을 띄운 역할을 끝낸 뒤와, Codex를 올린 뒤에도 다른 역할이 위와 같이 동작하는지 본다.
- **판정 기준**:
  - 새 대화·재개·`/clear`·서브에이전트에서 다른 역할이나 다른 프로젝트의 신원으로 도는 경우가 **한 번도 없는가**? 가릴 수 없을 때 추측하지 않고 거부하는가?
  - 역할별 mise 환경을 셸 명령에 줄 방법이 있는가? 없으면 축 A는 "역할 = mise 환경"이라는 현재 계약을 지키지 못한다.

### 실험 2. 축 B: 역할별 전용 `app-server --listen` + `codex --remote` 환경 격리
- **가설**: 역할마다 고유 Unix 소켓(`.orai/roles/<role>.codex.sock`)으로 `codex app-server --listen`을 띄우면, 역할의 `ORAI_*`·`mise` 환경이 hook과 셸 도구에 격리되면서 TUI(`--remote`)와 Orai 제어 클라이언트가 동시에 연결될 수 있다.
- **확인 절차**:
  1. 격리 `CODEX_HOME`에서 서로 다른 `ORAI_ROLE`(`pm`, `staff`) 환경변수로 두 개의 `codex app-server --listen unix://...` 프로세스를 띄운다.
  2. 각 소켓에 `codex --remote unix://...`로 TUI(또는 비대화형 클라이언트)를 연결해 SessionStart hook과 셸 명령(`env | grep ORAI_`)의 환경변수를 확인한다.
  3. TUI 종료 후 `app-server` 프로세스 정리·재연결(`resume`) 동작과 소켓 파일 권한(`0600`)을 확인한다.
  4. 새 대화에 필요한 `--add-dir <프로젝트 폴더>`(worktree 역할이 메일함에 쓰려면 필요)를 `--remote`와 함께 쓸 수 있는지, 안 되면 서버 쪽 설정으로 대신할 수 있는지 확인한다. 이전 소스 조사에서는 함께 쓸 수 없는 것으로 보았다.
- **판정 기준**:
  - `pm`과 `staff`의 hook·셸 환경변수가 섞이지 않고, `--remote` 종료/재접속 시 소켓 고아 프로세스나 잔여 잠금이 남지 않는가?

### 실험 3. (A·B 공통) JSON-RPC 스레드 이벤트 직접 구독·주입 가능성
- **가설**: `app-server`의 JSON-RPC 스트림으로 `session_id` 캡처, `/clear` 시 ID 변경, 턴 중단/실패 상태(Claude의 `Interrupt`/`StopFailure` 수준), 대기 메시지 주입까지 처리하면 hook + `codex queue` 우회보다 더 정확하고 단순한 제어가 가능하다.
- **확인 절차**:
  1. `codex app-server --help` 및 실제 소켓 핸드셰이크로 사용 가능한 JSON-RPC 메서드·알림 이벤트 목록을 기록한다.
  2. 스레드 시작·재개·`/clear` 시 어떤 이벤트가 어떤 필드로 나오는지 캡처한다.
  3. `Esc` 중단 및 API 실패 시 이벤트가 발생해 Orai가 `turn_cut`에 준하는 상태를 판별할 수 있는지 확인한다.
  4. JSON-RPC를 통한 메시지 주입이 현재 `codex queue --thread`와 동등하게 다음 모델 턴으로 들어가는지, 실행 중 TUI와 충돌 없이 동작하는지 확인한다.
- **판정 기준**:
  - Codex 버전 업그레이드에 민감한 비공식 내부 JSON-RPC 필드에 과도하게 의존하지 않고도, 현재 hook + `codex queue`보다 명확히 안정적인가?

### 실험 4. (A·B 공통) `codex remote-control` 연동 및 단일 writer lock(`409 Conflict`) 동작
- **가설**: `codex remote-control`을 함께 쓰면 자리 비움 시 ChatGPT 모바일/데스크톱 앱에서 Orai 역할 세션을 모니터링·승인할 수 있다. 단, TUI·Orai·원격 클라이언트가 동시 접근할 때 single-writer lock 충돌이 발생할 수 있다.
- **확인 절차**:
  1. 설치된 Codex 버전에서 `codex remote-control --help` 지원 플래그(`start`, `pair`, `--no-daemon`, `--remote` 연동 여부)를 확인한다.
  2. 로컬 TUI가 붙어 있는 활성 스레드에 원격 클라이언트 또는 두 번째 `--remote` TUI가 붙을 때 `409 Conflict` 또는 읽기 전용/프록시 라우팅 중 어떻게 동작하는지 관찰한다.
  3. 원격으로 도구 승인을 수행했을 때 Orai의 `role.lock` 및 메일함 알림(`codex queue` 또는 JSON-RPC 주입)이 끊기지 않고 유지되는지 본다.
- **판정 기준**:
  - 데스크톱/모바일 연동 시 기존 역할 잠금과 알림 전달이 깨지지 않는가, 아니면 원격 연결 자체가 single-writer 제약으로 TUI와 양립하기 어려운가?

### 실험 5. 3자 비교와 결론 (Go / No-Go)

실험 1~4의 결과를 같은 표로 채운다(실험 1~3의 값은 [결과](codex-daemon-spike-results.md)의 "비교" 표에 있다). 기준선의 아는 값은 `docs/history.md` 0.15.4 절에서 가져온다(Codex 0.179.0, mock 모델).

| 비교 항목 | 축 A (공용 daemon + 대화 ID) | 축 B (전용 서버 + `--remote`) | 기준선 (`--no-daemon` + `queue`) |
|---|---|---|---|
| 새 대화·재개의 신원 | | | hook이 그 실행의 환경을 받음 |
| `/clear`의 신원 | | | |
| 서브에이전트의 신원 | | | |
| 셸 명령의 역할 mise 환경 | | | |
| 알림 전달 | | | 다음 모델 요청에 들어감 |
| 턴 중단·실패 감지 | | | |
| 데스크톱·모바일 연결 | | | |
| 비정상 종료 뒤 남는 것 | | | 정상 종료 때 남은 프로세스 없음, 비정상 종료는 미확인 |
| 의존하는 Codex 인터페이스와 바뀐 빈도 | | | |
| Orai에 더할 코드와 상태 | | | 없음 |

- 먼저 거르는 조건: 다른 역할의 신원으로 도는 경우가 있거나, 역할 mise 환경을 줄 수 없는 방식은 뺀다.
- **결론 도출 기준**:
  - **Go (0.18.0 채택)**: 거르는 조건을 통과한 축이 원격 제어나 턴 상태 관측에서 기준선보다 분명한 실익이 있고, 수명주기 관리 비용이 그 실익보다 작을 때. 둘 다 통과하면 Orai에 더할 코드와 비공식 인터페이스 의존이 적은 쪽을 고른다.
  - **No-Go (현행 유지)**: **두 축을 모두 실험한 뒤** 어느 쪽도 위를 만족하지 못하면 `--no-daemon`을 Orai의 정식 아키텍처로 확정한다. 한 축만 실험한 결과로 확정하지 않는다.

---

## 5. 실험 결과 기록 (실행 후 채움)

| 항목 | 날짜 / Codex 버전 | 결과 요약 | 비고 |
|---|---|---|---|
| 실험 1 (축 A: 공용 daemon + 대화 ID) | 2026-12-27 / Codex 0.180.0 | 탈락. `/clear` 뒤 역할 환경이 사라진다 | 클라우드 Linux, 가짜 모델. [결과](codex-daemon-spike-results.md) |
| 실험 2 (축 B: 전용 `app-server --listen` + `--remote`) | 2026-12-27 / Codex 0.180.0 | 통과. 서브에이전트는 보지 않았다 | 클라우드 Linux, 가짜 모델. [결과](codex-daemon-spike-results.md) |
| 실험 3 (JSON-RPC 이벤트·주입) | 2026-12-27 / Codex 0.180.0 | 일부 확인. 스레드 시작·`/clear` 이벤트는 확인, 중단 이벤트·주입은 보지 않았다 | [결과](codex-daemon-spike-results.md) |
| 실험 4 (`remote-control`·writer lock) | 미실행 | | |
| 실험 5 (3자 비교, Go / No-Go 최종 판정) | 2026-12-28 (사용자 결정) | 0.18.0은 `--no-daemon`을 유지한다. 원격 제어 실험(실험 4) 뒤 다음 버전에서 정한다 | [결과](codex-daemon-spike-results.md) |
