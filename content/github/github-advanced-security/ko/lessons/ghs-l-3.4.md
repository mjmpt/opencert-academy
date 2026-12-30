---
id: ghs-l-3.4
exam: github-advanced-security
lang: ko
title: "공급망 정책, Dependabot 권한, 웹훅 및 SIEM 통합"
summary: "사용자 지정 보안 구성으로 조직 전반의 공급망 보안을 거버넌스하고, Dependabot 시크릿 및 프라이빗 레지스트리 액세스를 격리하며, Dependabot 웹훅과 API를 외부 SIEM 및 티켓팅 시스템과 통합합니다."
---

:::brief 다중 조직 보안 거버넌스 및 SIEM 통합 프로젝트
한 금융 서비스 그룹이 세 개의 GitHub Enterprise Cloud 조직에 걸쳐 240개의 리포지토리를 운영하고 있습니다. 프라이빗 npm 및 Maven 패키지는 퍼블릭 인터넷 러너에서 접근할 수 없는 내부 Artifactory 레지스트리에 있으며, 중앙 SOC는 실시간 Dependabot 경고 이벤트를 Jira와 Splunk로 전달해야 합니다. 한편 여러 팀이 레거시 리포지토리에서 Dependabot alerts를 계속 비활성화하거나, Dependabot이 읽을 수 없는 일반 Actions 시크릿 안에 레지스트리 토큰을 저장하고 있습니다.
:::

## 보안 구성(Security configurations)으로 공급망 정책 표준화

240개 리포지토리에서 종속성 설정을 개별적으로 관리하면 구성 드리프트가 발생하기 쉽습니다. 조직 소유자와 **보안 관리자(security managers)**는 조직 **Settings** -> **Advanced Security** -> **Configurations** 아래에서 공급망 기능을 중앙에서 거버넌스합니다.

- **GitHub 권장(GitHub-recommended) 구성**: 선택된 리포지토리 전반에 GitHub의 기본값을 적용합니다(리포지토리 가시성 및 라이선스에 적합하게 Dependency graph, Dependabot alerts, Dependabot security updates 및 핵심 Advanced Security 기능을 활성화).
- **사용자 지정 보안 구성(Custom security configurations)**: 관리자가 공급망 제어 전반에 걸쳐 정확한 상태(`Enabled`, `Disabled`, `Not set`)와 **적용 잠금(enforcement locks)**을 설정할 수 있습니다.
  - **Dependency graph** 및 **Automatic dependency submission**(지원되는 에코시스템용)
  - **Dependabot alerts**
  - **Dependabot security updates** 및 **Grouped security updates**
  - 동일한 통합 정책 개체 내의 **Secret Protection** 및 **Code Security** 설정
- **새 리포지토리의 기본 정책**: 새로 생성되는 프라이빗/인터널 또는 퍼블릭 리포지토리의 기본값으로 사용자 지정 구성을 할당하고, 리포지토리 관리자가 로컬에서 재정의할 수 없도록 타협 불가 규칙을 **Enforced**(적용됨)로 표시합니다.

| 거버넌스 메커니즘 | 범위 | 핵심 기능 | 강제 적용 권한 |
|---|---|---|---|
| **사용자 지정 보안 구성** | 조직 리포지토리 (현재 및 신규 생성) | Dependency graph, Dependabot alerts, security updates 및 grouped security updates의 균일한 활성화 | 로컬 리포지토리 관리자 변경에 대한 설정 잠금(`Enforced`) 지원 |
| **엔터프라이즈 보안 정책** | GitHub Enterprise 산하 여러 조직 | 기능 가용성, 자체 호스팅/Actions 러너 정책 및 조직 전체 기본값 제어 | 조직 전반에서 기준 기능을 제한하거나 의무화 |
| **Dependabot 자동 트리아지 규칙** | 조직 전체 경고 스트림 | CVE, CWE, 심각도, EPSS 또는 범위 기준과 일치하는 경고를 자동 해제하거나 표시 | 리포지토리별 편집 없이 일관된 트리아지 규칙 자동화 |
| **리포지토리 규칙 세트** | 선택된 리포지토리 또는 조직 전반의 브랜치 | PR 병합 전에 `Dependency Review` 상태 검사를 요구 | `actions/dependency-review-action`이 통과할 때까지 병합 차단 |

## Dependabot 권한, 시크릿 및 프라이빗 레지스트리 관리

팀이 **Actions secrets** 아래에 Artifactory 또는 프라이빗 npm 자격 증명을 저장하고 Dependabot이 이를 이용해 인증하기를 기대할 때 빈번한 운영 장애가 발생합니다. 자동화된 종속성 업데이트가 임의의 CI 배포 시크릿을 공유하지 않도록 **Dependabot은 자체 격리된 시크릿 저장소를 유지**합니다.

