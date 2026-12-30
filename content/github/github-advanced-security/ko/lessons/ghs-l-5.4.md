---
id: ghs-l-5.4
exam: github-advanced-security
lang: ko
title: "보안 역할, 위임된 예외 및 스위트 간 거버넌스 조율"
summary: "최소 권한 Security Manager 및 리포지토리 권한을 할당하고, 위임된 경고 해제 및 Push Protection 우회를 적용하며, 스위트 간 거버넌스를 통합합니다."
---

:::brief 엔지니어링 속도와 감사 승인의 분리
한 의료 소프트웨어 조직의 SOC 2 감사 중 감사자들은 두 가지 거버넌스 격차를 발견했습니다. 리포지토리 쓰기 권한이 있는 개발자가 동료 승인 없이 CodeQL 경고를 직접 해제할 수 있으며, 보안 엔지니어가 120개 리포지토리 전반에서 Security Overview를 볼 수 있도록 하기 위해 이전에 전체 Organization Owner 권한이 부여되어 있었다는 점입니다. AppSec 분석가에게 Organization Owner를 부여하는 것은 최소 권한 원칙을 위반하며, 제한 없는 개발자 해제는 직무 분리를 훼손합니다. GitHub의 Security Manager 역할과 위임된 예외 워크플로가 두 격차를 모두 해소합니다.
:::

## 보안 역할과 최소 권한 경계

효과적인 거버넌스는 단일 팀이 불필요한 파괴적 권한을 보유하지 않도록 **코드 작성**, **보안 감독**, **조직 관리**를 서로 다른 GitHub 역할로 분할합니다.

| 역할 | 조직 전반의 코드 액세스 | 보안 경고 가시성 및 분류 | 조직 보안 구성 및 청구 | 일반적 담당자 |
|---|---|---|---|---|
| **Organization Owner** | 모든 조직 리포지토리에 대한 전체 관리자 권한(활성화된 경우) | 모든 조직 리포지토리 및 Security Overview에 대한 전체 액세스 | 전체 조직 설정, 청구, 역할 할당 | 플랫폼 엔지니어링 리드(소수 그룹) |
| **Security Manager** | 모든 조직 리포지토리에 대한 **읽기 액세스**(기본적으로 코드 푸시나 리포지토리 삭제 불가) | 모든 보안 경고, Security Overview, 캠페인 및 해제/우회 승인에 대한 **쓰기 액세스** | 보안 설정, 경고 규칙 및 사용자 지정 패턴 구성(허용된 경우) | AppSec / SecOps 팀(GitHub 팀을 통해 할당) |
| **Repository Admin** | 할당된 리포지토리에서만 전체 관리자 권한 | 할당된 리포지토리에서 경고 보기 및 관리(적용된 구성 또는 위임된 해제로 제한되지 않는 한) | 조직 강제 적용으로 잠기지 않은 리포지토리 수준 설정 관리 | 테크 리드 또는 리포지토리 메인테이너 |
| **Developer (Write / Maintain)** | 할당된 리포지토리에서 브랜치 푸시, PR 열기 | 경고 보기(보안 경고 액세스가 부여된 경우); 조직 구성 편집 불가 | 없음 | 기능 엔지니어 |

전담 AppSec 팀에 **Security Manager** 역할을 할당하면(**Organization Settings > Security > Security managers** 또는 **Access > Organization roles**에서 설정) 분석가에게 리포지토리를 삭제하거나, 청구를 변경하거나, 조직 전체 멤버십을 수정할 수 있는 권한을 주지 않고도 조직 내 모든 리포지토리에 걸쳐 리포지토리 코드 읽기 액세스와 모든 코드 스캐닝, 시크릿 스캐닝, Dependabot 경고에 대한 쓰기 액세스를 부여할 수 있습니다.

## 위임된 예외: 경고 해제 및 Push Protection 우회

거버넌스 정책이 개발자의 일방적인 보안 게이트 무력화를 금지할 때, GitHub은 두 가지 병렬적인 **위임된 예외(delegated exception)** 메커니즘을 제공합니다.

1. **위임된 경고 해제(Delegated alert dismissal, Code Security)**: 보안 구성 또는 리포지토리 설정 내부에 구성됩니다. 활성화되면 `Write` 또는 `Maintain` 액세스 권한이 있는 개발자는 **코드 스캐닝 또는 Dependabot 경고를 직접 해제할 수 없습니다**. 대신 **Dismiss**를 클릭하면 사유(`false positive`, `won't fix` 또는 `used in tests`)와 근거 코멘트를 지정하는 **해제 요청(dismissal request)**이 제출됩니다. 지정된 검토자, 특히 **Organization Owners** 및 **Security Managers**(또는 사용자 지정 지정 팀/역할)가 요청을 수신하고 증거를 검토한 뒤 해제를 **승인(approve)** 또는 **거부(deny)**합니다. 승인될 때까지 경고는 열려 있는 상태로 유지되며 PR 보호 검사는 계속 차단됩니다.
2. **위임된 우회(Delegated bypass, Secret Protection Push Protection)**: Secret Protection 아래의 보안 구성에서 구성됩니다. 활성화되면 `git push`가 Push Protection을 트리거한 개발자는 간단한 클릭만으로 자체 우회를 수행할 수 없습니다. 대신 해당 시크릿이 오탐, 테스트 자격 증명 또는 일시적 위험인 이유를 설명하는 **우회 요청(bypass request)**을 제출합니다. **Security Manager** 또는 지정된 검토자가 리포지토리의 **Security > Requests** 대기열에서 요청을 검사하고 영구적인 감사 로그 항목을 남기면서 임시 푸시 우회를 승인 또는 거부합니다.

