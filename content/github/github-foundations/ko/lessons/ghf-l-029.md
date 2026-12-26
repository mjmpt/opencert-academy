---
id: ghf-l-029
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-6.4
lang: ko
title: 저장소 공개 범위와 중요한 브랜치 보호
summary: 저장소 공개 범위 변경의 영향을 평가하고, 검토 요구 사항을 브랜치 보호 또는 규칙 집합과 결합합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/about-repositories
  title: About repositories
  checked: '2026-12-13'
  expect:
  - Public repositories are accessible to everyone
  - Private repositories are only accessible
- url: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/managing-repository-settings/setting-repository-visibility
  title: Setting repository visibility
  checked: '2026-12-13'
  expect:
  - public forks
  - automatically unpublished
- url: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets
  title: About rulesets
  checked: '2026-12-13'
  expect:
  - all applicable rules are enforced
  - most restrictive version
- url: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches
  title: About protected branches
  checked: '2026-12-13'
  expect:
  - passing status checks
  - linear commit history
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
의료 소프트웨어 팀은 오래된 테스트 픽스처가 포함된 저장소가 공개되어 있음을 발견합니다. 해당 픽스처는 내부용으로 사용하려던 것이었습니다. 또한 저장소의 기본 브랜치에 직접 푸시할 수 있어 검토자가 풀 리퀘스트 검사 결과에 의존할 수 없습니다. 팀은 한 가지 설정으로 두 문제가 모두 해결된다고 가정하지 않고 접근을 바로잡고 검토 절차를 마련해야 합니다.
:::

## 알아야 할 내용

### 공개 범위는 저장소를 볼 수 있는 사람을 결정합니다

저장소 공개 범위는 누가 저장소에 접근할 수 있는지를 정하는 경계입니다. 공개 저장소는 인터넷상의 모든 사람이 이용할 수 있습니다. 비공개 저장소는 소유자, 명시적으로 접근 권한을 부여받은 사람, 특정 조직 구성원으로 제한됩니다. 내부 공개 범위는 GitHub Enterprise Cloud의 엔터프라이즈 계정이 소유한 저장소에서 사용할 수 있으며, 엔터프라이즈 내에서 해당 규칙에 따라 저장소를 이용할 수 있게 합니다.

공개 범위를 변경할 때는 영향을 분석해야 합니다. 비공개 저장소를 공개로 바꾸면 GitHub를 방문할 수 있는 누구나 해당 콘텐츠와 기록을 볼 수 있습니다. 사람들은 저장소를 포크할 수 있으며, 작업 기록과 로그도 공개됩니다. 저장소가 비공개 또는 내부에서 공개로 바뀌면 푸시 규칙 집합이 비활성화됩니다. 공개 범위가 변경되면 별과 감시자가 삭제됩니다. 소스 파일 자체가 공개에 적합하더라도 이러한 영향은 운영 기록과 제어에 영향을 줄 수 있습니다.

공개 저장소를 비공개로 바꿔도 기존 공개 포크는 비공개가 되지 않습니다. GitHub는 해당 포크를 새 네트워크로 분리합니다. 요금제에 따라 일부 기능을 사용할 수 없게 될 수 있으며, 게시된 GitHub Pages 사이트가 게시 취소될 수 있습니다. 해당 사이트에 사용자 지정 도메인이 연결되어 있다면 도메인 탈취 위험을 방지하기 위해 공개 범위를 변경하기 전에 DNS를 검토해야 합니다. 따라서 변경 요청에서는 연결된 서비스, 포크, 로그, 보안 설정, 도메인 소유권을 확인해야 합니다.

공개 범위는 비밀 정보 처리의 대안이 아닙니다. 자격 증명이 공개 저장소에 커밋되었다면 저장소를 비공개로 바꿔도 자격 증명이 무효화되거나 이미 확보된 복사본이 제거되지 않습니다. 자격 증명을 발급한 시스템에서 노출된 비밀을 폐기하거나 교체한 다음, 저장소 기록과 사고 대응 의무를 평가하세요. GitHub의 공개 범위 제어는 현재 저장소에 접근할 수 있는 사람을 변경할 뿐, 이전 접근을 되돌릴 수는 없습니다.

