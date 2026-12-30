---
id: ghs-l-6.2
exam: github-advanced-security
lang: ko
title: "기본 설정, 사용자 지정 보안 구성 및 상속 구성"
summary: "GitHub 권장 및 사용자 지정 보안 구성을 적용하고, 새 리포지토리에 대한 기본 할당을 관리하며, 상속 및 강제 재정의를 제어합니다."
---

:::brief 250개 엔지니어링 리포지토리 전반의 구성 드리프트
한 엔터프라이즈 플랫폼 팀은 이전에 리포지토리별로 수동으로 보안 기능을 활성화했습니다. 6개월 만에 새로 생성된 40개의 리포지토리가 Push Protection 없이 시작되었고, 18개의 리포지토리에서는 로컬 메인테이너에 의해 Dependabot 보안 업데이트가 꺼졌으며, 누군가 고급 CodeQL 워크플로를 실수로 덮어쓰려 했을 때 사용자 지정 C++ 빌드를 실행하던 12개의 리포지토리가 중단되었습니다. 명시적인 기본값과 상속 규칙을 갖춘 **GitHub 보안 구성(security configurations)**으로 표준화하면 사용자 지정 파이프라인을 손상시키지 않고 구성 드리프트를 방지할 수 있습니다.
:::

## GitHub 권장 vs. 사용자 지정 보안 구성

**보안 구성(security configuration)**은 조직 또는 엔터프라이즈 소유자가 리포지토리에 일괄 연결하는 Supply Chain Security, Code Security 및 Secret Protection 활성화 설정의 재사용 가능한 템플릿입니다.

GitHub은 **Organization Settings > Code security > Configurations** 아래에서 두 가지 구성 유형을 제공합니다.

1. **GitHub 권장 구성(GitHub recommended configuration)**: GitHub에서 유지 관리하는 기본 제공 편집 불가 기준선입니다. 리포지토리 수준 변경에 대해 설정을 잠그지(`Enforce`) 않고 종속성 그래프, Dependabot 경고, Dependabot 보안 업데이트, CodeQL 기본 설정(표준 `default` 쿼리 스위트), 시크릿 스캐닝, 푸시 보호를 활성화합니다. 사용자 지정 거버넌스 규칙 없이 표준 리포지토리를 빠르게 온보딩할 때 *GitHub recommended*를 사용하십시오.
2. **사용자 지정 보안 구성(Custom security configurations)**: 관리자가 각 보안 기능의 정확한 토글을 지정하고, CodeQL 기본 설정용 쿼리 스위트(`default` vs. `security-extended`) 및 위협 모델을 선택하며, **위임된 경고 해제** 또는 **위임된 우회**를 활성화하고, 비공급자/일반 시크릿 탐지를 켜고, 해당 설정을 **강제 적용(Enforce)**할지 선택할 수 있는 작성 가능한 템플릿입니다.

| 구성 기능 | GitHub recommended | 사용자 지정 보안 구성 |
|---|---|---|
| **편집 가능한 토글** | 아니요(GitHub에서 관리하는 기준선) | 예(기능별 전체 제어: `Enabled`, `Disabled` 또는 `Not set`) |
| **강제 잠금(Enforcement locking)** | 강제 적용 안 됨(리포지토리 관리자가 로컬 설정 변경 가능) | 구성 가능(`Enforce`는 리포지토리 관리자 재정의에 대해 관리 설정을 잠금) |
| **CodeQL 쿼리 스위트 선택** | 표준 `default` 스위트 | `default` 또는 `security-extended` 선택 및 `remote` / `local` 위협 모델 |
| **위임된 워크플로** | 표준 기본값 사용 | 위임된 푸시 우회 및 위임된 경고 해제를 명시적으로 구성 |
| **새 리포지토리 기본 할당** | 조직 기본값으로 설정 가능 | **퍼블릭** 및 **프라이빗/내부** 리포지토리에 대해 별도로 조직 기본값 설정 가능 |

## 기본값 설정 및 `"Not set"` 상속 처리

각 사용자 지정 보안 구성을 사용하면 모든 개별 기능을 세 가지 상태 중 하나로 설정할 수 있습니다.

- **`Enabled`**: 연결된 모든 리포지토리에서 해당 기능을 켭니다(CodeQL 기본 설정의 경우 덮어쓰기 설정에 따라 고급 설정이 깔끔하게 처리되지 않는 한 기본 설정을 구성함).
- **`Disabled`**: 연결된 모든 리포지토리에서 해당 기능을 끕니다.
- **`Not set`**: 해당 기능의 현재 리포지토리 설정을 전혀 건드리지 않고 그대로 둡니다.