:::exam-lens 위임된 해제 vs. 위임된 우회
두 기능 모두 정당한 작업을 중단시키지 않으면서 **2인 무결성(two-person integrity)**을 적용합니다. **위임된 경고 해제**는 탐지 후 **Code Security**(및 Dependabot) 경고를 닫는 작업을 제어하며, **위임된 우회**는 `git push` 시점에 **Secret Protection Push Protection**을 재정의하는 작업을 제어합니다. 두 워크플로 모두에서 **Security Managers**가 Organization Owners와 함께 기본 중앙 검토자 역할을 수행합니다.
:::

아래 정책 평가기에서 역할 권한과 위임된 정책이 어떻게 상호 작용하는지 테스트해 보십시오.

```oca-lab
{
  "id": "ghs-l-5-4-delegated-policy",
  "type": "policy",
  "title": "위임된 해제 및 Security Manager 거버넌스 평가",
  "prompt": "최소 권한을 적용하도록 규칙을 전환하십시오. 개발자는 경고를 읽고 해제 요청을 제출할 수 있으며, Security Manager는 리포지토리를 삭제하지 않고 해제 요청을 승인하며 보안 캠페인을 관리하고, 직접적인 개발자 해제는 명시적으로 차단되어야 합니다.",
  "trademark": "GitHub 문서를 기반으로 한 브라우저 시뮬레이션입니다. GitHub 및 GitHub Advanced Security는 GitHub, Inc.의 상표입니다. OpenCert Academy는 GitHub와 제휴하거나 GitHub의 보증을 받지 않습니다.",
  "rules": [
    {
      "id": "dev-submit-dismiss-req",
      "effect": "ALLOW",
      "subject": "developer_write",
      "action": "alert:RequestDismissal",
      "resource": "repo:payments-api",
      "enabled": true
    },
    {
      "id": "dev-direct-dismiss",
      "effect": "ALLOW",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "enabled": true
    },
    {
      "id": "delegated-dismiss-lock",
      "effect": "DENY",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "enabled": false
    },
    {
      "id": "sec-mgr-approve-dismiss",
      "effect": "ALLOW",
      "subject": "security_manager",
      "action": "alert:ApproveDismissal",
      "resource": "org:acme-med",
      "enabled": false
    },
    {
      "id": "sec-mgr-delete-repo",
      "effect": "ALLOW",
      "subject": "security_manager",
      "action": "repo:Delete",
      "resource": "org:acme-med",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "개발자가 코드 스캐닝 해제 요청을 제출함",
      "subject": "developer_write",
      "action": "alert:RequestDismissal",
      "resource": "repo:payments-api",
      "expect": "ALLOW",
      "explain": "개발자는 검토를 위해 정당한 해제 요청을 제출할 수 있도록 여전히 허용되어야 합니다."
    },
    {
      "label": "개발자가 검토 없이 경고를 직접 해제하려 함",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "expect": "DENY",
      "explain": "직접적인 개발자 해제에 대해 명시적 DENY를 적용하려면 delegated-dismiss-lock을 활성화하십시오."
    },
    {
      "label": "Security Manager가 보류 중인 해제 요청을 승인함",
      "subject": "security_manager",
      "action": "alert:ApproveDismissal",
      "resource": "org:acme-med",
      "expect": "ALLOW",
      "explain": "Security Manager가 예외를 검토하고 승인할 수 있도록 sec-mgr-approve-dismiss를 활성화하십시오."
    },
    {
      "label": "Security Manager가 리포지토리 삭제를 시도함",
      "subject": "security_manager",
      "action": "repo:Delete",
      "resource": "org:acme-med",
      "expect": "DENY",
      "explain": "Security Manager가 파괴적인 관리자 권한 없이 최소 권한 감독을 유지하도록 sec-mgr-delete-repo를 비활성화하십시오."
    }
  ]
}
```

## 팀 간 경고 소유권 및 스위트 간 규칙 집합

경고가 글로벌 대시보드에서 소유자 없이 방치되면 거버넌스가 실패합니다. 고성능 GitHub 조직은 책임을 깔끔하게 라우팅하기 위해 세 가지 메커니즘을 연결합니다.

