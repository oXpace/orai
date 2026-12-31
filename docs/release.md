# 배포 계획

이 문서는 Orai의 배포 경로, 버전 정책, 릴리스 점검 항목을 소유한다.

## 배포 단위와 설치 방식

Orai는 Go 단일 실행 파일(`orai`)이다. 외부 도구(Codex, Claude Code, QMD, CodeGraph)는 번들하지 않고 사용자 설치를 진단한다. 메일함은 Orai가 직접 관리하므로 AMQ가 필요 없다.

설치는 **프로젝트 단위**다. 각 프로젝트의 `mise.toml`에 `"github:oXpace/orai" = "latest"`를 적으면, mise github backend가 GitHub Release에 첨부된 해당 플랫폼 바이너리를 받는다. 버전은 고정하지 않고 `orai upgrade`로 최신을 따라간다. 저장소를 받은 사람은 `mise install`만 하면 된다.

| 버전 | 형태 | 설치 명령 |
|---|---|---|
| 0.1.0 | Python 패키지 (AMQ 필요) | `mise use pypi:oXpace/orai@0.1.0` |
| 0.2.0~ | Go 바이너리 (AMQ 불필요) | `mise use github:oXpace/orai` (latest, 0.13.0부터 고정하지 않음) 또는 `mise use github:oXpace/orai@0.7.0` |

## 릴리스 절차

