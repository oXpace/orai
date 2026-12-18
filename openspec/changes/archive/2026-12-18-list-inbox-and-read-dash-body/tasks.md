# Tasks

## 1. 계약 테스트

- [x] 1.1 긴 보고와 짧은 승인 회신: 인자 없는 inbox를 반복해도 둘 다 남고, 보고만 열면 다음 목록에 회신만 남는다. `--all`은 예전처럼 받는다
- [x] 1.2 본문 `-`와 stdin: send, todo, reply, reply --thread, todo block·done, review approve, handoff. 터미널 stdin과 `--body`·`--file` 겹침은 거부
- [x] 1.3 시한 지난 follow-up은 목록에서 대기 알림이 된다(기존 시나리오 테스트가 목록으로 확인)

## 2. 구현

- [x] 2.1 `readBody`·`workBody`의 `-`
- [x] 2.2 inbox 기본 목록, `--all`, `--limit` 검사, 기존 테스트의 일괄 받기를 `--all`로

## 3. 문서

- [x] 3.1 도움말과 `docs/cli.md`, operations, README, architecture, 스킬 템플릿과 `setup --no-tools`, 마이그레이션 표
