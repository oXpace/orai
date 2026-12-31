<!-- orai:generated — `orai setup`이 관리한다. 프로젝트 규칙은 AGENTS.md나 역할 지침에 둔다. -->

# 도구 상태 확인과 복구

역할이 없어도 쓴다.

## 확인

| 할 일 | 명령 |
|---|---|
| 전체 진단 | `orai doctor`. 출력의 "Next steps"가 남은 조치다 |
| 실제 검색까지 확인 | `orai doctor --deep` |
| 기계가 읽을 출력 | `orai doctor --json` |
| 역할별 실행 여부, 적용 중인 설정, 알림 상태, 받지 않은 메시지 수 | `orai status` |
| 답할 요청, 멈춘 것, 진행 중인 change와 job | `orai board` |
| 메시지 하나가 어디까지 갔는지 (적재·배달·알림·수신·회신) | `orai trace <ID>`. 근거가 없는 단계는 `no_evidence`와 다음 단계를 보인다. 알림이 갔다고 추정하지 않는다. 찾지 못하면(종료 코드 3) 찾아본 메일함과 폴더를 보이니, 다른 프로젝트나 바뀐 역할 이름이 아닌지 먼저 본다 |
| shelf 서버만 확인 (QMD를 켠 경우) | `orai shelf check` |
| 코드 그래프만 확인 | `orai code check` |

- `not-checked`는 확인하지 못했다는 뜻이다. 문제가 있다는 근거도, 없다는 근거도 아니다.
- 샌드박스의 접근 거부와 도구 실패는 서버가 꺼졌다는 근거가 아니다. 샌드박스 밖에서 다시 확인한다.

## 복구

| 상황 | 명령 |
|---|---|
| 재부팅 뒤 shelf 서버가 꺼져 있다 (QMD를 켠 경우) | `orai shelf recover` |
| 문서를 고쳤다 (QMD를 켰고, 역할 세션 밖에서 바로 검색할 때) | `orai shelf sync` |
| 코드 그래프가 없거나 CodeGraph가 다시 지으라고 한다 | `orai code init` |
| 코드를 고쳤다 (역할 세션 밖에서 바로 검색할 때) | `orai code sync` |
| `orai.toml`의 `collections`를 바꿨다 (QMD를 켠 경우) | `orai shelf stop && orai shelf refresh` |
| `orai.toml`의 `context`를 바꿨다 (QMD를 켠 경우) | `orai shelf recover` |
| 생성 파일이나 설정이 어긋났다 | `orai setup` (바꿀 내용을 먼저 보려면 `orai setup --dry-run`) |
| `orai status`에 `마지막 턴 끊김`·`마지막 턴 실패`가 있다 | 그 역할의 턴이 끊긴 채다. 사용자에게 알린다. 다시 보내지 않는다 |
| `orai status`에 `준비 안 됨 · <까닭>`이 있거나, 보낸 뒤 `gets no notification`이 나온다 | 메시지는 메일함에 남아 있다. 다시 보내지 않는다. 사용자에게 `orai doctor`의 `role.<역할>` 안내를 전한다 |
| `channel_ready`가 알림이 오지 않는다고 답했다 | 사용자에게 변수 이름을 알린다. 일을 하나 마칠 때마다 `orai inbox`를 실행한다 |
| 역할의 mise 환경을 읽지 못한다(`role.<역할>.env`) | 프로젝트 폴더에서 `mise trust`, `mise.<역할>.toml`을 확인한 뒤 `orai doctor` |
| 새 Orai가 나왔다(`orai.version`) | 역할 세션 밖에서 `orai upgrade`. 역할 세션은 사용자에게 알린다 |
| job 슬롯이 오래 잡혀 있다 | `orai job list`로 쥔 job을 찾아 `orai job cancel <ID>` |
| 저장된 대화의 재개가 거부된다 | 사용자가 `orai <역할> --fresh`로 새 대화를 시작한다 |
| Codex가 Orai hook을 신뢰하지 않는다(`hook.codex`) | 사용자가 다음에 Codex 역할을 열 때 `/hooks`에서 신뢰한다 |
| 역할 지침이 추적 브랜치보다 뒤처졌거나 커밋·push하지 않은 수정이 있다(`guide.<역할>`) | 사용자에게 알린다. 프로젝트 폴더는 여러 역할이 쓰므로 역할 세션이 pull·커밋하지 않는다 |
| 바뀐 코드를 설명하는 문서가 그대로다(`docs.stale`) | 이름 댄 문서를 읽고 낡은 문장을 같은 작업에서 고친다. 고칠 것이 없으면 커밋 메시지의 마지막 문단에 `Docs-Checked: <알린 이름>`을 남긴다(`git commit --trailer 'Docs-Checked: <알린 이름>'`, 커밋할 것이 없으면 `--allow-empty`) |
| 문서 대응표가 없는 경로·문서·절을 가리킨다(`docs.stale`) | `orai.toml`의 `[docs.owners]`를 고친다 |
| 겹치는 외부 지침(`guidance.overlap`)이나 예전 버전의 흔적(`setup.migrations`)이 있다 | `orai setup`이 프로젝트 안 항목과 흔적을 백업한 뒤 정리한다. 사용자 폴더(`~/.claude` 등)의 항목은 사용자에게 알린다(다른 프로젝트에도 영향) |
| setup이 바꾼 것을 되돌린다 | `orai setup --backups`로 실행을 고르고 `orai setup --restore <시각>` (`--dry-run`으로 먼저 확인) |

- 그 밖의 조치는 `orai doctor`의 "Next steps"를 따른다.
- 명령별 항목은 `orai <명령> --help`에 있다.

## 커밋하지 않는 파일

`.orai/`(로컬 상태), `.agent-mail/`(메일함), `orai.local.toml`(이 컴퓨터의 설정). `.gitignore`가 제외한다. 역할 지침(`.agents/roles/`)은 커밋해 팀이 공유한다. `orai.local.toml`에만 있는 역할의 지침은 `.git/info/exclude`가 제외한다.
