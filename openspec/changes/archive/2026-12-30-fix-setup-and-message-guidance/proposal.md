# Proposal

## Why

다음 네 가지를 0.20.0에서 재현했다.

- 대화형 setup이 질문하는 동안 고친 `orai.toml`·`orai.local.toml`을 덮어쓴다(#234).
- 다른 폴더에서 `--project A`로 실행한 명령이 안내하는 다음 명령에 A가 없다. 붙여 넣으면 지금 폴더의 프로젝트에 실행된다. `--as user`로 받은 메시지의 `닫기:` 줄에는 `--as user`가 없어 실패한다(#235).
- 같은 사람이 한 결정 요청에 두 번 답하면 서로 다른 결정이 모두 배달된다(#236).
- `user` 데스크톱 알림이 결정 요청과 보고를 똑같이 보인다(#237).

## What Changes

- 대화형 setup은 진행을 고른 뒤 쓰기 전에 두 설정 파일이 읽은 때와 같은지 본다. 다르면 아무것도 바꾸지 않고 멈춘다.
- 안내하는 `orai` 명령은 그대로 붙여 넣어도 같은 프로젝트와 같은 메일함에 실행된다.
- 이미 답한 결정 요청에 다시 답하면 거부하고, 앞선 답과 결정을 바꾸는 명령을 알린다.
- `user` 데스크톱 알림이 답할 요청의 종류와 수를 보인다.

하지 않는 것: 설정 파일 합치기, 턴 끝의 회신 누락 감지(#228), 저장하는 메시지 본문과 세션 문구에 든 명령 바꾸기.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `guided-setup`: 쓰기 전 설정 파일 확인
- `cli-output`: 안내하는 명령의 대상
- `message-commands`: 두 번째 결정 거부
- `notifications`: user 알림의 요청 종류

## Impact

- 코드: `internal/setup`, `internal/project`, `internal/work`, `internal/providers`, 안내를 찍는 패키지
- 문서: README, 운영 안내, 아키텍처, `docs/cli.md`
