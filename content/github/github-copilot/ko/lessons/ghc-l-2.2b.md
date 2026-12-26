---
id: ghc-l-2.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.2
lang: ko
title: Copilot CLI의 대화형 세션, 스크립트 생성 및 파일 관리
summary: GitHub Copilot CLI에서 신뢰할 수 있는 대화형 세션을 실행하고, 편집을 롤백하며, 프로그래밍 방식으로 스크립트를 생성하고, 최소 권한 도구 승인을 적용합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/overview
  title: Using GitHub Copilot CLI (GitHub Docs)
  checked: 2026-12-18
  expect:
  - trust the files
  - permission prompts
  - copilot
- url: https://docs.github.com/en/copilot/how-tos/copilot-cli/automate-copilot-cli/run-cli-programmatically
  title: Running GitHub Copilot CLI programmatically (GitHub Docs)
  checked: 2026-12-18
  expect:
  - --allow-tool
  - --no-ask-user
  - --assisted-approval
- url: https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/roll-back-changes
  title: Rolling back changes in GitHub Copilot CLI (GitHub Docs)
  checked: 2026-12-18
  expect:
  - /undo
  - /rewind
  - esc
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 시나리오
한 릴리스 엔지니어가 GitHub Copilot CLI를 사용해 실패한 CI 빌드를 트리아지하고, 로그 순환 셸 스크립트를 생성하며, 리포지토리 전반의 배포 매니페스트를 편집합니다. 어제 복잡한 리팩터링 도중 Copilot이 세 개의 YAML 파일을 잘못된 방향으로 수정했으며, 엔지니어는 또한 빌드 러너에서 Copilot에게 무제한 셸 액세스를 부여하지 않고 셸 스크립트로 야간 릴리스 노트 요약을 자동화하려고 합니다. 대화형 세션 신뢰, 롤백 제어, 프로그래밍 방식 스크립트 생성 및 안전한 권한 플래그를 숙달해야 합니다.
:::

## 알아야 할 핵심 내용

### 대화형 세션 및 디렉터리 신뢰

프로젝트 디렉터리 내부에서 `copilot`을 실행하면 Copilot이 해당 위치와 하위 위치의 파일을 읽고, 수정하며, 실행할 수 있기 때문에 Copilot CLI는 먼저 해당 폴더의 파일을 신뢰하는지 묻습니다.

1. **Yes**: 현재 세션 동안만 디렉터리를 신뢰합니다.
2. **Yes, and remember this folder for future sessions**: 향후 실행을 위해 신뢰를 영구적으로 저장합니다(완전히 제어하는 리포지토리에만 적합).
3. **No (`Esc`)**: 즉시 종료합니다.

활성 세션 내부에서는 자연어 프롬프트, `@path` 파일 참조 및 슬래시 명령을 통해 상호 작용합니다.

- **`/plan` 또는 `Shift + Tab`(Plan 모드)**: 파일을 수정하기 전에 Copilot이 리포지토리를 분석하고, 명확히 할 사항을 질문하며, 구현 계획을 제시하도록 합니다.
- **`/autopilot` 또는 `Shift + Tab`(Autopilot 모드)**: 요청된 결과와 테스트 검사가 완료될 때까지 다단계 편집과 검사를 자율적으로 실행합니다.
- **`/context` 및 `/chronicle`**: 토큰 컨텍스트 창 사용량을 검사하거나 `~/.copilot/session-state/` 아래에 저장된 과거 로컬 세션 기록을 쿼리합니다.
- **`/permissions show` 및 `/permissions manual`**: 수동 도구 승인 프롬프트를 보거나 강제합니다.

도구가 파일 수정이나 명령(`touch`, `chmod`, `node`, `sed`, `git`) 실행을 제안하면 Copilot은 한 번만 허용할지, 현재 세션 동안 허용할지 또는 해당 리포지토리/디렉터리에 대해 승인을 기억할지 묻습니다.

### 작업 취소 및 파일 변경 사항 롤백

Copilot CLI는 진행 중인 작업 중지와 완료된 파일 편집 되돌리기를 구분합니다.

