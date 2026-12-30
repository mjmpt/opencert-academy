---
id: ghs-l-3.2
exam: github-advanced-security
lang: ko
title: "공급망 경고, EPSS 우선순위 지정, Dependabot security updates 및 캠페인"
summary: "CVSS, EPSS 악용 예측 및 도달 가능성 분석을 사용하여 Dependabot 경고를 트리아지하고, Dependabot security updates로 최소 패치를 자동화하며, Security campaigns를 통해 대규모 수정을 조율합니다."
---

:::brief 60개 마이크로서비스에 걸친 월요일 오전 CVE 홍수
주말 동안 두 개의 새로운 취약점이 GitHub Advisory Database에 등록되었습니다. 권고 A는 문서 생성기에서만 사용하는 `devDependencies` 내부 XML 파서의 CVSS 점수 9.8 취약점이며, EPSS 점수는 0.1%입니다. 권고 B는 28개 서비스의 프로덕션에서 실행 중인 HTTP 라우터의 CVSS 점수 7.5 취약점이며, EPSS 점수는 84%이고 야생에서 활발한 악용이 확인되었습니다. CVSS 심각도만을 트리아지 대기열 기준으로 삼으면 엔지니어들이 악용되지 않는 개발 도구를 먼저 쫓느라 프로덕션 API를 노출된 채 두게 됩니다.
:::

## Dependabot 경고가 트리거되고 컨텍스트를 제공하는 방식

**Dependabot alerts**는 리포지토리의 기본 브랜치 dependency graph를 모니터링하고 패키지 버전이 **GitHub Advisory Database**의 알려진 취약점과 일치할 때마다 유지 관리자에게 알립니다. 경고는 리포지토리의 **Security** 탭에 나타나며 조직 **Security Overview** 보기로 롤업됩니다.

각 Dependabot 경고는 엔지니어가 수정 사항을 작성하기 전에 필요한 컨텍스트를 제공합니다.

- **영향 받는 매니페스트 또는 스냅샷 경로**: 종속성을 도입한 정확한 `package-lock.json`, `go.sum` 또는 제출된 빌드 대상을 표시합니다.
- **권고 메타데이터**: **GHSA** 및 **CVE** 식별자, **CVSS** 심각도(`Critical`, `High`, `Moderate`, `Low`), **EPSS** 점수, 영향 범위 및 **최초 패치 버전(first patched version)**을 나열합니다.
- **종속성 범위(Dependency scope)**: 에코시스템 잠금 파일이 범위 메타데이터를 보존하는 경우 패키지가 `runtime`(프로덕션) 범위에 있는지 `development`(빌드/테스트 전용) 범위에 있는지 나타냅니다.
- **취약한 호출 / 도달 가능성(Reachability)**: 지원되는 언어와 권고에 대해 GitHub는 단순히 상위 패키지를 설치하는 것을 넘어 코드베이스가 실제로 취약한 함수를 가져와 호출하는지 분석합니다.

## CVSS, EPSS 및 도달 가능성으로 우선순위 지정

순전히 CVSS에만 의존하면 결함이 도달 가능하고 악용 가능하다고 가정한 이론적 최악의 영향을 측정하기 때문에 심각한 경고 피로를 유발합니다. **CVSS**, **EPSS(Exploit Prediction Scoring System)**, **종속성 범위** 및 **도달 가능성**을 결합하면 실제 위험에 엔지니어링 시간을 집중할 수 있습니다.

| 우선순위 지정 신호 | 측정 대상 | 강점 | 단독 사용 시 한계 |
|---|---|---|---|
| **CVSS 심각도** | 내재적 기술 영향 (기밀성, 무결성, 가용성) | 규정 준수 SLA를 위한 표준화된 기준 | 실제 악용 존재 여부나 코드 도달 가능성을 무시함 |
| **EPSS 확률 및 백분위수** | 30일 이내에 CVE가 야생에서 악용될 데이터 기반 확률 | High(7.x) CVSS에서도 활발히 무기화된 CVE를 강조함 | CVE를 대상으로 하며 새로 공개된 제로데이는 빠르게 급등할 수 있음 |
| **종속성 범위 (`runtime` 대 `dev`)** | 패키지가 프로덕션에 배포되는지 아니면 테스트/도구에서만 실행되는지 여부 | 빌드 전용 도구의 우선순위를 빠르게 낮춤 | CI에서 실행되는 일부 개발 패키지는 여전히 빌드 파이프라인 위험을 가짐 |
| **도달 가능성 (취약한 호출)** | 리포지토리 코드가 취약한 심볼을 호출하는지 확인하는 정적 검사 | 사용되지 않는 전이적 함수에 대한 불필요한 긴급성 감소 | 일부 선택된 언어와 권고에 대해서만 지원됨 |

