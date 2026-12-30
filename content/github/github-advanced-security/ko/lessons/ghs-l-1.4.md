---
id: ghs-l-1.4
exam: github-advanced-security
lang: ko
title: "경고 액세스, 역할, 위임된 우회 및 공급망 개요 관리"
summary: "경고를 보고 해제하기 위한 최소 권한 역할과 세분화된 권한을 할당하고, push protection의 위임된 우회 아키텍처를 이해하며, GitHub의 공급망 보안 핵심 축을 연결합니다."
---

:::brief 과도한 보안 액세스 권한에 관한 감사 지적 사항
외부 SOC 2 감사 중 평가자들은 GitHub Enterprise 조직에서 두 가지 액세스 거버넌스 격차를 지적했습니다. 첫째, 8명의 애플리케이션 보안 분석가에게 리포지토리 전반의 Security Overview를 검사하고 Dependabot 및 시크릿 경고를 관리할 수 있도록 단순히 **Organization Owners**(조직 소유자) 권한을 부여해, 리포지토리를 삭제하고 SSO 설정을 수정할 수 있는 의도치 않은 권한까지 주어졌습니다. 둘째, 쓰기 액세스 권한이 있는 모든 개발자가 검토 없이 단독으로 push protection을 우회할 수 있었습니다.
:::

## 역할 기반 액세스 및 세분화된 경고 권한

GitHub는 리포지토리 및 청구에 대한 **관리 제어**와 **보안 가시성 및 트리아지**를 분리합니다. 단순히 보안 대시보드를 보기 위해 Organization Owner나 Repository Admin 권한을 부여하는 것은 최소 권한 원칙에 위배됩니다. 대신 GitHub는 전용 조직 역할과 세분화된 사용자 지정 리포지토리 역할을 제공합니다.

- **Security manager 역할 (조직 수준)**: GitHub Team 및 GitHub Enterprise Cloud에서 팀이나 개별 조직 구성원에게 할당할 수 있습니다. Security manager는 보안 관리를 위해 조직 내 모든 리포지토리에 대한 읽기 액세스, **Security Overview** 전체 가시성, 보안 기능 구성 권한, code scanning/Dependabot/secret scanning 경고 보기 및 관리 권한, 위임된 우회 요청 검토 권한을 얻지만, 청구, 구성원 제거 또는 리포지토리 삭제에 대한 조직 소유자 권한은 **받지 않습니다**.
- **Repository Administrators 및 Write/Maintain 협력자**: 기본적으로 리포지토리 관리자는 세 가지 경고 유형(secret scanning, Dependabot, code scanning)을 모두 볼 수 있습니다. `Write` 또는 `Maintain` 역할을 가진 협력자는 **code scanning** 경고와 **Dependabot** 경고를 볼 수 있는 반면, **secret scanning** 경고는 권한이 없는 기여자가 UI에서 노출된 자격 증명을 수집하지 못하도록 기본적으로 리포지토리 관리자, 조직 소유자 및 security manager로 제한됩니다.
- **세분화된 권한을 갖춘 사용자 지정 리포지토리 역할**: GitHub Enterprise Cloud에서 조직은 `Read`, `Triage`, `Write` 또는 `Maintain`을 상속하는 사용자 지정 역할을 만들고 다음과 같은 세분화된 보안 권한을 선택적으로 추가할 수 있습니다.
  - `View Dependabot alerts` / `Dismiss Dependabot alerts`
  - `View code scanning alerts` / `Dismiss code scanning alerts`
  - `View secret scanning alerts` / `Dismiss secret scanning alerts`
  - `Review and manage secret scanning bypass requests`

