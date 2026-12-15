# Tasks

## 1. 계약 테스트

- [x] 1.1 패턴별 경고(종류·줄 번호), 값이 경고에 없음, 본문은 그대로 저장
- [x] 1.2 오탐 없음: UUID, 커밋 해시, `TOKEN=$VAR`, `KEY=<값>`
- [x] 1.3 CLI `orai send`가 stderr로 경고하고 종료 코드 0

## 2. 구현

- [x] 2.1 `mail.ScanSecrets`, `mail.SecretWarnings`, `Send`에서 호출
- [x] 2.2 `cli.Main`이 stderr로 연결

## 3. 문서

- [x] 3.1 operations 메시지 절, architecture 메일함 절, 스킬 템플릿과 `setup --no-tools`
