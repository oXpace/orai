# Proposal

## Why

#100: doctor의 `setup.migrations`와 `guidance.overlap`은 "터미널에서 `orai setup`을 실행해 고르라"고만 안내한다. 역할 세션, 에이전트, CI는 문제를 보고도 고칠 수 없어 매번 사람이 터미널을 열어야 한다. 0.11.0 계획에서 0.12.0으로 미뤘다(12-08).

벤치마킹: AMQ `doctor --fix-*`는 진단한 것 가운데 이름 붙은 항목만 고친다. terraform은 `plan`으로 보이고 `apply`로 고른 계획만 적용한다. 같은 생각으로, 이름으로 고른 항목만 미리 보기와 백업을 갖춰 적용한다.

## What Changes

- `orai setup --apply <ID>[,<ID>...] [--dry-run] [--user-scope]`: doctor가 보인 항목 가운데 이름 붙은 것만 묻지 않고 적용한다. 이전 Orai의 흔적은 그 ID(`setup.migrations`의 `id`), 다른 도구의 지침은 `overlap:<경로>`다. 나머지 setup 단계는 돌지 않는다.
- 원본은 대화형 setup과 같은 백업 실행(`.orai/backups/<시각>/`, manifest)에 두어 `orai setup --restore`로 되돌린다. 실패한 항목은 되돌리고 ✗로 알리며 종료 코드 1이다.
- 사용자 폴더(`~/.agents`, `~/.claude` 등)의 항목은 모든 프로젝트에 영향을 주므로 `--user-scope`가 있어야 적용한다(원칙 7). 선택을 묻는 흔적(엔진 고르기)은 거부하고 터미널의 setup을 안내한다. 모르는 ID, 묻는 흔적, `--user-scope` 없는 사용자 항목이 하나라도 있으면 아무것도 적용하지 않는다(종료 코드 2).
- doctor의 `setup.migrations`, `guidance.overlap`, 흔적을 맡은 검사의 다음 단계에 정확한 `--apply` 명령을 더한다. `guidance.overlap`의 `--json` detail에 `apply_ids`.

## Capabilities

### Modified Capabilities

- `setup-migrations`: 고른 항목만 비대화형으로 적용한다.

## Impact

- 코드: `internal/setup/apply.go`, `internal/scaffold/overlap.go`(`OverlapID`, 안내), `internal/migrate/migrate.go`(안내), `internal/cli/cli.go`
- 문서: `orai setup --help`, `docs/operations.md`, 생성 스킬 진단 안내
