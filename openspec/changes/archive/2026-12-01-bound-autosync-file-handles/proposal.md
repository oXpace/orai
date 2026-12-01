# Proposal

## Why

QMD 자동 sync가 묶음 폴더 아래를 fsnotify로 감시한다. macOS kqueue는 감시 폴더의 파일마다 파일 핸들을 열어, 큰 저장소에서 역할 호스트 두 개가 시스템 파일 표의 83%를 채웠다(이슈 #36, #42~#46). 빌드 산출물처럼 git이 무시하는 폴더도 감시 대상이었다.

## What Changes

- 자동 sync는 파일 핸들을 쥐고 있는 감시 대신 주기적인 문서 확인으로 변경을 알아챈다.
- 자동 sync는 git이 무시하는 경로의 문서 변경에 반응하지 않는다.

## Capabilities

### New Capabilities

(없음)

### Modified Capabilities

- `shelf-autosync`: 파일 핸들 상한, git 무시 규칙

## Impact

- 코드: `internal/shelf/autosync.go`. 문서: architecture, operations, history.
