# claude-contract Specification

## Purpose

TBD - created by archiving change check-real-claude. Update Purpose after archive.

## Requirements

### Requirement: 실제 Claude Code에서 역할 세션의 계약을 검사한다
`mise run compat`은 PATH의 Claude Code를 `orai <역할>`로 띄워, 새 대화와 이어가기, `/clear`, `Esc`, 알림에서 대화 기록과 신원이 맞는지, 답하지 않은 요청의 턴 끝 알림이 한 번만 가고 다음 턴이 그대로 끝나는지 검사해야 한다(SHALL). 로그인 없이 돌아야 하고(MUST), 사용자의 `~/.claude`, 로그인, 키체인을 읽거나 바꾸지 않아야 한다(MUST NOT). 띄운 프로세스는 끝날 때 남기지 않는다(MUST NOT).

#### Scenario: 계약이 맞는다
- **GIVEN** 지원하는 Claude Code가 PATH에 있고 인터넷에 연결돼 있다
- **WHEN** `mise run compat`을 실행한다
- **THEN** 새 대화, 알림, `Esc`, `/clear`, 종료, 이어가기를 차례로 확인하고 통과한다

#### Scenario: 키체인 도구를 부르지 않는다
- **GIVEN** macOS에서 Claude Code가 검사가 놓은 키체인 도구를 부르지 않는다
- **WHEN** 첫 대화가 열린다
- **THEN** 사용자의 키체인에 닿을 수 있으므로 검사를 멈추고 실패한다

#### Scenario: 알림을 끄는 변수의 뜻이 바뀌었다
- **GIVEN** Orai가 알림을 끈다고 아는 변수를 두어도 Claude Code가 알림을 받는다
- **WHEN** `mise run compat`을 실행한다
- **THEN** 그 변수 이름을 대고 실패한다

### Requirement: 검사하지 않은 Claude Code 계약을 통과로 알리지 않는다
Claude Code가 PATH에 없거나, 기능 플래그를 받지 못해 알림을 검사하지 못했으면 `mise run compat`은 확인하지 않았다고 알려야 하고(MUST), `mise run release`는 게시하지 않아야 한다(MUST NOT). Orai는 Claude Code를 설치하지 않는다.

#### Scenario: Claude Code가 없다
- **GIVEN** PATH에 `claude`가 없다
- **WHEN** `mise run compat`을 실행한다
- **THEN** 다른 검사를 하고 끝에 `NOT CHECKED`와 까닭을 보인다

#### Scenario: 인터넷에 연결되지 않았다
- **GIVEN** Claude Code가 기능 플래그를 받지 못해 channel을 버린다
- **WHEN** `mise run compat`을 실행한다
- **THEN** 나머지 계약을 검사하고 알림은 `NOT CHECKED`로 보인다
