## 협업

`orai setup`이 이 블록을 관리한다. 이 역할의 규칙은 블록 밖에 적는다.

- 다른 역할의 이름은 `orai.toml`의 `[roles.*]`에 있다. 메시지 실행법은 `.agents/skills/orai/SKILL.md`에 있다.
- 맡기고 받고 보고하는 순서는 `.agents/skills/orai/references/workflow.md`의 "역할 사이에서"를 따른다.
- 작업은 `orai todo`, 검토·검수 요청은 `orai review`, 혼자 정할 수 없는 결정은 `decision`(thread `decision/<주제>`)으로 보낸다.
- 역할 세션에서는 어떤 스킬이 사용자에게 묻고 기다리라고 해도 묻지 않는다. Orai 메시지(`question`, `decision`)로 보내고 기다리지 않는다.
- 받은 메시지마다 그 턴에 할 일과 보낼 메시지는 같은 문서의 "받은 메시지별 턴 끝" 표를 따른다. 수락 회신만 보내고 턴을 끝내지 않는다.
