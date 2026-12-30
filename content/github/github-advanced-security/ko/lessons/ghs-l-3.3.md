---
id: ghs-l-3.3
exam: github-advanced-security
lang: ko
title: "Dependency Review, 병합 전 검사 및 라이선스 규정 준수 검증"
summary: "Dependency Review로 풀 리퀘스트의 매니페스트 및 잠금 파일 diff를 검사하고 actions/dependency-review-action을 사용하여 심각도, 패키지, 범위 및 SPDX 라이선스 게이트를 강제합니다."
---

:::brief 풀 리퀘스트 병합 후 발생한 법무 및 AppSec 에스컬레이션
한 프론트엔드 엔지니어가 풀 리퀘스트에서 PDF 렌더링용 npm 패키지 하나를 추가했는데, 잠금 파일 diff가 1,400줄에 달했습니다. 아무 검토자도 `package-lock.json`을 한 줄씩 스크롤해 보지 않았기 때문에 풀 리퀘스트는 `main`에 병합되었습니다. 이틀 후 Dependabot이 전이적 하위 패키지에서 두 건의 high 심각도 경고를 발생시켰고, 법무팀은 중첩된 종속성 중 하나에 회사의 독점 SaaS 배포 정책과 호환되지 않는 **AGPL-3.0** 라이선스가 포함되어 있음을 발견했습니다.
:::

## 공급망 가시성을 풀 리퀘스트로 앞당기기

Dependabot alerts는 매니페스트 변경 사항이 반영된 **후에** `main`을 보호하므로 팀이 병합 후 핫픽스나 법적 재작업을 수행해야 합니다. **Dependency review**(종속성 검토, GitHub.com 퍼블릭 리포지토리에서는 무료이며 프라이빗 및 인터널 조직 리포지토리의 경우 **GitHub Code Security**에 포함)는 공급망 검사를 풀 리퀘스트 검토 워크플로 내부로 직접 이동시킵니다.

풀 리퀘스트가 지원되는 매니페스트나 잠금 파일을 수정할 때마다 GitHub는 기준 브랜치와 헤드 브랜치 간의 구조화된 **종속성 diff**를 계산하고 풀 리퀘스트의 **Files changed** 탭 안에 **Dependency review** 패널을 표시합니다. 검토자는 다음을 확인할 수 있습니다.

- 잠금 파일 내부의 **직접** 및 **간접(전이적)** 종속성 전반에서 **추가, 제거 및 업데이트된 패키지**.
- 심각도 배지와 함께 GitHub Advisory Database에서 매핑된 **알려진 취약점**.
- **라이선스 메타데이터**(`MIT`, `Apache-2.0`, `BSD-3-Clause`, `GPL-3.0` 또는 `UNKNOWN` 같은 SPDX 식별자).
- **패키지 성숙도 신호**: 릴리스 날짜/경과 기간(검토자가 새로 만들어진 패키지나 의심스러운 타이포스쿼팅 패키지를 식별하는 데 도움) 및 해당 버전을 사용하는 피종속 프로젝트 수.

시각적 diff는 사람 검토자에게 도움이 되지만, 마감 압박 속에서 사람이 경고를 놓칠 수 있습니다. Dependency Review를 자동화된 CI 강제 적용과 결합하면 권고 메타데이터가 필수 병합 게이트로 전환됩니다.

| 기능 | Dependency review (PR UI 리치 diff) | `actions/dependency-review-action` | 병합 후 Dependabot alerts |
|---|---|---|---|
| **실행 시점** | PR `Files changed` 탭의 대화형 보기 | `pull_request`에서 실행되는 자동화된 GitHub Actions 검사 | 기본 브랜치의 지속적 모니터링 |
| **자동 병합 차단** | 아니요 (검토자를 위한 정보성 UI) | 예 (브랜치 보호 / 규칙 세트 필수 검사와 결합 시) | 아니요 (병합 후 경고) |
| **취약점 심각도 검사** | 알려진 모든 권고 표시 | 구성 가능한 임계값 (`fail-on-severity`) | 일치하는 모든 권고 보고 |
| **SPDX 라이선스 규칙 적용** | 탐지된 라이선스 표시 | `deny-licenses` 또는 `allow-licenses` 적용 | 라이선스를 검사하지 않음 |
| **전이적 잠금 파일 차분 평가** | 예 | 예 (컴파일 빌드용 Dependency Submission API 스냅샷 포함) | 예 |