| 역할 또는 권한 계층 | Secret scanning 경고 | Dependabot 및 code scanning 경고 | 조직 보안 설정 구성 | 조직 리포지토리 삭제 또는 SSO 변경 |
|---|---|---|---|---|
| **Organization Owner** | 보기 및 해제 (모든 조직 리포지토리) | 보기 및 해제 (모든 조직 리포지토리) | 예 | 예 |
| **Security Manager (조직 역할)** | 보기 및 해제 (모든 조직 리포지토리) | 보기 및 해제 (모든 조직 리포지토리) | 예 | 아니요 |
| **Repository Admin** | 보기 및 해제 (할당된 리포지토리) | 보기 및 해제 (할당된 리포지토리) | 리포지토리 수준만 | 아니요 |
| **Write / Maintain** | 기본적으로 보이지 않음 | 보기 (제한되지 않은 경우 해제 가능) | 아니요 | 아니요 |
| **사용자 지정 역할 (`View secret scanning alerts`만)** | 보기만 가능 (해제 불가) | 기본/추가된 권한에 따라 다름 | 아니요 | 아니요 |

:::exam-lens Security Manager와 사용자 지정 역할 중 선택하기
GH-500에서는 팀의 범위에 맞는 메커니즘을 연결하세요. AppSec 팀이 청구 또는 SSO를 건드리지 않고 **모든 리포지토리**에 걸쳐 조직 전체의 경고 가시성, Security Overview 액세스 및 보안 구성 배포 권한이 필요하다면 **security manager** 조직 역할을 할당합니다. **특정 한 팀**의 시니어 개발자가 브랜치 삭제나 웹훅 변경 같은 전체 Repository Admin 제어권을 얻지 않고 자기 팀 리포지토리에서 secret scanning 경고를 트리아지하거나 우회 요청을 승인해야 한다면, 해당 세분화된 권한이 포함된 **사용자 지정 리포지토리 역할**을 만드세요.
:::

## Push protection을 위한 위임된 우회 아키텍처

push protection이 커밋을 차단하면 기본 설정에서는 푸시(쓰기) 권한이 있는 누구나 우회 링크를 클릭하고 사유(`false_positive`, `used_in_tests` 또는 `will_fix_later`)를 선택해 커밋을 강제로 통과시킬 수 있습니다. 규제가 엄격한 환경에서는 토큰을 하드코딩한 개발자가 차단까지 스스로 해제할 수 있으므로 자체 우회가 예방적 보안을 약화시킵니다.

**Push protection용 위임된 우회(Delegated bypass)**는 우회 권한을 통제된 검토 워크플로로 전환합니다.

1. **우회 목록 (직접 우회 권한)**: 조직 소유자, security manager, 그리고 우회 목록에 추가된 모든 팀, 기본 역할 또는 사용자 지정 역할(및 `"review and manage secret scanning bypass requests"` 세분화 권한을 보유한 사용자)은 필요할 때 여전히 push protection을 즉시 우회할 수 있습니다.
2. **우회 요청 및 검토 주기**: 푸시가 차단된 다른 모든 기여자는 시크릿이 안전하거나 임시적인 이유를 설명하는 **우회 요청(bypass request)**을 제출할 수 있습니다. 지정된 검토자는 알림을 받아 차단된 시크릿 컨텍스트를 검사한 후 승인하거나 거부합니다. 보류 중인 우회 요청은 처리되지 않으면 **7일 후 만료**됩니다.
3. **자동화를 위한 면제(Exemptions)**: 리포지토리 마이그레이션 봇, 릴리스 자동화 계정 또는 미러링 서비스 계정처럼 대량 커밋을 푸시하는 비인간 행위자는 **면제 목록(exemption list)**에 등록할 수 있습니다. 면제된 행위자는 수동 검토 요청을 대기열에 쌓는 대신 push protection 평가를 완전히 건너뛰므로 자동화 파이프라인이 멈추지 않습니다.

