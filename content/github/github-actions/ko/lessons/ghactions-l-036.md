---
id: ghactions-l-036
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-4
lang: ko
title: 워크플로 토큰의 범위를 작업에 맞게 설정하기
summary: 실행마다 발급되는 GITHUB_TOKEN을 이해하고, 필요한 저장소 권한만 부여하며, 해당 토큰의 권한이 충분하지 않을 때는 GitHub App 또는 PAT를 선택합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/tutorials/authenticate-with-github_token
  title: Use GITHUB_TOKEN for authentication in workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Use the permissions key in your workflow file to modify permissions for the GITHUB_TOKEN
  - minimum required permissions
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - permissions
  - The permissions are then adjusted based on any configuration within the workflow file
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
문서 저장소에는 링크를 확인하는 워크플로 하나와 지원 양식으로 제출된 이슈에 레이블을 지정하는 워크플로 하나가 있습니다. 링크 검사기에는 저장소 콘텐츠 권한만 필요하고, 레이블 지정 작업에는 이슈 쓰기 권한이 필요합니다. 보안 팀은 두 작업 모두 광범위한 토큰 권한을 상속한다는 사실을 발견하고, 기본 제공 `GITHUB_TOKEN`의 개념과 수명 주기, 최소 권한 권한 설계를 명확히 설명해 달라고 요청합니다.
:::

## 알아야 할 내용

### 토큰의 역할과 수명

`GITHUB_TOKEN`은(는) GitHub와 상호작용하기 위해 워크플로 작업에 제공되는 GitHub App 설치 액세스 토큰입니다. GitHub는 워크플로 실행마다 토큰을 생성하며, 워크플로의 `permissions` 키를 통해 토큰 권한을 설정할 수 있습니다. 이 토큰은 저장소 파일에 저장하거나 실행 간에 복사하는 영구 자격 증명이 아닙니다. 작업이 실행되는 동안 민감한 정보로 취급하세요. 토큰을 출력하거나 아티팩트에 넣거나 관련 없는 서비스에 사용하지 마세요.

이 토큰은 저장소 컨텍스트에서 GitHub Actions 앱을 나타내며, 저장소 또는 조직 정책에서 허용하는 권한과 워크플로에서 요청한 범위를 가집니다. 이는 사용자 계정과 연결되고 해당 사용자의 권한 부여와 토큰에 설정된 범위에 따라 접근 권한이 정해지는 개인 액세스 토큰(PAT)과 다릅니다. PAT는 개별 워크플로 실행이 끝난 뒤에도 유효할 수 있고 단일 저장소를 넘어 접근 권한을 제공할 수도 있습니다. `GITHUB_TOKEN`으로 수행할 수 없는 지원 작업에 PAT가 필요한 경우도 있지만, 자격 증명 수명 주기를 관리해야 하므로 기본 대체 수단으로 사용해서는 안 됩니다.

### 워크플로 및 작업 수준의 권한

`permissions`을(를) 사용해 접근 권한을 정의하세요. 워크플로 수준에서는 작업들의 기본 권한을 설정합니다. 작업 수준 맵에서는 특정 작업에 필요한 접근 권한을 부여할 수 있습니다. 권한을 지정하면 목록에 없는 권한은 모두 `none`(으)로 설정됩니다. 따라서 간결하고 명시적인 권한 목록은 암묵적으로 광범위한 권한을 부여하는 것보다 감사하기 쉽습니다. 일반적인 권한 영역에는 `contents`, `issues`, `pull-requests`, `checks`, `packages`이(가) 있으며, 지원되는 경우 각각 읽기 또는 쓰기 접근 권한을 설정할 수 있습니다.

예를 들어 저장소 코드를 체크아웃하려면 일반적으로 `contents: read` 권한이 필요합니다. 이슈 레이블을 만들려면 `issues: write` 권한이 필요합니다. 토큰을 사용한다는 이유만으로 작업에 `contents: write` 권한을 부여해서는 안 되며, `write-all` 권한을 부여하면 실제 필요한 기능을 파악하기 어렵습니다. 워크플로 전체에 최소 권한을 기본값으로 설정하고, 특정 작업에 추가 권한이 필요한 경우 해당 작업에만 부여할 수 있습니다. 조직 또는 저장소 설정에서 추가 제한을 적용할 수 있으며, 워크플로는 정책에서 거부한 권한을 부여할 수 없습니다.

워크플로에서 입력값으로 토큰을 명시적으로 전달하지 않아도 작업은 `github.token` 컨텍스트를 통해 토큰에 접근할 수 있습니다. 따라서 화면에 표시되는 `with: token` 필드만 검토해서는 충분하지 않습니다. 작업에서 실행되는 모든 액션과 스크립트가 작업 토큰을 사용할 수 있으므로 이를 모두 고려하세요. 쓰기 권한이 있는 작업에는 신뢰할 수 없는 서드파티 코드를 포함하지 말고, 저장소의 공급망 정책에 따라 액션을 고정하고 검토하세요.

