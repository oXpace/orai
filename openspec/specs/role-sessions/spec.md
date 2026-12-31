# role-sessions Specification

## Purpose

`orai <역할>`(= `orai run <역할>`)로 Codex·Claude Code를 역할 세션으로 실행할 때, 그 역할의 대화를 정확히 이어 가고 신원이 다른 실행에 덮어쓰이지 않게 한다.

## Requirements

### Requirement: 저장된 세션은 정확한 ID로만 재개한다
역할에 저장된 세션이 있으면 Orai는 캡처한 세션 ID로 재개해야 한다(SHALL). provider, 작업 폴더, 기록된 transcript 파일이 모두 일치할 때만 재개하고, 하나라도 다르면 시작을 거부해야 한다(MUST). "가장 최근 대화"를 추측하거나 provider의 writer lock을 지워 복구하지 않는다. Codex 재개에는 `--add-dir`를 넘기지 않아야 한다(MUST). 새 대화에 넘긴 프로젝트 폴더는 Codex가 저장했다가 재개 때 되살린다.

#### Scenario: 저장된 ID로 재개한다
- **GIVEN** 세션 ID와 transcript가 기록된 역할
- **WHEN** `orai run <역할>`을 실행한다
- **THEN** provider 인자에 그 ID의 재개(Codex `resume <ID>`, Claude `--resume <ID>`)가 들어간다

#### Scenario: Codex 재개에는 `--add-dir`가 없다
- **GIVEN** 세션 ID가 기록된 Codex 역할
- **WHEN** `orai run <역할>`을 실행한다
- **THEN** provider 인자에 `resume <ID>`가 있고 `--add-dir`는 없다
- **AND** 새 대화로 시작한 Codex 역할의 인자에는 `--add-dir <프로젝트 폴더>`가 있다

#### Scenario: transcript가 기록과 다르다
- **GIVEN** 기록된 transcript 파일이 없거나 다른 파일이다
- **WHEN** `orai run <역할>`을 실행한다
- **THEN** provider를 실행하지 않고 오류로 끝나며 `--fresh`를 안내한다

### Requirement: 새 대화는 --fresh로만 시작한다
저장된 세션이 있는 역할을 `orai run`으로 실행할 때 새 대화는 `--fresh`를 줄 때만 시작해야 한다(SHALL). 실행 중인 역할 세션 안의 clear로 바뀐 대화는 신원 캡처 요구에 따라 이어받는다. 두 경우 모두 이전 상태는 지우지 않고 `history/`로 옮긴다.

#### Scenario: --fresh로 다시 시작한다
- **GIVEN** 저장된 세션이 있는 역할
- **WHEN** `orai run <역할> --fresh`를 실행한다
- **THEN** 새 세션이 시작되고 이전 상태 파일이 `history/`에 남는다

#### Scenario: clear한 뒤 다시 실행한다
- **GIVEN** clear로 바뀐 세션 ID와 transcript가 캡처된 뒤 종료한 역할
- **WHEN** `--fresh` 없이 `orai run <역할>`을 실행한다
- **THEN** clear 뒤의 ID로 재개하고 clear 전 상태는 `history/`에 남아 있다

### Requirement: 신원은 같은 실행의 nonce로만 캡처한다
SessionStart hook이 보낸 세션 신원은 환경의 run nonce가 상태 파일의 nonce와 같을 때만 기록해야 한다(SHALL). 신원을 처음 기록하거나 바꿀 때는 hook의 작업 폴더가 역할 작업 폴더 안(하위 폴더 포함)이어야 한다(MUST). 이미 기록된 ID와 같은 ID로 온 hook(compact, resume)은 세션이 다른 폴더로 옮겼어도 받아 역할 문맥을 다시 넣어야 한다(SHALL) 이때 이미 기록된 transcript는 바꾸지 않는다. 서브에이전트 안에서 온 hook(입력에 `agent_id`가 있다)은 신원을 기록하지 않고 문맥도 내지 않은 채 성공해야 한다(SHALL). 이미 기록된 ID와 다른 ID는 hook의 source가 `clear`이고, transcript 경로가 있을 때만 받아 ID와 transcript를 함께 교체해야 한다(SHALL). 그 밖의 경우는 기록하지 않고 거부해야 한다(MUST). 멈춘 실행으로의 캡처도 거부한다.

#### Scenario: 이전 실행이 남긴 hook
- **GIVEN** 상태 파일의 nonce와 다른 nonce를 가진 hook 입력
- **WHEN** `_capture`가 실행된다
- **THEN** 신원이 기록되지 않고 기존 신원이 그대로다

#### Scenario: 다른 폴더에서 온 hook
- **GIVEN** 세션 ID가 아직 기록되지 않았고, nonce는 같지만 cwd가 역할 작업 폴더 밖이다
- **WHEN** `_capture`가 실행된다
- **THEN** 캡처가 거부된다

#### Scenario: 폴더를 옮긴 뒤 compact한다
- **GIVEN** 신원 캡처가 끝났고 세션이 역할 작업 폴더 밖으로 `cd`했다
- **WHEN** 같은 nonce, 기록된 ID, source `compact`나 `resume`, 다른 cwd로 `_capture`가 실행된다
- **THEN** 기록된 ID가 유지되고 hook의 추가 문맥에 역할 문맥이 있다

#### Scenario: 기록된 ID와 다른 ID
- **GIVEN** 이미 세션 ID가 기록된 실행
- **WHEN** `clear`가 아닌 source와 다른 세션 ID로 `_capture`가 실행된다
- **THEN** 캡처가 거부되고 기록된 ID가 유지된다

#### Scenario: 같은 실행에서 clear한다
- **GIVEN** 신원 캡처가 끝난 실행
- **WHEN** 같은 nonce와 cwd, source `clear`, 새 ID와 transcript 경로로 `_capture`가 실행된다
- **THEN** ID와 transcript가 함께 바뀌고 이전 상태가 `history/`에 남으며 이후 Codex 알림은 새 ID로 간다

#### Scenario: 시작 hook보다 빠른 clear
- **GIVEN** ID가 정해진 채 시작했지만 이번 실행의 첫 캡처가 끝나지 않았다
- **WHEN** 같은 nonce와 cwd, source `clear`, 다른 세션 ID와 transcript 경로로 `_capture`가 실행된다
- **THEN** 새 신원으로 교체되고 캡처가 끝난다

#### Scenario: transcript 경로가 없는 clear
- **GIVEN** 신원 캡처가 끝난 실행
- **WHEN** transcript 경로가 빈 clear hook이 다른 ID로 온다
- **THEN** 캡처가 거부되고 기존 ID와 transcript가 유지된다

#### Scenario: 서브에이전트에서 온 hook
- **GIVEN** 신원 캡처가 끝난 실행
- **WHEN** 같은 nonce로 `agent_id`가 있고 cwd나 세션 ID가 다른 `_capture`가 실행된다
- **THEN** 오류 없이 끝나고 상태가 그대로이며 추가 문맥을 내지 않는다

#### Scenario: 하위 폴더에서 clear한다
- **GIVEN** 신원 캡처가 끝났고 세션이 역할 작업 폴더의 하위 폴더로 `cd`했다
- **WHEN** 같은 nonce, source `clear`, 새 ID와 transcript 경로, 그 하위 폴더 cwd로 `_capture`가 실행된다
- **THEN** ID와 transcript가 함께 바뀌고 추가 문맥에 clear 뒤 역할 문맥이 있다

