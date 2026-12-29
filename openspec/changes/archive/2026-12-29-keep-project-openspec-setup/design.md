# Design

## Context

실제 OpenSpec 2.4.2와 2.5.0을 격리한 HOME에서 실행해 확인했다.

| 명령 (프로젝트에 고친 스킬이 있을 때) | 프로젝트 스킬 | `openspec/changes` |
|---|---|---|
| `init --tools claude,codex --scope global` | 모두 지움, `skillsScope`도 지움 | 만듦 |
| `init --tools claude,codex --scope project` | 고친 내용을 덮어씀 | 만듦 |
| `init --tools none` | 그대로 | 만듦 |

## Decisions

- **폴더만 필요하면 `--tools none`을 쓴다.** 셋 가운데 프로젝트 스킬을 바꾸지 않는 유일한 명령이다. 사용자 폴더에도 스킬을 깔지 않는다.
- **어느 도구의 스킬이든 있으면 전역 init을 막는다.** 전역 init은 `--tools`로 고른 도구만이 아니라 프로젝트에 설정된 모든 도구의 스킬을 지운다. `.*/skills/openspec*`를 이름으로 본다(`.claude`의 것은 `.agents`로 가는 링크다).
- **doctor는 Claude Code나 Codex가 읽는 스킬이 있어야 healthy다.** 프로젝트에 두기로 했는데 둘 다 없으면 `orai setup`으로는 풀리지 않으므로 `openspec init --tools claude,codex --scope project`를 알린다. 저장소에 무엇을 넣을지는 프로젝트가 정하므로 Orai가 실행하지 않는다.
- **YAML을 파싱하지 않는다.** `skillsScope`는 최상위 한 줄로 본다. 의존성을 늘리지 않는다.
- **블록 안의 남의 키는 `lifecycle`이 아닌 최상위 키다.** 예전 블록과 본문이 달라도 판정이 같다. 바로 위의 주석은 키와 함께 옮긴다.
- **블록 뒤로 옮긴다.** 앞으로 옮기면 `lifecycle`이 여전히 마지막 키라 다음 설정이 또 블록 안에 들어간다.

## Risks / Trade-offs

- `openspec init`은 프로젝트에 있는 스킬 구성에 맞춰 사용자의 OpenSpec profile(`~/.config/openspec/config.json`)을 바꿀 수 있다. `--tools none`도 같다. OpenSpec의 동작이라 막지 않고 운영 안내에 적는다.
