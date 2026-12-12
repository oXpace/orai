# 모태 저장소 다시 훑기: 0.10.1·0.11.0 후보

작성: 2026-12-08, 기준 Orai trunk `9c09f2b`(0.10.0 배포 뒤). 조사·보고만 했고 코드는 바꾸지 않았다. 직전 보고서는 [upstream-review-20261202.md](upstream-review-20261202.md)이고, 거기서 고른 A(열린 요청 목록), B(passive 알림), C(CodeGraph 재색인·텔레메트리), D(고정 hook 명령)는 모두 0.10.0에 들어갔으므로 이번에는 다루지 않는다.

근거 표기: **소스**는 코드를 읽은 것, **upstream**은 upstream 저장소(오늘 클론)를 읽은 것이다. 실행해서 확인한 것은 없다.

## 무엇이 바뀌었나 (12-02 이후)

| 저장소 | 12-02 기준점 | 오늘 | 요약 |
|---|---|---|---|
| AMQ | 0.207.0 | 0.230.0 (12-07) | 23개 릴리스. 대부분 board(사용량·비용 화면), 원격 link, launch(Rex·Ghostty), 자기 업그레이드. 메일함·요청 쪽 몇 건이 해당 |
| OpenSpec | 2.2.0 | 2.3.0 (12-03) | lifecycle actions 배포, `openspec archive`의 결정적 병합은 유지보수 모드로 |
| CodeGraph | 1.6.7 | 1.6.7 + main 커밋 | 새 태그 없음. 네이티브 파서 이식, 언어별 버그 수정뿐 |
| QMD | 2.9.0 | 2.9.0 + main 커밋 2개 | 새 태그 없음. 외부 재순위 모델 연결, 임베딩 배치 수정 |
| wikimap | `9991f60` | `9991f60` | 변화 없음 |

## 0.10.1 핫픽스에 쓸 근거 (AMQ의 열린 요청 규칙)

0.10.0의 열린 요청 판정(`internal/work/work.go`의 `Open`·`requestStatus`, 소스)을 AMQ의 같은 기능(`internal/thread/obligation.go`, upstream)과 비교했다. 오늘 올라온 회귀 이슈 대부분이 AMQ가 이미 정해 둔 규칙과 다른 지점에서 나왔다. 핫픽스 스레드에 먼저 전달했다.

| 이슈 | Orai 0.10.0 동작 (소스) | AMQ 규칙 (upstream) | 고치는 방향 |
|---|---|---|---|
| #97, #105 여러 수신자 | 요청 하나를 한 줄로 판정. 누가 보냈든 그 요청을 가리키는 답을 모두 모은다. 보낸 쪽 목록은 수신자를 이어 붙인 한 줄 | (요청, 수신자)마다 obligation을 하나씩 연다. 그 수신자(owner)가 보낸 답만 그 obligation을 닫는다 | 수신자별 행으로 쪼개고, 답의 `From`이 그 수신자인지 본다 |
| #104, #97 형식 없는 todo | `todo:`/`change:` 첫 줄 형식일 때만 상태 줄(완료·반려)을 읽는다. 형식이 없으면 답이 와도 "답 있음, 상태 미확인"에서 멈춘다 | todo는 형식을 보지 않고, owner 답의 닫는 label(`done`, `merged`, `closed`, `wontfix`)로 닫는다 | 상태 줄 판정을 형식과 상관없이 적용한다. AMQ에서 온 답과 맞추려면 `done`·`wontfix` label도 인정한다 |
| #109 막힘 답이 "답 없음" | 형식 todo에서 최신 상태가 완료·반려가 아니면 "답 없음"을 돌려준다. 수락·막힘이 와도 "답 없음"이다 | 닫지 않는 답이 오면 상태를 pending에서 acknowledged로 바꾼다 | 최신 상태(수락·막힘)를 그대로 보인다 |
| #98, #106 옛 메일 일괄 정리 | 기간 제한 없이 전체 메일함을 본다. `--close`는 이 컴퓨터의 파일에 ID를 하나씩 적는다 | `thread open`은 기본 `--max-age 14d`라 더 오래된 요청은 만료로 빠진다. `thread settle --older-than <기간> [--owed-by] [--thread] [--dry-run]`은 요청자가 (스레드, 수신자)마다 `settled-through` label 메시지를 하나 보내 그보다 오래된 요청을 모두 닫는다. 메일로 남아 양쪽·다른 컴퓨터에서 같은 결과가 나온다 | 핫픽스: 기본 기간 창과 `--close`의 여러 ID·`--older-than`. 메일 표식은 0.11.0 후보(아래 1번) |
| #104 혼동 예방 | 진행 답을 보내도 아무 안내가 없다 | 0.210.0(`94563ef`): todo에 진행 답(닫는 label 없는 status)을 보내면 stderr에 "이 요청을 닫는 답은 …"을 한 줄 알린다 | `orai todo accept`·`block` 뒤 한 줄 안내 |
| #99 Ctrl+Z, #108 status 과다 | | 직접 선례 없음. board의 "실행 중이라고 단정하지 않고, 상태 낱말은 근거를 가리킨다" 원칙 정도 | 근거 없음 |

