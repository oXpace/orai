# Design

- 근거(맥 실측, Codex 0.179.0, 격리 `CODEX_HOME`, mock 모델): `codex --no-daemon`과 `codex resume <ID> --no-daemon` 모두 SessionStart hook이 TUI 프로세스의 자식으로 그 실행의 환경변수를 받아 돌았다(새 대화 `startup`, 재개 `resume`). 실행 중에 보낸 `codex queue --thread <ID> --message`는 두 경우 모두 다음 모델 요청에 들어갔다. 끝난 뒤 남은 codex 프로세스는 없었다.
- 실사용 근거: Pockets의 daemon(17:22 시작)은 0.15.1 `orai pm`의 nonce를 들고 있었고, 18:38 `orai pm`의 상태 nonce와 달랐다. 같은 입력을 다른 nonce로 `orai _capture`에 넣으면 `stale launch hook`과 exit 1이 난다.
- 대안: 신원을 nonce 대신 세션 ID로만 판단하면 hook 오류는 없어지지만 명령이 다른 역할·프로젝트 신원으로 도는 문제가 남는다. 실행마다 daemon을 재시작하면 같은 daemon의 다른 Codex 세션이 끊긴다.
- 이미 떠 있는 daemon은 건드리지 않는다. Orai 역할이 더 이상 붙지 않으므로 영향이 없다.
