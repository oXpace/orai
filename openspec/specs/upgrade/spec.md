# upgrade Specification

## Purpose

Orai와 그 도구를 버전 고정 없이 최신 Release로 올리고, 새 Release가 나왔음을 알린다.

## Requirements

### Requirement: orai upgrade는 mise로 올리고 setup한다
`orai upgrade`는 `mise upgrade github:oXpace/orai`를 실행한 뒤 PATH의 새 orai로 `orai setup`을 실행해야 한다(SHALL). `--now`는 `--minimum-release-age 0s`를, `--check`는 `--dry-run-code`(올릴 것이 있으면 종료 코드 1)를, `--dry-run`은 `--dry-run`을 붙이고 setup을 실행하지 않는다. mise 파일이 Orai를 정확한 번호로 고정했으면 올리지 않고 `mise use github:oXpace/orai`를 안내해야 한다(MUST). `--tools`는 전역 mise 설정에서 연동 도구의 알려진 설치 이름과 같은 spec도 올리고, OpenSpec이 있으면 `openspec update`를 실행한다.

#### Scenario: 바로 받기
- **WHEN** `orai upgrade --now`
- **THEN** `mise upgrade --minimum-release-age 0s github:oXpace/orai` 다음 `orai setup`이 실행된다

#### Scenario: 고정된 버전
- **GIVEN** `mise.toml`이 Orai `0.12.0`을 고정했다
- **WHEN** `orai upgrade`
- **THEN** mise를 실행하지 않고 고정을 푸는 명령을 보이며 종료 코드 1이다

### Requirement: doctor가 새 Release를 알린다
`orai doctor`의 `orai.version`은 GitHub의 최신 Release가 실행 중인 버전보다 새로우면 healthy로 두고 `orai upgrade`를 선택 안내로 보여야 한다(SHALL). Release가 나온 지 24시간이 안 됐으면 `orai upgrade --now`와 기다릴 시각을 보인다. GitHub에는 하루 한 번만 묻고, 역할 세션 안·`ORAI_NO_UPDATE_CHECK`·개발 빌드에서는 묻지 않아야 한다(MUST). 묻지 못하면 not-checked다.

#### Scenario: 새 Release
- **GIVEN** 실행 중 0.13.0, 최신 Release 0.14.0이 2시간 전에 나왔다
- **WHEN** `orai doctor`를 두 번 실행한다
- **THEN** 둘 다 0.14.0과 `orai upgrade --now`를 보이고 GitHub에는 한 번만 묻는다

### Requirement: --tools는 올리지 못한 것을 알린다
`orai upgrade --tools`는 이름이 비슷할 뿐인 도구를 올리지 않아야 한다(MUST NOT). 전역 mise 설정에서 찾지 못한 연동 도구는 이름을 알려야 한다(SHALL). `mise ls`가 실패하면 아무것도 올리지 않고 이유와 함께 종료 코드 1로 끝나야 한다(SHALL). `openspec update`가 실패하면 경고와 다시 실행할 명령을 보이고 setup을 이어서 한다.

#### Scenario: 이름이 비슷한 도구
- **GIVEN** 전역 mise 설정에 `npm:@colbymchenry/codegraph`와 `npm:my-codegraph-viewer`가 있다
- **WHEN** `orai upgrade --tools`
- **THEN** `npm:@colbymchenry/codegraph`만 올린다

#### Scenario: mise ls 실패
- **WHEN** `orai upgrade --tools`에서 `mise ls`가 실패한다
- **THEN** 올릴 것이 없다고 하지 않고, 이유를 보이며 종료 코드 1이다

#### Scenario: openspec update 실패
- **WHEN** 도구를 올린 뒤 `openspec update`가 실패한다
- **THEN** OpenSpec 스킬이 갱신되지 않았다고 알리고 `orai setup`을 실행한다
