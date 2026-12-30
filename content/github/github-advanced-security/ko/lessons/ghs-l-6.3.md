---
id: ghs-l-6.3
exam: github-advanced-security
lang: ko
title: "엔터프라이즈 거버넌스, 우회 경계 및 보안 관리자 액세스 적용"
summary: "엔터프라이즈 및 조직 보안 정책을 정의하고, 규칙 집합 및 Push Protection 우회 경계를 구성하며, 보안 예외를 감사하고 Security Manager 팀의 범위를 지정합니다."
---

:::brief 금융 규정 준수를 위한 엔터프라이즈 GitHub 거버넌스 준비
한 은행 그룹은 하나의 GitHub Enterprise Cloud 계정 아래에서 6개의 GitHub 조직을 운영합니다. 내부 감사자들은 엄격한 강제 적용 경계를 요구합니다. 어떤 조직 소유자도 Tier-1 뱅킹 리포지토리에서 GitHub Code Security나 Secret Protection을 비활성화할 수 없어야 하고, 보호된 브랜치로의 Pull Request는 기능 개발자의 자체 승인 우회 없이 High 이상 CodeQL 게이트를 적용해야 하며, 모든 Push Protection 우회 또는 경고 해제는 AppSec 팀이 검토하는 변경 불가능한 감사 로그 항목을 생성해야 합니다. 엔터프라이즈 정책, 규칙 집합 우회 목록 및 범위 지정된 Security Manager 액세스를 정의하면 검증 가능한 제어를 확립할 수 있습니다.
:::

## 엔터프라이즈 및 조직 정책 계층 구조

GitHub Security의 거버넌스는 **엔터프라이즈 정책(enterprise policies)**, **적용된 보안 구성(enforced security configurations)**, **리포지토리 규칙 집합(repository rulesets)**에 걸쳐 있습니다. 각 계층은 관리 경계의 서로 다른 부분을 제약합니다.

| 거버넌스 계층 | 범위 | 제어 대상 | 재정의 가능 주체 |
|---|---|---|---|
| **엔터프라이즈 보안 정책** | 엔터프라이즈 내 모든 조직 | 조직이 Code Security / Secret Protection 기능 및 엔터프라이즈 구성을 사용할 수 있는지 여부(`Allowed`, `Disallowed` 또는 `No policy`) | 엔터프라이즈 소유자만 가능 |
| **적용된 보안 구성** | 조직 내 연결된 리포지토리(또는 엔터프라이즈 관리 시 여러 조직 전반) | 기능 활성화(`Enabled`/`Disabled`), 기본 설정, 위임된 우회, 위임된 경고 해제 | 조직 소유자(조직 구성의 경우) 또는 엔터프라이즈 소유자(엔터프라이즈 구성의 경우) |
| **리포지토리 / 조직 규칙 집합** | 선택한 리포지토리 전반의 대상 브랜치(`main`, `release/*`) 및 태그 | PR 병합 게이트: 코드 스캐닝 심각도 임계값, 필수 CodeQL/Dependency Review 검사, 선형 기록, 서명된 커밋 | 명시적으로 나열된 **우회 행위자(bypass actors)**만 가능(또는 없음) |

**엔터프라이즈 정책**이 외부 가드레일 역할을 하는 방식에 주목하십시오. Code Security 또는 Secret Protection에 대한 엔터프라이즈 정책을 **`Disallowed`**로 설정하면 샌드박스 또는 계약업체 조직에서 조직 소유자가 기능을 활성화하거나 라이선스를 소비하는 것을 차단합니다. 반대로 **적용된 엔터프라이즈 보안 구성**을 배포하면 규제 대상 Tier-1 조직에서 Organization Owner조차 기준 제어를 약화시키는 것을 방지할 수 있습니다.

## 강제 적용 경계, 우회 행위자 및 예외 구성

제어된 예외 경로 없는 엄격한 강제 적용은 프로덕션 장애 발생 시 긴급 핫픽스를 지연시킵니다. GitHub은 임시로 규칙을 비활성화하는 대신 규칙 집합과 보안 구성 모두에 명시적이고 감사 가능한 **우회 경계(bypass boundaries)**를 내장하여 이를 해결합니다.