:::warning 위임된 우회와 웹 UI 편집
위임된 우회는 HTTPS 또는 SSH를 통한 로컬 `git push` 작업뿐만 아니라 **GitHub 웹 인터페이스**에서 직접 생성, 편집 또는 업로드되는 파일에도 적용됩니다. 그러나 면제를 부여하면 해당 행위자에 대해 push protection이 완전히 건너뛰어지므로, 면제는 엄격하게 통제되는 서비스 계정에만 제한적으로 사용하고 활동을 정기적으로 감사하세요.
:::

## GitHub의 공급망 보안 핵심 축

액세스 거버넌스와 시크릿 제어 외에도 도메인 1은 도메인 3에서 깊이 다루는 GitHub의 공급망 기능을 하나의 종단 간 아키텍처로 연결합니다.

- **Dependency graph**: 패키지 매니페스트, 잠금 파일 및 CI 빌드 제출(Dependency Submission API 경유)을 구문 분석하여 직접 및 전이적 종속성 인벤토리를 구축하고 **SPDX Software Bills of Materials(SBOM)**를 내보냅니다.
- **Dependabot alerts**: dependency graph를 **GitHub Advisory Database**와 지속적으로 대조하여 CVSS 심각도, **EPSS** 악용 예측 점수 및 취약한 호출 도달 가능성을 사용해 수정 우선순위를 정합니다.
- **Dependabot security updates 및 version updates**: 취약한 종속성을 패치(`security updates`)하거나 `.github/dependabot.yml`을 통해 일정에 따라 패키지를 최신 상태로 유지(`version updates`)하는 풀 리퀘스트를 자동으로 엽니다.
- **Dependency Review**: 병합 전에 **풀 리퀘스트** 내부의 종속성 변경 사항을 평가하여 새로운 취약점, 라이선스 충돌, 릴리스 경과 기간 및 커뮤니티 채택 지표를 표시하며, `actions/dependency-review-action`을 통해 자동 차단을 적용합니다.

:::predict 확인 전에 예측해 보기: 한 조직이 `Triage`를 기반으로 사용자 지정 리포지토리 역할을 만들고 `View secret scanning alerts`를 추가하면서 `Dismiss secret scanning alerts`는 선택하지 않았습니다. 이 역할을 가진 사용자가 시크릿 경고를 보고 오탐을 닫을 수 있습니까?
해당 사용자 지정 역할을 가진 리포지토리에서 secret scanning 경고를 **볼 수는 있지만** 해제할 수는 **없습니다**. 보기와 해제가 별도의 세분화된 권한이기 때문에, 보안 팀은 경고 종료 권한을 부여하지 않고도 읽기 전용 감사 검사를 허용할 수 있습니다.
:::

## 정책 실습: 최소 권한 경고 및 우회 평가

개발자나 AppSec 분석가를 차단하지 않으면서 SOC 2 감사 지적 사항을 해결하기 위해 GitHub가 기본 제공 역할, 세분화된 권한 및 위임된 우회 면제를 어떻게 평가하는지 테스트해 보세요.

