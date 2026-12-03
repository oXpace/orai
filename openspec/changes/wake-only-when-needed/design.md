# Design

## Context

- notifier(Codex queue, Claude 채널)는 `inbox/new`의 파일 이름에서 ID만 얻고, 1초 모은 뒤 아직 남은 ID를 알린다(`providers.Fresh`). 파일 내용을 읽지 않는 것이 `mailbox` 스펙의 요구다.
- 받은 todo의 회신은 kind `status`이고, `상태:` 줄이 수락·반려·막힘·완료를 나눈다.

## 벤치마킹

| 도구 | 방식 | 출처 |
|---|---|---|
| AMQ (upstream 0.172.0, 0.174.0, 0.178.0) | 머리말 선택 필드 `notify: wake\|passive`. passive는 혼자 턴을 열지 않고 다음 진짜 알림 때 함께 읽힌다(`drain --for-turn`은 passive를 한 줄 요약으로 보인다). urgent는 passive가 될 수 없다. 보내는 도구가 의도를 고른다. 깨울 때마다 20만 토큰 이상이 든다고 적었다 | upstream CHANGELOG, 조사 문서 `research/upstream-review-20261202.md` |

## Decisions

### D1. 필드 이름과 값은 AMQ와 같다
`notify: passive`만 뜻이 있고, 없거나 다른 값이면 깨운다. AMQ가 보낸 passive 메시지도 같은 뜻으로 읽힌다. schema 번호는 바꾸지 않는다(선택 필드).

### D2. passive로 보내는 것은 수락 회신 하나다
사용자 결정(2026-12-02)은 "상태 답장만으로 좁게 시작"이다. 상태 답장 가운데 반려·막힘·완료는 보낸 쪽이 다음 행동(다시 맡기기, 막힌 것 풀기, 검토)을 해야 하므로 깨운다. 받는 쪽이 할 일이 없는 것은 수락뿐이다. 넓히는 것은 쓰임을 본 뒤 정한다.

### D3. 머리말만 읽는다
알림 경로는 파일 앞의 머리말 블록까지만 읽고(크기 상한 4KB), 본문은 읽지 않는다. 머리말을 읽지 못하거나 깨진 파일은 깨우는 것으로 보고 ID를 알린다. 깨진 파일 하나가 알림을 막지 않는다는 기존 계약을 지킨다. 같은 ID는 한 연결 동안 한 번만 읽는다(결과를 기억).

### D4. passive ID는 다음 알림에 함께 싣는다
깨우는 메시지를 알릴 때, 아직 `inbox/new`에 남은 passive ID를 같은 `IDs:` 줄에 싣는다. 역할은 평소처럼 `orai inbox <ID…>`로 받는다. passive만 남아 있으면 알리지 않지만 `orai status`의 새 메시지 수와 `orai inbox`에는 나온다.

## Open Questions

없음.