#### Scenario: 작업 폴더 밖에서 clear한다
- **GIVEN** 신원 캡처가 끝났고 세션이 역할 작업 폴더의 형제 폴더로 `cd`했다
- **WHEN** 같은 nonce, source `clear`, 새 ID와 transcript 경로, 그 폴더 cwd로 `_capture`가 실행된다
- **THEN** 캡처가 거부되고 기록된 ID가 유지된다

### Requirement: 한 역할은 한 번에 하나만 실행된다
같은 프로젝트의 같은 역할이 이미 실행 중이면 두 번째 실행을 거부해야 한다(MUST). 다른 프로젝트의 같은 이름 역할은 막지 않는다.

#### Scenario: 같은 역할을 두 번 실행한다
- **GIVEN** `orai run lead`가 실행 중이다
- **WHEN** 같은 프로젝트에서 다시 `orai run lead`를 실행한다
- **THEN** "already running" 오류로 거부된다

### Requirement: 역할 세션의 환경은 그 역할에 고정된다
역할 세션의 자식 환경에서 Orai는 호출 셸의 `AM_*`, `AMQ_GLOBAL_ROOT`, `ORAI_*`를 지우고 그 역할의 `ORAI_ROLE`, `ORAI_PROJECT`, `ORAI_SESSION`, `ORAI_RUN_NONCE`, `ORAI_MAIL_ROOT`와 AMQ 호환 `AM_ROOT`, `AM_ME`, `AM_SESSION`을 설정해야 한다(SHALL). provider는 프로세스 인자로만 설정하고 전역 설정 파일을 바꾸지 않는다.

#### Scenario: 다른 역할의 환경에서 실행한다
- **GIVEN** 호출 셸에 다른 역할의 `AM_ME`와 `ORAI_ROLE`이 있다
- **WHEN** `orai run lead`를 실행한다
- **THEN** 자식 환경의 `AM_ME`와 `ORAI_ROLE`은 `lead`다

### Requirement: clear 뒤에는 역할 문맥을 다시 안내한다
clear로 신원을 교체한 hook은 새로 연 세션과 같은 문구(역할, 프로젝트 폴더, 역할 지침 경로, 받은편지함 줄, 스킬의 "세션 시작" 안내)를 넣어야 한다(SHALL). 지침 본문과 메시지 본문은 담지 않고(MUST NOT), 하던 작업을 이어가라고 안내하지 않는다(MUST NOT).

#### Scenario: clear 뒤 첫 응답 전
- **WHEN** clear로 신원이 교체된다
- **THEN** hook의 추가 문맥에 역할 지침 경로, 받은편지함 줄, 스킬의 "세션 시작" 안내가 있고 "하던 작업을 이어간다"가 없다

### Requirement: 실행 안내는 세 줄로 요약한다
역할을 시작할 때 Orai는 stderr에 프로젝트·역할·대화(새 대화 또는 이어서와 ID 앞 8자), provider·모델·effort, 작업 폴더·새 메시지 수를 세 줄로 내야 한다(SHALL). 검색 엔진과 hook 설명은 내지 않는다.

#### Scenario: 저장된 대화로 시작한다
- **GIVEN** 모델, effort, 별도 작업 폴더가 있고 새 메시지가 2개인 Claude 역할 staff와 저장된 세션
- **WHEN** `orai staff`를 실행한다
- **THEN** `● <프로젝트> › staff  이어서 <ID 8자>`, `Claude · <모델> · <effort>`, `<폴더> · 새 메시지 2` 세 줄이 나온다

#### Scenario: 선택 값이 없다
- **GIVEN** 모델과 effort가 없고 작업 폴더가 `.`인, 저장된 세션 없는 역할
- **WHEN** 역할을 시작한다
- **THEN** `새 대화`, `기본 모델`, `프로젝트 폴더`로 표시되고 effort 칸은 없다

#### Scenario: 메일함을 읽지 못한다
- **GIVEN** 새 메시지 수를 읽는 데 실패한다
- **WHEN** 역할을 시작한다
- **THEN** 0으로 표시하지 않고 `새 메시지 확인 실패`로 표시한다

#### Scenario: 메일함을 더한다
- **GIVEN** 설정에 있으나 메일함이 없는 역할 qa
- **WHEN** 다른 역할을 시작한다
- **THEN** 세 줄 뒤에 `메일함 추가: qa`가 나오고 절대 경로는 나오지 않는다

#### Scenario: dry-run
- **WHEN** `orai run <역할> --dry-run`을 실행한다
- **THEN** stdout의 JSON만 나오고 실행 안내는 나오지 않는다

### Requirement: 종료 안내는 다음 행동을 알린다
provider가 끝나면 Orai는 저장된 상태와 작업 폴더를 다음 실행과 같은 기준으로 판정해, 이어갈 수 있으면 실행 명령을, 대화를 이어갈 수 없으면 `--fresh` 명령을, 실행 자체가 막히면 `orai doctor`를 알려야 한다(SHALL). hook 승인 안내는 이번 실행의 캡처가 없고 provider가 정상 종료한 Codex 역할에만 붙인다. 경고는 실제로 생긴 문제만 한 줄로 낸다.

#### Scenario: 이어갈 수 있다
- **GIVEN** 다음 실행의 재개 판정을 통과하는 상태
- **WHEN** provider가 끝난다
- **THEN** `○ <프로젝트> › <역할> 종료 · 이어가기: orai <역할>`이 나온다

#### Scenario: Codex 대화를 이어갈 수 없다
- **GIVEN** 세션 신원이 캡처되지 않은 새 Codex 대화
- **WHEN** provider가 끝난다
- **THEN** `! 이어갈 수 없음 → orai <역할> --fresh 후 hook 승인`이 나온다

#### Scenario: 캡처는 됐지만 transcript가 없다
- **GIVEN** 이번 실행에서 캡처된 Codex 신원의 transcript 파일이 없다 (예: clear 직후 종료)
- **WHEN** provider가 끝난다
- **THEN** `! 이어갈 수 없음 → orai <역할> --fresh`가 나오고 hook 안내는 나오지 않는다

#### Scenario: provider가 오류로 끝난다
- **GIVEN** 캡처 전에 0이 아닌 코드로 끝난 Codex 역할
- **WHEN** 종료 안내를 낸다
- **THEN** 원인을 hook으로 단정하지 않고 hook 안내를 내지 않는다

#### Scenario: 다음 실행이 막힌다
- **GIVEN** 세션 중에 작업 폴더가 없어졌거나, 선언한 브랜치와 달라졌거나, 상태 파일을 읽지 못한다
- **WHEN** provider가 끝난다
- **THEN** `! 다시 실행할 수 없음 → orai doctor`가 나오고 `--fresh`나 이어가기는 나오지 않는다

#### Scenario: Claude 대화를 이어갈 수 없다
- **GIVEN** 재개 판정을 통과하지 못하는 Claude 상태
- **WHEN** provider가 끝난다
- **THEN** `! 이어갈 수 없음 → orai <역할> --fresh`가 나오고 Codex 안내는 나오지 않는다