1. **Dependabot 시크릿 (`Settings` -> `Secrets and variables` -> `Dependabot`)**: **리포지토리** 또는 **조직** 수준(선택된 프라이빗/모든 리포지토리에 범위 지정)에서 자격 증명을 추가합니다. `.github/dependabot.yml`의 `registries` 섹션 내부에서 `${{secrets.ARTIFACTORY_TOKEN}}`을 사용해 이를 참조합니다.
2. **신뢰할 수 없는 PR 토큰 제한 (`GITHUB_TOKEN`)**: Dependabot이 풀 리퀘스트를 열 때 `pull_request`에 의해 트리거되는 워크플로는 **읽기 전용 `GITHUB_TOKEN`**을 받으며 일반 GitHub Actions 리포지토리 시크릿에 대한 액세스 권한을 받지 **않습니다**(손상된 업스트림 종속성의 설치 스크립트가 PR CI 중에 배포 키를 유출하는 것을 방지). Dependabot PR에서 명시적으로 시크릿이 필요한 워크플로는 비권한 테스트 토큰을 **Dependabot 시크릿**에 저장하거나(특정 보안 구성 하에서만 Dependabot 트리거 워크플로에서 액세스 가능) 엄격한 체크아웃 안전장치를 갖춘 `pull_request_target`으로 권한 단계를 옮겨야 합니다.
3. **자체 호스팅 러너를 통한 프라이빗 네트워크 액세스**: 내부 Artifactory 또는 Nexus 서버가 퍼블릭 엔드포인트 없이 프라이빗 VPC 내부에 있는 경우, 리포지토리 또는 조직 Dependabot 설정에서 **자체 호스팅 러너**(또는 Azure/AWS 프라이빗 네트워킹으로 연결된 GitHub Actions 대형 러너)를 사용하는 **Dependabot on Actions**를 구성하여 Dependabot 업데이트 작업이 프라이빗 네트워크 경계 내부에서 실행되도록 합니다.

아래는 조직 **Dependabot 시크릿**을 사용하여 내부 Artifactory npm 레지스트리에 인증하는 `.github/dependabot.yml` 예시 조각입니다.

```yaml
version: 2
registries:
  internal-npm:
    type: npm-registry
    url: https://artifactory.internal.example/artifactory/api/npm/npm-virtual/
    token: ${{secrets.ARTIFACTORY_NPM_TOKEN}}

updates:
  - package-ecosystem: "npm"
    directory: "/"
    registries:
      - internal-npm
    schedule:
      interval: "weekly"
```

:::warning Actions 시크릿과 Dependabot 시크릿의 혼동
리포지토리의 **Actions** 시크릿 아래에 이미 `ARTIFACTORY_NPM_TOKEN`이 저장되어 있더라도, **Dependabot** 시크릿 아래에 구체적으로 `ARTIFACTORY_NPM_TOKEN`을 추가(또는 해당 리포지토리와 조직 수준 Dependabot 시크릿 공유)할 때까지 `.github/dependabot.yml`은 `401 Unauthorized` 또는 누락된 시크릿 오류로 인증에 실패합니다.
:::

## 웹훅, REST 및 GraphQL을 통한 공급망 이벤트 통합

5분마다 모든 리포지토리를 폴링하지 않고 Splunk, Jira 또는 ServiceNow에 자동으로 피드를 공급하려면 실시간 이벤트용 **GitHub 웹훅**과 조정(reconciliation)용 **REST** 또는 **GraphQL API**를 결합하세요.

- **웹훅(Webhooks)**: 조직 또는 GitHub App 웹훅을 **`dependabot_alert`**(`created`, `dismissed`, `fixed`, `reopened`, `auto_dismissed`, `auto_reopened` 시 발생), **`repository_vulnerability_alert`** 및 **`security_advisory`** 이벤트에 구독합니다. Jira 티켓이나 Splunk 이벤트를 생성하기 전에 수집 서비스에서 `X-Hub-Signature-256` HMAC 헤더를 검증하세요.
- **REST API 조정**: 광범위한 개인 액세스 토큰 대신 **`Dependabot alerts: read`** 권한이 부여된 **GitHub App** 설치 토큰을 사용하여 `GET /orgs/{org}/dependabot/alerts`(또는 엔터프라이즈 규모에서는 `GET /enterprises/{enterprise}/dependabot/alerts`)를 쿼리하는 주기적 조정 작업을 예약합니다.
- **GraphQL API**: 단일 왕복으로 중첩된 종속성 매니페스트 경로, 보안 권고 세부 정보 및 리포지토리 메타데이터가 필요할 때 `repository.vulnerabilityAlerts`를 쿼리합니다.