- **진행 중인 작업 취소**: 알림을 보려면 `Esc`를 한 번 누르고 활성 작업을 깔끔하게 중단하려면 두 번 누릅니다(또는 대화 상자를 닫거나 권한 프롬프트를 거부하려면 한 번 누름). 즉시 취소하려면 `Ctrl + C`를 누릅니다.
- **완료된 변경 사항 롤백**: Copilot이 유휴 상태일 때 `Esc`를 두 번 누르거나 `/undo`(별칭 `/rewind`)를 입력합니다. 대화 기록만 되돌릴지, 아니면 **대화와 Copilot이 변경한 파일 모두**를 되돌릴지 선택할 수 있습니다. 되돌리기는 Git 리포지토리 외부의 모든 디렉터리에서도 작동하며 Copilot이 수정한 파일만 복원합니다.

### 프로그래밍 방식 모드, 스크립트 생성 및 파일 관리

스크립트, cron 작업 및 CI 워크플로의 경우 `-p`(`--prompt`)로 단일 프롬프트를 전달하거나 표준 입력을 파이프(`echo "..." | copilot`)합니다. `-p`도 함께 제공되면 파이프된 입력은 무시됩니다.

안전하고 결정론적인 자동화를 위한 주요 플래그는 다음과 같습니다.

- **`-s`**: 세션 통계와 배너 장식을 억제하고 깔끔한 셸 파이핑을 위해 응답 텍스트만 반환하는 자동 모드(Silent mode)입니다.
- **`--no-ask-user`**: 터미널에 사람이 없을 때 대화형 확인 질문 프롬프트를 비활성화합니다.
- **`--model`**: CI 실행 전반에서 일관된 출력을 위해 특정 AI 모델을 고정합니다.
- **`--allow-tool=TOOL` 및 `--allow-url=URL`**: 무차별 액세스 대신 특정 도구(예: `'shell(git log)'`) 또는 도메인에 대한 최소 권한 액세스를 부여합니다.
- **`--assisted-approval`**: 미리 모든 도구를 나열할 수 없을 때 모델 기반 안전성 검토를 사용하여 적격한 저위험 요청을 승인하고, 무인 실행에서 인간 승인이 필요한 요청은 여전히 거부합니다.
- **`--allow-all` (`--yolo`)**: `--allow-all-tools`, `--allow-all-paths` 및 `--allow-all-urls`를 결합합니다. 격리된 샌드박스나 일시적 컨테이너 전용으로 엄격히 제한해 사용하십시오.
- **`--add-dir=DIRECTORY`**: 현재 작업 디렉터리 외부의 추가 디렉터리에 대한 읽기/쓰기 액세스를 허용합니다.

| 작업 또는 안전 요구 사항 | 대화형 CLI 제어 | 프로그래밍 방식 CLI 플래그 / 패턴 |
| --- | --- | --- |
| 리뷰되지 않은 파일 편집 방지 | 먼저 Plan 모드(`/plan`)로 전환 | `--allow-all` 생략, `-s`로 출력 검토 |
| 원치 않는 파일 변경 되돌리기 | `Esc` 두 번 누르기 또는 `/undo` / `/rewind` 실행 | 깨끗한 Git 브랜치 내부에서 실행 후 `git diff` 확인 |
| 셸 명령 제한 | 수동 승인(`Yes` 한 번) 또는 `/permissions manual` 선택 | `--allow-tool='shell(git log)'` 또는 `--assisted-approval` |
| 깔끔한 스크립트 출력 캡처 | 응답 복사 또는 세션 아티팩트 리디렉션 | `copilot -p "..." -s --no-ask-user` |
| 중단된 실행 재개 | 로컬 세션 저장소에서 재개 | 종료 시 출력된 `copilot --resume=SESSION-ID` |

## 실무 작동 방식

대화형으로 검증된 로그 순환 스크립트를 생성한 다음 CI에서 주간 릴리스 노트 요약을 안전하게 자동화해야 한다고 가정해 보십시오.