#### Scenario: 재개한 Codex에서 hook이 실행되지 않았다
- **GIVEN** 재개할 수 있지만 이번 실행의 캡처가 없는 Codex 역할
- **WHEN** provider가 끝난다
- **THEN** `! 이번엔 알림 꺼짐 → 다음 실행에서 hook 승인`이 나온다

#### Scenario: 재개한 Claude에서 캡처가 없다
- **GIVEN** 재개할 수 있지만 이번 실행의 캡처가 없는 Claude 역할
- **WHEN** provider가 끝난다
- **THEN** 알림이 꺼졌다는 경고는 나오지 않는다

### Requirement: 실행 안내는 터미널과 quiet를 따른다
Orai는 안내를 내는 스트림(실행 안내는 stderr, 항목표는 stdout)이 터미널이고 `NO_COLOR`가 비어 있으며 `TERM`이 `dumb`이 아닐 때만 색을 써야 한다(SHALL). `orai run`과 단축형의 `--quiet`, `-q`는 경고와 오류만 남긴다.

#### Scenario: 색을 쓰지 않는다
- **GIVEN** 출력 스트림이 터미널이 아니거나, `NO_COLOR`가 있거나, `TERM=dumb`이다
- **WHEN** 실행 안내를 낸다
- **THEN** ANSI 이스케이프가 없다

#### Scenario: quiet와 도움말을 같이 준다
- **WHEN** `orai <역할> --fresh -q --help`를 실행한다
- **THEN** 도움말만 나오고 provider를 실행하거나 상태를 바꾸지 않는다

#### Scenario: quiet로 실행한다
- **WHEN** `orai <역할> --quiet`로 실행한다
- **THEN** 시작·종료 안내는 없고, 문제가 있으면 경고 한 줄은 나온다

### Requirement: 역할 상태는 항목표로 보여 준다
`orai status <역할>`은 상태·실행·대화·폴더·알림·메일을 항목표로 내야 한다(SHALL). 인자 없는 `orai status`는 역할마다 같은 항목표를 내고, `--json`이면 역할마다의 JSON을 내야 한다(MUST). 값과 판정은 JSON과 같되 전달 오류는 이번 실행의 것만 보여야 한다. 검색 엔진은 표시하지 않는다.

#### Scenario: 실행 중인 역할
- **GIVEN** 알림이 준비된 실행 중인 역할과 새 메시지 2개
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** `실행 중`, provider·모델·effort, 세션 ID 앞 8자, 작업 폴더, `준비됨`, `새 메시지 2`가 항목마다 한 줄로 나온다

#### Scenario: 멈춘 역할
- **GIVEN** 이어갈 수 있는 멈춘 역할
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 상태에 `멈춤 · 이어가기: orai <역할>`이 나오고 알림은 `-`로 나온다. Codex 역할에 hook 실행 기록이 있으면 알림은 `마지막 hook 실행 <경과> 전 (신뢰 상태: orai doctor)`이다

#### Scenario: 이어갈 수 없는 멈춘 역할
- **GIVEN** 재개 판정이나 작업 폴더 검사를 통과하지 못하는 멈춘 역할
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 이어가기 대신 종료 안내와 같은 다음 행동이 나온다

#### Scenario: 실행한 적 없는 역할
- **GIVEN** 저장된 상태가 없고 실행할 수 있는 역할
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** `멈춤 · 시작: orai <역할>`과 빈 대화(`-`)가 나온다

#### Scenario: 알림 문제
- **GIVEN** 실행 중이지만 알림이 준비되지 않았거나 마지막 전달 오류가 있다
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 알림 항목에 확인된 상태나 오류가 나오고 `준비됨`으로 표시하지 않는다

#### Scenario: 이전 실행이 남긴 전달 오류
- **GIVEN** 실행 중인 역할과 이전 실행의 nonce로 기록된 전달 오류
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 그 오류를 보이지 않고 알림은 `준비 안 됨`으로 나온다

#### Scenario: 없는 역할
- **WHEN** 설정에 없는 이름으로 `orai status <이름>`을 실행한다
- **THEN** 설정된 역할 목록과 함께 종료 코드 2로 끝난다

#### Scenario: 인자 없는 status
- **WHEN** `orai status`를 실행한다
- **THEN** 역할마다 항목표가 나온다

#### Scenario: 인자 없는 status의 JSON
- **WHEN** `orai status --json`을 실행한다
- **THEN** 이전과 같은 JSON이 나온다

### Requirement: 선언에서 빠진 역할의 흔적을 알린다
`orai doctor`는 `orai.toml`에 없는 역할의 메일함, 저장된 대화, `.agents/roles/`의 지침이 남아 있으면 `roles.leftover`로 알려야 한다(SHALL). 받지 않은 메시지, 따로 둔 메시지, 저장된 대화가 있으면 degraded이고, 없으면 healthy다. 메일함에는 받지 않은 메시지 수와 그 폴더를 적고, 다음 조치에는 지울 경로를 담은 `rm -r` 명령을 적는다. doctor는 아무것도 지우지 않아야 한다(MUST).

#### Scenario: 선언에서 빠진 역할의 흔적
- **GIVEN** 지운 역할 `old`의 메일함에 받지 않은 메시지 1건, 저장된 대화, 지침이 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `roles.leftover`가 degraded이고 `old`, `1 unread`, `inbox/new` 폴더, 지침 경로가 나온다
- **AND** 파일은 그대로다

#### Scenario: 빈 흔적은 정보로 알린다
- **GIVEN** 지운 역할의 메일함이 비어 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `roles.leftover`가 healthy이고 다음 조치에 `rm -r`과 그 경로가 나온다

#### Scenario: 흔적이 없다
- **GIVEN** 선언한 역할의 메일함만 있다
- **WHEN** `orai doctor`를 실행한다
- **THEN** `roles.leftover` 항목이 없다

### Requirement: 재개 문맥은 받지 않은 메시지 수를 알린다
compact 뒤 SessionStart hook이 넣는 역할 문맥의 받은편지함 줄은 받지 않은 메시지가 있으면 그 수를 알려야 한다(SHALL). 메시지를 받지 않아야 한다(MUST).

#### Scenario: 받지 않은 메시지가 있는 재개
- **GIVEN** 역할의 받은편지함에 받지 않은 메시지가 두 개 있다
- **WHEN** compact 문맥을 만든다
- **THEN** 문맥에 `받은편지함: 새 메시지 2`가 있고 두 메시지는 그대로 남는다

### Requirement: 실행 때 낡은 지침을 알린다
`orai <역할>`은 생성한 지침(AGENTS.md 블록, 스킬, 역할 지침 블록)이 이 Orai 버전이 쓸 내용과 다르면 시작 안내에 `orai setup`을 안내하는 경고 한 줄을 내야 한다(SHALL). `--quiet`여도 경고는 낸다. 지침을 고치지 않아야 한다(MUST).

#### Scenario: 낡은 지침으로 실행
- **GIVEN** 생성된 스킬 파일이 없다
- **WHEN** `orai lead -q`를 실행한다
- **THEN** 경고 줄에 `orai setup`이 있고 스킬은 여전히 없다

