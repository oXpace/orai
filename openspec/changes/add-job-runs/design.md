# Design

## Context

- Orai에는 상주 프로세스가 없고, 역할은 각자의 worktree와 provider 권한에서 일한다.
- 역할 실행은 `--add-dir <프로젝트 루트>`를 넘기므로 역할 worktree에서도 루트의 `.orai/`를 쓸 수 있다고 본다. 격리한 Codex 샌드박스에 같은 쓰기 범위를 준 실험에서는 flock이 됐고, 실제 역할 세션은 미검증이다.
- mise task는 이미 프로젝트가 테스트와 빌드를 선언하는 자리다.
- 아래 mise 동작은 2026.11.11(macOS)에서 실측했고, 2026.11.14에서 종료 코드 전달과 `--timeout`(SIGTERM 뒤 5초에 SIGKILL)을 다시 확인했다(2026-11-30). 2026.9.0은 `tasks ls --local --json`과 `run --timeout`이 문서에 있는 것만 확인했다.

## Goals / Non-Goals

- 목표: worktree 사이의 충돌 방지, 어느 코드의 결과인지 남기기.
- 목표가 아닌 것: 권한 확대, 실행 환경 준비, 병합 승인. job 기록은 역할이 고칠 수 있으므로 병합 근거는 CI가 맡는다.

## Decisions

### D1. 상주 러너 없이 호출자가 실행한다

| 대안 | 고르지 않은 이유 |
|---|---|
| 메일 job 또는 파일 큐와 러너 | 데몬, lease, 복구가 필요하다. 역할이 고친 코드와 task가 러너 권한으로 돌아 샌드박스를 우회한다 |
| mise task의 `lock`만 사용 | 잠금 파일이 `$MISE_STATE_DIR`에 있어 Codex 샌드박스에서 실패한다. 2026.10.0 문서에는 없는 기능이고 결과도 남지 않는다 |
| GitHub Actions 위임 | push와 PR이 필요해 로컬 반복에 맞지 않는다. 병합 관문으로는 그대로 쓴다 |

### D2. task 선택과 실행은 mise에 맡긴다

- 호출한 디렉터리에서 `mise tasks ls --local --json`을 읽어 이름이 정확히 같을 때만 `mise run --timeout <실행 제한> <task>`를 셸 없이 실행한다. mise는 패턴과 `:::`로 여러 task를 돌리므로 정확히 대조한다.
- task 정의는 호출한 worktree의 것이고, 잠금과 기록은 프로젝트 루트의 것이다.
- task 이름은 생략할 수 없고 별칭과 추가 인자는 받지 않는다.
- 표준 입력은 `/dev/null`이다. `orai.toml` 키는 더하지 않는다.

### D3. 잠금 두 종류

- 실행 자리 `.orai/jobs/run.lock`: flock 배타 잠금. 제한 시간과 신호를 처리할 수 있게 논블로킹으로 되풀이해 잡는다. 얻은 fd를 `cmd.ExtraFiles`로 mise에 넘긴다(`RoleLock`과 같은 방식). 명시적 unlock 없이 닫기만 해야 자식의 잠금이 남는다. 자리를 얻으면 자기 기록에 `deadline_at`을 쓴 뒤 잠금 파일 내용에 job ID를 쓴다. 기다리는 쪽은 이것으로 보유자와 남은 기한을 안다.
- 생존 `.orai/jobs/<ID>/alive.lock`: Orai 프로세스만 잡고 자식에게 넘기지 않는다. 끝 상태가 없는데 이 잠금이 풀려 있으면 읽는 쪽이 `interrupted`로 보여 주며, 기록은 고치지 않는다.
- 자식 환경의 `ORAI_JOB`에 프로젝트 루트를 넣어 같은 프로젝트의 중첩 실행을 거부한다. 거부하지 않으면 자기 잠금을 기다린다.

### D4. 멈추기

