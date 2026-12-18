# Design

- `-`는 `todo --batch -`와 같은 관례다. `workBody`의 `readStdin`이 거짓인 자리(change todo, review 요청)도 `-`를 명시하면 읽는다. 글자 `-`를 보내려면 `--body -`.
- 기본 목록은 `--headers` 경로를 그대로 쓴다. 출력·`--json`·`unanswered:` 줄이 같아 새 형식이 없다. 열린 요청 집계는 `inbox/new`도 세므로 받지 않아도 `unanswered:`가 맞다.
- 시한 지난 follow-up 타이머는 목록(`--headers` 포함)과 `--all`에서 처리한다. 알림을 `inbox/new`에 넣을 뿐 아무것도 받지 않는다. 알림기 없는 `--as user`도 목록만으로 알림을 본다.
- 일괄 받기는 지우지 않고 `--all`로 남긴다. 스크립트가 고를 수 있게 하되 기본은 확인 전 읽음 처리를 하지 않는다.
