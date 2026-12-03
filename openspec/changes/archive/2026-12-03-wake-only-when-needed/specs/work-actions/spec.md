## ADDED Requirements

### Requirement: 수락 회신은 받는 쪽을 깨우지 않는다
`orai todo accept <ID>`의 회신은 머리말에 `notify: passive`를 넣어 보내야 한다(SHALL). `reject`, `block`, `done` 회신에는 넣지 않아야 한다(MUST).

#### Scenario: 수락과 완료
- **WHEN** 받은 todo에 `orai todo accept <ID>`로, 다른 todo에 `orai todo done <ID> --body 보고`로 회신한다
- **THEN** 수락 회신의 머리말에는 `notify: passive`가 있고 완료 회신에는 없다
