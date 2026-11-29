# Proposal

## Why

QMD를 켰거나 껐을 때의 경계 상태 세 가지에서 Orai의 안내가 사실과 다르다. 끈 뒤 남은 서버를 정상으로 보고, 문서가 0개인 자기 색인을 다른 index라고 부르고, QMD가 색인하지 않는 경로의 문서를 색인 누락으로 세어 `init`을 실패시킨다.

## What Changes

- 내장 검색의 진단이 이 프로젝트가 띄운 QMD 서버가 남았는지 알린다.
- 문서가 0개인 색인은 계속 거부하되, 식별할 수 없다는 이유와 빠져나오는 명령을 안내한다.
- QMD가 색인하지 않는 경로의 문서는 누락과 지연으로 세지 않고, 검색에서 찾지 않았다고 알린다.
- 자동 sync는 QMD가 색인하지 않는 경로의 변경에 반응하지 않는다.
- 묶음 패턴의 쉼표와 중괄호를 QMD와 같게 읽어, 내장 검색과 QMD가 같은 문서를 대상으로 삼는다.

## Capabilities

### New Capabilities

(없음)

### Modified Capabilities

- `shelf-engine`: 식별할 수 없는 색인의 안내, 색인 대상이 아닌 문서
- `document-search`: 남은 서버의 진단, 묶음 패턴의 해석
- `shelf-autosync`: 엔진이 색인하지 않는 경로의 변경

## Impact

- 코드: `internal/shelf`, `internal/search`. 문서: architecture, operations, compatibility.