### Requirement: hook 명령은 버전과 프로젝트에 묶이지 않는다
Orai가 provider에 넘기는 SessionStart hook 명령은 실행 파일 경로, 버전, 프로젝트 경로를 담지 않는 고정 문자열이어야 하고, PATH의 `orai`가 없으면 아무것도 하지 않고 성공해야 한다(SHALL). `_capture`는 프로젝트를 역할 세션 환경의 `ORAI_PROJECT`로 정해야 한다(MUST). 역할을 시작할 때 자식 환경의 PATH에서 `orai`를 찾지 못하면 시작하지 않아야 한다(MUST).

#### Scenario: 두 프로젝트의 hook
- **GIVEN** 서로 다른 프로젝트 두 개의 Codex 역할
- **WHEN** 각각 `orai <역할> --dry-run`을 실행한다
- **THEN** 두 provider 명령의 SessionStart hook 명령이 같다

#### Scenario: 폴더를 옮긴 세션의 hook
- **GIVEN** 역할 세션 환경(`ORAI_PROJECT`, nonce)에서 cwd가 프로젝트 밖이다
- **WHEN** hook 명령이 실행된다
- **THEN** `ORAI_PROJECT`의 프로젝트에서 신원 캡처 규칙대로 처리된다

#### Scenario: 업그레이드 중 실행 파일이 없다
- **GIVEN** PATH에 `orai`가 없다
- **WHEN** hook 명령이 실행된다
- **THEN** 출력 없이 종료 코드 0으로 끝난다

#### Scenario: PATH에 orai가 없는 실행
- **GIVEN** 자식 환경의 PATH에서 `orai`를 찾을 수 없다
- **WHEN** `orai <역할>`을 실행한다
- **THEN** provider를 시작하지 않고 PATH를 고치라고 알린다

### Requirement: 알렸지만 받지 않은 메시지와 대기 채널을 보인다
`orai status`는 실행 중인 역할의 알림 항목에 알렸지만 받지 않은 메시지 수와 가장 오래된 알림의 경과 시간, 같은 역할의 대기 채널을 보여야 한다(SHALL). 대기 채널이 살아 있으면 알림을 `준비됨`으로 표시하지 않고 JSON의 `delivery_ready`도 false여야 한다(MUST). `--json`은 기존 필드의 이름을 바꾸지 않고 이 값들을 필드로 더한다. `orai doctor`는 알린 지 10분이 지나도록 받지 않은 메시지가 있거나 대기 채널이 살아 있는 역할을 degraded로 보고하고 다음 조치를 적어야 한다(SHALL).

#### Scenario: 알렸지만 받지 않았다
- **GIVEN** 실행 중인 역할에 12분 전에 알린, 받지 않은 메시지 2개가 있다
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 알림 항목에 `알렸지만 받지 않음 2건`과 가장 오래된 것이 12분 전이라는 표시가 있다

#### Scenario: 같은 역할의 채널이 둘이다
- **GIVEN** 알림을 맡은 채널과 살아 있는 대기 채널이 있는 Claude 역할
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 알림 항목에 대기 채널 수와 pid가 나오고 `준비됨`으로 표시하지 않으며, `--json`의 `delivery_ready`는 false다

#### Scenario: doctor의 오래된 알림
- **GIVEN** 알린 지 10분이 지난, 받지 않은 메시지가 있는 실행 중인 역할
- **WHEN** `orai doctor`를 실행한다
- **THEN** `role.<역할>`이 degraded이고 다음 조치에 그 역할 터미널의 진행 중인 턴·대화상자 확인과 `orai inbox`가 있다

#### Scenario: status JSON의 호환
- **WHEN** `orai status --json`을 실행한다
- **THEN** 기존 필드의 이름은 그대로이고, 대기 채널이 없으면 기존 필드의 값도 이전과 같으며, 알림 기록과 대기 채널 필드가 더해진다

### Requirement: 일시정지한 역할을 실행 중으로 보이지 않는다
실행 중인 역할의 세션 프로세스가 멈춰 있으면(Ctrl+Z, 프로세스 상태 T) `orai status`는 상태를 `일시정지`로, 알림을 받지 못함으로 보여야 하고 `--json`에 `suspended: true`와 `delivery_ready: false`를 넣어야 한다(SHALL). `orai doctor`는 그 역할을 degraded로 알리고 그 터미널에서 `fg`로 되살리라는 다음 단계를 내야 한다(MUST). 프로세스 상태를 알 수 없으면 멈춘 것으로 보지 않는다.

#### Scenario: Ctrl+Z로 멈춘 역할
- **GIVEN** 실행 중이고 알림이 준비된 역할의 세션 프로세스가 멈춰 있다
- **WHEN** `orai status <역할>`과 `orai doctor`를 실행한다
- **THEN** 상태에 `일시정지`와 `fg`가 나오고 `준비됨`은 나오지 않으며, JSON은 `suspended: true`, doctor는 degraded다

#### Scenario: 되살린 역할
- **GIVEN** 같은 역할을 `fg`로 되살렸다
- **WHEN** `orai status --json`을 실행한다
- **THEN** `suspended`가 없고 알림 준비 판정은 이전과 같다

### Requirement: hook 실행을 실행과 따로 기록한다
SessionStart hook이 역할을 캡처하면 그 시각과 처리한 orai 버전을 역할별 기록(`.orai/roles/<역할>.hook.json`)에 남겨야 한다(SHALL). 신원 기록을 거부하면 거부한 시각과 까닭을 같은 기록에 남기고, 다음 캡처가 그것을 지워야 한다(SHALL). 이 기록은 새 실행과 `--fresh`에 지워지지 않는다. `orai status`는 멈춘 Codex 역할에 마지막 hook 실행 시각을 보인다.

#### Scenario: 캡처한 뒤 멈춘 Codex 역할
- **GIVEN** Codex 역할 lead의 hook이 2시간 전에 캡처했고 지금은 멈춰 있다
- **WHEN** `orai status lead`
- **THEN** 알림 칸에 `마지막 hook 실행 2시간 전 (신뢰 상태: orai doctor)`가 보인다

#### Scenario: hook이 신원 기록을 거부했다
- **GIVEN** 실행 중인 역할에 다른 실행의 nonce를 가진 SessionStart hook이 돌았다
- **WHEN** hook이 신원 기록을 거부한다
- **THEN** hook은 실패로 끝나고, 거부한 시각과 까닭이 역할별 hook 기록에 남는다

### Requirement: Codex hook 신뢰 상태를 진단한다
`orai doctor`는 이 컴퓨터에서 실행한 Codex 역할이 있으면 Codex app-server의 `hooks/list`로 Orai hook(SessionStart, Interrupt, Stop)의 신뢰 상태를 물어 `hook.codex`로 보여야 한다(SHALL). 판정은 Orai hook 명령과 같은 항목만 본다. 모두 trusted·managed면 healthy, 하나라도 untrusted·modified면 degraded와 "다음에 Codex 역할을 열 때 `/hooks`에서 신뢰"를 다음 단계로 보인다. SessionStart와 Interrupt·Stop은 영향이 다르므로 어느 쪽인지 알려야 한다(SHALL). 묻지 못하거나 답을 읽지 못하면 신뢰됨으로 보이지 않고 알 수 없다고(unknown) 기록된 마지막 hook 실행 시각을 보여야 한다(MUST).

#### Scenario: 신뢰가 필요하다
- **GIVEN** Codex가 Orai hook을 modified로 답한다
- **WHEN** `orai doctor`
- **THEN** `hook.codex`는 degraded이고 다음 단계에 `/hooks`가 있다

