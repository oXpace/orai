# Proposal

## Why

코드 점검에서 런타임 결함 6건(#196~#201)이 나왔다. 제한 시간이 있는 외부 명령이 panic을 내거나 제한을 넘길 수 있고, Codex 역할 둘을 함께 시작하면 설정 파일이 손상될 수 있으며, 도구 실패가 "없음"으로 보인다. 0.17.0의 다른 기능을 올리기 전에 먼저 고친다.

## What Changes

- `[jobs] collect`는 task를 시작하기 직전의 파일 상태와 비교해 새로 생겼거나 달라진 파일만 모은다. 수정 시각이 1초 단위인 파일도 빠지지 않는다.
- `ps`·`lsof`가 실패하면 "남은 프로세스 없음"으로 보이지 않고, 확인하지 못했다는 사실을 기록(`process_note`)과 출력에 남긴다.
- `orai upgrade --tools`는 연동 도구의 알려진 설치 이름과 정확히 같은 전역 도구만 올린다. 찾지 못한 도구, `mise ls` 실패, `openspec update` 실패를 알린다.
- 제한 시간이 있는 외부 명령 4곳이 자식 프로세스가 남아도 제한 시간 안에 돌아온다.
- `.codex/config.toml`과 `.git/info/exclude`를 잠금 아래에서 원자적으로 바꾼다.
- 엔진을 적지 않고 QMD 색인을 쓰는 프로젝트에서도 QMD를 연동 도구로 센다.
- 역할 실행이 끝나면 신호를 넘기는 고루틴도 끝난다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `job-runs`: 결과 파일을 모으는 기준, 프로세스를 확인하지 못했을 때의 표시
- `upgrade`: `--tools`가 올릴 도구를 고르는 기준과 실패 표시

## Impact

- 코드: `internal/proc`(새 패키지), `internal/{providers,doctor,shelf,runtime,tools,job,upgrade,cli}`
- `job.json`에 `process_note`가 더해진다(확인하지 못했을 때만)
- 문서: `docs/operations.md`, `docs/architecture.md`, `orai job --help`, `orai upgrade --help`
