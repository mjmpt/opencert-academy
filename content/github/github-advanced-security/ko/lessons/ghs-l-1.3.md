---
id: ghs-l-1.3
exam: github-advanced-security
lang: ko
title: "GitHub 전반에서 보안 경고 탐지, 트리아지 및 대응하기"
summary: "리포지토리 Security 탭과 조직 Security Overview 보기를 탐색하고, 시크릿, Dependabot 및 코드 스캐닝 경고가 트리거되고 해결되는 방식을 이해하며, GitHub CLI로 트리아지를 자동화합니다."
---

:::brief 화요일 오전 보안 운영 트리아지
AppSec 당직 엔지니어가 Slack을 열자 간밤의 활동에서 세 개의 별도 알림이 도착해 있습니다. 새로 공개된 권고로 인해 내부 Node 서비스 전반에 42개의 Dependabot 경고가 발생했고, CodeQL PR 스캔이 API 라우트에서 경로 탐색(path-traversal) 결함을 표시했으며, 파트너 웹훅이 보관된 지원 리포지토리에서 활성 토큰을 보고했습니다. 세 경고를 모두 동일한 해제 워크플로로 처리하거나 리포지토리 탭 하나만 확인하면 관련 위치를 놓치고 격리가 지연됩니다.
:::

## GitHub가 보안 경고를 탐지하고 그룹화하는 방식

GitHub는 세 가지 보호 엔진의 결과를 각 리포지토리의 **Security** 탭(코드 품질 보기가 활성화된 조직에서는 **Security and quality**로도 표시됨)에 집중시키고, **Security Overview**에서 조직 및 엔터프라이즈 전반으로 집계합니다. 경고는 하나의 통합 작업 공간에 표시되지만, 각 경고 유형은 문제를 탐지하는 방식, 모니터링하는 브랜치, 그리고 자동으로 닫히는 시점이 서로 다릅니다.

- **Secret Protection 경고 (secret scanning)**: **모든 브랜치에 걸친 전체 Git 기록**과 이슈 제목/설명/댓글, 풀 리퀘스트 제목/설명/댓글, GitHub Discussions, 위키 및 시크릿 gist를 스캔합니다. 이전 커밋의 시크릿은 이후 커밋이 해당 줄을 삭제하더라도 계속 읽을 수 있으므로, HEAD에서 시크릿을 제거해도 secret scanning 경고는 **자동으로 닫히지 않습니다**. 자격 증명을 해지한 후 사람이나 API 호출이 명시적으로 경고를 해결(resolve)해야 합니다.
- **Dependabot alerts (공급망)**: **기본 브랜치**의 dependency graph를 모니터링합니다. 추적 중인 패키지와 일치하는 새 권고가 **GitHub Advisory Database**에 등록되거나 커밋이 기본 브랜치의 매니페스트/잠금 파일을 업데이트할 때마다 경고가 트리거됩니다. 취약한 패키지를 패치된 버전으로 업데이트하는 수정 사항을 병합하면 Dependabot 경고가 자동으로 닫힙니다.
- **Code Security 경고 (code scanning / CodeQL / SARIF)**: CodeQL이나 SARIF 파일을 업로드하는 타사 도구가 분석한 코드를 평가합니다. 분석된 브랜치의 새 커밋이 표시된 데이터 흐름을 수정하거나 취약한 코드를 제거하고 다음 분석이 실행되면 GitHub는 경고를 자동으로 `fixed`로 표시합니다.

| 경고 속성 | Secret Protection 경고 | Dependabot 경고 | Code Security 경고 (CodeQL/SARIF) |
|---|---|---|---|
| **브랜치 적용 범위** | 모든 브랜치와 전체 Git 기록, 이슈, PR, 위키, 토론 | 기본 브랜치 dependency graph | 분석된 브랜치 및 풀 리퀘스트 |
| **코드 수정 시 자동 종료** | 아니요 (자격 증명이 Git 기록에 남으므로 해지 후 명시적으로 닫아야 함) | 예 (기본 브랜치가 취약 버전 이후로 업데이트될 때) | 예 (브랜치 재분석에서 결함 제거가 확인될 때) |
| **중복 처리** | 커밋/파일 전반의 동일한 시크릿 발생을 경고 위치(locations)로 그룹화 | 매니페스트 및 취약한 패키지별로 그룹화 | 커밋/PR 전반의 동일한 결과를 핑거프린트화 |
| **유효한 해제(dismissal) 사유** | `revoked`, `false_positive`, `wont_fix`, `used_in_tests` | `fix_started`, `inaccurate`, `no_bandwidth`, `not_used`, `tolerable_risk` | `false positive`, `won't fix`, `used in tests` |