:::exam-lens 최소 권한 통합 토큰 선택
GH-500에서 200개 이상의 리포지토리에 걸쳐 외부 티켓팅 또는 SIEM 플랫폼을 Dependabot 경고에 연결하는 방법을 묻는 경우, 사용자 **개인 액세스 토큰(PAT)**보다 **GitHub App**(세분화된 읽기 전용 권한인 `Dependabot alerts: read` 및 `Secret scanning alerts: read`와 웹훅 구독 결합)을 우선 선택하세요. GitHub App은 직원 계정의 수명 주기에 종속되지 않으며, 더 높은 속도 제한(rate limits)을 제공하고, 좁은 리포지토리/조직 권한을 강제합니다.
:::

## GitHub CLI로 정책 및 경고 통합 감사하기

관리자는 SOC 자동화 팀에 엔드포인트를 인계하기 전에 보안 구성 연결을 확인하고, Dependabot 시크릿을 검사하며, 조직 경고 쿼리를 테스트합니다.

```bash
# List custom security configurations defined in an organization
gh api orgs/octo-finance/code-security/configurations \
  --jq '.[] | {id: .id, name: .name, enforcement: .enforcement, dependabot_alerts: .dependabot_alerts, dependabot_security_updates: .dependabot_security_updates}'

# List Dependabot secret names configured at the organization level (values are never returned)
gh api orgs/octo-finance/dependabot/secrets \
  --jq '.secrets[] | {name: .name, visibility: .visibility, updated_at: .updated_at}'

# Query newly opened Dependabot alerts across an enterprise for SIEM reconciliation
gh api "enterprises/octo-group/dependabot/alerts?state=open&per_page=50" \
  --jq '.[] | {org: .repository.owner.login, repo: .repository.name, number: .number, severity: .security_vulnerability.severity, created_at: .created_at}'
```

`orgs/{org}/dependabot/secrets`가 시크릿 값을 노출하지 않고 메타데이터(`name`, `visibility`, `updated_at`)만 반환하므로 감사자가 자격 증명 교체 위생을 안전하게 확인할 수 있다는 점에 주목하세요.

:::predict 확인 전에 예측해 보기: 한 조직이 `Dependabot alerts: Enabled`로 **사용자 지정 보안 구성**을 만들고 **Enforced**로 표시한 뒤 240개 리포지토리 모두에 적용했습니다. 이후 한 리포지토리 관리자가 리포지토리 Settings를 열어 레거시 마이크로서비스 하나에서 Dependabot alerts를 비활성화하려고 합니다. 어떤 일이 일어납니까?
리포지토리 Settings에서 해당 토글이 **잠겨**(그리고 REST API를 통해서도 차단됨) 있습니다. 조직 보안 구성이 `Dependabot alerts: Enabled`를 강제 적용하고 있으므로 리포지토리 관리자는 로컬에서 이를 비활성화할 수 없으며, 조직 구성을 수정하거나 할당 해제하는 조직 소유자 또는 보안 관리자만 해당 상태를 변경할 수 있습니다.
:::

## 금융 그룹의 거버넌스 설계 제공

네 가지 요소를 모두 결합하면 보안 운영팀과 엔지니어링팀의 요구 사항을 모두 충족할 수 있습니다.

- **강제 적용된 보안 구성으로 드리프트 방지**: Dependency graph, Dependabot alerts, Dependabot security updates 및 grouped security updates가 활성화되고 **Enforced**로 설정된 조직 **사용자 지정 보안 구성**을 만들어 세 조직 모두에서 새 리포지토리의 기본값으로 설정합니다.
- **Artifactory 토큰 격리 및 도달 가능성 유지**: 조직 **Dependabot 시크릿** 아래에 `ARTIFACTORY_NPM_TOKEN`과 Maven 자격 증명을 저장하고, `dependabot.yml` `registries`에서 이를 참조하며, 회사 네트워크 내부의 **자체 호스팅 Actions 러너**에서 Dependabot을 실행합니다.
- **Jira 및 Splunk로 경고를 안전하게 스트리밍**: 최소 권한 읽기 권한을 사용해 `/enterprises/{enterprise}/dependabot/alerts`에 대한 예약 조정으로 뒷받침되는 `dependabot_alert` 웹훅(`X-Hub-Signature-256`으로 검증)을 구독하는 전용 **GitHub App**을 설치합니다.
