## MODIFIED Requirements

### Requirement: Orai 고정을 묻는다
프로젝트의 mise 설정에 Orai가 없으면 대화형 setup은 `mise.toml`에 latest로 더할지 물어야 한다(SHALL). 고르면 `mise use github:oXpace/orai`(번호 없음)를 실행하고, mise가 없으면 묻지 않고 설치 안내를 남겨야 한다(MUST). mise 파일이 Orai를 정확한 번호로 고정했으면 묻지 않고 `orai upgrade`가 그 프로젝트를 올리지 않는다는 것과 푸는 명령을 알려야 한다(SHALL). 개발 빌드(버전에 `dev`가 든 것)와 Orai 소스 checkout에서는 묻지 않는다.

#### Scenario: 고정이 없다
- **GIVEN** `mise.toml`에 Orai가 없고 mise가 설치돼 있다
- **WHEN** 대화형 setup에서 더하기를 고르고 진행한다
- **THEN** `mise use github:oXpace/orai`가 한 번 실행된다

#### Scenario: 고정을 고르지 않는다
- **WHEN** 그 질문에 Enter를 누른다
- **THEN** `mise`를 실행하지 않고 안내 참고가 남는다
