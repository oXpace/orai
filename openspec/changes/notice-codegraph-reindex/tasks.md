# Tasks

## 1. 재색인 권고

- [ ] 1.1 `codegraph status --json`의 `index.reindexRecommended`를 읽어 checkout 판정에 더한다
- [ ] 1.2 `orai doctor`의 `codegraph.worktrees`와 `orai code check`가 권고와 `codegraph index`를 알리게 한다

## 2. 사용 보고

- [ ] 2.1 `[integrations.codegraph] telemetry` 키를 읽는다
- [ ] 2.2 역할 세션의 자식 환경과 주입하는 codegraph MCP 서버 정의(Codex·Claude)에 `CODEGRAPH_TELEMETRY=0`을 넣는다

## 3. 문서

- [ ] 3.1 setup 도움말, `docs/operations.md`(키, 떠 있는 daemon), `docs/compatibility.md`(CodeGraph 재색인)를 고친다
