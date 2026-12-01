# Design

## 결정

- **감시 대신 확인**: 3초(`autoSyncDebounce`)마다 대상 문서의 경로와 수정 시각을 모아 지난번과 비교한다. 다르면 변경 시각을 갱신하고, 한 주기 동안 그대로면 sync한다. 확인이 끝나면 핸들이 남지 않는다. 지운 문서는 목록에서 빠지는 것으로 알아챈다.
- **대상**: 묶음 패턴에 맞고 QMD가 색인하며(`covers`) git이 무시하지 않는 문서. git 목록은 `git -C <묶음> ls-files -z --cached --others --exclude-standard`로 얻는다. git의 무시 규칙(.gitignore, `.git/info/exclude`, 전역 excludes)을 그대로 따르고 무시된 폴더는 내려가지 않는다. git 밖이거나 git이 없으면 숨김 폴더와 QMD가 건너뛰는 폴더를 뺀 탐색으로 대신한다.

## 검토한 대안

- **감시 범위만 줄이기**: 패턴이 닿는 폴더만 감시해도 kqueue는 그 폴더의 파일마다 핸들을 연다. 문서 폴더가 크면 상한이 없다.
- **macOS FSEvents**: 폴더 단위 재귀 감시라 핸들을 쓰지 않지만 cgo나 새 의존성이 필요하다. 릴리스는 `CGO_ENABLED=0`이다.

## 유사 도구

VS Code는 Parcel watcher로 macOS FSEvents 재귀 감시를 쓰고 제외는 `files.watcherExclude`로 받는다([File Watcher Issues](https://github.com/microsoft/vscode/wiki/File-Watcher-Issues)). watchman은 `.watchmanconfig`의 `ignore_dirs`, chokidar 4는 `ignored` 옵션을 쓴다. 셋 다 `.gitignore`를 자동으로 읽지 않는다. chokidar는 핸들이 모자라면 폴링으로 바꾸라고 안내한다. Orai는 cgo 없이 FSEvents를 못 쓰므로 폴링을 택했고, 무시 규칙은 사용자 결정(2026-12-01)대로 git에 맡긴다.

## 비용

확인 비용은 주기마다 git 목록 한 번과 대상 문서 수만큼의 stat이다. Pockets 트리(숨김 포함 45만 항목)에서 `git ls-files`는 57ms였다. 역할마다 따로 확인한다.

## 위험

- 묶음 안의 중첩 저장소·서브모듈 문서, 묶음 폴더 전체가 무시 대상인 경우는 보지 않는다.
- git 목록이 한 번 성공한 묶음에서 git이 실패하면 그 회차를 건너뛴다. 무시된 문서까지 걷는 대체 탐색이 변경으로 읽히지 않게 하기 위해서다.
- QMD 2.8.3은 `.gitignore`를 보지 않는다. git이 무시하는 문서는 색인되더라도 자동 sync하지 않는다. 운영 문서에 `orai shelf sync`를 안내한다.