- 실행 제한은 mise의 `--timeout`에 맡긴다. mise는 task를 별도 process group으로 띄우므로 mise만 kill하면 task가 남는다. `--timeout`은 SIGTERM 뒤 SIGKILL까지 보낸다.
- 기한 10초 뒤에도 mise가 살아 있으면 Orai가 mise를 kill한다. 살아 있는 Orai는 기한 뒤 반드시 끝나야 D7의 대기가 막히지 않는다.
- Orai도 같은 기한을 재서 넘겼으면 종료 코드와 무관하게 `timeout`으로 적는다. mise는 timeout과 task 실패에 같은 종료 코드 1을 낼 수 있다.
- Orai가 받은 중단 신호는 mise에 SIGTERM으로 전달하고, 10초 뒤에도 남으면 mise를 kill한다. TERM을 무시한 task는 0으로 끝날 수도 있으므로 신호를 받았다는 사실로 `interrupted`를 정한다. 남은 자식은 실행 자리를 계속 잡는다.

### D5. 코드 상태

- 실행 자리를 얻은 직후와 종료 직후에 worktree 전체의 HEAD와 내용 해시를 구한다. 해시는 `git diff --no-ext-diff --no-textconv --binary HEAD`와, 무시되지 않은 추적 밖 파일의 경로·내용으로 만든다. 커밋이 없으면 추적 파일도 경로·내용으로 넣는다.
- `GIT_OPTIONAL_LOCKS=0`으로 읽어 `.git`에 쓰지 않는다. Git 밖이면 `source`는 null이다. Git 안에서 읽기가 실패하면 `error`다.
- 판정 순서: `interrupted`, `timeout`, `failed`(0이 아닌 종료), `changed`, `passed`.

### D6. 기록과 출력

- `.orai/jobs/<ID>/job.json`은 `state.WriteJSON`으로 원자적으로 쓰고, 권한은 디렉터리 0700, 파일 0600이다. ID는 `mail.NewID` 형식이며 조회할 때 경로 이탈을 거부한다.
- 필드: `schema`(1), `id`, `task`, `role`, `worktree`, `cwd`, `status`(`waiting`, `running`, 종료 상태 7가지), `created_at`, `started_at`, `deadline_at`, `ended_at`, `task_exit_code`, `source`(`head`, `hash`), `source_changed`, `error`, `log`.
- `--json`은 여기에 `current`(true, false, null)와 `lock_held`를 계산해 더한다.
- mise의 출력은 pipe가 아니라 `output.log` fd로 보내고 Orai가 따라 읽어 보여 준다. 남은 자식이 pipe를 잡아 종료를 막거나 Orai가 죽을 때 로그가 끊기는 일을 피한다.
- mise의 `--report-file`은 쓰지 않는다. 2026.11.0 문서에 없어, 쓰면 소비 프로젝트에 그보다 새 mise를 요구하게 된다.

### D7. 제한 시간 (제안값)

실행은 `--timeout 60m`이 기본이다. 대기는 고정 기본값 없이 실행 자리의 보유자를 따른다.

유사 도구의 기본값(2026-11-22에 공식 문서와 소스로 확인):

