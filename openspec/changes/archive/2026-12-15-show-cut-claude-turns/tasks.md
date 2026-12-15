# Tasks

## 1. 계약 테스트

- [x] 1.1 Claude settings에 Interrupt·StopFailure·Stop hook
- [x] 1.2 Interrupt·StopFailure가 기록을 쓰고 Stop이 지운다. 다른 세션·subagent·다른 nonce는 무시
- [x] 1.3 status 알림 항목과 JSON `turn_cut`, 다른 세션의 기록은 안 보임

## 2. 구현

- [x] 2.1 `providers.ClaudeArgs` hook, `state.RoleFiles.Turn`
- [x] 2.2 `runtime.Capture` 분기, `roleStatus`와 `notifyNotes`, 역할 기록 파일 목록

## 3. 문서

- [x] 3.1 architecture 세션 수명주기, operations status, compatibility, 진단 안내 템플릿과 `setup --no-tools`
