# Design

## Context

QMD 2.8.3은(설치본 소스) 묶음 패턴을 `splitGlobMask`(중괄호·대괄호 밖의 쉼표로 나눔)로 나눈 배열을 fast-glob 3.3.3에 넘긴다(설치본 `dist/store.js`). fast-glob은 `!`로 시작하는 항목을 제외 패턴으로 다루고, picomatch 4.0.5가 extglob을 읽는다.

실측(2026-12-01, QMD 2.8.3의 `splitGlobMask`와 fast-glob, 파일 `a.md archive/x/b.md notes/c.md planning/d.md ui/e.md ui/penpot/captures/f.md`):

| 패턴 | 결과 |
|---|---|
| `{*.md,!(archive\|notes)/**/*.md},!ui/penpot/captures/**` | `a.md planning/d.md ui/e.md` |
| `!(archive)/**/*.md` | `notes/c.md planning/d.md ui/e.md ui/penpot/captures/f.md` (루트의 `a.md`는 빠진다) |
| `**/*.md,!notes/**` | `a.md archive/x/b.md planning/d.md ui/e.md ui/penpot/captures/f.md` |

## Decisions

### D1. 부정 조각
경로 조각 하나가 `!(a|b|…)`이면, 그 조각이 대안 가운데 어느 glob에도 맞지 않을 때 맞는다. 대안은 `filepath.Match`로 비교한다. 조각 안의 다른 글자와 섞인 형태(`foo!(a)`)는 D3으로 다룬다.

### D2. 제외 항목
쉼표로 나눈 항목이 `!`로 시작하고 `!(`로 시작하지 않으면 제외 항목이다. 경로가 포함 항목 하나 이상에 맞고 제외 항목 어디에도 맞지 않을 때 대상이다. 포함 항목이 없으면 아무것도 대상이 아니다(fast-glob과 같다).

### D3. 읽지 못하는 문법
`@(`, `+(`, `*(`, `?(`나 D1 밖의 `!(`가 있는 묶음은 내장 검색일 때 `orai doctor`의 `shelf.patterns`가 "QMD와 범위가 다를 수 있다"로 알린다. 상태는 healthy이고 다음 조치는 선택(Optional)에 나온다(doctor에 info 상태가 없다). 그 대안은 지금처럼 `filepath.Match`로 비교한다.

### D4. 대조 테스트
위 실측 표를 고정 fixture로 두고 `Documents()` 결과와 맞춘다. QMD를 테스트에서 실행하지 않는다.

## Open Questions

없음.
