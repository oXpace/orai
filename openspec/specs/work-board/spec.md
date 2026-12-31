# work-board Specification

## Purpose

프로젝트의 일이 어디까지 왔고 무엇이 누구를 기다리는지 `orai board` 한 번으로 읽게 한다. 저장하는 상태 없이 원천을 읽고, 다른 역할의 메시지는 제목과 본문을 보이지 않는다.

## Requirements

### Requirement: board는 프로젝트의 일을 묶음으로 보인다
`orai board`는 `내 차례`, `멈춘 것`, `기다리는 요청`, `변경`, `job` 순서로 묶음을 보여야 한다(SHALL). `나`는 역할 세션이면 그 역할이고 밖이면 `user`다. 볼 것이 없는 묶음은 빼고, 모든 묶음이 비었으면 그렇다고 알린다. `--json`은 같은 내용을 JSON으로 낸다(SHALL). 종료 코드는 확인하지 못한 것이 있어도 0이다.

#### Scenario: 역할 세션 밖
- **GIVEN** `user`가 dev에게 todo를 보냈고 lead가 `user`에게 질문을 보냈다
- **WHEN** 역할 세션 밖에서 `orai board`를 실행한다
- **THEN** 질문은 `내 차례`에 있고 todo는 다른 묶음에 `user → dev`로 있다

#### Scenario: 역할 세션
- **GIVEN** 같은 메일함
- **WHEN** dev 역할 세션에서 `orai board`를 실행한다
- **THEN** todo는 `내 차례`에 있고 질문은 다른 묶음에 `lead → user`로 있다

#### Scenario: 볼 것이 없다
- **GIVEN** 열린 요청, 진행 중인 change, 최근 job이 없는 프로젝트
- **WHEN** `orai board`를 실행한다
- **THEN** 묶음 제목 없이 볼 것이 없다는 한 줄이 나온다

### Requirement: 열린 요청은 한 묶음에만 나온다
board의 요청은 역할마다, 그리고 `user`가 받은 열린 요청이고 판정은 그 쪽의 `orai inbox --open`과 같아야 한다(SHALL). 내가 받은 것은 `내 차례`, 남이 받은 것 가운데 멈춘 근거가 있는 것은 `멈춘 것`, 나머지는 `기다리는 요청`에 한 번만 나온다(MUST). 여럿이 받은 요청은 닫지 않은 수신자마다 한 줄이다. 요청마다 종류, 짧은 ID, 보낸 쪽 → 받은 쪽, thread, 상태와 마지막 움직임부터의 경과, 시한이 지났으면 그 사실을 보이고 오래 머문 것부터 늘어놓는다(SHALL). `내 차례`는 받지 않은 메시지 수와 `orai inbox`도 보인다(SHALL).

#### Scenario: 답할 요청
- **GIVEN** lead가 dev에게서 검토 요청, 질문, 결정 요청을 받아 읽었고 새 메시지가 하나 있다
- **WHEN** lead 역할 세션에서 `orai board`를 실행한다
- **THEN** `내 차례`에 새 메시지 1과 `orai inbox`, 세 요청이 한 줄씩 있고, lead의 `orai inbox --open`과 같은 ID들이다

#### Scenario: 여럿에게 보낸 요청
- **GIVEN** `user`가 실행 중인 dev와 실행 중이 아닌 lead에게 함께 보낸 todo
- **WHEN** 역할 세션 밖에서 `orai board`를 실행하고, lead가 `orai todo done`으로 답한 뒤 다시 실행한다
- **THEN** 처음에는 dev의 것이 `기다리는 요청`에, lead의 것이 `멈춘 것`에 있고, 다음에는 dev의 것만 있다

#### Scenario: 판정 뒤
- **GIVEN** 검토 요청 하나를 받은 lead
- **WHEN** lead가 `orai review changes`로 판정한 뒤 `orai board`를 실행한다
- **THEN** 그 검토 요청은 어느 묶음에도 없다

#### Scenario: 시한이 지난 요청
- **GIVEN** `--follow-up`의 시한이 지난 todo
- **WHEN** 보낸 쪽이 follow-up 알림을 받기 전과 받은 뒤에 `orai board`를 실행한다
- **THEN** 두 번 다 그 요청에 `시한 지남`이 있다

### Requirement: 멈춘 것은 근거와 다음 명령을 보인다
남이 받은 열린 요청에 다음 근거가 하나라도 있으면 `멈춘 것`에 근거를 모두 적고 다음에 할 명령 하나를 적어야 한다(SHALL): 받은 역할이 실행 중이 아님, 일시정지, 마지막 턴이 끊김, 알린 지 10분이 지나도록 받지 않음, 시한 지남, 막힘, 수락한 뒤 하루 넘게 회신이 없음. 원인을 추정하지 않아야 한다(MUST NOT). `user`가 받은 요청에는 세션 근거를 붙이지 않는다.