### GITHUB_TOKEN과 PAT 중 선택하기

권한이 작업을 수행하기에 충분하다면 현재 저장소 내 작업에는 `GITHUB_TOKEN`을(를) 우선 사용하세요. 작업 수준 범위 지정과 워크플로 통합으로 수동 저장한 자격 증명을 만들고 교체할 필요를 줄일 수 있습니다. 기본 제공 토큰으로 수행할 수 없는 작업이나 저장소 간 설계에 더 넓은 접근 권한이 필요한 경우에만 GitHub App 설치 토큰 또는 PAT를 사용하세요. 해당 자격 증명에는 필요한 저장소와 권한만 부여하고, 비밀로 저장하며, 교체와 폐기 계획을 마련하세요.

PAT는 단순히 `GITHUB_TOKEN`보다 더 강력한 형태가 아닙니다. 소유자, 수명, 권한 모델이 다른 별개의 자격 증명입니다. PAT는 사용자와 연결된 권한을 가질 수 있고 실행이 끝난 뒤에도 유효할 수 있으므로, 실수로 노출되면 영향 범위가 더 넓어질 수 있습니다. 워크플로에서 다른 저장소에 접근해야 한다면 조직 정책에 따라 GitHub App 설치 토큰 또는 범위를 좁힌 세분화된 PAT를 검토하세요. 하나의 통합을 지원하려고 모든 워크플로 작업의 권한을 확대하지 마세요.

## 실제 작동 방식

문서 검사기는 추적 중인 파일을 읽습니다. 레이블 지정 작업은 저장소 메타데이터를 읽고 이슈를 업데이트합니다. 팀은 워크플로 수준에서 읽기 전용 콘텐츠 접근 권한을 부여한 다음, 레이블 지정 작업에만 이슈 쓰기 권한을 부여합니다. 토큰은 환경 변수를 사용해 GitHub CLI에 전달하므로 명령 텍스트에 비밀 값을 직접 넣지 않습니다.

```yaml
name: Repository maintenance
on:
  workflow_dispatch:
permissions:
  contents: read
jobs:
  check-docs:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/check-links.sh
  label-issue:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      issues: write
    steps:
      - name: Add support label
        env:
          GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}
        run: gh issue edit 42 --add-label triaged
```

워크플로 수준 권한을 설정하면 기본적으로 콘텐츠에 대한 읽기 전용 접근 권한이 부여됩니다. 두 번째 작업의 명시적 맵에는 해당 작업에 필요한 추가 `issues: write` 권한이 포함되며, 생략된 권한은 해당 작업에서 사용할 수 없습니다. 실제 워크플로에서는 이슈 번호를 고정된 예시 값이 아니라 검증된 이벤트 입력에서 가져와야 합니다. 이 예시에서는 권한 결정을 명확히 보여 주기 위해 고정된 번호를 사용합니다. `GH_TOKEN` 환경 변수는 GitHub CLI에서 사용되며, 비밀 값은 스크립트 본문에 기록되지 않습니다.

검토는 작업에서 필요한 권한을 역으로 추적하는 방식으로 진행됩니다. 검사기에는 저장소 콘텐츠 권한이 필요하며 릴리스를 만들 이유는 없습니다. 레이블 지정 작업에는 이슈 쓰기 권한이 필요하지만 저장소 콘텐츠를 수정할 필요는 없습니다. 그런 다음 팀은 저장소 및 조직 정책을 확인하고 각 작업이 실행하는 액션을 살펴봅니다. 이후 기능에서 패키지 게시가 필요해지면 게시 작업에만 패키지 권한을 추가하세요. 관련 없는 작업의 기본 권한은 변경하지 마세요.

기본 제공 토큰으로 요청된 작업을 수행할 수 없다면 어떤 API 또는 저장소 경계 때문에 권한이 부족한지 기록하세요. 그런 다음 승인된 GitHub App 또는 PAT를 선택하고, 저장소 접근 권한과 권한 범위를 제한하고, 비밀 저장소에 보관하며, 누가 이를 교체할지 문서화하세요. 자격 증명이 유출되면 즉시 폐기하거나 교체하고 워크플로 로그와 아티팩트를 확인하세요. 수명이 짧은 기본 제공 토큰도 실행 중에는 주의해서 다뤄야 합니다.

### 자격 증명 비교