### 브랜치 보호는 병합 및 푸시 조건을 정의합니다

브랜치 보호 규칙은 풀 리퀘스트, 검토, 상태 검사, 코드 소유자 검토, 대화 해결, 서명된 커밋, 선형 기록 또는 배포 성공을 요구할 수 있습니다. 푸시, 강제 푸시, 삭제를 제한할 수도 있습니다. 선택한 요구 사항은 팀의 위험에 대응해야 합니다. 소규모 문서 저장소에는 규제 대상 서비스의 릴리스 브랜치와 다른 검토 절차가 필요할 수 있습니다.

기존 브랜치 보호에는 일치 규칙이 있으며 한 번에 하나의 브랜치 보호 규칙만 적용됩니다. 패턴은 이름이 지정된 브랜치 하나 또는 브랜치 이름 그룹을 대상으로 할 수 있습니다. 이 단일 규칙 동작으로 인해 예외와 겹치는 패턴을 이해하기 어려울 수 있습니다. 검토할 때는 일치 패턴을 살펴보고 실제로 어떤 브랜치를 대상으로 하는지 확인하세요. `release/*`에 대한 규칙은 패턴이 `main`에도 일치하지 않는 한 해당 브랜치를 자동으로 보호하지 않습니다.

규칙 집합은 이름이 지정된 규칙 모음이며, 지원되는 요금제에서는 저장소 하나 또는 조직 내 여러 저장소를 대상으로 할 수 있습니다. 하나의 브랜치에 여러 규칙 집합을 적용할 수 있습니다. 규칙 집합과 브랜치 보호 규칙은 함께 작동할 수 있습니다. 적용 가능한 요구 사항이 모두 합산되며, 같은 규칙이 서로 다르게 설정된 경우 더 제한적인 버전이 적용됩니다. 규칙 집합에는 활성 또는 비활성 같은 적용 상태도 있으므로, 적용을 일시적으로 중단하기 위해 기존 규칙 집합을 삭제할 필요는 없습니다.

이러한 합산 방식은 조직 전체 기준을 저장소별 요구 사항과 함께 적용하는 데 유용합니다. 또한 검토자는 적용 가능한 전체 규칙을 살펴봐야 합니다. 규칙 하나만 따로 보면 다른 규칙이 검토 수나 상태 검사를 추가하는 것을 놓칠 수 있습니다. 읽기 권한이 있는 사람은 활성 규칙 집합을 볼 수 있으므로 개발자와 감사자가 브랜치에 적용되는 제어를 파악하는 데 도움이 됩니다.

### 공개 범위와 브랜치 제어는 서로 다른 문제를 해결합니다

저장소 공개 범위는 누가 저장소에 접근할 수 있는지를 결정합니다. 브랜치 제어는 보호된 브랜치에 어떤 변경 사항을 반영할 수 있는지를 결정합니다. 비공개 저장소도 권한이 있는 작성자가 안전하지 않은 직접 푸시를 할 수 있습니다. 공개 저장소에도 강력한 검토 관문을 둘 수 있지만 소스는 계속 공개됩니다. 각 제어를 독립적으로 선택한 다음 요금제, 포크, Actions, Pages, 조직 정책과 어떻게 상호 작용하는지 확인하세요.

## 실제 적용 방식

의료 저장소의 경우 소유자는 먼저 테스트 픽스처에 규제 대상 데이터, 비밀 정보 또는 제거해야 할 다른 항목이 포함되어 있는지 확인합니다. 팀은 사고 대응 절차에 따라 증거를 보존하고, 필요한 경우 노출된 자격 증명을 교체하며, 포크나 게시된 아티팩트를 검토합니다. 사고 대응에 관한 결정을 내린 후에만 소유자가 공개 범위를 변경합니다. 소유자는 Pages와 사용자 지정 도메인 설정을 확인하고 변경 후 원하는 접근 목록이 적용되었는지 확인합니다.

