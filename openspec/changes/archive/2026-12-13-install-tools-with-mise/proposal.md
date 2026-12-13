# Proposal

## Why

Orai를 쓰려면 사람이 OpenSpec·CodeGraph·QMD를 따로 깔았고, doctor는 `npm install -g`를 안내했다. `npm -g`는 그때 활성인 Node 버전 안에 깔려 Node를 바꾸면 사라지고, 남은 사본이 mise 것을 가린다(2026-12-13 실험 T1·T4). 결정(12-13): 외부 도구는 mise 전역(`mise use -g`, latest), `npm install -g` 금지, Codex·Claude 설치는 건드리지 않음, 버전은 고정하지 않고 최신을 따라간다(이 저장소 포함).

## What Changes

- setup 도구 단계(두 모드 같음): 켠 연동의 도구 중 PATH에 없는 것을 `mise use -g`로 설치한다. OpenSpec `github:Fission-AI/OpenSpec`(실패하면 `npm:@fission-ai/openspec`), CodeGraph `codegraph`, QMD `npm:@tobilu/qmd[node=24]`. 있으면 그대로 둔다. 설치 뒤 mise shims를 PATH 앞에 두어 다음 단계가 찾는다.
- doctor `install.path`: PATH의 orai·도구가 Node 버전 안의 `npm -g` 사본이거나 mise 것보다 앞선 사본이면 알리고 지울 명령을 보인다.
- 모든 설치 안내에서 `npm install -g`를 빼고, Codex·Claude는 설치 명령 없이 "직접 설치, 로그인"만.
- Release에 `SHA256SUMS`와 build provenance(attestation)를 붙인다(mise github backend가 확인).
- 이 저장소: `go = "latest"`, `lockfile`·`mise.lock` 제거, 주 1회 예약 CI.

## Capabilities

### New Capabilities

- `tool-install`: 외부 도구 설치와 PATH 진단

## Impact

- 코드: `internal/tools`(새), `internal/doctor`(설치 안내), `internal/cli`, `internal/openspec`, `internal/codegraph`
- CI: `.github/workflows/release.yml`, `ci.yml`, `mise.toml`, `mise.lock` 지움
- 문서: README, compatibility, operations, architecture, AGENTS, `--help`