| 자격 증명 | ID 및 범위 | 일반적인 선택 |
|---|---|---|
| `GITHUB_TOKEN` | 워크플로의 저장소 컨텍스트에서 설정된 작업 권한을 갖는 GitHub Actions 앱 토큰 | 워크플로 저장소 내의 일반적인 저장소 작업 |
| GitHub App 설치 토큰 | 설치 및 권한 경계가 적용되는 앱 ID | 선택한 저장소 또는 통합이 필요한 관리형 자동화 |
| 개인 액세스 토큰 | 설정된 계정 또는 저장소 접근 권한을 갖는 사용자 연결 자격 증명 | 승인된 대안으로 해결할 수 없는 특정 작업 |

### 작동 진단: 두 job의 token 권한 분리하기

link checker와 issue labeler는 같은 workflow를 공유하지만 같은 token 권한이 필요하다는 뜻은 아닙니다. checker는 추적 파일을 읽으므로 workflow의 contents 읽기 기본 권한을 사용할 수 있습니다. labeler는 label을 추가하기 위해 issues 쓰기 권한이 필요하지만 contents 쓰기는 필요하지 않습니다. workflow와 job 수준에서 유효한 권한을 검토하세요. job 수준 권한 mapping은 해당 job이 받는 권한을 바꾸며 생략된 권한은 none이 됩니다.

보이는 token 입력만이 아니라 각 job에서 실행되는 코드도 확인합니다. workflow가 with를 통해 전달하지 않아도 action은 github.token에 접근할 수 있습니다. 신뢰할 수 없는 action이 쓰기 권한이 있는 labeler job에서 실행되면 job token 접근도 위험에 포함됩니다. 권한을 넓히기 전에 job을 분리하거나 신뢰할 수 없는 action을 읽기 전용 job으로 옮기세요.

:::predict 증거: check-docs는 추적 파일만 읽고 label-issue는 issue label을 추가해야 합니다. 현재 workflow는 두 job에 모두 contents: write와 issues: write를 부여합니다. 명시된 작업에 맞는 권한 변경은 무엇입니까?
workflow에는 읽기 전용 contents 기본 권한을 설정하고 issues: write는 label-issue에만 부여합니다. checker에는 쓰기 권한이 필요 없고 labeler에는 contents: write가 필요하지 않습니다. 쓰기 권한 job의 모든 action이 context를 통해 github.token에 접근할 수 있으므로 검토합니다.
:::

:::warning 흔히 발생하는 문제
- **모든 작업에 동일한 접근 권한이 필요하다고 가정합니다.** 읽기 전용 기본 권한을 설정하고 쓰기 작업을 수행하는 작업에만 추가 접근 권한을 부여하세요.
- **권한 오류를 해결하려고 `write-all`을(를) 사용합니다.** 실패한 API 작업을 파악하고 해당 작업에 필요한 구체적인 권한을 부여하세요.
- **액션에 토큰을 명시적으로 전달하지 않으면 액션이 토큰을 볼 수 없다고 생각합니다.** 액션은 `github.token`에 접근할 수 있습니다. 작업 내 모든 액션을 토큰의 신뢰 경계에 포함해 취급하세요.
- **같은 저장소에서 하는 일반 작업에 PAT를 사용합니다.** 먼저 `GITHUB_TOKEN`을(를) 사용하고 필요한 최소 권한을 설정하세요.
- **PAT를 실행 범위 토큰으로 취급합니다.** PAT에는 별도의 수명 주기, 소유자, 범위, 폐기 요건이 있습니다.
- **워크플로 YAML이 엔터프라이즈 정책을 덮어쓴다고 가정합니다.** 조직 및 저장소 설정에서 실행에 허용되는 권한을 제한할 수 있습니다.
:::

:::exam-lens 시험 핵심
- `GITHUB_TOKEN`이(가) 워크플로 작업에 제공되며 권한을 설정할 수 있음을 설명합니다.
- 생략된 권한의 효과를 포함해 워크플로 수준 및 작업 수준 권한 맵을 파악합니다.
- 이슈 변경에 필요한 `issues: write`처럼 API 작업에 맞는 최소 권한을 선택합니다.
- Actions 앱 토큰과 사용자 연결 PAT를 구분하고 자격 증명 수명 주기의 위험을 파악합니다.
- 액션은 명시적 입력이 없어도 컨텍스트를 통해 토큰에 접근할 수 있음을 기억합니다.
:::

## 요약

- 범위가 충분하다면 저장소 내 일반 작업에는 실행의 `GITHUB_TOKEN`을(를) 사용합니다.
- 권한을 명시적으로 설정하고 작업 수행에 필요한 권한만 각 작업에 부여합니다.
- 컨텍스트를 통해 토큰에 접근할 수 있으므로 작업의 모든 액션을 감사합니다.
- PAT는 사용자와 연결되어 별도로 관리되므로, 정당한 필요가 있을 때만 사용합니다.
- 워크플로 토큰 접근 권한을 추가로 제한하는 조직 및 저장소 정책을 준수합니다.
