# Tasks

## 1. 계약 테스트

- [x] 1.1 setup: 재색인 권고 폴더를 `index --quiet <폴더>`로 다시 짓고, 이어진 진단에 `codegraph.worktrees`가 없다. 두 번째 setup은 "already indexed"
- [x] 1.2 setup: 미완성 상태의 프로젝트 폴더를 다시 짓는다. 값 없는 status는 판단하지 않는다. 실패는 "rebuild failed: <폴더>: <출력 꼬리>"
- [x] 1.3 `orai code init`: "<폴더>: rebuilt (CodeGraph recommended it)", 실패는 오류
- [x] 1.4 doctor: 재색인 권고의 다음 단계는 `orai code init`, 문장에 실행 파일 경로가 없고 detail에 있다

## 2. 구현

- [x] 2.1 `SetupStep`, `Lifecycle` init의 다시 짓기(`reindexFolder`, 600초 제한)
- [x] 2.2 `Diagnose` 안내를 `orai code init`으로, guide.* 다음 단계 문구 축약
- [x] 2.3 `orai code --help`

## 3. 문서

- [x] 3.1 architecture, compatibility, operations(재색인 권고, 마이그레이션 표), history, README 상태 줄, release 단계 표