## 0.11.0 후보

### 1. 정리 표식을 메일로 남기기 (AMQ `settled-through`) — 추천, M

- **기존 동작**: `orai inbox --close`는 받은 요청만, 이 컴퓨터의 파일에만 적는다. 상대 목록과 다른 컴퓨터에는 반영되지 않는다(소스, 스킬 문구도 "상대에게는 아무것도 가지 않는다").
- **문제**: 보낸 쪽의 열린 요청(`--open --sent`)은 정리할 수단이 없다. 받은 쪽이 `--close`로 지워도 보낸 쪽 목록에는 계속 남는다.
- **AMQ 선례**: 요청자가 `settled-through` label을 단 결정 메시지를 보내면 그 (스레드, 수신자) 쌍의 더 오래된 요청이 양쪽 모두에서 닫힌다. 요청자만 정리할 수 있다.
- **방향**: 보낸 요청은 메일 표식으로 정리하고, 받은 요청은 지금의 로컬 표시를 유지한다. label 이름을 AMQ와 같게 쓰면 디스크 형식 호환이 유지된다.
- **의존**: 핫픽스의 수신자별 판정이 먼저 있어야 한다.

### 2. 세션을 열 때 열린 요청을 알리기 (AMQ 0.210.0) — 추천, S

- **기존 동작**: SessionStart hook이 넣는 문맥(`RecoveryContext`, `ClearContext`, 소스)은 받지 않은 메시지 수만 알린다. 열린 요청은 `orai inbox`를 실행해야 끝 줄에 보인다.
- **문제**: `/clear`나 compact 뒤에는 이미 읽었지만 답하지 않은 요청을 잊는다. #78이 이 경로로 생겼다.
- **AMQ 선례**: 0.210.0부터 SessionStart(startup, resume, clear, compact) 안내에 "Requests still owed an answer: amq thread open --owed-by <handle>" 한 줄을 넣는다. 메일함을 읽을 수 없으면 0건으로 보이지 않고 오류를 알린다.
- **방향**: 받은 열린 요청이 있으면 "답할 요청 N건: orai inbox --open"을 붙인다.
- **의존**: 핫픽스로 옛 메일 1,800건이 걸러진 뒤에 해야 한다. 그 전에 넣으면 매 세션 잘못된 숫자를 알린다.

### 3. Codex hook 신뢰 상태 진단 (#102) — 추천, S~M

- **기존 동작**: 0.10.0부터 hook은 PATH의 `orai`를 부르는 고정 명령이다. doctor는 Codex가 그 hook을 신뢰하는지 보이지 않는다.
- **AMQ 선례**: 0.210.0(`97412ae`)부터 doctor가 Claude·Codex 설정의 hook 명령을 현재 바이너리가 설치하는 명령과 비교해 빠졌거나 낡은 것을 이름으로 알린다. Codex에는 승인하고 새 대화를 여는 단계까지 안내한다. 0.211.0(`ccd507e`)은 Codex `/hooks`에 "Unnamed hook"으로 보이던 것을 이름("AMQ mail notice" 등)으로 보이게 했다.
- **방향**: doctor·status가 Codex 역할의 hook 신뢰 여부를 보인다. hook에 이름을 붙이면 사용자가 `/hooks`에서 찾기 쉽지만, 명령 정의가 바뀌어 한 번 다시 승인해야 한다(0.10.0이 줄이려던 재승인이 한 번 생긴다).
- **결정할 것**: 이름 붙이기를 할지. 추천은 신뢰 진단만 먼저, 이름은 다음에 hook을 바꿀 일이 생길 때 같이.

### 4. 여러 수신자 중 일부만 배달됐을 때 결과 알리기 (AMQ 0.210.0) — 추천, S

- **기존 동작**: 두 번째 수신자에게 배달이 실패하면 `Send`가 오류만 돌려준다. 첫 수신자에게는 이미 배달됐다는 사실은 오류 문구에만 있고 `SendResult`는 비어 있다(`internal/mail/queue.go`, 소스). 0.7.0 때 남긴 P3이다.
- **AMQ 선례**: `send --json`·`reply --json`이 부분 배달 때 `delivery` 객체(배달된 수신자, 실패한 수신자, 시도하지 않은 수신자)를 낸다. 다시 보내지는 않는다.
- **방향**: 같은 형태로 JSON에 낸다. `orai todo --batch`가 "실패분만 다시 보내기"를 하려면 이 정보가 필요하다.