먼저 리포지토리에서 대화형 세션을 시작하고 편집 전에 계획을 세웁니다.

```text
$ copilot
> /plan Create scripts/rotate-logs.sh to compress logs older than 7 days in /var/log/app, verify syntax with shellcheck, and add a dry-run flag.
```

제안된 단계를 검토하고, 프롬프트가 표시되면 파일 생성을 승인한 다음, 생성된 `scripts/rotate-logs.sh`를 검사합니다. 경로를 조정하던 중 Copilot이 실수로 관련 없는 구성 파일을 수정했다면 전체 작업 영역을 잃지 않고 즉시 롤백하십시오.

```text
> /undo
```

대화와 Copilot이 수정한 파일을 모두 되돌리는 옵션을 선택한 다음, `scripts/rotate-logs.sh`만 대상으로 하도록 프롬프트를 다듬습니다.

둘째, 쓰기 권한이나 임의의 셸 권한을 부여하지 않고 변경 로그 요약을 생성하기 위해 셸 스크립트나 CI 파이프라인에서 프로그래밍 방식 명령을 실행합니다.

```sh
# Generate a clean Markdown summary using read-only git log access
NOTES=$(copilot -p 'Summarize commits since v2.4.0 grouped by feat and fix in Markdown' \
  -s \
  --no-ask-user \
  --allow-tool='shell(git log)')

printf "%s\n" "$NOTES" > RELEASE_NOTES_DRAFT.md
```

bash 변수나 백틱 확장을 방지하기 위해 프롬프트 주위에 작은따옴표를 사용하고, 깔끔한 stdout 캡처를 위해 `-s` 플래그를 사용하며, CI가 입력을 기다리며 멈추지 않도록 `--no-ask-user`를 사용하고, 최소 권한을 적용하기 위해 `--allow-tool='shell(git log)'`를 사용한 점에 주목하십시오.

### 신뢰, 취소, 되돌리기를 별개의 통제로 사용하기

디렉터리 신뢰는 CLI가 특정 위치와 그 아래 파일을 다룰 수 있는지를 결정합니다. 저장소가 지속적으로 사용하는 개인 작업 공간이 아니거나 작업이 일회성 검토인 경우 세션에만 신뢰를 부여하세요. 운영자가 제어하는 저장소라면 신뢰를 기억하는 것이 편리하지만 일반 파일 시스템 권한을 우회하는 데 사용해서는 안 됩니다. 에이전트 작업을 시작하기 전에 현재 디렉터리와 저장소 상태를 확인해 범위를 분명히 하세요.

취소와 되돌리기는 서로 다른 문제를 해결합니다. 계획이나 제안된 명령이 잘못되었을 때 아직 진행 중인 작업을 취소하세요. CLI가 유휴 상태일 때 `/undo` 또는 `/rewind`를 사용하면 Copilot이 완료한 파일 변경을 되돌릴 수 있습니다. 결과 diff를 즉시 살펴보세요. 이 기능은 일반적인 버전 제어 백업이 아니며 사람이나 다른 프로세스가 수정한 내용은 복원하지 않습니다. 더 넓은 복구 경로가 필요한 작업에는 깨끗한 브랜치와 일반 Git 기록이 여전히 유용한 보호 장치입니다.

프로그래밍 방식 출력에는 명시적인 계약이 있어야 합니다. 예약 작업이 Markdown을 기대한다면 제목과 그룹화를 지정하고 생성된 응답을 검토용 초안 파일로 보내세요. 생성된 요약이 릴리스를 직접 게시하거나 운영 변경을 수행하게 하지 마세요. `-s`는 터미널 장식을 줄이고 `--no-ask-user`는 운영자 없는 상태에서 질문하는 일을 막지만, 어느 플래그도 답변을 검증하지는 않습니다. 범위가 제한된 `--allow-tool` 권한에는 작업에 필요한 명령만 지정해야 하며, 주변 스크립트가 수행하는 쓰기 단계는 별도로 검토해야 합니다.