#### Scenario: 묻지 못했다
- **GIVEN** app-server가 5초 안에 답하지 않는다
- **WHEN** `orai doctor`
- **THEN** `hook.codex`는 not-checked "unknown"이고 마지막 hook 실행 시각을 함께 보인다

#### Scenario: 실행한 Codex 역할이 없다
- **GIVEN** Codex 역할을 선언만 하고 이 컴퓨터에서 실행하지 않았다
- **WHEN** `orai doctor`
- **THEN** app-server를 띄우지 않고 `hook.codex`는 not-checked다

#### Scenario: 사람의 다른 hook
- **GIVEN** 같은 폴더에 신뢰하지 않은 사람의 SessionStart hook이 있고 Orai hook은 trusted다
- **WHEN** 신뢰 상태를 판정한다
- **THEN** 결과는 trusted다

#### Scenario: 끊긴 턴 hook만 신뢰하지 않았다
- **GIVEN** SessionStart는 trusted이고 Interrupt나 Stop은 untrusted다
- **WHEN** `orai doctor`
- **THEN** `hook.codex`는 degraded이고 끊긴 Codex 턴을 보일 수 없다는 것과 `/hooks`를 알린다

#### Scenario: 아직 쓰지 않은 hook
- **GIVEN** Orai를 올린 뒤 Codex 역할을 열지 않아 설정 파일에 Interrupt·Stop이 없다
- **WHEN** `orai doctor`
- **THEN** `hook.codex`는 degraded이고 Codex 역할을 다시 열라고 안내한다

### Requirement: 역할 지침 사본이 추적 브랜치와 다르면 알린다
`orai doctor`는 역할 지침 파일을 추적 브랜치(`@{u}`)의 같은 경로와 마지막 fetch 기준으로 비교해, 추적 브랜치가 바뀐 경우(뒤처짐), 작업 파일이 HEAD와 다른 경우(커밋하지 않은 수정), HEAD가 공통 조상과 다른 경우(올리지 않은 커밋)를 구분해 보이고 각각 `git pull`, `git commit`, `git push`를 안내해야 한다(SHALL). 커밋하지 않은 차이가 Orai 블록 안뿐이면 healthy로 두고 커밋할 파일만 안내해야 한다(MUST). 그 밖에 뒤처지거나 수정이 있으면 `orai status`의 `지침` 칸과 SessionStart 안내(재개·clear 문맥)에 한 줄을 보인다. fetch·pull은 하지 않는다. 비교할 수 없으면(저장소 아님, 추적 브랜치 없음, git이 추적하지 않는 파일) 최신으로 보이지 않아야 한다(MUST): doctor는 비교하지 못했다고 보이고, status와 세션 안내에는 아무것도 붙이지 않는다.

#### Scenario: worktree에서 고쳐 올렸다
- **GIVEN** 역할 지침을 다른 체크아웃에서 고쳐 추적 브랜치에 올렸고, 프로젝트 폴더는 fetch만 했다
- **WHEN** `orai doctor`, `orai status <역할>`, 역할 세션 재개
- **THEN** doctor는 degraded "is behind origin/trunk (as of the last fetch)"와 `git pull` 안내를, status는 `지침` 칸 "origin/trunk보다 뒤처짐 (마지막 fetch 기준)"을, 세션 문맥은 같은 한 줄을 보인다

#### Scenario: 프로젝트 폴더를 갱신했다
- **WHEN** 프로젝트 폴더를 추적 브랜치로 갱신한 뒤 다시 본다
- **THEN** 표시가 사라진다

#### Scenario: 프로젝트 폴더에서 고쳤다
- **GIVEN** 프로젝트 폴더의 지침을 고치고 커밋하지 않았다
- **WHEN** `orai doctor`
- **THEN** degraded "has uncommitted changes"와 `git commit` 안내를 보이고 뒤처짐으로 보이지 않는다
- **AND** 커밋한 뒤에는 "has commits not pushed to origin/trunk"와 `git push` 안내를 보인다

#### Scenario: setup이 Orai 블록만 고쳤다
- **GIVEN** `orai setup`이 지침의 Orai 블록을 갱신했고 블록 밖은 그대로다
- **WHEN** `orai doctor`와 역할 세션 재개
- **THEN** doctor는 healthy와 그 파일을 커밋하라는 안내를 보이고 push를 말하지 않으며, 세션 문맥에는 지침 줄이 없다

#### Scenario: 비교할 수 없다
- **GIVEN** 프로젝트가 git 저장소가 아니다
- **WHEN** `orai doctor`와 역할 세션 재개
- **THEN** doctor는 not-checked(was not compared)이고, 세션 문맥에는 지침 줄이 없다

### Requirement: 역할은 다음 세션에 인계를 남긴다
역할 세션의 `orai handoff [--work <이름>] <본문>`은 자기 메일함에 kind `status`, label `handoff`, thread `handoff/<역할>` 또는 `handoff/<역할>/<이름>`인 메시지를 자기에게 보내야 하고, 같은 thread의 이전 인계가 있으면 refs로 가리켜야 한다(SHALL). 알림과 대기 메시지를 만들지 않아야 하고, 다른 메시지의 수신 여부나 요청 상태를 바꾸지 않아야 한다(MUST). `orai handoff --close`는 label `handoff-closed`를 더한 메시지로 그 작업의 인계를 끝내야 한다(SHALL). 빈 본문과 16 KiB를 넘는 본문은 거부한다.

#### Scenario: 인계 남기기와 갱신
- **GIVEN** 역할 dev
- **WHEN** `orai handoff --work save '목표: 저장 확인'`을 실행한 뒤 같은 작업으로 다시 실행한다
- **THEN** 두 메시지가 dev의 메일함에 받은 것으로 있고, 둘째가 첫째를 refs로 가리키며, `orai inbox`에 대기 메시지가 없다

#### Scenario: 인계 끝내기
- **GIVEN** 작업 save의 인계가 있다
- **WHEN** `orai handoff --close --work save`를 실행한다
- **THEN** `orai handoff --show --work save`는 끝난 인계라고 알리고, 새 세션 문맥에 그 인계가 나오지 않는다

### Requirement: Codex 역할 설정은 프로젝트 설정 파일로 넣는다
Codex 역할을 실행할 때 Orai는 deprecated 옵션(`-c`, `--config`)을 쓰지 않아야 한다(MUST). SessionStart hook은 main checkout의 `.codex/config.toml`에 이름 `Orai session context`(`statusMessage`)로, Interrupt·Stop hook은 `Orai turn record`로, 역할의 추론 강도와 주입하는 MCP 서버는 역할 작업 폴더의 `.codex/config.toml`에 Orai 표식 블록으로 써야 한다(SHALL). 블록 밖의 줄은 바꾸지 않아야 하고(MUST), 파일이 이미 정한 같은 키는 그대로 두고 경고한다. 저장소가 추적하는 파일이나 합치면 TOML로 읽히지 않는 파일은 쓰지 않고 실행을 멈춘다. 추적하지 않는 파일은 git 상태에 나타나지 않게 한다. `--dry-run`은 파일을 쓰지 않는다.

