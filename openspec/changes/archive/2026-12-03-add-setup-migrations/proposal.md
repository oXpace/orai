# Proposal

## Why

Orai를 올릴 때 해야 할 일은 `docs/operations.md`의 버전별 절에만 있다. 시간이 지나면 사용자는 어느 버전에서 무엇을 바꿔야 했는지 기억하지 못하고, 낡은 설정이 남아도 doctor가 증상만 알린다. 사용자 요청(2026-12-03): setup이 버전별 흔적(낡은 설정, 지침, hook 등)을 찾아 안내하고 적용한다. 실제 사례: Pockets의 doctor가 내장 검색인데 `.codex/config.toml`에 shelf MCP 등록이 남은 것을 `shelf.registration`으로 알리지만 고치는 것은 사용자 몫이다.

## What Changes

- Orai 코드에 버전 흔적 목록을 둔다. 항목마다 이름, 생긴 버전, 읽기 전용 감지, 설명, 적용 방법(자동 적용 또는 안내만)이 있다.
- `orai doctor`가 감지된 항목을 `setup.migrations`로 알린다.
- 대화형 `orai setup`이 감지된 항목을 하나씩 묻고, 고른 것을 백업 뒤 적용한다. 안내만 가능한 항목은 할 일을 보여 준다. 비대화형 setup은 적용하지 않고 알리기만 한다.
- 첫 목록: QMD 흔적(남은 MCP 등록, 남은 서버, 엔진을 정하지 않은 색인), schema 1 `orai.toml`, 예약어가 된 역할 이름, 0.8.0이 복사한 worktree의 CodeGraph pid 파일, 0.10.0의 Codex hook 재신뢰(안내만).
- 하지 않는 것: 마지막으로 setup한 버전 기록, 버전 내리기, 외부 도구 업그레이드, 역할 세션 안에서 적용.

## Capabilities

### New Capabilities

- `setup-migrations`: 버전 흔적의 감지, 진단, 대화형 적용

## Impact

- 새 패키지 또는 `internal/scaffold` 안의 목록, `internal/doctor`(새 검사), `internal/setup`(질문 단계), `internal/shelf`(등록 정리), `internal/config`(schema 1 읽기).
- `docs/operations.md`의 버전별 절을 "setup이 안내한다"로 줄이고, 릴리스 절차(`docs/release.md`)에 "올릴 때 할 일이 있으면 목록에 항목을 더한다"를 넣는다.
- `add-guided-setup`의 질문·요약·확인을 쓴다.
