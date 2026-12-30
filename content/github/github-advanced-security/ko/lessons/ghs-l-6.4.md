---
id: ghs-l-6.4
exam: github-advanced-security
lang: ko
title: "REST 및 GraphQL API를 통한 CodeQL 워크플로 및 보안 거버넌스 자동화"
summary: "일괄 기본 설정과 재사용 가능한 Actions 워크플로를 사용하여 수백 개의 리포지토리로 CodeQL을 확장하고, GitHub REST 및 GraphQL API로 보안 태세 및 SARIF 파이프라인을 자동화합니다."
---

:::brief 600개 리포지토리 전반의 CodeQL 및 규정 준수 보고 관리
한 클라우드 소프트웨어 회사는 3개의 GitHub 조직에 걸쳐 600개의 리포지토리를 보유하고 있습니다. 600개의 개별 `.github/workflows/codeql.yml` 파일을 수동으로 관리하면 CodeQL 액션 버전이 업그레이드될 때마다 유지 관리 혼란이 발생하며, 경영진은 열려 있는 모든 Critical/High CodeQL 및 Dependabot 경고를 내부 위험 데이터 웨어하우스로 매일 밤 자동 내보내기를 원합니다. 중앙에서 관리되는 **재사용 가능한 워크플로(reusable workflows)**, 일괄 **기본 설정(default setup)** API, 페이지네이션된 **REST 및 GraphQL** 쿼리를 결합하면 스캐닝과 거버넌스를 모두 깔끔하게 확장할 수 있습니다.
:::

## CodeQL 확장: 일괄 기본 설정 vs. 재사용 가능한 워크플로

수백 개의 리포지토리를 운영하는 조직은 동일한 `.github/workflows/codeql.yml` 파일을 수동으로 복사해 붙여 넣는 방식을 피해야 합니다. 대신 두 가지 중앙 집중식 패턴을 짝지어 사용하십시오.

1. **대규모 기본 설정(표준 리포지토리용)**: 조직 **Security Configuration**(또는 Code Scanning Default Setup REST API)을 사용하여 YAML 파일 없이 적격한 리포지토리 전반에 CodeQL을 활성화하고 관리합니다. GitHub이 CodeQL 엔진 업데이트, 언어 감지 및 예약 주기를 자동으로 처리합니다.
2. **중앙에서 관리되는 재사용 가능한 워크플로(`workflow_call`) + 공유 `codeql-config.yml`(고급 리포지토리용)**: 사용자 지정 빌드 플래그, 자체 호스팅 러너 또는 사용자 지정 쿼리 팩이 필요한 리포지토리의 경우 중앙 거버넌스 리포지토리 내부에 버전이 지정된 하나의 재사용 가능한 워크플로(예: `acme-org/security-workflows/.github/workflows/reusable-codeql.yml@v2`)와 중앙 CodeQL 구성(`.github/codeql/org-config.yml`)을 배치합니다. 개별 리포지토리는 `@v2`가 업데이트될 때 모든 변경 사항을 상속받는 최소한의 12줄 호출자 워크플로만 커밋합니다.

```yaml
# Caller workflow in an application repository (.github/workflows/codeql.yml)
name: "Org Standard CodeQL"
on:
  push:
    branches: ["main"]
  pull_request:
    branches: ["main"]
  schedule:
    - cron: "20 4 * * 1"

jobs:
  codeql:
    permissions:
      actions: read
      contents: read
      security-events: write
    uses: acme-org/security-workflows/.github/workflows/reusable-codeql.yml@v2
    with:
      language: java-kotlin
      build-mode: manual
      build-command: "mvn -B package -DskipTests"
```

호출자 작업의 `permissions` 블록에 주목하십시오. 재사용 가능한 워크플로는 호출자가 명시적으로 부여한 수준 이상으로 권한을 높일 수 없으므로 SARIF 업로드가 성공하려면 호출자(또는 워크플로 기본값)에 `security-events: write`를 선언해야 합니다.

중앙 거버넌스 리포지토리(`acme-org/security-workflows/.github/workflows/reusable-codeql.yml`) 내부에서 재사용 가능한 피호출자(callee)는 `on.workflow_call` 입력(`language`, `build-mode`, `build-command`)을 정의하고 `actions/checkout`, `github/codeql-action/init` 및 `github/codeql-action/analyze`에 대해 검증된 정확한 커밋 SHA 또는 버전 태그를 고정합니다. 중앙 워크플로 내부에서 서드파티 또는 CodeQL 액션을 전체 커밋 SHA로 고정하면 모든 호출 리포지토리를 업스트림 공급망 변조로부터 보호하는 동시에, 러너나 쿼리 스위트를 업그레이드할 때 AppSec 엔지니어가 패치해야 할 단일 파일을 제공합니다.