#### Scenario: worktree의 Codex 역할
- **GIVEN** Codex 역할의 작업 폴더가 linked worktree이고 추론 강도와 codegraph MCP가 있다
- **WHEN** 역할을 실행한다
- **THEN** 명령에 `-c`가 없고, main checkout 파일에 hook 블록이, worktree 파일에 추론 강도와 `[mcp_servers.codegraph]` 블록이 있으며, 두 파일이 `git status`에 나오지 않는다

#### Scenario: 사용자가 쓴 줄
- **GIVEN** 역할 작업 폴더의 `.codex/config.toml`에 사용자의 설정과 `[mcp_servers.penpot]`이 있다
- **WHEN** 역할을 두 번 실행한다
- **THEN** 사용자의 줄은 그대로이고 Orai 블록은 한 벌이다

#### Scenario: 저장소가 추적하는 파일
- **GIVEN** `.codex/config.toml`이 커밋돼 있다
- **WHEN** 그 폴더에서 Codex 역할을 실행한다
- **THEN** 파일은 그대로이고 실행은 추적을 끊으라는 안내와 함께 멈춘다

### Requirement: 세션 문구는 받은편지함 한 줄과 스킬 안내만 담는다
새로 열거나 다시 열 때의 프롬프트와 clear 뒤 문맥은 제목 줄, 받은편지함 줄, 뒤처진 역할 지침 줄(있으면), `` `$orai` 스킬의 "세션 시작"을 따른다. `` 줄만 담아야 한다(SHALL). 새 대화는 프로젝트 폴더와 역할 지침 경로를 한 줄 더 담는다. Orai 명령, 옵션, 턴 끝 규칙, 인계 제목과 본문은 담지 않아야 한다(MUST NOT). hook은 startup·resume에 문맥을 넣지 않고, compact에는 제목, 경로, 받은편지함 줄을 넣는다.

#### Scenario: 다시 연 세션
- **GIVEN** 역할이 받은 todo 하나의 follow-up 시한이 지났고 question 하나가 열려 있으며 새 메시지가 하나 있다
- **WHEN** 저장된 역할 세션을 다시 연다
- **THEN** 프롬프트는 제목 줄, `받은편지함: 새 메시지 1 · 답할 요청 2 (시한 지남 1)`, `` `$orai` 스킬의 "세션 시작"을 따른다. `` 세 줄이고 `orai`로 시작하는 명령이 없다

#### Scenario: 새로 연 세션
- **GIVEN** 역할이 남긴 열린 인계가 하나 있다
- **WHEN** Codex 역할과 Claude 역할을 새로 연다
- **THEN** 프롬프트에 프로젝트 폴더와 역할 지침 경로, `인계 1`이 있고 인계 제목과 `channel_ready`는 없다

#### Scenario: 다른 역할의 인계
- **GIVEN** lead만 인계를 남겼다
- **WHEN** dev 역할을 새로 연다
- **THEN** 받은편지함 줄에 인계가 없다

#### Scenario: hook 문맥
- **WHEN** SessionStart hook이 startup, resume, compact로 온다
- **THEN** startup과 resume은 문맥을 넣지 않고, compact는 제목과 역할 지침 경로, 받은편지함 줄을 넣는다

### Requirement: 받은편지함 줄은 수만 보인다
받은편지함 줄은 받지 않은 메시지 수, 받은 열린 요청 수와 그 가운데 follow-up 시한이 지난 수, 새 대화에서는 그 역할의 열린 인계 수를 0이 아닌 것만 보여야 하고(SHALL), 모두 0이면 `비어 있음`이다. 확인하지 못한 수는 `확인 못 함`이라고 알려야 한다(MUST). 메시지를 받지 않는다.

#### Scenario: 확인 못 한 수
- **GIVEN** 처리 표시 파일이 깨져 열린 요청을 판정할 수 없다
- **WHEN** compact 문맥을 만든다
- **THEN** 받은편지함 줄에 `답할 요청 확인 못 함`이 있다

### Requirement: 스킬이 세션 시작 절차를 소유한다
생성된 Orai 스킬은 "세션 시작" 절에서 새 대화의 지침 읽기, 역할 지침의 "세션 시작"과 Claude 역할의 `channel_ready`, 인계 읽기(`orai handoff`), `orai inbox`와 `orai board`를 안내해야 한다(SHALL).

#### Scenario: 스킬의 세션 시작
- **WHEN** 생성된 `SKILL.md`의 "세션 시작" 절을 읽는다
- **THEN** 지침 읽기, `channel_ready`, `orai handoff --show`, `orai inbox`, `orai board`가 있다

### Requirement: 역할 세션은 역할 mise 환경을 받는다
`orai <역할>`은 mise가 있으면 provider 환경의 `MISE_ENV`를 호출 셸의 목록(역할 이름은 뺌)과 역할 이름으로 다시 쓰고, 역할 작업 폴더의 `mise env --json` 값을 넣어야 한다(SHALL). `ORAI_*`·`AM_*`·`AMQ_*`는 Orai 값이 이겨야 한다(MUST). mise가 환경을 읽지 못하면(신뢰 없음 등) 경고와 함께 역할을 시작한다. Claude 역할의 SessionStart hook은 `$CLAUDE_ENV_FILE`에 `eval "$(mise hook-env -s bash)"`를 한 번 적어야 한다(SHALL).

#### Scenario: 역할 값과 신원
- **GIVEN** 호출 셸의 `MISE_ENV=ci,dev`, 역할 lead, mise가 `API_URL`과 `ORAI_ROLE`을 낸다
- **WHEN** lead 세션의 환경을 만든다
- **THEN** `MISE_ENV=ci,lead`, `API_URL`이 있고 `ORAI_ROLE`은 lead다

#### Scenario: 신뢰되지 않은 설정
- **WHEN** mise가 설정을 신뢰하지 않아 실패한다
- **THEN** 역할은 시작되고 `orai doctor`를 가리키는 경고가 나온다

### Requirement: doctor가 역할 mise 환경을 진단한다
`orai doctor`는 mise가 있으면 역할마다 `role.<역할>.env`로 선택 파일이 그 환경을 고르는지, `mise.<역할>.toml`이 Orai의 신원 변수를 정의하는지, mise가 그 환경을 읽는지를 보여야 한다(SHALL). 같은 환경 이름으로 읽히는 다른 파일(사용자·시스템 설정, 프로젝트 위 폴더)과 플랫폼 이름 역할은 막지 않고 알리기만 해야 한다(MUST).

#### Scenario: 신원 키
- **GIVEN** `mise.dev.toml`의 `[env]`에 `ORAI_ROLE`이 있다
- **WHEN** `orai doctor`
- **THEN** `role.dev.env`가 degraded이고 그 키를 지우라고 한다

#### Scenario: 겹치는 파일
- **GIVEN** `~/.config/mise/config.dev.toml`이 있다
- **WHEN** `orai doctor`
- **THEN** `role.dev.env`는 healthy이고 그 파일을 알리는 선택 안내가 있다

### Requirement: 세션 시작 문구가 역할 사실을 알린다
새 대화의 세션 시작 문구는 역할 이름과 provider, 다른 역할들과 provider, `leader`가 있으면 리더를 한 줄로 담아야 한다(SHALL). Orai는 이 사실을 역할 지침에 쓰지 않는다(MUST NOT).

#### Scenario: 새 대화
- **GIVEN** 역할 lead(codex), dev(claude), `leader = "user"`
- **WHEN** lead의 새 대화를 시작한다
- **THEN** 문구에 "역할 lead(codex) · 다른 역할 dev(claude) · 리더 user"가 있다

