# Tasks

## 1. 메일

- [x] 1.1 메시지 머리말에 선택 필드 `notify`를 더한다(AMQ와 같은 이름, 없으면 쓰지 않음)
- [x] 1.2 대기 목록이 머리말만 읽어 ID마다 passive 여부를 돌려주게 한다(4KB 상한, 읽지 못하면 깨움, 연결 동안 결과 기억)

## 2. 알림

- [x] 2.1 Codex notifier와 Claude 채널이 passive만 남았으면 알리지 않고, 다음 알림에 passive ID를 함께 싣게 한다

## 3. 보내기

- [x] 3.1 `orai todo accept` 회신에 `notify: passive`를 넣는다

## 4. 문서

- [x] 4.1 architecture의 알림 흐름, operations의 알림 설명, 스킬 안내(수락 회신은 알림이 가지 않는다)를 고치고 이 저장소의 생성 파일을 갱신한다
