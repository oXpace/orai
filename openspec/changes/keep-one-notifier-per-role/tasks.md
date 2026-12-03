# Tasks

## 1. 계약 테스트 먼저

- [x] 1.1 같은 상태 폴더에 채널 둘을 띄우는 fake 테스트: 알림이 한쪽으로만 가고, 대기 채널의 `channel_ready` 결과에 소유자 pid가 있고, 대기 채널이 끝나도 상태 파일이 소유자 것으로 남는다
- [x] 1.2 소유자가 끝나면 `channel_ready`를 받은 대기 채널이 이어받아 남은 ID를 알린다
- [x] 1.3 역할 상태 nonce와 다른 nonce의 채널은 알리지 않고 잠금을 놓아 대기로 내려간다. 등록된 실행의 대기 채널이 이어받아 알린다(아무도 알리지 않는 상태가 없다)
- [x] 1.4 기존 notifications 계약 테스트(ID만, 소비하지 않음, 한 연결에서 한 번, 준비 전 알리지 않음, 1초 묶음)가 그대로 통과한다

## 2. 채널

- [x] 2.1 `state.RoleFiles`에 채널 잠금·대기 파일 경로를 더한다
- [x] 2.2 `Channel.Run`: 채널 잠금 시도, 실패하면 대기 파일 기록과 2초 주기 재시도, 이어받으면 대기 항목 삭제
- [x] 2.3 `channel_ready`: 대기 중이면 소유자 pid를 담은 결과 문구를 돌려준다
- [x] 2.4 `poll`: 알리기 전 역할 상태 nonce를 확인한다
- [x] 2.5 `writeState`는 소유자만 쓴다. 종료 때도 소유자일 때만 `ready=false`를 쓴다

## 3. 알림 기록

- [x] 3.1 채널과 `CodexNotifier`가 `notified`(ID → 처음 알린 시각)와 `last_notified_at`을 쓰고, 받은 ID는 지운다
- [x] 3.2 채널은 알림 직후와 목록이 줄었을 때만 상태 파일을 쓴다. `CodexNotifier.Step`은 지금처럼 Step마다 delivery 파일을 쓰되 `notified`를 함께 싣는다

## 4. status와 doctor

- [x] 4.1 `roleStatus`: `notified_pending`, `oldest_notified_at`, `standby_channels`(살아 있고 명령줄에 `_channel`이 있는 pid만)
- [x] 4.2 항목표 알림 줄: `알렸지만 받지 않음 N건 (가장 오래된 것 M분 전)`, 대기 채널 표시, 대기 채널이 있으면 `준비됨` 아님
- [x] 4.3 `Diagnose`의 `role.<역할>`: 10분 기준 degraded와 다음 조치, 대기 채널 degraded와 다음 조치
- [x] 4.4 `orai status --json`의 기존 필드 이름이 바뀌지 않고, 대기 채널이 있을 때만 `delivery_ready`가 false가 됨을 테스트로 고정한다

## 5. 문서

- [x] 5.1 architecture: 상태 파일 표(채널 잠금·대기 파일, `notified`), 알림 경로의 소유자 규칙
- [x] 5.2 operations: "Claude 알림 준비 안 됨" 진단 표에 대기 채널과 알렸지만 받지 않음의 의미와 복구 절차(두 Claude 모두 종료 → `orai <역할>`)