### Requirement: 끝난 실행의 잠금은 역할을 막지 않는다
역할 잠금은 실행한 orai가 provider를 기다리는 동안 쥐어야 하고, provider와 그 자손에게 넘기지 않아야 한다(MUST). 마지막 실행이 끝났다고 기록됐는데(`status: stopped`) 다른 프로세스가 잠금을 쥐고 있으면 `orai <역할>`은 새 잠금으로 시작하고, status와 doctor는 실행 중으로 보이지 않아야 한다(SHALL). 실제로 실행 중이라 막을 때는 그 orai의 pid와 다음 행동을 보여야 한다(SHALL).

#### Scenario: 데몬이 잠금을 물려받았다
- **GIVEN** pm의 마지막 실행이 `stopped`이고 다른 프로세스가 `pm.lock`을 쥐고 있다
- **WHEN** `orai pm`
- **THEN** 막히지 않고 시작하며, 그 전에도 `orai status`는 pm을 실행 중으로 보이지 않는다

#### Scenario: 실제로 실행 중
- **GIVEN** pm이 실행 중(`running`, owner_pid 4242)이다
- **WHEN** 다른 터미널에서 `orai pm`
- **THEN** "already running"과 orai pid 4242, 그 터미널이 없으면 그 프로세스를 끝내라는 안내가 나온다

### Requirement: 역할의 끊긴 턴을 보인다
Claude 역할 세션은 `Interrupt`, `StopFailure`, `Stop` hook으로, Codex 역할 세션은 `Interrupt`, `Stop` hook으로 Orai의 hook 명령을 실행해야 한다(SHALL). `Interrupt`와 `StopFailure`는 그 세션의 마지막 턴 끊김(시각, hook 이름, hook이 준 `source`·`reason`·`via`·`error` 값 그대로, 세션 ID)을 기록해야 하고, 같은 세션의 `Stop`은 그 기록을 지워야 한다(SHALL). 다른 실행·subagent·다른 세션의 hook은 기록을 바꾸지 않고 오류도 내지 않아야 한다(MUST). `orai status`는 실행 중인 역할의 기록이 지금 세션의 것일 때만 알림 항목에 끊김과 그 값, 경과 시간을 보이고 `--json`의 `turn_cut`으로 실어야 한다(SHALL). 끊김으로 역할을 다시 깨우거나 다시 알리지 않는다(MUST NOT).

#### Scenario: 사람이 Esc로 끊었다
- **GIVEN** 실행 중인 Claude 역할 dev
- **WHEN** dev 세션에서 `source` user, `reason` stop, `via` terminal인 `Interrupt` hook이 돈다
- **THEN** `orai status dev`의 알림 항목에 `마지막 턴 끊김 (user, stop, terminal`이 있고, `--json`의 `turn_cut.event`는 `Interrupt`다

#### Scenario: 다음 턴이 정상으로 끝났다
- **GIVEN** 끊김 기록이 있는 dev
- **WHEN** 같은 세션에서 `Stop` hook이 돈다
- **THEN** 기록이 지워지고 status에 끊김이 없다

#### Scenario: API 오류
- **GIVEN** 실행 중인 Claude 역할 dev
- **WHEN** `error`가 server_error인 `StopFailure` hook이 돈다
- **THEN** status에 `마지막 턴 실패 (server_error`가 있다

#### Scenario: 다른 세션의 기록
- **GIVEN** 지난 세션의 끊김 기록이 있고 dev가 `/clear`로 새 세션이 됐다
- **WHEN** `orai status dev`를 실행한다
- **THEN** 끊김이 보이지 않는다

#### Scenario: Codex 역할을 Esc로 끊었다
- **GIVEN** 실행 중인 Codex 역할 lead가 Orai의 hook을 신뢰한다
- **WHEN** lead 세션의 턴을 `Esc`로 끊는다
- **THEN** `orai status lead`의 알림 항목에 `마지막 턴 끊김`과 경과 시간이 있고, 다음 턴이 정상으로 끝나면 사라진다

#### Scenario: Codex의 모델 요청 오류
- **WHEN** Codex 역할의 턴이 모델 요청 오류로 끝난다
- **THEN** Codex가 hook을 돌리지 않으므로 기록은 바뀌지 않고, 운영 안내는 이 경우를 알 수 없다고 적는다

### Requirement: Codex 역할은 공유 daemon 없이 실행한다
Codex 역할은 새 대화와 재개 모두 `--no-daemon`으로 실행해야 한다(MUST). hook과 셸 명령이 다른 실행이 띄운 공유 app-server의 환경(옛 run nonce, 다른 역할·프로젝트의 신원)으로 돌지 않고, 역할의 서버가 역할과 함께 끝나야 한다.

#### Scenario: 다른 실행이 띄운 daemon이 떠 있다
- **GIVEN** 이전 Codex 역할 실행이 띄운 공유 daemon이 다른 run nonce를 들고 떠 있다
- **WHEN** `orai <codex 역할>`로 저장된 대화를 재개한다
- **THEN** provider 인자에 `--no-daemon`이 있고, SessionStart hook은 이번 실행의 nonce로 신원을 기록한다

### Requirement: 알림을 받지 못하는 까닭을 보인다
실행 중인 역할의 알림이 준비되지 않았으면 `orai status`는 알림 항목에 까닭을 보이고 `--json`의 `not_ready`에 `reason`, `detail`, `since`를 넣어야 한다(SHALL). 까닭은 hook이 돌지 않음(`hook_not_run`), 이번 실행에서 hook이 거부함(`hook_refused`), 마지막 알림 실패(`delivery_failed`), 알림 연결 대기(`notifier_waiting`), Claude Code가 알림을 버림(`channel_off`)이다. `orai doctor`는 그 상태가 1분 이상 이어진 역할과, 기다려도 달라지지 않는 `channel_off`인 역할을 degraded로 알리고 그 역할 터미널에서 할 일을 적어야 한다(SHALL). 일시정지와 대기 채널은 각자의 안내를 따른다.

#### Scenario: hook이 돌지 않은 Codex 역할
- **GIVEN** 연 지 2분이 지났고 SessionStart hook이 돌지 않은 Codex 역할
- **WHEN** `orai status <역할>`과 `orai doctor`를 실행한다
- **THEN** 알림 항목은 `준비 안 됨 · hook이 아직 돌지 않음`이고, doctor는 `role.<역할>`을 degraded로 알리며 `/hooks` 신뢰와 첫 입력을 안내한다

#### Scenario: hook이 거부했다
- **GIVEN** 이번 실행이 시작된 뒤 hook이 신원 기록을 거부한 역할
- **WHEN** `orai status <역할>`을 실행한다
- **THEN** 알림 항목에 거부한 까닭이 나온다

#### Scenario: 막 연 역할
- **GIVEN** 연 지 1분이 지나지 않은, 알림이 준비되지 않은 역할
- **WHEN** `orai doctor`를 실행한다
- **THEN** 알림이 준비되지 않았다는 이유로 degraded가 되지 않는다