:::exam-lens Dependency Review 및 라이선스 정책 규칙의 전제 조건
GH-500에서는 Dependency Review를 권장하기 전에 두 가지 아키텍처 전제 조건을 확인하세요.
1. 리포지토리에서 **Dependency graph**가 활성화되어 있어야 합니다(프라이빗/인터널 리포지토리의 경우 **GitHub Code Security** 라이선스도 필요).
2. `actions/dependency-review-action`에서 **`allow-licenses`와 `deny-licenses`는 상호 배타적**이므로 동일한 단계에 두 입력을 모두 지정할 수 없습니다. `MIT`, `Apache-2.0` 또는 `BSD-3-Clause`만 허용하는 엄격한 규제 제품의 경우 허용 목록(`allow-licenses`)을 선택하고, `GPL-3.0` 및 `AGPL-3.0` 같은 특정 카피레프트 라이선스만 금지되는 경우 거부 목록(`deny-licenses`)을 선택하세요.
:::

## `actions/dependency-review-action`으로 강제 적용 자동화

dependency review를 필수 상태 검사로 만들려면 `pull_request`에서 트리거되는 GitHub Actions 워크플로를 추가하고 리포지토리 **규칙 세트(ruleset)** 또는 브랜치 보호 규칙 내부에서 해당 검사를 필수로 지정하세요. `permissions` 블록과 주요 구성 입력에 주목하세요.

```yaml
name: Dependency Review Gate
on:
  pull_request:
    branches: [ main, "release/*" ]

permissions:
  contents: read
  pull-requests: write

jobs:
  dependency-review:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Enforce vulnerability, license, and package policies
        uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: high
          fail-on-scopes: runtime
          deny-licenses: GPL-3.0, AGPL-3.0, LGPL-3.0
          deny-packages: pkg:npm/event-stream, pkg:npm/ua-parser-js@0.7.29
          warn-only: false
          comment-summary-in-pr: on-failure
```

각 입력의 동작 방식을 이해하면 배포 중 잘못된 가정을 방지할 수 있습니다.

- **`fail-on-severity`**: 추가되거나 업데이트된 종속성이 선택한 임계값(`low`, `moderate`, `high` 또는 `critical`) 이상의 취약점을 도입하면 검사를 실패 처리합니다.
- **`fail-on-scopes`**: 검사가 `runtime` 종속성에서만 실패할지 아니면 `development` 종속성에서도 실패할지 제어합니다(기본값은 `runtime` 평가). 잠금 파일에 범위 메타데이터가 없으면 패키지는 보수적으로 `runtime`으로 취급되는 경우가 많습니다.
- **`deny-licenses` 대 `allow-licenses`**: 탐지된 SPDX 라이선스 문자열을 검사합니다. 법무팀이 알 수 없거나 사용자 지정 라이선스에 대한 명시적 승인을 요구할 때는 **`allow-licenses`**를 사용하세요(`allow-dependencies-licenses`를 통해 면제되지 않는 한 `UNKNOWN` 패키지는 `allow-licenses` 검사에서 실패함).
- **`deny-packages` 및 `deny-groups`**: CVE가 할당되기 전이라도 Package URL(`purl`)을 통해 손상된 것으로 알려진 패키지나 특정 npm/Maven 네임스페이스를 차단합니다.
- **`comment-summary-in-pr`**: PR에 직접 간결한 Markdown 표를 게시하며(`always`, `on-failure` 또는 `never`), 워크플로 토큰에 `pull-requests: write` 권한이 필요합니다. 신뢰할 수 없는 포크에서 `pull-requests: write`가 제한되는 포크된 퍼블릭 리포지토리 PR의 경우 `comment-summary-in-pr: never`를 설정하거나 댓글 단계를 명시적으로 보호하세요.
- **`warn-only: true`**: 도입 첫 주 동안 팀이 노이즈 많은 `UNKNOWN` 라이선스 메타데이터를 정리하거나 `allow-dependencies-licenses`에 기존 라이선스 예외를 문서화하는 동안 병합을 차단하지 않고 정책 위반을 수집하고 PR 댓글을 게시하는 데 유용합니다.
- **`external-dependency-submission-wait-timeout`**: `actions/dependency-review-action`을 Dependency Submission API를 통해 Maven/Gradle 스냅샷을 제출하는 별도의 빌드 작업 또는 워크플로와 결합할 때, 기준 브랜치와 비교하기 전에 액션이 헤드 커밋의 종속성 스냅샷을 기다리도록 구성합니다.

