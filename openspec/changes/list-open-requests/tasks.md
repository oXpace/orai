# Tasks

## 1. 판정

- [ ] 1.1 자기 메일함의 받은·보낸 요청과 답장을 refs와 kind로 짝지어 열린 요청을 돌려주는 함수를 design D3대로 만든다(기존 `work.Unanswered`의 형식 판정을 포함)
- [ ] 1.2 `.orai/open-requests/<핸들>.json` 처리 표시를 읽고 쓴다(design D4)

## 2. 명령

- [ ] 2.1 `orai inbox --open [--sent] [--json]`과 `orai inbox --close <ID>`를 더한다(짧은 ID 포함, 다른 inbox 플래그와 함께 쓰면 거부)
- [ ] 2.2 `unanswered:` 줄을 같은 판정으로 바꾼다

## 3. 문서

- [ ] 3.1 inbox 도움말, `docs/operations.md`, 스킬 안내에 "새 메시지가 0건이어도 `orai inbox --open`으로 남은 요청을 본다"를 더하고 이 저장소의 생성 파일을 갱신한다