이질적인 조직에서는 **`Not set`**을 전략적으로 사용하는 것이 필수적입니다. 200개의 리포지토리가 CodeQL 기본 설정을 사용하는 반면, 15개의 C++ 리포지토리가 사용자 지정 `.github/workflows/codeql.yml` 고급 설정을 실행한다고 가정해 보십시오. **Code scanning default setup: `Enabled`**가 포함된 강제 적용 구성을 무차별적으로 연결하면 범위에 따라 고급 워크플로와 충돌하거나 고급 워크플로를 비활성화하게 됩니다. 대신 두 개의 구성을 생성하십시오.

1. **`Tier-1 Standard Apps`**(새 프라이빗/내부 리포지토리의 기본값으로 설정): `Enforced`, **Secret Protection: Enabled**, **Push Protection: Enabled**, **Dependabot alerts & security updates: Enabled**, **Code scanning default setup: Enabled(`security-extended`)**.
2. **`Tier-1 Custom Build Apps`**(15개 C++ 리포지토리에 명시적으로 적용): `Enforced`, **Secret Protection: Enabled**, **Push Protection: Enabled**, **Dependabot alerts & security updates: Enabled**, **Code scanning default setup: `Not set`**(Secret Protection과 Dependabot을 잠근 채로 사용자 지정 `.github/workflows/codeql.yml` 파일은 그대로 유지함).

```json
{
  "name": "Tier-1 Custom Build Apps",
  "description": "Enforces Secret Protection and Dependabot while preserving custom CodeQL workflows",
  "enforcement": "enforced",
  "dependency_graph": "enabled",
  "dependabot_alerts": "enabled",
  "dependabot_security_updates": "enabled",
  "code_scanning_default_setup": "not_set",
  "secret_scanning": "enabled",
  "secret_scanning_push_protection": "enabled",
  "secret_scanning_validity_checks": "enabled"
}
```

:::exam-lens `"Not set"`과 `"Enforced"`의 상호 작용 방식
GH-500에서는 **Enforced** 구성에 대한 두 가지 규칙을 기억하십시오.
1. **`Enabled`** 또는 **`Disabled`**로 명시적으로 설정된 필드만 강제 적용에 의해 잠기며, **`Not set`**으로 설정된 모든 필드는 리포지토리 관리자 제어 하에 남습니다.
2. 구성을 **새로 생성된 리포지토리의 기본값**(**퍼블릭** 리포지토리 vs. **프라이빗 및 내부** 리포지토리 각각 별도로 구성됨)으로 표시하면, 모든 새 리포지토리가 생성 시점에 자동으로 해당 구성을 상속하므로 보안 기능이 켜지기 전에 첫 번째 푸시가 발생하는 공백을 없앨 수 있습니다.
:::

## 대규모 구성 및 기본 설정 적용

보안 구성을 통하거나 **Security Overview > Coverage**의 **Bulk actions**를 통해 수십 또는 수백 개의 리포지토리에서 동시에 CodeQL **기본 설정**을 활성화하면, GitHub은 각 리포지토리에 대해 자동화된 사전 적격성 검사를 실행합니다.

- GitHub이 리포지토리에서 감지된 언어를 검사합니다.
- 리포지토리에 **지원되지 않는 언어**만 포함되어 있거나 이미 **고급 설정** CodeQL 워크플로를 사용 중인 경우, GitHub은 빌드를 조용히 실패시키는 대신 기본 설정을 깔끔하게 적용할 수 없는 이유를 보고합니다.
- 적격한 경우 GitHub은 선택한 쿼리 스위트(`default` 또는 `security-extended`)와 위협 모델(`remote` 또는 `remote, local`)로 기본 설정을 프로비저닝하고 즉시 초기 기준 스캔을 대기열에 넣습니다.

비즈니스 단위 전반에 롤아웃하기 전에 GitHub REST API를 통해 프로그래밍 방식으로 사용자 지정 구성을 검사하고 생성할 수도 있습니다.

```bash
# Create an organization custom security configuration via GitHub CLI
gh api -X POST /orgs/acme-org/code-security/configurations \
  -f name="Tier-1 Standard Apps" \
  -f description="Enforced Secret Protection, Dependabot, and CodeQL default setup" \
  -f dependency_graph="enabled" \
  -f dependabot_alerts="enabled" \
  -f dependabot_security_updates="enabled" \
  -f code_scanning_default_setup="enabled" \
  -f secret_scanning="enabled" \
  -f secret_scanning_push_protection="enabled" \
  -f secret_scanning_validity_checks="enabled" \
  -f enforcement="enforced"
```

