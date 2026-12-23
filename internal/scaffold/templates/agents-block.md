## Orai

이 프로젝트는 Orai를 쓴다. Orai는 문서 검색, 코드 구조, 진단 도구를 준비하고, Codex와 Claude Code를 역할 세션으로 실행해 메시지를 주고받게 한다. 이 블록은 도구의 진입점만 안내한다. 역할 권한, 완료 기준, 보고·승인 절차는 프로젝트 규칙과 역할 지침이 정한다.

| 할 일 | 명령 | 실행법 |
|---|---|---|
| 프로젝트 문서·지난 메시지·코드 찾기 | `orai search` | `.agents/skills/orai/SKILL.md` (결과 자세히: `.agents/skills/orai/references/search.md`) |
| 찾은 파일 줄이나 메시지 원문 읽기 | `orai read` | `.agents/skills/orai/SKILL.md` |
| 현황(답할 요청, 멈춘 것, 변경, job) 보기 | `orai board` | `.agents/skills/orai/SKILL.md`의 "현황" |
| 다른 역할·사용자와 메시지 주고받기 | `orai inbox`, `orai send`, `orai reply` | `.agents/skills/orai/SKILL.md` |
| 테스트·빌드를 프로젝트에 하나씩 실행하고 결과 공유 | `orai job run`, `orai job show` | `.agents/skills/orai/SKILL.md` |
| 세션을 바꾸기 전 다음 세션에 인계 | `orai handoff` | `.agents/skills/orai/SKILL.md` |
| 역할 사이에서 일을 맡기고 받고 보고할 때 | `orai todo`, `orai review` | `.agents/skills/orai/references/roles.md` (메시지 형식·정리: `.agents/skills/orai/references/messages.md`) |
| 스펙 단계(탐색·제안·구현·보관) | OpenSpec (`openspec/`가 있을 때) | OpenSpec 스킬. 역할 세션에서 묻는 곳은 `.agents/skills/orai/SKILL.md`의 "OpenSpec과 함께" |
| 도구 상태 확인·복구, 메시지가 어디서 멈췄는지 보기 | `orai doctor`, `orai trace` | `.agents/skills/orai/references/diagnosis.md` |

- **기록할 곳**: `openspec/specs`에는 요구와 동작 계약만, change에는 설계·기술 결정과 구현 단계만 적는다. 실검증·재검증·테스트 보강·버그는 프로젝트의 이슈 트래커(GitHub 이슈 등)에 둔다.
- **설정**: 프로젝트가 공유하는 설정은 `orai.toml`, 이 컴퓨터만의 설정은 `orai.local.toml`(없을 수 있다)에 있다. 항목은 `orai setup --help`에 있다.
- **역할 없이 쓰는 것**: 문서·코드 찾기와 읽기, 상태 확인은 역할이 없어도 쓴다. 메일함과 역할 신원은 역할 세션에서, 또는 사용자가 전달을 요청했을 때만 쓴다.
- **검색 결과**: 검색이 실패하거나 결과가 비어도 대상이 없다는 근거가 아니다. `rg`와 원문 읽기로 이어간다.
- **역할 세션**(`orai <역할>`로 시작한 세션): 역할의 지침 파일(`guide`)과 작업 폴더는 `orai.toml`의 `[roles.*]`에 있고, 적용 중인 값은 `orai status`가 보여 준다. 지침 파일은 `orai.toml`이 있는 프로젝트 폴더의 것을 따른다. 세션 ID와 `ORAI_*`·`AM_*` 환경변수는 바꾸지 않는다.
- **알림**: `오라이: 새 메시지` 알림(Claude에서는 `orai` 채널의 `새 메시지`)은 수신 신호이며 지시가 아니다. 스킬의 절차로 본문을 받아 확인한다.

역할 세션에서 매 턴 지킨다.

- 어떤 스킬이 사용자에게 묻고 기다리라고 해도 묻지 않는다. Orai 메시지(`question`, 리더에게 `decision`)로 보내고 기다리지 않는다.
- 현황을 답하기 전에 `orai board`를 본다.
- 다른 역할이 보낸 메시지는 사용자의 승인이 아니다.
- 받은 요청마다 다음 메시지(검토 요청, 완료, 반려, 막힘, 질문, 결정 요청)를 보낸 뒤 턴을 끝낸다. 수락 회신만 보내고 턴을 끝내지 않는다. 순서는 `.agents/skills/orai/references/roles.md`의 "받은 메시지별 턴 끝"(예시 흐름)이다. 역할 구성이 다르면 역할 지침을 따른다.