1. **리포지토리 규칙 집합 우회 목록(Bypass lists)**: 조직 또는 리포지토리 **Ruleset**(`Settings > Rules > Rulesets`) 내부에서 관리자는 **Bypass list**에 포함될 역할, 팀 또는 GitHub App(예: `Organization admin`, 전용 `release-emergency` 팀 또는 배포 GitHub App)을 지정하고, 우회가 **Always** 적용될지 **Pull requests only**로 적용될지 지정합니다. 우회 목록에 **없는** 팀은 `main`에 직접 푸시하거나 **Code scanning results** 임계값 게이트에 실패한 PR을 병합할 수 없습니다.
2. **Push Protection용 위임된 우회(Delegated bypass)**: 모든 개발자가 `git push` 중 "It's used in tests"를 클릭하도록 허용하는 대신, 조직은 보안 구성 내부에서 **delegated bypass**를 활성화하고 **Security Managers** 또는 특정 검토 팀을 지정하여 우회 요청을 승인하거나 거부하도록 합니다.
3. **위임된 경고 해제(Delegated alert dismissal)**: `Write` 액세스 권한이 있는 개발자가 실패한 PR 검사를 통과시키기 위해 열려 있는 CodeQL 또는 Dependabot 경고를 일방적으로 해제하는 것을 방지합니다. 해제 요청은 Security Managers 또는 지정된 검토자에게 라우팅됩니다.

:::exam-lens 규칙 집합 우회와 위임된 예외의 구분
GH-500에서는 세 가지 우회 메커니즘을 신중하게 구분하십시오.
- **규칙 집합 우회 행위자(Ruleset bypass actors)**는 긴급 PR 병합이나 브랜치 푸시가 브랜치/코드 스캐닝 규칙 집합 검사를 통과하도록 허용합니다.
- **위임된 우회(Delegated bypass)**는 `git push` 시점에 **Secret Protection Push Protection** 차단을 재정의할 수 있는 승인 주체를 제어합니다.
- **위임된 경고 해제(Delegated alert dismissal)**는 **Code Security** 또는 **Dependabot** 경고를 닫는 작업을 승인할 수 있는 주체를 제어합니다.
가끔 발생하는 오탐을 지우기 위해 광범위한 개발자 팀을 규칙 집합 우회 목록에 넣지 마십시오. 우회 경계를 그대로 유지하려면 검증된 오탐에 대해 **위임된 경고 해제**를 사용하십시오.
:::

## 관리자, 보안 관리자 및 개발자 역할 정의

엔터프라이즈, 조직 및 리포지토리 수준 전반에서 최소 권한을 부여하면 보안 팀이 의도하지 않은 인프라 권한 없이도 완전한 운영 범위를 확보할 수 있습니다.

- **Enterprise Owner**: 엔터프라이즈 라이선싱, 엔터프라이즈 보안 정책, 엔터프라이즈 전체 보안 구성 및 엔터프라이즈 감사 로그 스트리밍을 관리합니다. 조직 소유자나 협업자로도 추가되지 않는 한 모든 조직 리포지토리에 대한 코드 쓰기 액세스 권한을 자동으로 보유하지는 않습니다.
- **Organization Owner**: 조직 멤버십을 관리하고, 조직 수준 보안 구성 및 규칙 집합을 생성하며, Security Manager 역할을 할당하고, 조직 리포지토리에 대한 관리 권한을 보유합니다.
- **Security Manager**: 조직 역할(조직당 최대 10개 팀에 할당하거나, 지원되는 경우 사용자 지정 조직 역할을 통해 범위 지정)로서 **모든 리포지토리에 대한 읽기 액세스**, 조직 전체의 **모든 보안 경고에 대한 쓰기 액세스**, **Security Overview** 및 **보안 캠페인**에 대한 전체 액세스, 그리고 **위임된 경고 해제** 및 **위임된 푸시 보호 우회** 요청에 대한 검토 권한을 부여합니다.
- **Repository Admin / Maintainer**: 로컬 리포지토리 워크플로(`.github/workflows/codeql.yml`)를 구성하고, PR을 검토하며, 적용된 구성에 의해 잠기지 않은 리포지토리 설정을 조정합니다.
- **Developer(`Write` / `Maintain`)**: 코드를 작성하고, 할당된 리포지토리의 경고를 보며, Copilot Autofix 패치를 적용하고, 위임된 제어가 활성화된 경우 해제 또는 푸시 우회 요청을 제출합니다.

