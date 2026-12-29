# Design

## Context

실제 OpenSpec 2.4.2와 2.5.0을 격리한 HOME에서 실행해 확인했다. 두 버전의 결과가 같다. preset은 2.4.0부터 있다.

| 상황 | OpenSpec의 응답 |
|---|---|
| 같은 동작이 프로젝트와 preset에 있음 | `lifecycle actions --json`이 종료 코드 0, 그 preset에 `error`와 겹친 동작 이름. change의 `instructions`에는 동작이 없다 |
| preset 파일이나 폴더가 없음 | 종료 코드 1, `status`에 메시지와 고치는 법 |
| 없는 schema | `schema which --json`이 종료 코드 1과 쓸 수 있는 이름 |
| 위의 모든 상황에서 `openspec doctor` | 정상 |

## Decisions

- **preset이 동작을 주는지는 `scaffold.Plan` 한 곳에서 정한다.** setup, `--no-tools`, `guidance` 진단이 같은 답을 내야 두 번째 setup이 파일을 바꾸지 않는다.
- **`presets:` 줄이 있을 때만 OpenSpec에 묻는다.** 나머지 프로젝트의 setup과 doctor는 전과 같고 OpenSpec이 없어도 된다.
- **답은 셋이다.** 주면 블록을 걷어내고, 주지 않으면 전처럼 두고, 알 수 없으면(설치 안 됨, 옛 버전, 읽기 실패) 파일을 바꾸지 않고 알린다. 추측으로 넣거나 빼면 동작이 통째로 사라진다.
- **하나만 겹쳐도 블록 전체를 걷어낸다.** 블록에서 일부 동작만 두면 버전마다 내용이 다른 블록이 생긴다. 빠진 동작은 doctor가 preset에 더하라고 알린다.
- **preset 파일은 고치지 않는다.** 여러 프로젝트가 함께 쓰는 남의 파일이다. 템플릿과 비교해 낡았다고 알리기만 한다.
- **`openspec schema`의 결과를 읽지 못하면 not-checked다.** 실험 기능이라 모양이 바뀔 수 있고, 그것은 프로젝트의 문제가 아니다.
- **스킬 폴더는 glob이 아니라 디렉터리 목록으로 찾는다.** 프로젝트 경로에 `[`나 `*`가 있으면 glob이 스킬을 놓쳐 전역 init이 그 스킬을 지운다.

## Risks / Trade-offs

- preset으로 옮긴 뒤 Orai를 올리면 동작이 자동으로 새로워지지 않는다. doctor가 알리고 사용자가 고친다.
- 겹침은 OpenSpec 오류 문구에 든 동작 이름으로 알아낸다. 문구가 바뀌면 알 수 없음이 되어 파일을 바꾸지 않는다.
