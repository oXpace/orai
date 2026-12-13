# tool-install Specification

## Purpose

프로젝트의 연동이 쓰는 외부 도구(OpenSpec, CodeGraph, QMD)를 Node 버전과 무관하게 mise 전역 설정으로 설치하고, PATH가 엉뚱한 사본을 찾는 상황을 진단한다.

## Requirements

### Requirement: setup은 없는 도구를 mise로 설치한다
`orai setup`은 대화형·비대화형 모두 켠 연동의 도구 중 PATH에 없는 것을 `mise use -g <spec>`(버전 없음)으로 설치해야 한다(SHALL). PATH에 이미 있는 도구는 설치하지 않아야 한다(MUST). `npm install -g`를 실행하거나 안내하지 않아야 한다(MUST NOT). Codex와 Claude Code는 설치하지 않는다. mise가 없으면 건너뛰고 알린다. OpenSpec의 첫 spec이 실패하면 `npm:@fission-ai/openspec`로 한 번 더 받는다.

#### Scenario: 없는 도구
- **GIVEN** `[integrations.openspec]`·`[integrations.codegraph]`가 있고 codegraph만 PATH에 있다
- **WHEN** `orai setup`의 도구 단계
- **THEN** `mise use -g github:Fission-AI/OpenSpec`만 실행되고 출력이 더한 것과 되돌리는 법을 적는다

#### Scenario: mise가 없다
- **WHEN** 도구가 없고 mise도 없다
- **THEN** 아무것도 실행하지 않고 mise가 없다고 알린다

### Requirement: doctor가 PATH의 사본을 진단한다
`orai doctor`의 `install.path`는 PATH가 찾는 orai와 연동 도구가 Node 버전 안의 `npm -g` 사본이면 그 Node의 `npm rm -g <패키지>` 명령과 함께, mise가 설치한 것보다 앞선 다른 사본이면 두 경로와 함께 degraded로 알려야 한다(SHALL). 파일은 바꾸지 않는다.

#### Scenario: npm -g 사본
- **GIVEN** PATH의 `openspec`이 `~/.local/share/mise/installs/node/22.1.0/bin/openspec`이다
- **WHEN** `orai doctor`
- **THEN** `install.path`가 Node 22.1.0 안의 사본이라고 알리고 그 Node의 `npm rm -g @fission-ai/openspec`을 보인다