## REST API를 통한 보안 구성 및 CodeQL 자동화

GitHub은 프로비저닝, 구성 연결, SARIF 수집 및 경고 추적을 자동화할 수 있도록 엔터프라이즈, 조직 및 리포지토리 범위 전반에 걸쳐 전용 REST API 엔드포인트를 제공합니다.

| 자동화 작업 | REST API 엔드포인트 | 필요한 범위 / 권한 |
|---|---|---|
| **조직 보안 구성 목록 조회** | `GET /orgs/{org}/code-security/configurations` | `read:org` / 조직 보안 관리자 |
| **리포지토리에 구성 연결** | `POST /orgs/{org}/code-security/configurations/{configuration_id}/attach` | `write:org` / 조직 소유자 |
| **CodeQL 기본 설정 구성** | `PATCH /repos/{owner}/{repo}/code-scanning/default-setup` | `security_events` write / 리포지토리 관리자 |
| **엔터프라이즈 코드 스캐닝 경고 목록 조회** | `GET /enterprises/{enterprise}/code-scanning/alerts` | `security_events` read / 엔터프라이즈 소유자 |
| **조직 코드 스캐닝 경고 목록 조회** | `GET /orgs/{org}/code-scanning/alerts` | `security_events` read / 보안 관리자 |
| **SARIF 업로드 상태 확인** | `GET /repos/{owner}/{repo}/code-scanning/sarifs/{sarif_id}` | `security_events` read |
| **경고 업데이트 또는 해제** | `PATCH /repos/{owner}/{repo}/code-scanning/alerts/{alert_number}` | `security_events` write |

수백 개의 리포지토리 전반에서 자동화할 때는 항상 두 가지 API 엔지니어링 관행을 따르십시오.

- **페이지네이션 사용(`--paginate` 또는 `Link` 헤더)**: 대부분의 목록 엔드포인트는 기본값이 페이지당 30개 항목입니다(최대 `per_page=100`). `gh api`에서 `--paginate`를 전달하면 모든 페이지를 자동으로 순회합니다.
- **비동기 작업 상태 확인**: 보안 구성을 연결하거나 CodeQL 기본 설정을 활성화하면 GitHub이 워크플로를 비동기적으로 프로비저닝하므로 `202 Accepted`를 반환합니다. 검증 완료를 선언하기 전에 `GET /repos/{owner}/{repo}/code-scanning/default-setup`을 폴링하거나 `sarifs/{sarif_id}`에서 `processing_status: "complete"`를 확인하십시오.

```bash
# 1. Enable CodeQL default setup with security-extended on a repo via REST API
gh api -X PATCH /repos/acme-org/billing-api/code-scanning/default-setup \
  -f state=configured \
  -f query_suite=security-extended \
  -f 'languages[]=java-kotlin'

# 2. Export all open Critical and High code scanning alerts across an organization
gh api --paginate "/orgs/acme-org/code-scanning/alerts?state=open&severity=critical,high&per_page=100" \
  --jq '.[] | {repo: .repository.full_name, number: .number, rule: .rule.id, severity: .rule.security_severity_level, created: .created_at}'

# 3. Attach custom security configuration ID 42 to selected repositories
gh api -X POST /orgs/acme-org/code-security/configurations/42/attach \
  -f scope=selected \
  -F 'selected_repository_ids[]=1048576' \
  -F 'selected_repository_ids[]=2097152'
```

:::exam-lens GH-500에서 적절한 API 표면 선택
언제 **REST**, **GraphQL**, **Actions**를 사용해야 하는지 파악하십시오.
- 설정 변경, 보안 구성 일괄 연결, 외부 SARIF 업로드, 코드/시크릿 스캐닝 경고 내보내기에는 **REST**(`/code-security/configurations`, `/code-scanning/default-setup`, `/code-scanning/alerts`, `/code-scanning/sarifs`, `/secret-scanning/alerts`, `/dependabot/alerts`)를 사용하십시오.
- 단일 중첩 쿼리에서 리포지토리 메타데이터(토픽, 가시성, 기본 언어, 소유자)를 Dependabot `securityVulnerability` 권고 세부 정보와 조인해야 할 때는 **GraphQL**(`Repository`의 `vulnerabilityAlerts`와 `repository.codeScanning` 메타데이터 또는 조직 리포지토리 인벤토리)을 사용하십시오.
- 고급 설정 리포지토리 전반에서 사용자 지정 CodeQL 빌드 단계를 표준화할 때는 **재사용 가능한 Actions 워크플로**(`workflow_call`)를 사용하십시오.
:::

## GraphQL을 사용한 중첩 취약점 컨텍스트 쿼리