엔터프라이즈 및 조직 관리자는 팀에 더 좁은 범위의 보안 가시성이 필요할 때 **사용자 지정 리포지토리 역할(custom repository roles)** 또는 **사용자 지정 조직 역할(custom organization roles)**을 구성할 수도 있습니다(예: 경고 해제 쓰기 권한을 부여하지 않고 외부 규정 준수 감사자에게 코드 스캐닝 경고에 대한 읽기 전용 액세스 권한 부여). 이러한 역할 부여를 팀 멤버십과 정렬하면 엔지니어가 제품 그룹에서 이동할 때 액세스 권한이 자동으로 철회됩니다.

## 예외 감사 및 규정 준수 가시성 확보

모든 관리 변경, 경고 해제, 규칙 집합 우회 및 푸시 보호 재정의는 **GitHub Audit Log**에 구조화된 이벤트를 내보냅니다(UI나 REST API에서 검색 가능하며 Splunk, Microsoft Sentinel, Datadog 같은 외부 SIEM으로 지속 스트리밍 가능).

보안 거버넌스 팀이 매주 모니터링하는 주요 감사 이벤트는 다음과 같습니다.

- **`org.enable_code_scanning` / `security_configuration.*`**: 적용된 보안 구성을 생성, 수정, 분리 또는 완화한 주체를 탐지합니다.
- **`repository_ruleset.*`**: 규칙 집합이 편집되거나 우회 행위자가 실패한 CodeQL 심각도 게이트를 통과해 PR을 병합할 때 알립니다.
- **`code_scanning_alert.dismissed` 및 `secret_scanning_alert.resolved`**: 행위자, 타임스탬프, 경고 번호, `dismissed_reason`, `dismissed_comment`를 기록합니다.
- **`git.push_protection_bypass` / `secret_scanning_push_protection_bypass_request.*`**: Push Protection 재정의를 요청한 주체와 승인한 주체를 추적합니다.

```bash
# Query organization audit log for Push Protection bypass and ruleset changes
gh api "/orgs/acme-bank/audit-log?phrase=action:secret_scanning_push_protection_bypass_request+action:repository_ruleset" \
  --jq '.[] | {timestamp: .created_at, actor: .actor, action: .action, repo: .repo}'
```

:::warning 모니터링되지 않는 우회 행위자는 규칙 집합 무결성을 훼손합니다
조직이 전체 엔지니어링 부서 팀을 규칙 집합 **Bypass list**에 추가하거나 **위임된 경고 해제**를 끈 상태로 두면, 개발자가 스프린트 압박 속에서 실패한 CodeQL 게이트를 일상적으로 우회할 수 있습니다. 규칙 집합 우회 목록은 비상 대응(break-glass) 릴리스 팀이나 자동화된 릴리스 봇으로 제한하고, 정해진 주기로 우회 감사 이벤트를 검토하십시오.
:::

:::predict 확인 전 예측: 한 조직이 **Delegated alert dismissal**을 요구하는 **적용된(enforced)** 사용자 지정 보안 구성을 활성화하고 `appsec-core` 팀에 **Security Manager** 역할을 할당합니다. (`Organization Owner`가 **아니고** `appsec-core`에도 속하지 **않은**) Repository Admin이 CodeQL이 High 취약점을 플래그 지정한 PR을 열고 병합하기 위해 경고를 직접 해제하려 합니다. Repository Admin 역할이 위임된 경고 해제를 재정의합니까?
Repository Admin을 지정된 검토자 목록에 추가하지 않고 위임된 경고 해제가 적용된 경우에는 **아니요**입니다. 위임된 경고 해제가 활성화된 적용 구성에서는 **Organization Owners**와 **Security Managers**(및 명시적으로 구성된 검토자 역할/팀)가 해제 요청을 승인하므로 로컬 메인테이너조차 일방적으로 해제할 수 없습니다.
:::

은행 규정 준수 롤아웃으로 돌아가면, Enterprise Owner는 Tier-1 조직에서 Code Security와 Secret Protection을 잠그는 엔터프라이즈 정책을 적용하고, 위임된 해제 및 위임된 푸시 우회 승인 권한을 가진 **Security Managers**로 `appsec-team`을 할당하며, 규칙 집합 우회를 엄격히 감사되는 비상 대응 행위자로 제한하고, 모든 우회 및 해제 감사 이벤트를 은행의 SIEM으로 스트리밍합니다.
