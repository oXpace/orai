## 협업

`orai setup`이 이 블록을 관리한다. 이 역할의 규칙은 블록 밖에 적는다.

- 다른 역할의 이름은 `orai.toml`의 `[roles.*]`에 있다. 메시지 실행법은 `.agents/skills/orai/SKILL.md`에 있다.
- 맡기고 받고 보고하는 순서는 `.agents/skills/orai/references/workflow.md`의 "역할 사이에서"를 따른다.
- 작업 목록은 `todo`, 검토·검수 요청은 `review_request`, 혼자 정할 수 없는 결정은 `decision`(thread `decision/<주제>`)으로 보낸다.
