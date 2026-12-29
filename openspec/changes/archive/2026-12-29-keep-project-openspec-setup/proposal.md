# Proposal

## Why

`orai setup`이 프로젝트가 정한 OpenSpec 설정을 지운다.

- 프로젝트에 OpenSpec 스킬을 커밋해 두고 이 컴퓨터에 전역 스킬이 없으면, setup이 실행하는 전역 `openspec init`이 프로젝트 스킬을 지운다. 사용자가 고친 파일도 지우고 Orai 백업에도 남지 않는다.
- OpenSpec은 새 설정을 `config.yaml`의 마지막 키 뒤에 쓴다. 마지막 키가 Orai 블록의 `lifecycle`이면 `skillsScope`·`githubCopilot`이 블록 안에 들어가고, 다음 setup이 블록을 새로 쓰며 지운다.

## What Changes

- 프로젝트에 OpenSpec 스킬이 있거나 `config.yaml`이 `skillsScope: project`면 전역 init을 실행하지 않는다. `openspec/changes`가 없으면 스킬을 건드리지 않는 `openspec init --tools none`만 실행한다.
- doctor는 프로젝트에 있는 스킬도 준비된 것으로 본다.
- Orai 블록 안에 Orai가 쓰지 않은 최상위 키가 있으면 setup과 uninstall이 블록 뒤로 옮겨 남긴다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `openspec-integration`: 스킬을 전역으로 설치하는 조건, 블록 안에 들어온 설정의 보존

## Impact

- 코드: `internal/openspec`, `internal/scaffold`, `internal/uninstall`
- 문서: `orai setup --help`, `docs/cli.md`, README, 운영 안내, 아키텍처, 호환성
