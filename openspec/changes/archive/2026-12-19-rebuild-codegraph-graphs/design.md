# Design

- 근거: CodeGraph 1.6.7 `codegraph index [path]`는 처음부터 다시 짓는다(init과 같은 결과). 쓰기 잠금을 잡고 실행 중인 daemon·MCP 서버가 비켜나길 기다린다(upstream `src/bin/codegraph.ts` rebuildIndex). `--quiet`는 진행 출력을 끈다. 설치된 1.6.7의 `index --help`로 확인했다.
- 판단 기준은 그 폴더의 `status --json`이다. status가 실패하거나 `initialized`·`index` 값이 없으면 판단하지 않는다(옛 버전에서 매번 다시 짓지 않게).
- 다시 짓기는 status를 물은 그 실행 파일로 한다. 여러 설치가 있으면 PATH의 다른 `codegraph`가 낮은 버전으로 다시 지어 권고가 계속 남을 수 있다.
- 없는 그래프를 복사해 만든 뒤에도 판단한다. 복사본은 원본의 나이를 싣는다.
- 진단은 읽기 전용으로 둔다. 다시 짓기는 몇 분 걸릴 수 있어 doctor가 하지 않는다.
