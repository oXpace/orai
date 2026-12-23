# Tasks

## 1. 결정 요청

- [ ] 1.1 `work.IsRequest`, 결정의 열림·닫힘 판정, 받은편지함 줄·`--open`·`--close`·`닫기:` 줄에 적용
- [ ] 1.2 시한 판정에 follow-up 알림을 더하고 세션 문구와 함께 쓴다

## 2. board

- [ ] 2.1 `work.OpenIn`, 메일함의 읽지 못한 파일 수, `job.Recent`, `openspec.Progress`의 보관 전 change
- [ ] 2.2 `internal/board`: 요청의 묶음 나누기와 멈춘 근거, change, job, 확인 못 함
- [ ] 2.3 `orai board [--json] [--changes]`의 글과 JSON, 명령 표와 `--help`, 예약어

## 3. status

- [ ] 3.1 `미결`·`작업`과 JSON 필드를 빼고 `--changes`는 board를 안내한다

## 4. 지침과 문서

- [ ] 4.1 스킬(description, 경우 표, 현황, 세션 시작, 턴 끝 점검), messages, diagnosis, AGENTS.md 블록과 `setup --no-tools`
- [ ] 4.2 README, operations(명령, 마이그레이션 표), architecture, `docs/cli.md`, history