월요일 오전 시나리오에서는 권고 B(`runtime`, CVSS 7.5, EPSS 84%)가 권고 A(`devDependencies`, CVSS 9.8, EPSS 0.1%)보다 즉시 우선순위가 높습니다. GitHub UI나 Security Overview에서 EPSS 임계값(`epss_percentage:>0.5` 또는 EPSS 기준 정렬 등)과 범위(`scope:runtime`)를 사용해 Dependabot 경고를 직접 정렬하고 필터링할 수 있습니다.

:::exam-lens Dependabot security updates와 version updates 구분하기
GH-500에서는 **Dependabot security updates**와 **Dependabot version updates**를 명확히 분리해 두세요.
- **Dependabot security updates**는 **`dependabot.yml` 파일이 필요하지 않습니다**(단, `assignees`, `labels`, `groups` 같은 `dependabot.yml` 옵션으로 PR을 사용자 지정할 수는 있음). 이는 **미해결 Dependabot 경고가 존재할 때만** 자동으로 실행되며, 호환성 깨짐을 최소화하기 위해 취약한 패키지만 **최소 패치 버전**으로 올리려 합니다.
- **Dependabot version updates**는 리포지토리에 `.github/dependabot.yml`을 체크인해야 하며, 취약점이 **전혀 없을 때도** 종속성을 최신 릴리스로 유지하기 위해 예약된 PR을 엽니다.
:::

## Dependabot security updates로 수정 자동화

**Dependabot security updates**가 활성화되면 GitHub는 새로운 Dependabot 경고가 발생할 때마다 영향을 받은 매니페스트와 잠금 파일을 취약하지 않은 가장 낮은 버전으로 업데이트하는 풀 리퀘스트를 열려고 시도합니다. 운영 및 시험 문제에서 알아두어야 할 주요 메커니즘은 다음과 같습니다.

- **호환성 점수(Compatibility scores)**: Dependabot이 보안 업데이트 PR을 생성할 때 동일한 버전 업데이트를 수행한 퍼블릭 GitHub 리포지토리 전반의 CI 테스트 통과율로 계산된 **호환성 점수**를 표시합니다. 99% 호환성 점수는 검토자가 빠르게 병합할 수 있는 확신을 줍니다.
- **그룹화된 보안 업데이트(Grouped security updates)**: 하나의 다중 패키지 프레임워크 권고에 대해 리포지토리에 15개의 개별 보안 PR을 쏟아내는 대신, **그룹화된 보안 업데이트**는 관련 패치를 더 적은 수의 풀 리퀘스트로 결합합니다(조직 보안 구성 또는 `.github/dependabot.yml`을 통해 구성).
- **전이적 종속성 업데이트**: 취약한 라이브러리가 전이적인 경우 Dependabot은 직접 상위 패키지를 업데이트하면 안전한 버전을 가져오는지 확인하거나, 상위 패키지의 버전 제약 조건이 패치된 버전을 허용할 때 잠금 파일 해석을 직접 업데이트합니다.
- **비활성 리포지토리 자동 비활성화**: 컴퓨팅 자원을 절약하고 오래된 PR이 쌓이는 것을 방지하기 위해 GitHub는 장기간 활동이 없는 리포지토리(예: 커밋, PR 상호 작용 또는 보안 업데이트 병합이 없는 상태가 90일 지속)에서 Dependabot 업데이트를 자동으로 비활성화합니다.

:::warning `dependabot.yml`만으로 보안 경고가 비활성화되지 않는 이유
`.github/dependabot.yml`에 `ignore` 규칙을 추가하면 Dependabot이 무시된 종속성이나 메이저 업데이트에 대한 **업데이트 풀 리퀘스트**를 여는 것은 중지되지만, 해제되거나 **자동 트리아지 규칙(auto-triage rule)**으로 처리되지 않는 한 Security 탭의 **Dependabot alerts**는 여전히 열립니다. `dependabot.yml`은 경고 생성이 아니라 풀 리퀘스트 자동화를 제어한다는 점을 항상 기억하세요(생성된 PR이 병합될 때 경고를 자동으로 닫는 것 제외).
:::

## Security campaigns로 대규모 수정 조율