#### Scenario: 실행 중이 아닌 역할
- **GIVEN** 실행한 적 없는 dev가 받은 todo
- **WHEN** 역할 세션 밖에서 `orai board`를 실행한다
- **THEN** 그 todo가 `멈춘 것`에 있고 `dev 실행 중 아님`과 `orai dev`가 있다

#### Scenario: 막힌 todo
- **GIVEN** 실행 중인 dev가 lead의 todo에 `orai todo block`으로 답했다
- **WHEN** lead 역할 세션에서 `orai board`를 실행한다
- **THEN** 그 todo가 `멈춘 것`에 `막힘`으로 있고, 막힘의 본문은 없다

#### Scenario: 수락 뒤 소식이 없다
- **GIVEN** 실행 중인 dev가 이틀 전에 수락한 todo와 한 시간 전에 수락한 todo
- **WHEN** lead 역할 세션에서 `orai board`를 실행한다
- **THEN** 앞의 것은 `멈춘 것`에, 뒤의 것은 `기다리는 요청`에 있다

#### Scenario: user가 받은 요청
- **GIVEN** 실행 중인 lead가 방금 `user`에게 보낸 질문
- **WHEN** lead 역할 세션에서 `orai board`를 실행한다
- **THEN** 그 질문은 `기다리는 요청`에 있다

### Requirement: board는 읽기만 하고 제목과 본문을 싣지 않는다
board는 메시지를 받거나 닫거나 보내지 않고, 알림 기록과 follow-up 타이머를 바꾸지 않으며, 저장 상태를 두지 않아야 한다(MUST NOT). 요청에서는 머리말의 ID, 보낸 쪽, 받은 쪽, kind, thread, 시각과 판정한 상태만 써야 한다(MUST). 제목과 본문은 글과 JSON 어디에도 싣지 않아야 하고(MUST NOT), 회신의 상태 줄이 Orai가 쓰는 값이 아니면 그 글 대신 `답 있음, 상태 미확인`으로 보여야 한다(MUST).

#### Scenario: 실행 전후의 파일
- **GIVEN** 받지 않은 메시지, 열린 요청, 시한이 지난 타이머가 있는 프로젝트
- **WHEN** `orai board`, `orai board --json`, `orai board --changes`를 실행한다
- **THEN** 메일함과 `.orai/`의 파일이 그대로다

#### Scenario: 본문이 보이지 않는다
- **GIVEN** 제목과 본문이 있는 요청들, 그리고 둘째 줄이 `상태: <임의의 글>`인 회신을 받은 todo
- **WHEN** `orai board`와 `orai board --json`을 실행한다
- **THEN** 제목, 본문, 그 임의의 글이 출력에 없고 todo의 상태는 `답 있음, 상태 미확인`이다

#### Scenario: 되묻기만 한 요청
- **GIVEN** lead가 받은 결정 요청에 되묻는 질문만 보냈다
- **WHEN** lead가 `orai board`와 `orai board --json`을 실행한다
- **THEN** 그 요청의 상태가 `orai inbox --open`과 같은 `답함, 결정 대기`다

### Requirement: 변경 묶음은 역할 worktree의 change를 보인다
OpenSpec을 쓰면 `변경`은 역할 worktree마다 `openspec list --json`이 내는 활성 change의 이름, 완료한 task 수/전체 task 수(셀 과제가 없으면 `과제 없음`), 역할을 보여야 하고(SHALL), 모두 체크했지만 보관하지 않은 change를 `보관 전`으로 보여야 한다(MUST). 같은 폴더는 한 번만 읽고, 이름과 진행이 같으면 역할을 한 줄에 묶고 다르면 따로 보인다. 제목 줄은 change 수, 남은 task 수, 보관 전 수를 보인다. `orai board --changes`는 `변경` 묶음만 전부 나열해야 한다(SHALL). 역할이 없으면 프로젝트 폴더를 읽는다.

#### Scenario: 병합 전 진행
- **GIVEN** 역할 worktree에서 `add-x`는 다섯 가운데 둘, `fix-y`는 셋 가운데 셋을 체크했다
- **WHEN** `orai board`를 실행한다
- **THEN** `변경` 묶음에 `add-x 2/5`와 `fix-y 3/3 보관 전`이 역할 이름과 함께 있다

