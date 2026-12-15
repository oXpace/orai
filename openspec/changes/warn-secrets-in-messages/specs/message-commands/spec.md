## ADDED Requirements

### Requirement: 보내는 본문의 비밀값을 경고한다
메시지를 쓰는 모든 명령은 본문을 저장하기 전에 비밀값 패턴(PEM 개인 키 블록, `sk-` API 키, GitHub 토큰 `ghp_`·`gho_`·`ghu_`·`ghs_`·`ghr_`·`github_pat_`, Slack `xox?-` 토큰, AWS `AKIA` 키, 이름이 `TOKEN`·`SECRET`·`KEY`·`PASSWORD`로 끝나는 변수에 값을 대입한 줄)을 찾아야 한다(SHALL). 걸리면 stderr에 종류와 줄 번호만 한 줄로 알려야 하고, 값을 싣지 않아야 하며(MUST NOT), 본문을 바꾸거나 보내기를 막지 않아야 한다(MUST NOT).

#### Scenario: 토큰을 붙여 보낸다
- **GIVEN** 역할 dev
- **WHEN** dev가 3번째 줄에 `ghp_`로 시작하는 토큰이 있는 본문을 `orai send lead`로 보낸다
- **THEN** 메시지는 본문 그대로 저장되고 종료 코드는 0이며, stderr에 `github token (line 3)`이 있고 토큰 값은 없다

#### Scenario: 안내문의 변수 이름
- **GIVEN** 역할 dev
- **WHEN** 본문에 `GITHUB_TOKEN=$GITHUB_TOKEN`과 커밋 해시, UUID만 있다
- **THEN** 경고가 없다