긴급 권고가 8개 팀이 소유한 28개의 프로덕션 리포지토리에 영향을 미칠 때 개별 경고 알림은 이메일 필터에 묻히기 쉽습니다. **Security campaigns**(GitHub Code Security 또는 Secret Protection이 있는 GitHub Team 및 Enterprise 조직에서 사용 가능)를 사용하면 보안 관리자가 대상 경고를 추적 가능한 수정 캠페인으로 묶을 수 있습니다.

1. 조직 전반에서 미해결 경고를 필터링(예: 프로덕션 리포지토리 전반의 `runtime` Dependabot 경고 또는 높은 EPSS 경고)하고 선택하여 명확한 **제목**, **수정 지침**, **캠페인 관리자** 및 **마감일**이 있는 캠페인을 만듭니다.
2. GitHub는 리포지토리 유지 관리자에게 알리고 각 리포지토리의 Security 탭과 **Security Overview** 내부에 캠페인 진행률 표시줄을 표시합니다.
3. 팀이 Dependabot 보안 업데이트 PR을 병합함에 따라 경고가 자동으로 `fixed`로 닫히며 수동 스프레드시트 추적 없이 캠페인 완료율이 실시간으로 업데이트됩니다.

:::predict 확인 전에 예측해 보기: 조직이 `npm` 버전 업데이트를 위해 `.github/dependabot.yml` 내부에 `open-pull-requests-limit: 5`를 구성했고 현재 리포지토리에 5개의 미해결 버전 업데이트 PR이 있습니다. 이때 `express`에 치명적 CVE가 발생하여 Dependabot 경고가 열렸습니다. Dependabot security updates가 해당 `open-pull-requests-limit`에 의해 차단될까요?
아니요. Dependabot **security updates**는 `dependabot.yml`에서 **version updates**용으로 구성된 `open-pull-requests-limit`과 무관한 자체 별도 풀 리퀘스트 한도(기본적으로 최대 10개의 동시 미해결 보안 업데이트 PR)를 가집니다(보안 업데이트 동작을 별도로 재정의하지 않는 한). 다만 호환되지 않는 상위 제약 조건으로 인해 보안 업데이트 PR이 깔끔하게 해결되지 않으면 직접 상위 패키지를 수동으로 업그레이드해야 합니다.
:::

## CLI를 통해 EPSS 조회 및 보안 업데이트 트리거

보안 팀은 `gh api`를 사용하여 조직 전반의 높은 EPSS 미해결 경고를 검사하고 Dependabot security updates 활성화 상태를 확인합니다.

```bash
# List open runtime Dependabot alerts in an org sorted by EPSS score descending
gh api --paginate "orgs/octo-cloud/dependabot/alerts?state=open&scope=runtime" \
  --jq '[.[] | {
    repo: .repository.name,
    pkg: .security_vulnerability.package.name,
    severity: .security_vulnerability.severity,
    epss_pct: (.security_advisory.epss.percentage // 0),
    patched: .security_vulnerability.first_patched_version.identifier
  }] | sort_by(-.epss_pct) | .[:10]'

# Enable Dependabot security updates on a specific repository
gh api --method PUT repos/octo-cloud/api-gateway/automated-security-fixes
```

`PUT /repos/{owner}/{repo}/automated-security-fixes`는 이미 Dependabot alerts가 활성화된 리포지토리 전반에서 프로그래밍 방식으로 Dependabot security updates를 켠다는 점에 주목하세요.

## 월요일 CVE 홍수 해결

EPSS 기반 트리아지와 자동화된 업데이트를 적용하면 60개 마이크로서비스의 경고 물결을 깔끔하게 해결할 수 있습니다.

- **즉각 조치 (권고 B, CVSS 7.5, EPSS 84%, `runtime`)**: `/orgs/{org}/dependabot/alerts?state=open&scope=runtime`을 쿼리하고, 영향을 받은 28개 API 리포지토리 모두에서 **Dependabot security updates**가 활성화되어 있는지 확인한 뒤, 48시간 마감일이 있는 **Security campaign**을 시작하여 서비스 소유자가 높은 호환성 점수를 가진 최소 버전 PR의 우선순위를 정하고 병합하도록 합니다.
- **후순위 조치 (권고 A, CVSS 9.8, EPSS 0.1%, `dev`)**: CI에서 XML 파서가 신뢰할 수 없는 입력에 대해 호출되는지 검토하고, 그렇지 않다면 프로덕션 팀을 호출하는 대신 일반 스프린트 종속성 유지 관리 중에 패치하도록 일정을 잡습니다.
