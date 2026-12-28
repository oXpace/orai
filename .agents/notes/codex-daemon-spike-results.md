# Codex daemon·app-server 실험 결과 (2026-12-27)

`.agents/notes/codex-daemon-spike.md`의 실험 1~3을 클라우드 Linux 컨테이너에서 돌렸다. Codex 0.180.0, 격리 `CODEX_HOME`, 가짜 모델 서버, 스크래치 프로젝트. 실제 계정, 맥, 실제 역할 세션은 쓰지 않았다. 실험 4(원격 제어)는 실제 계정과 휴대폰이 필요해 하지 않았다. 스크립트는 프로젝트 파일 `plan-0.18.0/spike-scripts/`에 있다(경로는 `/root/spike` 기준).

## 비교

| 항목 | 축 A: 공용 daemon + 대화 ID | 축 B: 역할별 서버 + `--remote` | 기준선: `--no-daemon` |
|---|---|---|---|
| 새 대화의 hook 환경 | **틀림.** 세 역할 모두 daemon을 띄운 실행의 값 | 맞음. 같은 폴더의 두 역할도 섞이지 않음 | 맞음 |
| 대화 ID로 역할 찾기 | 셸에는 `CODEX_SESSION_ID`가 있고 hook은 입력의 `session_id`만 있음. JSON-RPC `thread/start`로 대화를 먼저 만들면 ID를 미리 앎 | 필요 없음 | 필요 없음 |
| 셸의 역할 mise 환경 | `thread/start`에 역할 환경을 넘기면 맞음. 만든 클라이언트가 붙어 있는 동안은 TUI가 재개해도 유지(1회 확인). 클라이언트가 끊긴 뒤 재개하면 **사라짐** | 맞음 | 맞음 |
| `/clear` 뒤 | hook 환경이 daemon을 띄운 실행의 값. 셸도 같음(역할 환경을 넘긴 대화에서 `/clear`했을 때) | hook·셸 모두 맞음 | 맞음 |
| 서브에이전트 | 안 봄 | 안 봄 | 안 봄 |
| `codex queue` 알림 | 안 봄 | 들어감(`--remote` 유무 모두). 첫 시도 한 번은 `--remote` 없이 5초 안에 들어오지 않았고 원인을 모름 | 0.15.4 때 확인 |
| worktree 역할의 프로젝트 폴더 쓰기 | `thread/start`의 `runtimeWorkspaceRoots`로 됨 | `--add-dir`는 `--remote`와 함께 쓰면 오류. 작업 폴더 `.codex/config.toml`의 `sandbox_workspace_write.writable_roots`로 됨(새 대화와 `/clear` 뒤의 권한 기록으로 확인) | `--add-dir` |
| 턴 중단 감지 | hook(아래) | hook(아래) | hook(아래) |
| TUI가 끝난 뒤 | daemon이 남음 | **서버가 남음.** Orai가 끝내야 함. SIGTERM이면 종료 코드 0, 소켓도 지워짐 | 남지 않음(0.15.4 때 확인) |
| 서버가 강제 종료되면 | 안 봄 | TUI가 "Reconnecting"으로 기다리다, 같은 소켓에 서버를 다시 띄우면 이어짐 | 해당 없음 |
| 같은 대화에 TUI 둘 | 안 봄 | 둘 다 열림(409 없음) | 안 봄 |
| 원격 제어(휴대폰·데스크톱) | 안 봄 | 안 봄 | 없음 |

## 읽어서 안 것 (Codex main, app-server-daemon README)

- 공용 daemon은 클라이언트마다 환경을 나누지 않는다고 적혀 있다. 수명주기 계약은 바뀔 수 있는 experimental이다.
- 공용 daemon은 기본으로 한 시간마다 새 버전을 보고 스스로 다시 시작한다. 60초 유예 뒤에는 도는 턴이 있어도 끊긴다.
- `codex remote-control`의 도움말은 "daemon을 원격 제어를 켠 채 관리한다"이다. 역할별 서버(축 B)에 원격 제어를 붙일 수 있는지는 도움말과 README만으로는 알 수 없다.

## 덤으로 찾은 것: Codex에도 `Interrupt` hook이 있다

`docs/architecture.md`는 "Codex에는 같은 hook이 없다"고 적지만, 0.180.0에서 `--no-daemon`으로 확인하니 다음과 같다.

| 상황 | 도는 hook |
|---|---|
| 턴이 정상으로 끝남 | `Stop` |
| `Esc`로 끊음 | `Interrupt` (입력에 `session_id`, `turn_id`. Claude의 `source`·`reason`·`via`는 없음) |
| 모델 요청이 오류(HTTP 400)로 끝남 | 없음 |
| 세션 종료 | `SessionEnd` |

그래서 역할별 서버로 옮기지 않아도 Codex의 끊긴 턴을 볼 수 있다. API 오류로 끝난 턴은 hook으로 알 수 없다.

## 판정

- **축 A는 거르는 조건에 걸린다.** `/clear` 뒤 역할의 환경을 줄 방법을 찾지 못했다. 작업 폴더의 `shell_environment_policy.set`은 시험하지 않았지만, 폴더를 함께 쓰는 역할은 가를 수 없고 값(비밀값 포함)이 파일에 남는다.
- **축 B는 거르는 조건을 통과했다**(서브에이전트는 안 봄). 다만 기준선보다 나은 점으로 남은 것은 원격 제어뿐이고, 되는지 아직 모른다. 더할 것은 서버 띄우기·끝내기·되살리기다.
- 남은 확인: 축 B 서버에 휴대폰이나 데스크톱이 붙는지, 붙은 상태에서 알림과 역할 잠금이 유지되는지. 맥, 실제 계정, 사람이 필요하다.
