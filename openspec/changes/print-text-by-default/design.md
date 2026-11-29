# Design

## Decisions

- **사람이 읽는 글이 기본이고 기계용은 플래그다.** GitHub CLI는 사람이 읽는 표가 기본이고 `--json <필드>`로 JSON을 낸다. OpenSpec CLI도 `list`, `validate`, `archive`가 글이 기본이고 `--json`을 둔다. kubectl은 표가 기본이고 `-o json`을 쓴다. Orai의 `search`, `read`, `doctor`도 이미 같은 방식이다.
- **메시지 모양은 `orai read`와 같다.** 에이전트가 이미 아는 모양이고, 본문이 머리말 뒤에 그대로 나와 따로 풀 필요가 없다.
- **JSON은 바꾸지 않는다.** `--json`의 모양은 이전 기본 출력과 같다(AMQ 출력과 같은 형태). 추가 필드 `kind`만 더한다.
- **`orai status`는 `orai status <역할>`의 표를 역할마다 잇는다.** 새 형식을 만들지 않는다.
