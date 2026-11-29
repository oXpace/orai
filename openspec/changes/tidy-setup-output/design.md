# Design

## Decisions

- **색은 관례를 따른다.** 터미널일 때만 쓰고, [NO_COLOR](https://no-color.org)와 `TERM=dumb`에서는 끈다. GitHub CLI와 Cargo도 같은 규칙이다. 역할 실행 안내(`internal/runtime`)가 이미 같은 조건을 쓴다.
- **표시는 doctor와 같다.** ✓ 정상, - 꺼짐·건너뜀(문제 아님), ✗ 실패, ! 확인할 것.
- **내부 명령은 실패 때만 보인다.** 오류 문구에는 이미 명령이 들어 있다. setup의 shelf 단계는 lifecycle 출력을 버리고, 실패하면 실패한 확인과 다음 조치가 단계 줄에 담긴다.
- **설정은 자동으로 고치지 않는다.** OpenSpec 선언과 엔진은 안내만 한다. setup은 기존 `orai.toml`을 고치지 않는다는 계약을 유지한다.
- **빈 흔적은 healthy와 다음 조치다.** 새 상태 값을 만들지 않는다. doctor는 healthy 항목의 다음 조치를 "Optional"에 보여 준다.