그런 다음 관리자가 기본 브랜치를 보호합니다. 설정 경로는 저장소 **Settings**에서 **Code, planning, and automation** 아래의 **Branches**로 이동하는 것입니다. 브랜치 보호 규칙은 풀 리퀘스트, 검토, 성공적인 CI 상태 검사를 요구할 수 있습니다. 검사 이름은 안정적으로 유지되는 필수 작업에 해당해야 합니다. 팀의 여러 저장소에 동일한 기준이 필요하다면 조직 규칙 집합으로 공통 요구 사항을 적용하고, 저장소 수준 제어로 민감한 코드 경로에 대한 요구 사항을 추가할 수 있습니다.

```text
Target: main
Require pull request before merging: yes
Required approvals: 2
Require status checks: test, security-scan
Require conversation resolution: yes
Allow force pushes: no
Allow deletions: no

Review before save:
- Do the required check names exist on pull requests?
- Can the right reviewers satisfy the approval rule?
- Do any active rulesets add stricter requirements?
```

위 값은 정책 예시이지 보편적인 기본값이 아닙니다. 팀은 요금제에서 지원하는 항목을 확인하고 위험도가 낮은 풀 리퀘스트로 규칙을 시험해야 합니다. 예상한 검사가 표시되는지, 검사가 없으면 병합이 차단되는지, 요구 사항을 충족하는 변경 사항은 병합할 수 있는지 확인해야 합니다. 규칙 집합의 경우 대상, 적용 상태, 우회 주체, 겹치는 규칙 집합을 살펴보세요. 브랜치 보호의 경우 일치하는 브랜치 패턴과 적용되는 단일 규칙을 확인하세요.

| 제어 | 주요 목적 | 변경 전 검토 항목 |
|---|---|---|
| 공개, 비공개 또는 내부 공개 범위 | 저장소 콘텐츠에 접근할 수 있는 사람 설정 | 포크, Pages, 사용자 지정 도메인, Actions 로그, 기능 사용 가능 여부, 데이터 노출 |
| 브랜치 보호 규칙 | 일치하는 브랜치에 푸시 또는 병합 조건 요구 | 패턴 일치, 상태 검사, 검토 요구 사항, 우회 동작, 요금제 지원 |
| 저장소 규칙 집합 | 저장소 대상에 이름이 지정된 규칙 모음 적용 | 대상 선택, 적용 상태, 우회 목록, 기타 적용 가능한 규칙 |
| 조직 규칙 집합 | 선택한 저장소 전반에 기준 적용 | 저장소 선택 및 저장소 수준 규칙과의 상호 작용 |

:::predict 증거: public repository에 내부 테스트 fixture가 들어 있고 `main`에 직접 push할 수 있습니다. 소유자는 fixture가 공개용이 아니라고 확인했습니다. 팀이 해결해야 할 두 가지 별도 제어는 무엇이며 공개 범위 변경만으로 해결할 수 없는 것은 무엇입니까?
답변: 노출된 fixture를 사고 절차에 따라 처리하고 영향 검토 후 repository 공개 범위를 변경한 다음 pull request 및 필수 check 규칙으로 `main`을 보호합니다. 공개 범위 변경은 commit된 자격 증명을 폐기하거나 이미 얻은 사본을 지우지 못합니다.
:::

