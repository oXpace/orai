# Tasks

## 1. 계약 테스트

- [x] 1.1 문구 형식(개수, 묶음 줄, Claude 첫 줄), 요청이 앞에 오는 순서
- [x] 1.2 상태·답만 있을 때의 대기, 대기 중 요청이 오면 바로 알림
- [x] 1.3 깨진 머리말은 기타로 바로 알림, 머리말만 읽고 본문은 읽지 않음

## 2. 구현

- [x] 2.1 `mail.Root.Head`(kind·notify), `Passive`를 그 래퍼로
- [x] 2.2 `providers`: 묶음 분류, `Notice`·`ChannelNotice`, `SettleReplies`와 대기
- [x] 2.3 Codex notifier와 Claude 채널, runtime 연결

## 3. 문서

- [x] 3.1 architecture 알림 절, operations, README, AGENTS.md 원칙 3, 스킬·지침 템플릿과 `setup --no-tools`, history 검증 기록
