# Orai 설치 절차 (에이전트용)

"이 프로젝트에 Orai를 깔아 줘"를 맡은 에이전트가 따르는 절차다. 명령과 옵션은 [docs/cli.md](docs/cli.md)(생성 문서)가 기준이다. 사람용 설명은 [README](README.md)와 [운영 안내](docs/operations.md)에 있다.

## 목표

프로젝트 폴더에서 `orai doctor`의 Diagnosis가 healthy이거나, 남은 항목이 모두 사람이 할 일(로그인, 커밋, Codex hook 신뢰)뿐인 상태.

## DONE WHEN

- [ ] `orai --version`이 실행된다
- [ ] 프로젝트 `mise.toml`에 `"github:oXpace/orai" = "latest"`가 있다
- [ ] `orai setup`이 종료 코드 0 또는 1로 끝났고, 그 출력의 남은 조치를 사용자에게 전했다
- [ ] `orai doctor`의 남은 항목을 사용자에게 그대로 전했다

## 단계

1. **mise 확인**: `mise --version`. 없으면 멈추고 사용자에게 설치를 부탁한다(https://mise.jdx.dev). mise를 대신 설치하지 않는다.
2. **저장소 루트로 이동**: `git rev-parse --show-toplevel`이 있으면 그 폴더. 없으면 사용자가 말한 폴더.
3. **Orai 설치**: `mise use github:oXpace/orai`. 막 나온 Release는 mise가 24시간 숨기므로 이전 버전이 설치될 수 있다. 그대로 둔다.
4. **역할 확인**: 사용자가 역할을 정했으면 `--role NAME=PROVIDER`(PROVIDER는 `codex` 또는 `claude`)로 넘긴다. 정하지 않았으면 역할 없이 진행한다. 역할 이름과 구성을 지어내지 않는다.
5. **미리 보기**: `orai setup --dry-run [--role ...]`. 바뀔 파일을 사용자에게 보인다.
6. **실행**: `orai setup [--role ...]`. 터미널이 없으면 묻지 않고 기본값으로 돈다(대화형에서 Enter만 누른 것과 같다). OpenSpec·CodeGraph가 없으면 `mise use -g`로 설치한다.
7. **진단**: `orai doctor`. 출력의 Next steps를 그대로 전한다.

## 멈출 곳

- mise가 없다.
- `orai setup`이 충돌(종료 코드 2)로 끝났다. 출력의 파일 목록을 전하고 고치지 않는다.
- 프로젝트가 git 저장소가 아니고 사용자가 새 저장소를 원하는지 모른다.

## 확인받을 곳

- 사용자 폴더(`~/.claude`, `~/.agents`)의 겹치는 지침을 지우는 일(`orai setup --apply overlap:<경로> --user-scope`).
- 커밋과 push.
- Codex·Claude 설치와 로그인. Orai는 이 둘을 설치하지 않는다.

## 하지 않는 것

- `npm install -g`로 도구를 설치하지 않는다(Node 버전을 바꾸면 사라지고 mise 것을 가린다).
- `mise use --pin`이나 버전 번호를 박지 않는다. 올리기는 `orai upgrade`.
- `orai <역할>`로 역할 세션을 시작하지 않는다. 사람이 자기 터미널에서 연다.
