# Proposal

## Why

Orai는 SessionStart hook 명령에 실행 파일의 절대 경로(mise 설치 경로라 버전을 포함)와 `--project <경로>`를 넣는다. Codex는 `-c`로 넘긴 hook의 신뢰를 컴퓨터에 한 칸만 저장하고 hash에 명령이 들어가므로, Orai를 올릴 때마다, 다른 프로젝트의 Codex 역할을 열 때마다 `/hooks`에서 다시 신뢰해야 한다. 역할 세션이 떠 있는 동안 Orai를 올리고 옛 버전을 지우면 그 세션의 hook은 없는 파일을 부른다.

## What Changes

- hook 명령을 버전과 프로젝트에 상관없는 고정 문자열로 바꾼다. 명령은 PATH의 `orai`를 부르고, 없으면 아무것도 하지 않고 성공한다. 프로젝트는 역할 세션 환경의 `ORAI_PROJECT`로 정한다.
- `_capture`는 `--project`가 없으면 `ORAI_PROJECT`의 프로젝트를 쓴다.
- 역할 실행 때 자식 환경의 PATH에서 `orai`를 찾지 못하면 실행을 거부하고 고칠 방법을 알린다.
- 하지 않는 것: Claude 채널(`_channel`) MCP 명령 변경, 프로젝트 `.codex` 설정 파일에 hook 영구 등록, Codex 신뢰 상태 조회.

## Capabilities

### Modified Capabilities

- `role-sessions`: hook 명령의 형태

## Impact

- `internal/runtime`(`HookCommand`, 실행 전 확인), `internal/cli`(`_capture`의 프로젝트 결정), `docs/operations.md`(재신뢰 안내), 릴리스 노트(올린 뒤 한 번 다시 신뢰).