세션이 끝난 뒤 도구 승인을 검토하세요. 기억된 승인은 현재 명령이 끝난 뒤에도 남아 해당 디렉터리의 이후 프롬프트에 적용될 수 있습니다. `/permissions show`로 유효한 규칙을 확인하고 작업이 바뀌면 수동 승인으로 되돌리세요. CI 작업이 대기하지 않게 하려고 무조건 `--allow-all`을 사용하지 마세요. 좁은 허용 목록과 감사 가능한 출력 경로로 실행할 수 없다면 작업을 감독하에 유지하거나 자동화하기 전에 재설계하세요.

:::predict 근거: 대화형 세션이 관련 없는 YAML 파일 세 개를 변경했지만 야간 작업에는 `git log`에서 Markdown 요약을 만드는 일만 필요합니다. 이 작업에 적합한 복구 및 권한 선택은 무엇인가요?
답변: Copilot이 완료한 변경에는 `/undo` 또는 `/rewind`를 사용하고 diff를 확인하세요. 작업에서는 좁은 `shell(git log)` 허용 목록을 사용하고 광범위한 승인 없이 초안을 생성하세요.
:::

:::warning 흔한 실수
- **파이프된 stdin과 `-p`를 모두 전달하기**: 둘 다 제공되면 Copilot CLI는 파이프된 입력을 무시하고 `-p`만 읽습니다.
- **공유 워크스테이션에서 `--allow-all`(`--yolo`) 사용하기**: 일괄 승인은 도구, 경로 및 URL 검사를 비활성화하므로 격리된 샌드박스 내부에서만 사용해야 합니다.
- **CI 스크립트에서 `-s`와 `--no-ask-user` 생략하기**: `-s`가 없으면 세션 배너와 메타데이터가 stdout을 오염시키고, `--no-ask-user`가 없으면 무인 실행이 확인 질문에서 멈추거나 실패할 수 있습니다.
- **`/undo`에 Git이 필요하다고 생각하기**: `/undo`(또는 `/rewind`)는 Copilot 자체의 파일 편집을 추적하여 Git이 아닌 폴더에서도 복원하지만, Copilot이 변경한 파일만 되돌립니다.
- **리포지토리에 대해 도구를 승인한 후 `/permissions show` 확인 잊기**: 영구 디렉터리 승인은 재설정할 때까지 해당 폴더의 향후 세션 전반에서 활성 상태로 유지됩니다.
:::

:::exam-lens 시험 핵심 포인트
- `copilot`을 시작할 때의 디렉터리 신뢰 옵션과 도구 권한 프롬프트가 승인의 범위를 지정하는 방식(한 번, 세션 또는 디렉터리/리포지토리)을 숙지합니다.
- 활성 작업 취소(`Esc` 두 번 또는 `Ctrl + C`)와 완료된 파일 변경 사항 롤백(`/undo`, `/rewind` 또는 유휴 상태에서 `Esc` 두 번)을 구분합니다.
- 프로그래밍 방식 플래그(`-p`/`--prompt`, `-s`, `--no-ask-user`, `--allow-tool`, `--allow-url`, `--assisted-approval`, `--add-dir`)와 `--allow-all`이 샌드박스에만 속하는 이유를 파악합니다.
- Copilot CLI가 최소 권한 스크립트 생성 및 파일 관리를 어떻게 적용하는지 이해합니다.
:::

## 요약

- 대화형 Copilot CLI 세션은 명시적인 디렉터리 신뢰로 시작하며 Plan, Ask/Execute 및 Autopilot 모드를 제공합니다.
- `/undo`(`rewind`)는 Copilot이 변경한 파일을 복원하며 Git 리포지토리 외부에서도 작동합니다.
- 프로그래밍 방식 실행은 `-p` 또는 파이프된 stdin, 깔끔한 출력을 위한 `-s`, 무인 실행을 위한 `--no-ask-user` 및 범위가 지정된 `--allow-tool` / `--allow-url` 권한을 사용합니다.
- 프로덕션 자동화에서는 `--allow-all`을 격리된 샌드박스 전용으로 예약하고 `--assisted-approval`이나 명시적 허용 목록을 사용하십시오.
