# Design

## Decisions

- **경고만 한다.** Docker Compose는 파일에서 빠진 서비스의 컨테이너를 orphan으로 경고하고 `--remove-orphans`를 줄 때만 지운다. Orai는 지우는 명령을 0.8의 `add-role-migration`에 둔다.
- **degraded로 둔다.** 받지 않은 메시지가 묻히지 않게 "Next steps"에 나오게 한다. 정리하면 항목이 사라진다.
- **지침은 기본 위치만 본다.** `.agents/roles/`의 `.md` 가운데 어떤 역할의 `guide`도 아닌 것. 다른 위치의 파일은 프로젝트 문서일 수 있다.
- **사용자 메일함은 흔적이 아니다.** `user`는 항상 선언된 handle이다.
