# Proposal

## Why

job의 task가 띄운 자식은 실행 자리 잠금(fd 3)을 물려받는다. 뒤에도 재사용하려고 남겨 둔 Android 에뮬레이터가 이 잠금을 쥐어, 다음 job이 "ended but something it started still holds the slot"로 멈췄다(#143, Orai 0.12.0). 프로젝트는 에뮬레이터를 띄울 때 fd 3을 닫아 피했지만 번호에 기대는 우회다. 일반 빌드 자식이 남으면 직렬화는 그대로 지켜야 한다. 결정(2026-12-13): task에서 `orai job detach -- <명령>`으로 띄운 것만 잠금에서 뺀다.

## What Changes

- `orai job detach [--log <파일>] -- <명령…>`: job 안(`ORAI_JOB`)에서만 쓴다. 실행 자리 파일과 같은 파일(dev/inode)인 fd를 모두 닫힌 채 넘기고, 새 세션·stdin `/dev/null`·출력은 `--log` 또는 `.orai/jobs/<ID>/detached.log`로 띄우고 바로 끝나며 pid를 출력한다. `.orai/jobs/<ID>/detached.json`에 pid·명령·시각·로그를 남긴다.
- job은 task에 `ORAI_JOB_ID`, `ORAI_JOB_SLOT`(실행 자리 파일)을 넘긴다.
- 대기·`wait_timeout`·`orai job show`·`cancel` 안내는 `lsof` 대신 자리를 쥔 pid와 명령 이름을 보이고, `orai job detach`와 `orai job cancel <ID>`를 알린다.
- `orai job show`는 detach한 프로세스(pid, 명령, 생존)를 보인다. 취소·시간 초과는 detach한 프로세스를 끝내지 않는다.

## Capabilities

### Modified Capabilities

- `job-runs`: 실행 자리의 detach 예외, 자리를 쥔 프로세스 표시

## Impact

- 코드: `internal/job`(detach, 쥔 프로세스, 기록), `internal/cli/job.go`
- 문서: README, operations, architecture, `--help`, `docs/cli.md`, Orai 스킬 템플릿
