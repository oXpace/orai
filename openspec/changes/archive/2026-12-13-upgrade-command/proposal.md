# Proposal

## Why

올리기가 네 줄(`mise use --pin` → doctor → setup → doctor)이었고, `--pin`은 그때의 최신 번호를 `mise.toml`에 박아 낡게 했다. 막 나온 Release는 mise가 24시간 숨겨 `--pin`이 이전 버전을 고른 사고가 있었다(0.3.0). 새 Release가 나왔는지 알리는 곳도 없었다. 결정(2026-12-13): 버전은 고정하지 않고 latest, `orai upgrade` = `mise upgrade`, 24시간 대기 기본값은 유지하고 바로 받을 땐 `--now`, doctor·status가 하루 한 번 확인(`ORAI_NO_UPDATE_CHECK`로 끔, 역할 세션 안에서는 안 함).

## What Changes

- `orai upgrade [--now] [--tools] [--check | --dry-run]`: `mise upgrade github:oXpace/orai`(`--now`는 `--minimum-release-age 0s`) → 새 orai의 `orai setup` → 진단. `--tools`는 전역 mise 설정의 OpenSpec·CodeGraph·QMD도 올리고 `openspec update`. 번호를 박은 프로젝트는 올리지 않고 푸는 법을 알린다. 실행 중인 역할을 알린다.
- doctor `orai.version`: GitHub의 최신 Release와 실행 중 버전 비교, 하루 한 번(`.orai/update-check.json`), 24시간 대기 중이면 `--now` 안내.
- `--pin` 제거: 대화형 setup은 "mise.toml에 Orai를 latest로 더할지"를 묻고 `mise use github:oXpace/orai`를 실행한다. 박힌 번호는 알린다.
- setup이 지난 setup 버전 이후의 "올릴 때 할 일"(Go 목록)을 보인다.

## Capabilities

### New Capabilities

- `upgrade`: `orai upgrade`와 새 버전 알림

### Modified Capabilities

- `guided-setup`: Orai를 mise.toml에 latest로 더한다
- `project-config`: setup이 부르는 `mise use`

## Impact

- 코드: `internal/upgrade`(새), `internal/cli/upgrade.go`(새), `internal/setup/{guided,notes}.go`, `internal/scaffold`, `internal/config`(예약어 `upgrade`)
- 문서: README, operations, architecture, release, `--help`, `docs/cli.md`