1. `mise run release-check X.Y.Z`: 생성 문서(`docs/cli.md`, `--help`), 보관하지 않은 OpenSpec change, README 상태 줄·이 문서의 단계 표·이력에 그 버전이 있는지, `docs.stale`을 본다. 운영 안내의 마이그레이션 절은 사용자가 할 일이 있을 때만 쓰므로, 없으면 알리기만 한다. 그리고 맥에서 `mise run check` 통과: gofmt, go vet, race 검사기를 켠 전체 테스트(빌드한 바이너리의 종단 테스트 포함). 맥에서 `mise run compat` 통과: 호환성 검증(실제 AMQ와의 메일함 교차 호환, PATH의 실제 Codex와 Claude Code에서 역할 세션의 계약). 둘 가운데 하나가 없거나 인터넷이 없어 Claude Code의 알림을 확인하지 못하면(`NOT CHECKED`) `mise run release`가 게시하지 않는다. AMQ는 `latest`로 적었어도 mise가 이미 깔아 둔 버전으로 돌므로, 출력에 찍힌 버전을 기록한다. trunk의 `ci` 통과: Linux 테스트와 3개 타깃 압축 빌드(`mise run dist`). `macos` 워크플로는 trunk push마다 따로 돈다. 러너를 받지 못해 취소된 것은 릴리스를 막지 않고, 테스트 실패는 막는다.
2. [호환성](compatibility.md) 표를 실제 확인 버전으로 갱신하고, 이번 버전의 변경마다 [AGENTS.md의 함께 갱신할 곳](../AGENTS.md#기능을-바꿀-때-함께-갱신할-곳)을 다시 확인한다(README 상태 표의 그 버전 줄 포함).
3. 릴리스 노트 파일을 쓰고 trunk checkout에서 `mise run release X.Y.Z <노트 파일>`을 실행한다. 작업 트리가 깨끗하고 로컬 trunk가 원격과 같은지, 그 커밋의 `ci`가 통과했고 `macos`에 테스트 실패가 없는지, `release-check`·`check`·`compat`·`vuln`(알려진 취약점, govulncheck)이 통과하는지 확인한 뒤에만 그 커밋에 태그 `X.Y.Z`로 GitHub Release를 만든다. 하나라도 확인하지 못하면 만들지 않는다. 태그에 `v`를 붙이지 않는다. mise는 Release 태그 이름을 그대로 버전으로 쓰므로(`v1.0.0` → `@v1.0.0`), 설치 명령을 `@X.Y.Z`로 맞추기 위해서다.
4. Release 게시가 `release` 워크플로를 실행한다. 게시한 뒤에 도는 것이라 테스트는 여기 두지 않고, 태그가 `X.Y.Z`가 아니면 빌드하지 않는다. 워크플로는 `mise run dist X.Y.Z`로 `orai_X.Y.Z_darwin_arm64.tar.gz`와 `orai_X.Y.Z_linux_{amd64,arm64}.tar.gz`, `SHA256SUMS`를 빌드해 첨부한다. 버전은 `-ldflags`로 바이너리에 들어간다. 첨부가 넷인지 확인한다.
5. 빈 폴더에서 `mise use github:oXpace/orai@X.Y.Z` → `orai --version` → `orai setup`을 실제로 수행한다.
6. 릴리스 노트: 변경, 호환성 영향, 검증 범위(실제 provider 파일럿 여부 포함). 올릴 때 사용자가 할 일이 생기면, 파일이나 프로세스 상태로 감지할 수 있는 것은 `internal/migrate`의 목록에 항목(감지, 적용 또는 안내, Owner 검사)을 더해 doctor와 대화형 `orai setup`이 알리고 처리하게 한다. 감지할 수 없는 것만 [운영 안내의 마이그레이션](operations.md#버전-올리기와-마이그레이션)에 그 버전의 절을 추가한다. README에는 버전 번호를 적지 않는다(배지가 최신 Release를 보여준다).

## 단계

| 단계 | 내용 | 진입 조건 |
|---|---|---|
| 1. 공개 배포 | `github.com/oXpace/orai` 공개, Release | 완료 (0.1.0, 0.2.0, 0.3.0, 0.4.0, 0.5.0, 0.5.1, 0.6.0, 0.7.0, 0.7.1, 0.8.0, 0.8.1, 0.9.0, 0.9.1, 0.10.0, 0.10.1, 0.11.0, 0.12.0, 0.13.0, 0.13.1, 0.13.2, 0.14.0, 0.15.0, 0.15.1, 0.15.2, 0.15.3, 0.15.4, 0.16.0, 0.17.0, 0.18.0, 0.19.0, 0.20.0, 0.20.1, 0.21.0) |
| 2. 파일럿 | Codex↔Claude 실제 검증 ([운영 안내](operations.md#실제-파일럿-계정호스트-준비-후)) | macOS 완료 (2026-11-22 기록, 0.6.0 실사용. 2026-11-29 0.7.0 기본 역할 흐름). Linux는 미검증. 내용은 [이력](history.md#2026-11-22-060-실사용-확인-macos) |
| 3. 소비 프로젝트 이전 | Pockets: `scripts/orai`와 `~/.local/bin/orai` 전역 링크 → 프로젝트 고정 `orai`, `.agents/orai.json` → `orai.toml`. 메일함 경로(`.agent-mail/orai`)는 같아서 기존 메일이 그대로 읽힌다 | 완료 (2026-10-03, 0.3.0). 파일럿 전에 사용자 요청으로 진행했다. 내용은 [이력](history.md#pockets-이전-2026-10-03) |
| 4. 작업 목록 | OpenSpec change와 메일 규칙으로 배정·의존성을 표현한다(임대 없음). 0.8.0에서 `orai todo`·`orai review`가 형식을 쓴다 | 규칙은 0.7.0(2026-11-22 사용자 결정), 명령은 0.8.0. 읽기 전용 현황은 0.10.0에서 `orai status`의 작업 항목(`add-work-status-view`)으로 넣었고, 0.16.0에서 `orai board`(`add-work-board`)로 옮겼다 |

## 버전 정책

- CLI 명령, JSON 출력, `orai.toml`, 로컬 상태의 형식은 고정하지 않는다. 더 나은 방식이 있으면 하위 호환에 묶이지 않고 바꾸거나 새로 만든다(사용자, 2026-12-13). 1.0은 따로 진입 조건을 두지 않고, 필요한 것이 갖춰지고 문제가 없을 때 간다.
- 바꿀 때는 릴리스 노트에 적고, 올릴 때 할 일은 `internal/migrate`(감지·적용)나 [운영 안내의 마이그레이션](operations.md#버전-올리기와-마이그레이션)으로 안내한다. `orai.toml` schema가 바뀌면 `schema` 번호를 올리고 가져오는 경로를 둔다.
- 메일함 디스크 형식은 AMQ schema 1과 호환되게 유지한다(원칙 1, 교차 호환 테스트).

## 결정된 항목 (2026-09-25)

- 라이선스: MIT, 저작권자 oXpace. 의존성 검토는 [호환성](compatibility.md#라이선스)에 있다.
- 저장소: `github.com/oXpace/orai`, 공개.
- 구현 언어: Go (0.2.0). 근거는 [이력](history.md#go-전환-020)에 있다.
- 설치 원천: GitHub Release 바이너리(`github:oXpace/orai@X.Y.Z`).
