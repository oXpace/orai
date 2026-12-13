# Design

## Decisions

- **있으면 두기.** 어느 출처든 PATH에 있으면 설치하지 않는다. 이미 `npm:` backend로 쓰는 사용자(이 맥)의 중복 설치를 피한다. 그림자는 `install.path`가 알린다.
- **OpenSpec 대안.** 2.4.0 Release의 attestation이 npm 태그에 묶여 mise 검증이 실패한다(2.4.1은 통과). 24시간 대기 중에는 2.4.0이 골라질 수 있어, 실패하면 `npm:` backend로 받는다. attestation 검증은 끄지 않는다.
- **되돌리기.** 전역 mise 설정 변경은 백업 실행에 넣지 않고 출력에 `mise unuse -g <spec>`을 적는다. 다른 프로젝트도 쓰는 전역 도구라 `--restore`가 거두면 안 된다.
- **npm -g 사본 정리는 안내만.** 계획의 `internal/migrate` 항목 대신 doctor가 그 Node의 `npm rm -g` 명령을 정확한 경로로 보인다. Node 버전 안을 Orai가 고치지 않는다.
- **이 저장소도 latest.** Go 언어 버전 계약은 `go.mod`의 `go` 지시어가 가진다. 깨짐은 주 1회 예약 CI가 먼저 잡는다.