### 5. 너무 큰 메시지는 보내기 전에 거부 (AMQ 0.222.0) — 작음, S

- **기존 동작**: 10MB 제한은 읽을 때(`Parse`)만 검사한다(소스). 보낼 때는 검사하지 않아, 큰 본문은 배달된 뒤 받는 쪽에서 읽히지 않고 dlq로 간다.
- **AMQ 선례**: 0.222.0(`b72a9f5`)부터 send·reply가 직렬화한 크기를 먼저 재고, 넘으면 아무 데도 쓰지 않고 거부한다.
- **방향**: `Send`·`Reply`에서 `Marshal` 뒤 같은 상수로 검사한다.

### 6. OpenSpec lifecycle actions를 역할 흐름에 연결 — 검토, S

- **upstream**: 2.3.0에서 `openspec/config.yaml`의 `lifecycle:`에 이름 붙인 지시를 선언하고 `change.create.before`, `change.apply.before`·`completed`, `change.archive.before`·`completed` 등에 `suggest`·`auto`로 건다. OpenSpec은 어떤 동작을 할지 알려 주기만 하고 실행은 에이전트가 한다. `openspec instructions create|apply|archive --json`의 `lifecycle` 필드로 온다.
- **Orai와의 관계**: Orai 스킬(`skill-workflow.md`)은 이미 `openspec instructions apply`·`archive --json`을 부른다(소스). 그러니 스킬에 "`lifecycle` 필드가 있으면 따른다" 한 줄만 넣으면 프로젝트가 선언한 동작이 역할 세션에서 돈다. 예를 들어 `change.apply.completed`에 "`orai review`로 매니저에게 검토 요청", `change.archive.completed`에 "리더에게 알림"을 걸 수 있다.
- **결정할 것**: 스킬에 따르는 규칙만 넣을지, `setup`이 기본 역할 흐름에 맞는 `lifecycle:` 블록까지 만들지. 추천은 따르는 규칙만. 기본 블록은 프로젝트마다 흐름이 달라 소비 프로젝트가 정할 일이다(원칙 1).
- **최소 버전**: `lifecycle` 필드는 2.3.0부터라 2.2.0에서는 필드가 없을 뿐 깨지지 않는다.

## 지켜볼 것

- **OpenSpec `archive` 유지보수 모드**: 2.3.0이 "CLI의 결정적 스펙 병합은 유지보수 모드이고, CLI가 거부한 변경도 archive 스킬은 맞출 수 있다"고 적었다. Orai는 `--tools none`이라 스킬이 없고 `openspec archive`만 쓴다. 지금은 지원이 계속되지만 방향은 #2033(upstream)에서 정해진다. 바뀌면 Orai 스킬의 보관 절차를 다시 봐야 한다.
- **AMQ 자기 업그레이드(0.226~0.229)**: wake·bridge·board 같은 상주 프로세스가 새 설치본을 조용한 때 이어받는다. Orai의 역할 호스트(notifier·채널)도 올린 뒤 끝날 때까지 옛 바이너리로 돈다. 아직 그로 인한 문제 보고는 없다.

## 반영하지 않을 것

| 항목 | 이유 |
|---|---|
| AMQ board 사용량·비용 화면(0.221~0.225) | 계정·요금 정보를 읽는 기능으로 범위 밖 |
| AMQ 0.208.0 필요한 메일함만 검사 | 역할 40개 규모의 성능 개선. Orai 규모에서는 이득이 작다 |
| AMQ 0.208.0 받는 쪽이 답할 경로가 없으면 경고 | 프로젝트를 넘는 메일 경로 문제. Orai는 프로젝트 하나 안에서 쓴다 |
| AMQ launch·remote·bridge·integration 제거 | 범위 밖(원칙 2) |
| CodeGraph main | 새 태그가 없고 파서 내부 개선뿐. 배포되면 재색인 안내는 0.10.0 진단이 이미 처리한다 |
| QMD main | 외부 재순위 모델 연결은 선택형 엔진의 고급 설정이라 Orai가 다룰 일이 아니다 |

## 사용자 결정

1. 0.11.0에 1(정리 표식을 메일로), 2(세션 시작 때 열린 요청 알림), 3(hook 신뢰 진단), 4(부분 배달 결과)를 넣을지. 추천: 넣는다. 2는 핫픽스 뒤에.
2. 5(보내기 전 크기 검사)는 작아서 0.10.1에 같이 넣어도 된다.
3. 6(OpenSpec lifecycle)은 스킬에 따르는 규칙만 넣는 것을 추천.
