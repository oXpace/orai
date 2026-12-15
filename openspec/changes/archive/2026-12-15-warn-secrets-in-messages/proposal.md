# Proposal

## Why

0.13.0부터 역할 mise 환경으로 토큰이 env에 들어오고, 역할끼리 로그·환경변수를 붙여 보내는 일이 잦다. 메일함은 커밋에서 빠지지만 받은 역할의 대화와 컨텍스트로 퍼진다. AMQ v0.266.0(#2395)은 보내는 본문이 비밀값 패턴에 걸리면 stderr에 종류와 줄 번호만 알린다. 결정(12-15, D-1): 같은 동작을 경고만으로 넣는다. 막거나 가리지 않는다.

## What Changes

- 메시지를 쓰는 모든 명령(`send`, `reply`, `todo`, `review`, `handoff`, `--deviation` 등)이 본문을 저장하기 전에 비밀값 패턴을 찾고, 걸리면 stderr에 종류와 줄 번호만 한 줄로 알린다. 본문은 그대로 저장하고 종료 코드는 바뀌지 않는다.
- 패턴: PEM 개인 키 블록, `sk-`(OpenAI·Anthropic), `ghp_`·`gho_`·`ghu_`·`ghs_`·`ghr_`·`github_pat_`, `xox[abprs]-`(Slack), AWS `AKIA`, `*_TOKEN`·`*_SECRET`·`*_KEY`·`*_PASSWORD`에 값을 대입한 줄.

## Capabilities

### Modified Capabilities

- `message-commands`: 보내는 본문의 비밀값 경고

## Impact

- 코드: `internal/mail`(패턴과 경고), `internal/cli`(경고를 stderr로)
- 문서: operations 메시지 절, architecture 메일함 절, README 0.14.0 줄, Orai 스킬(경고를 받았을 때)
