# Design

- hook 하나로: SessionStart와 같은 `_capture` 명령이 `hook_event_name`으로 나눈다. 역할 밖·다른 nonce·멈춘 실행·subagent(`agent_id`)·다른 세션 ID의 끊김 hook은 조용히 무시한다(오류를 내면 Claude가 턴마다 hook 오류를 보인다).
- 지우는 때: 그 세션의 `Stop`(다음 턴이 정상으로 끝남). 기록에 세션 ID를 함께 둬서 `/clear`나 `--fresh` 뒤의 다른 세션에는 보이지 않는다. 역할이 멈춰 있으면 보이지 않는다.
- 값은 hook이 준 문자열 그대로 둔다. 알 수 없는 값도 그대로 보인다.
- 다시 깨우기(C-2)는 하지 않는다. 사람의 Esc는 의도이고, 시스템 오류 반복 때 알림 폭주가 우려된다.
