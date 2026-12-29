# Proposal

## Why

OpenSpec은 프로젝트의 workflow 설정이 어긋나도 조용하다. `openspec doctor`와 `lifecycle actions`가 정상으로 끝나 사용자가 알 길이 없다.

- `openspec preset extract`로 Orai의 lifecycle 동작을 preset으로 옮기면 다음 `orai setup`이 프로젝트에 같은 동작을 다시 넣는다. 같은 동작이 양쪽에 있으면 OpenSpec은 그 preset을 쓰는 change에 동작을 하나도 주지 않아 완료 보고와 문서 확인이 빠진다.
- `config.yaml`의 `schema`가 없는 이름이면 새 change를 만들 때에야 실패한다.
- `orai board`는 과제를 셀 수 없는 change를 `0/0`으로 보인다.

## What Changes

- 연결한 preset이 Orai의 lifecycle 동작을 주면 setup이 프로젝트의 Orai 블록을 걷어낸다. 줄 수 있는지 알 수 없으면 파일을 바꾸지 않고 알린다.
- doctor가 preset을 읽지 못함, 동작 겹침, preset의 낡은 Orai 동작, 동작이 닿지 않는 change를 알린다(`openspec.lifecycle`).
- doctor가 없는 schema 이름을 알리고, `--deep`이 프로젝트 schema를 검증한다(`openspec.schema`).
- `orai board`는 과제 없는 change를 `과제 없음`으로 보인다.

schema나 preset을 만들거나 고르는 기능, `orai.toml` 설정은 두지 않는다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `openspec-integration`: preset이 있을 때의 lifecycle 블록, schema와 preset 진단
- `work-board`: 과제 없는 change

## Impact

- 코드: `internal/openspec`, `internal/scaffold`, `internal/cli`
- 문서: `--help`, `docs/cli.md`, README, 운영 안내, 아키텍처, 호환성
