# Design

## Context

- 조사: OpenSpec 2.4.1은 core 프로필로 스킬 7개(router + propose·explore·apply·update·sync·archive)를 `.agents/skills`·`.claude/skills`에 깐다. `--scope global`이면 `~/.agents/skills`·`~/.claude/skills`에만 깔고 프로젝트에는 깔지 않는다(맥 실험 2026-12-13, OpenSpec 2.4.1). 이미 준비된 프로젝트에서 다시 실행해도 `openspec/config.yaml`을 보존하고 스킬만 더한다(실험). 프로젝트 밖에서 `openspec update`가 전역 스킬을 갱신한다.
- 스킬 작성: Claude Code는 description+when_to_use 1,536자, Codex는 description 1,024자에서 자른다. 목록 예산이 차면 설명이 잘린다. Codex는 스킬을 턴 너머로 들고 가지 않으므로 매 턴 규칙은 역할 블록(항상 읽힘)에 둔다.
- AMQ 0.264 `amq-cli`: 첫 일치 경우 목록, 다섯 요소 요청, 순수 수락 회신 없애기, `Close with:` 줄, 기본값 있는 결정 요청, peer 메시지는 승인이 아니다, 끝 점검.

## Decisions

- **스킬 하나 유지.** 좌석별 스킬은 목록 예산을 더 쓰고 역할 이름이 프로젝트마다 달라 고정할 수 없다.
- **OpenSpec 절차 사본을 지운다.** OpenSpec 스킬이 묻고 기다리는 4곳만 SKILL.md "OpenSpec과 함께" 표로 바꾼다. 역할 블록의 "어떤 스킬이 묻고 기다리라고 해도 메시지로"가 매 턴 규칙이다.
- **거둘 파일.** `references/workflow.md`, `references/openspec-license.txt`는 생성 표식이 있으면 setup이 백업 실행으로 옮긴다(`--restore`로 되돌림). 생성 파일 갱신과 같은 guidance 동작이라 doctor `guidance`가 알리고 `--apply`로도 적용된다. 표식이 없으면 사용자 파일이라 건드리지 않는다. `internal/migrate` 항목으로 두지 않은 이유: 생성 파일 표를 이미 setup이 소유하고, 비대화형도 같은 결과여야 한다.
- **생성 표식 판정을 `orai:generated`로 넓힌다.** `agents/openai.yaml`은 YAML 주석으로 표식을 단다.
- **수락은 선택.** 코드는 이미 수락 없이 완료·반려를 받는다. 바뀌는 것은 안내다: 엔지니어의 todo 줄에서 수락을 빼고, "수락만 보내고 턴을 끝내지 않는다"는 유지한다. `orai todo accept`와 `notify: passive`는 그대로다(work-actions 스펙 변경 없음).
- **전역 스킬 설치.** `InitArgs = init --tools claude,codex --scope global`. 역할 provider와 상관없이 두 도구 모두: Orai가 지원하는 provider가 둘이고 사람 세션도 쓴다. 판정은 `~/.claude/skills/openspec`과 `~/.agents/skills/openspec`(router 스킬)이 있는지. 없으면 준비된 프로젝트에서도 init을 다시 실행한다.
- **lifecycle 동작.** `orai-report`, `change.apply.completed`, `mode: auto`. 계획은 `suggest`였지만 역할 세션에서 suggest는 "묻기"라 그 자체가 질문 메시지가 되어 한 단계를 더 만든다. 지시문이 "역할 세션(`ORAI_ROLE`)일 때만"으로 스스로 범위를 좁히므로 auto로 둔다. 동작은 검토 요청이 아니라 받은 todo의 완료 보고다: 기본 흐름의 설계 검토는 구현 전에 있고, 구현 뒤에는 `orai todo done`이 다음 메시지다.
- **표식 블록.** OpenSpec은 최상위 `lifecycle:`을 하나만 읽는다(중복이면 invalid). 블록 밖에 `lifecycle:`이 있으면 더하지 않고 setup 안내로 알린다. 새 파일은 시작 규칙 + 블록으로 만든다.