```oca-lab
{
  "id": "ghf-l-029-repository-boundary",
  "type": "branch",
  "title": "repository 노출 및 검토 제어 복구하기",
  "prompt": "가상 repository 증거를 사용하여 대상 접근 제어와 branch 변경 제어를 구분하세요.",
  "start": "exposure",
  "nodes": {
    "exposure": {
      "prompt": "public repository에 내부 테스트 fixture가 있습니다. 소유자는 공개용이 아니었다고 확인합니다. 공개 범위 수정 전후에 무엇을 해야 합니까?",
      "choices": [
        {
          "label": "repository를 즉시 private으로 바꾸고 fixture가 기본 페이지에서 보이지 않으므로 사고를 종료합니다.",
          "verdict": "avoid",
          "outcome": "fork, 복사된 데이터, 자격 증명, 연결 서비스가 검토되지 않은 채 남을 수 있습니다.",
          "explain": "공개 범위를 변경하기 전에 영향 분석이 필요하며 이전 접근을 되돌리지는 못합니다."
        },
        {
          "label": "사고 절차에 따라 증거를 보존하고 fixture 및 기록의 노출을 평가합니다. 그런 다음 소유자가 공개 범위를 변경하고 fork, 로그, Pages, 영향받은 자격 증명을 검토합니다.",
          "verdict": "best",
          "outcome": "팀은 사고의 과거 노출과 현재 대상 범위를 별도로 처리합니다.",
          "explain": "공개 범위 변경은 향후 repository 접근을 제한하지만 과거 접근을 취소하거나 자격 증명을 폐기할 수 없습니다.",
          "next": "branch-control"
        }
      ]
    },
    "branch-control": {
      "prompt": "노출 대응 후에도 `main`은 직접 push를 허용하며 팀은 병합 전 CI 검증을 원합니다. 이 두 번째 문제에 맞는 제어는 무엇입니까?",
      "choices": [
        {
          "label": "적용 가능한 branch protection rule 또는 ruleset을 추가해 pull request, 검토, 안정적인 CI check를 요구하고 차단 및 준수 변경을 모두 테스트합니다.",
          "verdict": "best",
          "outcome": "기본 branch에 명시적인 검토 및 검증 경로가 생깁니다.",
          "explain": "branch 제어는 branch에 들어오는 변경을 관리하고 repository 공개 범위는 콘텐츠에 접근할 수 있는 대상을 관리합니다."
        },
        {
          "label": "branch는 열어 두고 repository만 private으로 바꾸면 안전하지 않은 직접 push를 막을 수 있습니다.",
          "verdict": "avoid",
          "outcome": "권한 있는 작성자는 여전히 의도된 검토 조건 없이 push할 수 있습니다.",
          "explain": "공개 범위와 branch 보호는 서로 다른 문제를 해결합니다."
        }
      ]
    }
  }
}
```

:::warning 흔히 발생하는 문제
- **비공개 설정으로 공개 노출을 되돌릴 수 있다고 여기는 경우.** 자격 증명을 교체하고 복사본, 포크, 로그, 사고 대응 의무를 별도로 평가하세요.
- **Pages 또는 DNS를 확인하지 않고 공개 범위를 변경하는 경우.** 변경 전에 게시된 사이트와 사용자 지정 도메인을 검토하세요.
- **공개 포크도 원본과 함께 비공개가 된다고 가정하는 경우.** 기존 공개 포크는 계속 공개되며 새 네트워크로 분리됩니다.
- **`main`와 일치하지 않는 패턴으로 해당 브랜치를 보호하는 경우.** 실제 사용하는 정확한 브랜치 이름에 패턴을 적용해 확인하세요.
- **적용 가능한 여러 규칙 집합 중 하나만 살펴보는 경우.** 요구 사항이 합산되므로 모든 활성 규칙과 브랜치 보호를 함께 평가하세요.
- **결과를 보고하지 않는 상태 검사를 요구하는 경우.** 적용 전에 테스트 풀 리퀘스트에서 검사 이름이 표시되는지 확인하세요.
:::

:::exam-lens 시험 핵심 내용
- 공개, 비공개, 엔터프라이즈 내부 저장소 공개 범위를 설명합니다.
- 어느 방향으로든 공개 범위를 변경할 때의 운영상 결과를 파악합니다.
- 주어진 작업 흐름에 맞는 검토, 검사, 선형 기록, 서명된 커밋 등의 브랜치 요구 사항을 선택합니다.
- 적용 가능한 브랜치 보호 규칙 하나와 여러 겹으로 적용되는 규칙 집합을 구별합니다.
- 보호된 브랜치를 대상으로 하는 모든 규칙의 결합된 효과를 평가합니다.
:::

## 요약

- 공개 범위는 저장소 콘텐츠에 접근할 수 있는 사람을 관리하며 후속 영향을 미칩니다.
- 공개 범위를 변경해도 유출된 자격 증명이 폐기되거나 공개 포크가 비공개가 되지 않습니다.
- 브랜치 보호는 일치하는 브랜치에 병합 및 푸시 조건을 적용합니다.
- 여러 규칙 집합이 브랜치 보호와 함께 적용될 수 있으며, 중복된 규칙은 더 엄격한 쪽이 우선합니다.
- 변경 검토 시 패턴, 검사, 우회, Pages, 포크, 요금제 지원을 확인하세요.