#### Scenario: 같은 폴더를 쓰는 역할
- **GIVEN** 같은 worktree를 쓰는 두 역할
- **WHEN** `orai board`를 실행한다
- **THEN** change마다 한 줄에 두 역할이 있고 `openspec`은 한 번만 실행된다

#### Scenario: 전체 목록
- **GIVEN** 활성 change 열두 개(task가 없는 것 포함)
- **WHEN** `orai board`와 `orai board --changes`를 실행한다
- **THEN** 앞은 열 개와 나머지 수, `orai board --changes`를 보이고, 뒤는 열두 개를 모두 보인다

### Requirement: job 묶음은 도는 것과 최근 실패를 보인다
`job`은 실행 중이거나 기다리는 job을 모두(기다리면 그 이유와 함께), 지난 24시간 안에 실패한 job을 최근 것부터 셋까지 보여야 한다(SHALL). `passed`와 `cancelled`는 실패가 아니다. 코드 상태를 비교하지 않고 필요한 기록만 읽는다.

#### Scenario: 실행·대기·실패
- **GIVEN** 실행 중인 job 하나, 레인을 기다리는 job 하나, 한 시간 전에 실패한 job 넷, 이틀 전에 실패한 job 하나, 통과한 job 하나
- **WHEN** `orai board`를 실행한다
- **THEN** 실행 중 하나, 대기 하나와 기다리는 레인, 최근 실패 셋이 나오고 통과한 것과 이틀 전 것은 없다

### Requirement: 긴 묶음은 줄이고 확인하지 못한 것은 0과 구별한다
글 출력은 묶음마다 10건까지 보이고, 넘으면 나머지 수와 좁히는 명령을 보여야 한다(SHALL). `--json`은 자르지 않는다. 메일함, 닫기 표시, change, job 기록을 읽지 못하면 그 묶음에 대상과 함께 `확인 못 함 (<이유>)`을 보이고 JSON에도 대상과 이유를 실어야 하며(MUST), 읽은 것은 그대로 보인다. 읽지 못한 것을 0건이나 빈 묶음으로 보이지 않아야 한다(MUST NOT).

#### Scenario: 요청이 많다
- **GIVEN** 내가 받은 열린 질문 열두 건
- **WHEN** `orai board`와 `orai board --json`을 실행한다
- **THEN** 글은 가장 오래된 열 건과 `외 2건`, `orai inbox --open`을 보이고 JSON은 열두 건이다

#### Scenario: 한 역할의 닫기 표시가 깨졌다
- **GIVEN** dev의 닫기 표시 파일이 깨졌고 `user`가 받은 질문이 하나 있다
- **WHEN** lead 역할 세션에서 `orai board`를 실행한다
- **THEN** 그 질문이 보이고, dev는 `확인 못 함`과 이유로 보인다

#### Scenario: 읽을 수 없는 메시지
- **GIVEN** dev의 메일함에 깨진 메시지 파일이 하나 있다
- **WHEN** `orai board`를 실행한다
- **THEN** dev의 메시지 1개를 확인하지 못했다고 나온다

#### Scenario: OpenSpec 실패
- **GIVEN** 역할 worktree에서 `openspec list --json`이 실패한다
- **WHEN** `orai board`를 실행한다
- **THEN** `변경` 묶음이 `확인 못 함`과 이유를 보이고 종료 코드는 0이다

### Requirement: 내 차례에 열린 인계를 보인다
`내 차례`는 내가 남긴 열린 인계마다 작업 이름, 짧은 ID, 남긴 뒤의 경과, 읽는 명령을 보이고 `--json`의 `mine.handoffs`에 `id`, `work`, `created`를 넣어야 한다(SHALL). 인계의 첫 줄과 본문, 다른 역할의 인계는 보이지 않아야 한다(MUST NOT).

#### Scenario: 멈춘 일의 인계
- **GIVEN** dev가 `orai handoff --work a`로 남긴 열린 인계가 있다
- **WHEN** dev와 lead가 각각 `orai board`를 실행한다
- **THEN** dev의 `내 차례`에 `a`와 `orai handoff --show --work a`가 있고 첫 줄은 없으며, lead의 출력에는 그 인계가 없다

### Requirement: 과제 없는 change는 끝난 것으로 세지 않는다
OpenSpec이 셀 과제를 찾지 못한 change를 `변경` 묶음은 `과제 없음`으로 보여야 하고(SHALL), `보관 전`으로 보이거나 세지 않아야 한다(MUST NOT).

#### Scenario: 과제가 없는 change
- **GIVEN** 체크 목록이 없는 change `draft`
- **WHEN** `orai board`를 실행한다
- **THEN** `draft`가 `과제 없음`으로 있고 `보관 전`이 아니다