1. **팀 소유권 및 Security Overview 필터링**: 모든 리포지토리를 소유 엔지니어링 팀(`admin`, `maintain` 또는 `write` 팀 권한 부여)에 매핑하고 `.github/workflows/`, `.github/codeql/`, `auth/` 같은 중요 경로에 `CODEOWNERS`를 할당합니다. Security Manager는 팀별로 **Security Overview**를 필터링하여 비즈니스 단위별 경고 노출 및 평균 수정 시간을 측정합니다.
2. **팀 간 협업을 위한 보안 캠페인**: 캠페인 관리자는 특정 팀의 리포지토리를 대상으로 범위 지정된 캠페인을 생성하여 지침과 Autofix 프롬프트를 첨부하고, 엔지니어링 리드는 리포지토리 Security 탭 내부에서 마감일을 추적합니다.
3. **스위트 간 규칙 집합 및 강제 적용**: **리포지토리 규칙 집합(Repository Rulesets)**(`main`으로 병합하기 전에 CodeQL 상태 검사, 코드 스캐닝 심각도 임계값, 서명된 커밋 또는 PR 검토 요구)과 **적용된 보안 구성(Enforced Security Configurations)**(모든 조직 리포지토리에서 Secret Protection, Push Protection, 위임된 우회, Dependency Review, CodeQL 기본 설정 잠금)을 짝지으십시오. 적용된 구성은 개별 리포지토리 관리자가 Push Protection이나 Code Security를 끄는 것을 방지하고, 리포지토리 규칙 집합은 필수 상태 검사를 우회하는 것을 방지하므로 두 계층이 Code Security, Secret Protection 및 Supply Chain Security 전반에서 서로를 강화합니다.

:::warning 적용(Enforce)되지 않은 기능은 리포지토리 관리자가 비활성화할 수 있습니다
**Enforce configuration**을 선택하지 **않고** 조직 전반에 사용자 지정 보안 구성을 적용하면, Repository Admin이 리포지토리 **Settings > Code security**로 이동하여 Push Protection이나 CodeQL 기본 설정을 끌 수 있습니다. 프로덕션 및 규제 대상 리포지토리 계층에서는 설정이 잠기도록 **Enforce**를 사용하십시오.
:::

## 시간 경과에 따른 예외 및 역할 경계 감사

잘 설계된 위임 워크플로라도 팀이 재편되거나 임시 예외가 원래 인시던트 티켓의 수명을 넘겨 유지되면 점차 어긋날 수 있습니다. 세 가지 구체적인 신호를 사용하여 가벼운 월간 거버넌스 검토를 수립하십시오.

- **위임된 우회 감사 로그**: 조직 감사 로그에서 Push Protection 우회 이벤트와 해제 승인을 내보냅니다. 승인된 모든 예외가 유효한 변경 티켓에 연결되어 있고, 승인한 Security Manager의 이름이 기록되어 있으며, 실제 자격 증명이 잠시라도 노출된 경우 시크릿 교체를 트리거하는지 확인합니다.
- **역할 멤버십 검토**: **Security Manager** 역할이 광범위한 개발자 그룹이 아닌 전담 AppSec 또는 보안 엔지니어링 팀에 할당되어 있는지 확인하고, Organization Owner 멤버십이 비상용(break-glass) 관리자로 엄격히 제한되어 있는지 확인합니다.
- **구성 드리프트 검사**: 조직의 보안 구성 API를 쿼리하여 새로 생성된 리포지토리가 public, private 또는 internal 여부에 관계없이 의도한 **Default for new repositories** 구성을 자동으로 상속하고, 강제 적용 경계 밖에 관리되지 않는 프로덕션 서비스가 0개인지 확인합니다.

명확한 역할 분리와 반복적인 예외 감사를 결합하면 리포지토리, 팀 및 위협 모델이 발전하는 동안에도 예방 통제가 효과적으로 유지된다는 검증 가능한 증거를 감사자에게 제공할 수 있습니다.

:::predict 확인 전 예측: Organization Owner가 `appsec-analysts` 팀에 Security Manager 역할을 할당하고 적용된 조직 보안 구성에서 **Delegated alert dismissal**을 활성화합니다. `Write` 액세스 권한이 있는 개발자가 `main`의 Medium SQL 인젝션 경고를 `Won't fix`로 직접 해제하려고 시도합니다. 어떤 일이 발생합니까?
GitHub이 즉각적인 해제를 차단하고 해당 작업을 **해제 요청(dismissal request)**으로 전환합니다. 경고는 `open` 상태로 유지되며, (**Security Manager**로서의) `appsec-analysts` 구성원 또는 Organization Owner가 요청을 검토하고 승인해야만 경고가 `dismissed`로 전환됩니다.
:::

의료 소프트웨어 감사 사례로 돌아가면, 조직은 AppSec 분석가에 대한 Organization Owner 권한 부여를 **Security Manager** 역할로 교체하고, **위임된 경고 해제** 및 **위임된 Push Protection 우회**를 적용하며, `main` 브랜치 규칙 집합과 짝을 이룬 적용된 사용자 지정 보안 구성을 통해 Code Security와 Secret Protection을 잠급니다.
