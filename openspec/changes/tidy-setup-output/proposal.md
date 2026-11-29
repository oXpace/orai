# Proposal

## Why

0.7.0으로 Pockets에서 `orai setup`을 실행했다(2026-11-29). qmd 내부 명령과 shelf 확인 줄이 그대로 찍혔다. OpenSpec을 쓰는데도 `not configured`의 이유가 나오지 않았다. 빈 남은 메일함 하나 때문에 전체 진단이 degraded였다. 사용자는 출력을 깔끔하게, 필요하면 색을 넣고 내부 동작은 노출하지 말라고 했다.

## What Changes

- setup과 shelf·code 명령은 실행하는 내부 명령을 찍지 않는다. 실패하면 그 명령을 오류에 적는다. setup의 shelf 단계는 한 줄이고 주소를 붙인다.
- setup의 줄은 표시(✓, -, ✗, !)로 시작하고, doctor와 setup은 터미널에서만 색을 쓴다(NO_COLOR, `TERM=dumb`, 파이프는 끈다).
- `openspec/`가 있는데 `[integrations.openspec]`이 없으면 setup과 doctor가 켜는 방법을 알린다.
- 남은 역할의 흔적이 비어 있으면(받지 않은 메시지, 따로 둔 메시지, 저장된 대화가 없음) 정보로 알린다. 다음 조치는 지울 경로를 담은 `rm -r` 명령이다.
- 새 `orai.toml`은 `engine = "builtin"`을 적는다. `engine`이 없는데 이 컴퓨터의 색인 때문에 QMD가 쓰이면 doctor가 알린다.

## Capabilities

### New Capabilities

- `cli-output`: 사람이 읽는 출력의 표시, 색, 내부 명령 숨김

### Modified Capabilities

- `role-sessions`: 빈 흔적은 정보로
- `openspec-integration`: 선언하지 않은 OpenSpec 폴더 안내
- `document-search`: 기본 엔진 명시와 암묵적 QMD 안내

## Impact

- 코드: 새 `internal/style`, `internal/doctor`, `internal/setup`, `internal/shelf`, `internal/codegraph`, `internal/openspec`, `internal/runtime`, 설정 템플릿. 문서: operations.
