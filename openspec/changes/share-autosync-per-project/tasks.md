# Tasks

## 1. 확인 담당

- [ ] 1.1 `AutoSync`가 `.orai/shelf/autosync.lock`을 잡은 호스트에서만 문서를 확인하고, 못 잡으면 주기마다 다시 시도한다. 잠금 파일에 역할과 pid를 적는다 (D1)

## 2. 설정

- [ ] 2.1 `[integrations.shelf] autosync`를 읽고, 끄면 자동 sync와 시작 때 따라잡기를 하지 않는다. 떠 있는 호스트는 확인 주기마다 다시 읽는다 (D2)
- [ ] 2.2 `orai setup --help`, operations의 자동 sync 절, 이슈 #36의 회피책 안내를 새 설정으로 바꾼다

## 3. 상태

- [ ] 3.1 `orai doctor`의 `shelf.autosync` 항목과 `orai status`(글, JSON 필드)를 더한다 (D3)