**Security Overview > Coverage**에서 대규모로 기본 설정을 롤아웃할 때는 먼저 언어 적용 범위, 활성 상태 또는 가시성별로 리포지토리를 필터링하십시오. 보관된(archived) 리포지토리와 지원되지 않는 언어가 있는 리포지토리를 제외하면 롤아웃 진단이 노이즈가 많은 적격성 경고 대신 조치 가능한 빌드 실패에 집중되도록 유지할 수 있습니다.

## 기존 고급 워크플로와의 충돌 해결

자주 나오는 롤아웃 질문은 이미 사용자 지정 `.github/workflows/codeql.yml` 워크플로를 실행 중인 리포지토리에 조직이 보안 구성을 통해 **Code scanning default setup**을 활성화하면 어떻게 되는가입니다. 설계상 두 메커니즘이 동일한 CodeQL 경고 저장소를 두고 경쟁하게 되므로 리포지토리는 CodeQL 기본 설정과 고급 CodeQL 워크플로를 동시에 실행할 수 없습니다.

`code_scanning_default_setup`을 `enabled`로 설정하는 구성을 적용할 때 GitHub은 기존 고급 설정 구성이 있는지 확인합니다. 관리자가 고급 설정을 덮어쓰도록 명시적으로 선택하거나(또는 이전 워크플로 파일을 분리하지 않는 한), GitHub은 사용자 지정 워크플로를 보존하거나 충돌하는 리포지토리를 건너뛰고 롤아웃 요약에 충돌 상태를 보고합니다. 표준 마이크로서비스와 특수 컴파일 애플리케이션을 혼합하여 유지 관리하는 조직의 경우 두 개의 전용 사용자 지정 구성(표준 앱용 `Enabled`, 사용자 지정 워크플로 리포지토리용 `Not set`)을 유지하면 수동 조정된 C++ 또는 사용자 지정 쿼리 파이프라인을 실수로 지우지 않고 예측 가능한 상속을 제공할 수 있습니다.

엔터프라이즈 수준에서 생성되어 멤버 조직으로 푸시되는 **엔터프라이즈 보안 구성(enterprise security configurations)**을 적용할 수도 있습니다. 엔터프라이즈 소유 구성은 회사 전체의 모든 조직이 동일한 검증된 보안 기준선에서 시작하도록 보장하는 동시에, 엔터프라이즈 정책이 허용하는 경우 조직 소유자가 강제 적용되지 않은 로컬 설정을 관리하거나 조직별 구성을 할당할 수 있도록 합니다.

:::warning 적용(Enforced)된 구성은 로컬 리포지토리 토글을 재정의합니다
**Enforced** 사용자 지정 보안 구성이 리포지토리에 연결되면, 리포지토리 관리자에게는 **Settings > Code security**에서 해당 컨트롤이 비활성화(회색 표시)되어 조직 또는 엔터프라이즈 구성에 의해 관리되고 있음을 알리는 안내가 표시됩니다. 개별 리포지토리에 일시적인 예외를 부여하려면(예: 보관된 서비스에서 Dependabot 보안 업데이트 비활성화), 해당 리포지토리를 별도의 예외 구성으로 분리하거나 적용된 템플릿에서 특정 필드를 `Not set`으로 설정해야 합니다.
:::

:::predict 확인 전 예측: 조직이 `Push protection: Enabled`, `Code scanning default setup: Not set`, `Enforcement: Enforced`를 설정한 `Baseline-Dev`라는 사용자 지정 구성을 생성하고 이를 새 프라이빗 리포지토리의 기본값으로 지정했습니다. 새 리포지토리 `billing-worker`가 생성되고, Repository Admin이 Settings를 열어 Push Protection을 끄고 CodeQL 기본 설정을 활성화하려 합니다. 어떤 작업이 성공합니까?
Push Protection을 끄는 작업은 `Enforced` 구성 내부에서 Push Protection이 명시적으로 `Enabled`로 지정되어 있으므로 **차단됩니다**. CodeQL 기본 설정을 활성화하는 작업은 `Baseline-Dev`에서 `code_scanning_default_setup`이 `Not set`이므로 리포지토리 관리자가 로컬에서 CodeQL을 자유롭게 구성할 수 있어 **성공합니다**.
:::

250개 리포지토리의 엔터프라이즈 자산으로 돌아가면, 플랫폼 팀은 적용된 사용자 지정 구성을 **새로 생성되는 모든 프라이빗 및 내부 리포지토리의 기본값**으로 할당하고, 235개 마이크로서비스에 표준 구성을 적용하며, 15개 사용자 지정 C++ 리포지토리에는 `code_scanning_default_setup: not_set`이 포함된 두 번째 적용 구성을 적용하여 Secret Protection과 Dependabot은 잠근 채로 고급 워크플로는 그대로 유지합니다.