| 도구 | 실행 제한 | 대기 제한 |
|---|---|---|
| [GitLab CI](https://docs.gitlab.com/ci/pipelines/settings/) | 60분 | resource group은 미확인 |
| [Azure Pipelines](https://learn.microsoft.com/en-us/azure/devops/pipelines/process/phases?view=azure-devops) | 60분 | 미확인 |
| [AWS CodeBuild](https://docs.aws.amazon.com/codebuild/latest/APIReference/API_CreateProject.html) | 60분 | 미확인 |
| [Cloud Build](https://cloud.google.com/build/docs/build-config-file-schema) | 60분 | 큐 60분 |
| [GitHub Actions](https://docs.github.com/en/actions/reference/limits) | 360분 | self-hosted 큐 24시간. concurrency group은 기본으로 대기 1개만 남기고 앞선 대기를 취소 |
| [Buildkite](https://buildkite.com/docs/pipelines/configure/build-timeouts) | 설정하지 않으면 없음(Free 요금제는 4시간) | agent가 받기 전 30일 |
| [Jenkins Lockable Resources](https://github.com/jenkinsci/lockable-resources-plugin/blob/master/src/main/java/org/jenkins/plugins/lockableresources/LockStep.java) | 해당 없음 | 무제한 |
| [mise task lock](https://github.com/jdx/mise/blob/v2026.11.11/settings.toml) | 없음 | 무제한 |
| [Bazel](https://github.com/bazelbuild/bazel/blob/master/src/main/cpp/startup_options.h) | 테스트 하나 기본 5분(medium) | 무제한 |
| [Cargo](https://github.com/rust-lang/cargo/blob/master/src/util/flock.rs) | 해당 없음 | 무제한 |
| [Go](https://pkg.go.dev/cmd/go) | 테스트 바이너리 하나 10분 | 파일 잠금 무제한 |
| [flock(1)](https://man7.org/linux/man-pages/man1/flock.1.html), macOS lockf(1) | 해당 없음 | 무제한 |
| [Gradle](https://github.com/gradle/gradle/blob/master/platforms/core-execution/persistent-cache/src/main/java/org/gradle/cache/internal/DefaultFileLockManager.java) | 해당 없음 | 60초(짧게 잡는 캐시 잠금) |
| [Terraform](https://github.com/hashicorp/terraform/blob/main/internal/command/arguments/extended.go) | 해당 없음 | 0초, 바로 실패 |

- 실행은 60분으로 한다. job 하나의 제한을 둔 CI에서 가장 흔한 값이다. 5분과 10분은 테스트 하나의 제한이라 task 전체에 쓰지 않는다. 멈춘 job은 자리를 최대 60분 잡으므로 짧은 task는 `--timeout`으로 줄인다.
- 대기는 무제한을 따른다. 같은 컴퓨터에서 빌드를 줄 세우는 도구의 다수가 그렇다. CI의 큐 제한은 받을 실행기가 없는 경우까지 다루는 값이고, Gradle과 Terraform의 짧은 값은 빌드 전체를 기다리는 잠금이 아니다.
- 무제한만 쓰면 죽은 job이 남긴 자리에서 영원히 기다린다. 아래 판정으로 그 경우만 끝낸다(이 부분은 Orai의 선택이다).
- 선착순은 보장하지 않는다. GitLab의 기본(`unordered`)과 mise lock이 그렇고, Buildkite는 기본이 선착순이다.

| 보유자 | 기다리는 쪽 |
|---|---|
| Orai가 살아 있음(`alive.lock`이 잡힘) | 계속 기다린다. 보유자 자신의 실행 기한이 끝을 보장한다 |
| Orai는 없고 `deadline_at` 전 | 기다린다 |
| Orai는 없고 `deadline_at`이 지남, 이미 끝 상태, 또는 보유자를 모름 | 이 상태가 1분 동안 이어지면 `wait_timeout` |

- 고정값은 고르지 않는다. 처음 초안의 10분은 남은 실행이 10분을 넘는 job 하나에 실패하고, 실행 제한에 여유를 더한 70분도 긴 job 둘 뒤에서 실패한다.
- 1분은 잠금을 얻고 job ID를 쓰기 전의 짧은 틈과 종료 직후의 정리 시간을 실패로 보지 않기 위한 여유다.
- 보유자가 바뀌면 새 보유자로 다시 판정한다. 기다리는 동안 앞 job과 남은 기한을 출력한다.
- `--wait-timeout <시간>`은 선택이며 전체 대기에 적용한다.

provider의 도구 제한 시간이 더 짧으면 먼저 끊긴다(예: Claude Code Bash는 기본 2분, foreground 최대 10분. Codex의 unified exec는 main 소스 기준 최대 30초 뒤 제어를 돌려주며, 설치된 0.171.0의 동작은 미검증이다). 스킬은 그 도구의 백그라운드 실행을 쓰라고 안내한다. Orai가 신호를 받으면 D4로 기록하고, SIGKILL이면 기록하지 못하므로 D3의 읽는 쪽 판정에 기댄다.

### D9. 기록 보관과 `changed` (제안값, 2026-11-30 조사)

| 도구 | 기록·로그 보관 | 출처 |
|---|---|---|
| GitHub Actions | 로그·아티팩트 기본 90일 뒤 자동 삭제(공개 저장소 1~90일, 비공개 1~400일) | docs.github.com, "Configuring the retention period for GitHub Actions artifacts and logs in your organization" |
| GitLab CI | 아티팩트 `expire_in` 미지정 시 인스턴스 기본값, 기본 30일. 작업 로그는 문서에 없음 | docs.gitlab.com/ci/yaml, administration/settings/continuous_integration |
| Buildkite | 아티팩트 30·90·180일, 빌드 30·90·365일(요금제별) | buildkite.com/docs/platform/limits |

- CI는 모두 기한을 두고 자동으로 지운다. Orai는 자동 삭제를 하지 않는다. 기록은 이 컴퓨터의 작은 파일이고, 다른 역할이 메시지의 job ID로 나중에 읽는다. 지우는 시점은 사용자가 정한다(`.orai/jobs/<ID>/`를 지운다). 쌓이는 양이 문제가 되면 기한을 더한다. 사용자 확인 전이다.

| 도구 | 실행이 파일을 고칠 때 | 출처 |
|---|---|---|
| pre-commit | 파일을 고친 hook은 `Failed`와 "Files were modified by this hook"으로 실패한다 | pre-commit.com |
| mise | `sources`·`outputs`는 다시 실행할지만 정한다. 고친 것을 실패로 보는 규칙은 없다 | mise.jdx.dev/tasks/task-configuration.html |

- `changed`는 pre-commit과 같은 쪽이다. 검증 결과가 실행 전 코드의 것인지 보장할 수 없으므로 통과로 보지 않는다.

### D8. 전달은 기존 메일

역할이 `orai send`나 `reply`에 job ID를 적는다. 메일 종류를 더하면 AMQ 호환이 깨지고, 자동 알림은 이 범위에 없다.

## Risks / Trade-offs

- **샌드박스 제약은 그대로다.** 현재 확인한 Codex 설정에서는 기본 Go 빌드 캐시에 쓸 수 없다. 캐시 경로는 소비 프로젝트나 사용자가 정하고, Orai는 권한을 넓히지 않는다.
- **mise 안의 실패는 `failed`로 남는다.** 도구 설치나 mise 자체 `lock`의 실패는 task 실패와 종료 코드로 구분되지 않는다. 로그로 본다.
- **강제 종료되면 task가 자리를 잡은 채 남을 수 있다.** mise까지 죽으면 실행 제한을 세는 쪽도 없다. `list`가 잠금 파일 경로와 `lsof <경로>`를 안내하고, 남은 프로세스는 사용자나 호출한 역할이 확인해 멈춘다. Orai는 자동으로 죽이지 않는다.
- **대기에 상한이 없다.** 선착순이 아니므로 job이 계속 들어오면 오래 밀릴 수 있고, 일시 정지된 Orai가 자리를 잡고 있어도 기다린다. 대기 출력과 `list`로 보이고, 상한이 필요하면 `--wait-timeout`을 준다.
- **데몬을 남기는 task는 자리를 계속 잡을 수 있다.** `list`가 잡힌 자리를 보여 주고, 다음 job은 `wait_timeout`으로 끝난다. 잠금 파일은 지우지 않는다. 반대로 fd를 닫는 자식은 자리를 잡지 못한다.
- **파일을 고치는 task는 `changed`가 된다.** 포맷이나 생성 task는 `mise run`으로 직접 돌린다.
- **mise가 건너뛴 task도 종료 코드 0이면 `passed`다.** `sources`와 `outputs`의 최신 판정은 mise를 따른다.
- **무시된 파일은 해시에 없다.** 환경 파일이나 캐시만 바뀐 것은 알 수 없다.
- **직접 실행은 막지 않는다.** `mise run`으로 돌린 것과는 겹칠 수 있고, 다른 프로젝트의 job과도 순서를 맞추지 않는다.
- **기록과 로그가 쌓인다.** 자동 삭제는 이 범위에 없다. 로그에 찍힌 비밀값은 같은 사용자의 모든 역할이 읽을 수 있다.

## Migration

역할 이름 `job`은 릴리스 노트와 운영 안내의 마이그레이션 절에 적는다. 설정과 기존 상태는 옮길 것이 없다.