## Dependency Review API 및 Submission API로 컴파일 빌드 처리

해석된 잠금 파일을 커밋하지 않는 Java(Maven/Gradle), C/C++ 또는 Rust 프로젝트(또는 조건부 빌드 플래그가 종속성을 변경하는 경우)에서는 풀 리퀘스트의 정적 매니페스트 diff가 전이적 패키지를 볼 수 없습니다. GitHub는 CI에서 두 API의 결합을 지원합니다.

1. PR 워크플로에서 프로젝트를 빌드하고 에코시스템 액션(`gradle/actions/dependency-submission` 또는 `advanced-security/maven-dependency-submission-action` 등)을 사용하여 헤드 커밋의 해석된 종속성 스냅샷을 **Dependency Submission API**에 제출합니다.
2. **Dependency Review REST API**(`GET /repos/{owner}/{repo}/dependency-graph/compare/{basehead}`) 또는 제출된 스냅샷을 기다리거나 읽도록 구성된 `actions/dependency-review-action`을 사용하여 제출된 스냅샷을 기준 브랜치의 dependency graph와 비교합니다.

:::warning `actions/dependency-review-action`의 포크 PR 토큰 제한
기여자가 퍼블릭 리포지토리의 외부 **포크(fork)**에서 풀 리퀘스트를 열면 GitHub는 보안을 위해 `pull_request` 워크플로에 읽기 전용 `GITHUB_TOKEN`을 제공합니다. 종속성 비교 검사 자체는 `contents: read`로 성공하더라도, 포크 PR에 대해 보호되거나 비활성화되지 않으면 `comment-summary-in-pr: on-failure` 또는 `always` 설정이 403 권한 오류로 PR 댓글 게시에 실패합니다.
:::

## CLI로 Dependency Review REST API 테스트하기

플랫폼 엔지니어는 워크플로 게이트를 적용하기 전에 `gh api`를 사용하여 터미널에서 직접 브랜치 간 종속성 비교를 테스트할 수 있습니다.

```bash
# Compare dependencies between main and a feature branch using the Dependency Review API
gh api "repos/octo-web/storefront/dependency-graph/compare/main...feature/pdf-export" \
  --jq '.[] | {
    change: .change_type,
    pkg: .package_url,
    license: .license,
    vulns: ([.vulnerabilities[]?.severity] | join(","))
  }'
```

`.change_type`(`added`, `removed`), `.license` 및 `.vulnerabilities`를 검사하면 `actions/dependency-review-action`이 풀 리퀘스트 차분에서 정확히 무엇을 보는지 확인할 수 있습니다.

:::predict 확인 전에 예측해 보기: 개발자가 `express`를 `4.17.1`(알려진 moderate 취약점이 있었음)에서 `4.19.2`(패치됨)로 업그레이드하는 PR을 열었는데, `package-lock.json`에는 이미 `main`에 있던 무관한 패키지 `lodash`의 기존 `high` 취약점이 그대로 남아 있습니다. 워크플로는 `fail-on-severity: high`로 `actions/dependency-review-action@v4`를 실행합니다. 이 PR은 실패합니까?
아니요. Dependency Review 비교 엔진은 PR diff에서 **변경된** 종속성(`express`의 `4.19.2`)만 평가합니다. `lodash`는 이미 `main`에 정확히 같은 버전으로 존재했고 이 PR에서 추가되거나 업데이트되지 않았으므로 Dependency Review 검사는 통과합니다.
:::

## 향후 라이선스 및 전이적 문제 예방

병합 후 발생한 법무 및 AppSec 에스컬레이션으로 돌아가면 다음과 같이 조치합니다.

- **Dependency Review 활성화 및 `actions/dependency-review-action@v4` 추가**: `pull_request`의 모든 리포지토리 워크플로에 `fail-on-severity: high`와 `deny-licenses: GPL-3.0, AGPL-3.0`(또는 법무팀이 승인한 명시적 `allow-licenses` 정책)을 설정하여 추가합니다.
- **`dependency-review` 작업 상태 검사 필수 지정**: `main` 및 `release/*`를 대상으로 하는 조직 리포지토리 규칙 세트에서 해당 상태 검사를 필수로 지정하여 자동화된 전이적 취약점 및 라이선스 검증 없이 대형 잠금 파일 diff가 병합되지 않도록 합니다.