### Requirement: 역할의 커밋은 역할 이름을 담는다
`orai <역할>`은 provider 환경의 `GIT_AUTHOR_NAME`과 `GIT_COMMITTER_NAME`을 git이 쓸 이름 뒤에 ` (<역할>)`을 붙인 값으로 두어야 한다(SHALL). email은 바꾸지 않아야 하고(MUST NOT), 역할 mise 환경이 정한 값이 이겨야 한다(MUST). git이나 이름이 없으면 두지 않는다. GPG가 커미터 이름으로 서명 키를 찾는 설정이면 커미터 이름은 바꾸지 않아야 한다(MUST NOT).

#### Scenario: 역할이 만든 커밋
- **GIVEN** `user.name`이 Kim Min, `user.email`이 kim@example.com이다
- **WHEN** 역할 dev의 세션에서 커밋한다
- **THEN** 작성자와 커미터는 `Kim Min (dev)`, email은 kim@example.com이다

#### Scenario: 역할 mise 환경이 정한 이름
- **GIVEN** `mise.dev.toml`이 `GIT_AUTHOR_NAME`을 Bot으로 정한다
- **WHEN** dev 세션의 환경을 만든다
- **THEN** 작성자 이름은 Bot이다

#### Scenario: 이름으로 찾는 GPG 키
- **GIVEN** `commit.gpgsign`이 켜져 있고 `user.signingkey`가 없다
- **WHEN** dev 세션의 환경을 만든다
- **THEN** 작성자 이름에만 역할이 붙는다

### Requirement: 역할이 쓰는 이슈와 PR에 역할을 적는다
생성된 `SKILL.md`는 역할 세션에서 이슈·PR·댓글을 쓸 때 본문 끝에 `— <역할> (Orai)`를 적으라고 안내해야 한다(SHALL).

#### Scenario: 스킬의 서명 안내
- **WHEN** 생성된 `SKILL.md`의 "보내기" 절을 읽는다
- **THEN** 이슈·PR·댓글 끝의 서명 형식이 있다

### Requirement: Claude Code가 알림을 버리는 환경을 알린다
Claude Code가 channel 알림을 버리게 하는 환경변수가 켜져 있으면 `orai <역할>`의 시작 화면은 변수 이름과 알림이 오지 않는다는 것을 경고해야 한다(SHALL). 그 실행의 알림은 준비된 것으로 보이지 않아야 하고(MUST NOT), `channel_ready`의 결과는 역할에게 `orai inbox`로 확인하라고 알려야 한다(SHALL). Claude Code 설정 파일의 `env`에 있는 변수도 실행 뒤에는 같은 방식으로 알린다. Orai는 사용자의 환경변수를 바꾸지 않아야 한다(MUST NOT).

대상은 `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC`, `DISABLE_TELEMETRY`(비어 있지 않으면 `0`이어도), `CLAUDE_CODE_DISABLE_FEATURE_FLAGS`, `DISABLE_GROWTHBOOK`, `DO_NOT_TRACK`(참일 때)이다.

#### Scenario: 알림을 끄는 변수로 실행
- **GIVEN** 셸에 `DISABLE_TELEMETRY=0`이 있다
- **WHEN** Claude 역할을 `orai <역할> -q`로 연다
- **THEN** `DISABLE_TELEMETRY` 때문에 알림을 받지 않는다는 경고가 나오고 역할은 열린다

#### Scenario: 실행 중인 역할의 상태
- **GIVEN** Claude Code 설정 파일의 `env`에 `DISABLE_TELEMETRY`가 있고 Claude 역할이 실행 중이다
- **WHEN** `orai status <역할>`과 `orai doctor`를 실행한다
- **THEN** 알림 항목은 `준비 안 됨 · Claude Code가 알림을 받지 않음: DISABLE_TELEMETRY`이고, doctor는 바로 degraded로 알리며 그 변수 없이 다시 열라고 안내한다

#### Scenario: 꺼진 값
- **GIVEN** `DO_NOT_TRACK=0`이 있다
- **WHEN** Claude 역할을 연다
- **THEN** 경고하지 않고 알림은 평소처럼 준비된다

### Requirement: 답하지 않은 요청을 턴 끝에 한 번 알린다
역할의 턴이 정상으로 끝날 때(Stop hook), 그 역할이 받아 열어 보고 아무 답도 하지 않은 열린 요청(질문, 결정 요청, todo, 검토 요청)이 있으면 Orai는 턴을 한 번 이어 그 요청을 알려야 한다(SHALL). 알림은 요청마다 ID, 보낸 역할, 종류, 경과 시간, 종류에 맞는 답하는 명령을 담고, 셋이 넘으면 나머지는 건수와 `orai inbox --open`으로 담는다. 제목과 본문은 담지 않고(MUST NOT), 사용자의 승인이 아니라고 밝혀야 한다(MUST). 안내한 명령은 그대로 실행되어야 한다(MUST).

수락, 막힘, 진행 상황, 되묻기를 포함해 답을 하나라도 보낸 요청, 아직 받지 않은 메시지, 자기에게 남긴 메모, 닫기로 표시했거나 보낸 쪽이 정리한 요청, 상시 지시와 인계, 만든 지 14일이 넘은 요청은 알리지 않아야 한다(MUST NOT). 역할이 아닌 `user`에게는 알리지 않는다.

같은 요청은 새 대화나 다시 연 실행에서도 두 번 알리지 않아야 한다(MUST NOT). 알림으로 이어진 턴은 다시 잇지 않아야 한다(MUST NOT). 메일함을 0.5초 안에 읽지 못하거나, 알린 것을 기록하지 못하거나, 서브에이전트나 다른 실행·대화의 hook이면 알리지 않고 턴을 그대로 끝내야 한다(MUST).

#### Scenario: 열어 보고 답하지 않았다
- **GIVEN** dev가 lead에게 질문을 보냈고 lead가 `orai inbox`로 열었다
- **WHEN** lead가 답하지 않고 턴을 끝낸다
- **THEN** 턴이 한 번 이어지고, lead는 질문 ID, dev, 경과 시간과 `orai reply` 명령을 본다

#### Scenario: 그래도 답하지 않았다
- **GIVEN** 위 알림을 받은 lead
- **WHEN** 답하지 않고 다시 턴을 끝내거나, `/clear`나 재시작 뒤 턴을 끝낸다
- **THEN** 턴이 그대로 끝나고 같은 요청을 다시 알리지 않는다

#### Scenario: 이미 답을 보냈다
- **GIVEN** lead가 todo를 수락했고 질문에는 진행 상황만 보냈다
- **WHEN** lead의 턴이 끝난다
- **THEN** 둘 다 알리지 않는다

#### Scenario: 받지 않은 새 메시지
- **GIVEN** lead에게 온 질문을 lead가 아직 받지 않았다
- **WHEN** lead의 턴이 끝난다
- **THEN** 턴이 그대로 끝난다. 새 메시지 알림이 따로 간다

#### Scenario: 여러 건이 밀려 있다
- **GIVEN** 열어 보고 답하지 않은 요청이 다섯 건 있다
- **WHEN** lead의 턴이 끝난다
- **THEN** 세 건은 하나씩, 나머지 두 건은 건수로 한 번에 알리고, 다섯 건 모두 다시 알리지 않는다

#### Scenario: 메일함을 읽지 못한다
- **GIVEN** 메일함이나 기록을 읽지 못한다
- **WHEN** lead의 턴이 끝난다
- **THEN** 오류 없이 턴이 끝난다