:::exam-lens HEAD에서 시크릿을 삭제해도 경고가 열려 있는 이유
전형적인 GH-500 문제는 개발자가 구성 파일에서 API 키를 제거하는 패치를 커밋했는데도 secret scanning 경고가 왜 `open` 상태로 남아 있는지 묻습니다. CodeQL이나 Dependabot과 달리 secret scanning은 **모든 브랜치의 모든 과거 커밋**을 검사합니다. 새 커밋에서 키를 제거해도 이전 커밋은 그대로 남기 때문에 시크릿은 여전히 노출되어 있습니다. 팀은 먼저 공급자 측에서 자격 증명을 **해지 및 교체(revoke and rotate)**한 다음 경고를 `revoked`로 닫아야 합니다.
:::

## 조직 전체 트리아지를 위한 Security Overview 탐색

개별 리포지토리 Security 탭을 확인하는 방식은 리포지토리 수가 몇 개를 넘어가면 확장되지 않습니다. **Security Overview**는 조직이나 엔터프라이즈에서 사용자가 볼 수 있는 권한이 있는 모든 리포지토리의 경고 상태, 활성화 적용 범위 및 수정 추세를 집계합니다(지표는 코드/종속성 보기의 경우 기본 브랜치를, 시크릿의 경우 전체 기록 경고를 반영합니다).

주요 Security Overview 관점은 다음과 같습니다.

1. **Overview 및 Risk 보기**: CodeQL, Dependabot, Secret Protection 전반의 미해결 경고를 요약하며 critical/high 취약점이나 활성 시크릿이 가장 많이 집중된 리포지토리를 강조합니다. 리포지토리 가시성, 팀 소유권, 사용자 지정 속성 또는 경고 심각도로 필터링할 수 있습니다.
2. **Coverage 보기**: 기능이 아직 활성화되지 않은 사각지대를 식별하여, 어떤 리포지토리에 push protection, secret scanning, Dependabot alerts, Dependabot security updates 또는 CodeQL이 빠져 있는지 보여줍니다.
3. **Detection, Remediation 및 Prevention 보기**: push protection이 리포지토리에 도달하기 전에 차단한 시크릿 수, 수정된 경고 대 해제된 경고 수, 평균 해결 시간(MTTR) 등 시간 경과에 따른 추세를 보여줍니다.
4. **Assessments 보기**: GitHub Secret Protection을 구매하기 전에 시크릿 노출을 평가하는 조직을 위해 무료 **Secret risk assessment**를 제공합니다.

:::warning Security Overview의 권한 범위 지정
Security Overview는 리포지토리 수준 권한을 따릅니다. 개발자는 자신이 액세스할 수 있는 리포지토리의 지표와 경고만 보는 반면, **조직 소유자(organization owners)**와 **보안 관리자(security manager)** 역할을 부여받은 사용자는 리포지토리 전반의 조직 전체 적용 범위와 경고 요약을 봅니다. 엔지니어가 중요 서비스에 대해 Security Overview에 경고가 0개로 표시된다고 보고할 때는 스캐너 실패를 가정하기 전에 해당 팀 역할과 경고 액세스 권한부터 확인하세요.
:::

## 경고 대응 워크플로와 해제(dismissal) 위생

일관된 트리아지는 경고 피로를 방지하는 동시에 규정 준수 검토를 위한 감사 가능한 기록을 만듭니다. 새 경고를 트리아지할 때는 4단계 대응 루프를 따르세요.

1. **노출 및 도달 가능성 확인**: 시크릿 경고의 경우 **유효성 상태**(`active`, `inactive` 또는 `unknown`)를 확인하고 경고에 연결된 모든 **위치(locations)**(커밋 SHA, 파일 경로 또는 이슈 댓글)를 확장해 확인합니다. Dependabot 경고의 경우 CVSS 심각도, **EPSS** 악용 확률 및 코드베이스에서 취약한 함수에 도달 가능한지 확인합니다. CodeQL 경고의 경우 경고 보기에서 소스-싱크(source-to-sink) 데이터 흐름 경로를 추적합니다.
2. **소유권 할당 및 위험 격리**: 리포지토리 유지 관리자에게 경고를 할당하거나 관련 경고를 목표 기한이 있는 **Security campaign**(보안 캠페인)으로 묶습니다. 활성 시크릿의 경우 리포지토리 정리를 시도하기 전에 즉시 ID 또는 클라우드 공급자에서 자격 증명을 교체하세요.
3. **원본에서 수정**: Dependabot 보안 업데이트 PR을 병합하거나, CodeQL 또는 Copilot Autofix 패치를 적용하거나, 하드코딩된 시크릿을 제거하고 조직 정책상 해지 후 blob 제거가 필요하면 `git filter-repo`로 Git 기록을 다시 작성합니다.
4. **종료를 정확하게 문서화**: 대시보드 수치를 줄이기 위해 실제 취약점을 `false_positive`로 닫지 마세요. GitHub는 각 경고를 해제한 사람, 선택한 해제 사유, 선택적 해제 주석 및 타임스탬프를 **조직 감사 로그(organization audit log)**에 기록합니다. 조직이 CodeQL 또는 Dependabot/Secret Protection에 대해 **경고 해제 요청(alert dismissal requests)**을 활성화한 경우, 개발자는 닫기 전에 보안 검토자의 승인을 기다리는 해제를 제안할 수 있습니다.