더 적은 HTTP 왕복으로 리포지토리 속성(가시성, 보관 상태, 기본 언어)을 Dependabot 권고 심각도 및 패치 버전과 조인하는 위험 보고 파이프라인의 경우, GitHub **GraphQL API**(`https://api.github.com/graphql`)는 리포지토리당 수십 번의 REST 조회를 없애 줍니다. 엔터프라이즈 도구를 설계할 때 아래 세 가지 주요 자동화 표면을 비교해 보십시오.

| 자동화 방식 | 주요 강점 | 일반적 GHAS 워크로드 |
|---|---|---|
| **재사용 가능한 Actions 워크플로(`workflow_call`)** | 사용자 지정 빌드, 고정된 액션 SHA, 공유 `codeql-config.yml` 중앙 집중화 | 컴파일 언어 리포지토리 전반의 고급 CodeQL 표준화 |
| **GitHub REST API** | 조직 구성, 기본 설정, 경고 상태 변경 및 SARIF 업로드 | 일괄 온보딩, 경고 분류 스크립트, 외부 CI SARIF 수집 |
| **GitHub GraphQL API** | 리포지토리 메타데이터, 가시성 및 Dependabot 경고를 조인하는 중첩 쿼리 | 야간 위험 데이터 웨어하우스 내보내기 및 경영진 규정 준수 대시보드 |

```bash
# Fetch open Dependabot vulnerability alerts with repository metadata via GraphQL
gh api graphql -f query='
  query($org: String!, $cursor: String) {
    organization(login: $org) {
      repositories(first: 50, after: $cursor, isArchived: false) {
        pageInfo { hasNextPage endCursor }
        nodes {
          name
          visibility
          vulnerabilityAlerts(first: 25, states: OPEN) {
            totalCount
            nodes {
              securityVulnerability {
                severity
                package { ecosystem name }
                advisory { ghsaId summary }
                firstPatchedVersion { identifier }
              }
            }
          }
        }
      }
    }
  }
' -f org="acme-org"
```

GraphQL 쿼리 내부에서 `isArchived: false`를 직접 필터링하면 폐기된 리포지토리에 속도 제한 포인트와 대시보드 스토리지를 낭비하는 것을 방지할 수 있습니다. 대규모 조직의 경우 항상 `pageInfo { hasNextPage endCursor }`를 검사하고, GitHub 기본 및 보조 속도 제한을 준수하도록 `X-RateLimit-Remaining` 및 `Retry-After` 헤더를 따르며, 개별 사용자의 개인 액세스 토큰 대신(`Organization administration` 또는 `Code scanning alerts` / `Vulnerability alerts`로 범위가 엄격하게 지정된) **GitHub App 설치 토큰**으로 자동화 작업을 인증하십시오.

:::warning 조직 자동화에 개인 직원의 개인 액세스 토큰 사용 지양
엔지니어의 클래식 개인 액세스 토큰(PAT)으로 야간 규정 준수 내보내기나 구성 연결 스크립트를 실행하면 해당 엔지니어가 팀을 옮기거나 퇴사하는 순간 중단되며, 종종 과도하게 광범위한 `repo` 액세스 권한을 부여하게 됩니다. 엔터프라이즈 및 조직 보안 자동화는 조직에 설치된 최소 권한 **GitHub App**으로 인증하십시오.
:::

:::predict 확인 전 예측: 자동화 스크립트가 `--paginate`나 `per_page` 없이 `GET /orgs/acme-org/code-scanning/alerts?state=open`을 호출했는데, 조직에는 실제로 185개의 열려 있는 경고가 있습니다. 단일 API 호출은 몇 개의 경고를 반환하며, 185개를 모두 안정적으로 가져오려면 어떻게 해야 합니까?
페이지네이션하지 않은 단일 요청은 기본 첫 번째 페이지(**30개 경고**, 또는 `per_page=100`이 지정된 경우 최대 100개)만 반환합니다. 185개 경고를 모두 안정적으로 수집하려면 `gh api`에서 **`--paginate`**를 전달하십시오(또는 `per_page=100`과 함께 HTTP `Link: rel="next"` 헤더를 따라가십시오).
:::

600개 리포지토리의 클라우드 소프트웨어 회사로 돌아가면, 플랫폼 팀은 520개의 표준 리포지토리 전반에서 조직 보안 구성을 통해 **기본 설정**을 활성화하고, 나머지 80개의 컴파일 언어 서비스는 중앙에서 유지 관리되는 하나의 **재사용 가능한 CodeQL 워크플로**로 마이그레이션하며, 수동 스프레드시트 내보내기 없이 야간 위험 대시보드에 데이터를 공급하도록 페이지네이션된 REST 및 GraphQL 쿼리를 사용하는 GitHub App 자동화 파이프라인을 예약합니다.