```oca-lab
{
  "id": "ghs-l-1-4-alert-rbac",
  "type": "policy",
  "evaluation": "deny-overrides",
  "title": "최소 권한 보안 액세스 및 위임된 우회 감사",
  "prompt": "AppSec 분석가가 (Org Owner 권한 없이) Security Manager를 통해 경고를 보고 관리할 수 있고, 개발자가 push protection을 직접 우회할 수 없으며, 마이그레이션 봇은 면제되도록 아래 규칙을 활성화하거나 비활성화하세요.",
  "trademark": "GitHub 문서를 기반으로 한 예시 RBAC 평가입니다. GitHub는 GitHub, Inc.의 상표이며 OpenCert Academy는 GitHub와 제휴하거나 보증받지 않았습니다.",
  "rules": [
    {
      "id": "appsec-org-owner",
      "effect": "ALLOW",
      "subject": "appsec_team",
      "action": "org:DeleteRepo",
      "resource": "AllOrgRepos",
      "enabled": true
    },
    {
      "id": "appsec-security-manager",
      "effect": "ALLOW",
      "subject": "appsec_team",
      "action": "security:ManageAlertsAndOverview",
      "resource": "AllOrgRepos",
      "enabled": false
    },
    {
      "id": "dev-self-bypass-deny",
      "effect": "DENY",
      "subject": "feature_dev",
      "action": "pushProtection:BypassDirectly",
      "resource": "PaymentsRepo",
      "enabled": false
    },
    {
      "id": "dev-request-bypass",
      "effect": "ALLOW",
      "subject": "feature_dev",
      "action": "pushProtection:SubmitBypassRequest",
      "resource": "PaymentsRepo",
      "enabled": true
    },
    {
      "id": "migration-bot-exempt",
      "effect": "ALLOW",
      "subject": "repo_migration_bot",
      "action": "pushProtection:ExemptActor",
      "resource": "AllOrgRepos",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "AppSec 분석가가 Security Overview를 보고 시크릿 경고를 해제합니다",
      "subject": "appsec_team",
      "action": "security:ManageAlertsAndOverview",
      "resource": "AllOrgRepos",
      "expect": "ALLOW",
      "explain": "Security Manager 조직 역할을 할당하면 전체 경고 트리아지 및 Security Overview 액세스 권한이 부여됩니다."
    },
    {
      "label": "AppSec 분석가가 조직 리포지토리 삭제를 시도합니다",
      "subject": "appsec_team",
      "action": "org:DeleteRepo",
      "resource": "AllOrgRepos",
      "expect": "DENY",
      "explain": "Organization Owner 권한을 제거하면 보안 관리를 유지하면서 파괴적인 조직 관리 기능을 없앨 수 있습니다."
    },
    {
      "label": "피처 개발자가 검토 없이 push protection을 직접 우회하려고 시도합니다",
      "subject": "feature_dev",
      "action": "pushProtection:BypassDirectly",
      "resource": "PaymentsRepo",
      "expect": "DENY",
      "explain": "위임된 우회는 일반 쓰기 기여자의 직접 자체 우회를 차단합니다."
    },
    {
      "label": "피처 개발자가 검토를 위해 7일 유효 위임 우회 요청을 제출합니다",
      "subject": "feature_dev",
      "action": "pushProtection:SubmitBypassRequest",
      "resource": "PaymentsRepo",
      "expect": "ALLOW",
      "explain": "우회 목록 외부의 기여자는 Security Manager 또는 검토자 승인을 위해 우회 요청을 제출합니다."
    },
    {
      "label": "마이그레이션 서비스 계정이 차단 없이 자동화된 기록 가져오기를 푸시합니다",
      "subject": "repo_migration_bot",
      "action": "pushProtection:ExemptActor",
      "resource": "AllOrgRepos",
      "expect": "ALLOW",
      "explain": "신뢰할 수 있는 마이그레이션 봇을 위임된 우회 면제 목록에 추가하면 파이프라인 중단을 방지합니다."
    }
  ]
}
```

## SOC 2 감사 지적 사항 해결

두 감사 항목을 깔끔하게 종결하려면 다음과 같이 조치합니다.

- **Organization Owner 할당을 Security Manager로 교체**: `appsec-analysts` 팀을 만들고 **Security Manager** 조직 역할을 부여한 뒤, 8명의 분석가를 Organization Owners에서 일반 조직 구성원으로 강등합니다. 이들은 리포지토리 삭제나 SSO 관리 권한 없이도 Security Overview, 경고 트리아지 및 보안 구성에 대한 전체 액세스를 유지합니다.
- **push protection에서 위임된 우회 활성화**: 우회 목록을 Security Managers와 지정된 팀 리드로 제한하고, 다른 모든 작성자는 우회 요청(7일 후 만료)을 제출하도록 요구하며, 검증된 비인간 마이그레이션 또는 자동화 계정만 면제 목록에 추가합니다.