:::predict 확인 전에 예측해 보기: 한 AWS 액세스 키 경고에 3개 브랜치에 걸쳐 14개의 위치가 표시됩니다. AWS IAM에서 키를 교체하고 해당 단일 경고를 `revoked`로 닫으면, 나머지 13개의 별도 경고를 더 닫아야 합니까?
아니요. GitHub는 커밋, 브랜치 및 파일 전반의 동일한 시크릿 발생을 하나의 secret scanning 경고 아래의 **위치(locations)**로 그룹화합니다. 자격 증명을 한 번 교체하고 해당 경고를 닫으면 추적된 14개 위치가 모두 함께 해결되지만, 브랜치 전반에서 Git 기록을 제거할 계획이라면 해당 위치들을 계속 확인해야 합니다.
:::

## GitHub CLI로 경고 조회 및 트리아지하기

보안 팀은 `gh api`를 사용하여 리포지토리 전반의 경고 인벤토리를 티켓이나 일일 트리아지 보고서로 정기적으로 가져옵니다. 각 경고 엔진마다 별도의 REST 엔드포인트와 쿼리 매개변수를 사용한다는 점에 유의하세요.

```bash
# 1. List open secret scanning alerts with active validity in a repository
gh api "repos/octo-fintech/support-archive/secret-scanning/alerts?state=open&validity=active" \
  --jq '.[] | {number: .number, secret_type: .secret_type, validity: .validity, created_at: .created_at}'

# 2. List all locations (commits, files, lines) for secret scanning alert #12
gh api repos/octo-fintech/support-archive/secret-scanning/alerts/12/locations \
  --jq '.[] | {type: .type, path: .details.path, commit: .details.commit_sha}'

# 3. List critical or high open Dependabot alerts across an organization
gh api "orgs/octo-fintech/dependabot/alerts?state=open&severity=critical,high&per_page=100" \
  --jq '.[] | {repo: .repository.name, package: .security_vulnerability.package.name, severity: .security_vulnerability.severity, epss: .security_advisory.epss.percentage}'

# 4. List open CodeQL / code scanning alerts on the default branch
gh api "repos/octo-fintech/payments-api/code-scanning/alerts?state=open&ref=refs/heads/main" \
  --jq '.[] | {number: .number, rule: .rule.id, severity: .rule.security_severity_level, path: .most_recent_instance.location.path}'
```

각 명령이 서로 다른 트리아지 요구를 겨냥하는 방식에 주목하세요. `validity=active`로 시크릿 경고를 필터링하면 살아 있는 자격 증명이 즉시 드러나고, `/locations`를 가져오면 해당 시크릿을 보유한 모든 브랜치와 커밋이 밝혀지며, `severity=critical,high`로 `orgs/{org}/dependabot/alerts`를 쿼리하면 한 명의 보안 엔지니어가 영향을 받은 42개 Node 서비스를 몇 초 만에 검사할 수 있습니다.

## 화요일 트리아지 대기열 마무리

이 경고 메커니즘을 적용하면 간밤의 세 가지 알림이 모두 깔끔하게 해결됩니다.

- **보관된 지원 리포지토리의 활성 파트너 토큰**: 리포지토리가 보관(archived)되었더라도 `active` 시크릿은 교체될 때까지 유효합니다. 파트너 포털에서 즉시 토큰을 해지하고, `/locations`를 검사하여 의존하는 다른 시스템이 없는지 확인한 뒤, 경고를 `revoked`로 표시합니다(API 쓰기 권한이 필요한 경우에만 일시적으로 보관을 해제했다가 다시 보관).
- **PR의 경로 탐색 CodeQL 경고**: CodeQL이 병합 전에 결함을 표시했으므로 개발자가 파일 경로를 검증하고 정규화할 때까지 PR을 차단 상태로 유지합니다. 수정 후 다시 스캔되면 경고가 자동으로 닫힙니다.
- **Node 서비스 전반의 42개 Dependabot 경고**: 심각도와 EPSS 순으로 정렬하여 `/orgs/{org}/dependabot/alerts`를 쿼리하고, 영향을 받은 리포지토리에 Dependabot security updates를 활성화하거나 가장 높은 EPSS 경고를 **Security campaign**으로 묶어 서비스 소유자가 목표 SLA 내에 수정하도록 합니다.
