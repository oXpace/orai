# Tasks

## 1. 메일

- [x] 1.1 보내기 옵션에 context를 싣고, 회신이 kind·label·제목을 받는다

## 2. 회신 근거

- [x] 2.1 요청의 직접 근거와 같은 스레드 참고를 모으는 `work.Explain`
- [x] 2.2 `--open --why`, `--close --dry-run --why`의 텍스트와 JSON

## 3. 대체와 이탈

- [x] 3.1 `work.Supersede`(검증, 함께 닫힐 요청 거부, AMQ 형식 표식)와 `--settle <ID> --superseded-by --reason [--dry-run]`
- [x] 3.2 `orai reply <ID> --deviation`
- [x] 3.3 `orai trace` 회신 단계의 후속 요청·이유, `docs/operations.md`, 생성 스킬의 "요청 닫기", 도움말
