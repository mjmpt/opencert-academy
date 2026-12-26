---
id: ghc-l-2.4
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.4
lang: ko
title: 조직 전체 정책 관리 및 기능 사용 가능성
summary: 엔터프라이즈 및 조직 Copilot 정책을 구성하고, 라이선스가 없는 검토를 포함해 Copilot 코드 검토를 활성화하며, IDE와 GitHub.com 전반의 표면별 사용 가능성을 관리합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-organization/manage-policies
  title: Managing policies and features for GitHub Copilot in your organization (GitHub Docs)
  checked: 2026-12-18
  expect:
  - cannot override that setting at the organization level
  - opt in to preview features
  - copilot policies
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-organization/enable-copilot-code-review
  title: Enabling GitHub Copilot code review in your organization (GitHub Docs)
  checked: 2026-12-18
  expect:
  - allow reviews without a copilot license
  - ai credit paid usage
  - copilot code review
- url: https://docs.github.com/en/copilot/reference/supported-surfaces-for-policies
  title: Supported surfaces for GitHub Copilot policies (GitHub Docs)
  checked: 2026-12-18
  expect:
  - supported surfaces
  - copilot in github mobile
  - mcp servers in copilot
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
엔터프라이즈 관리자가 하나의 GitHub Enterprise Cloud 계정에서 세 개의 GitHub 조직인 `core-payments`, `internal-tools`, `sandbox-labs`를 관리합니다. 규정 준수를 위해 모든 곳에서 공개 코드와 일치하는 제안을 차단하고, `core-payments`에서는 MCP 서버를 비활성화한 채 `sandbox-labs`에서는 테스트할 수 있도록 허용해야 합니다. 또한 개별 Copilot 좌석이 없는 계약직 직원을 위해서도 Copilot 코드 검토를 활성화하고, 프로덕션 팀의 IDE에는 프리뷰 기능이 표시되지 않도록 해야 합니다. 엔터프라이즈 및 조직 정책을 정확하게 구성해야 합니다.
:::

## 알아야 할 내용

### 엔터프라이즈와 조직 정책 계층 및 충돌 해결

**Copilot Business** 및 **Copilot Enterprise**에서는 엔터프라이즈 수준(**Enterprise > AI controls**)에서 거버넌스를 시작해 조직(**Organization Settings > Copilot > Policies**)으로 적용합니다. GH-300에서는 정책 우선순위를 이해하는 것이 중요합니다.

- **엔터프라이즈의 세 가지 상태 제어**: 대부분의 정책에서 엔터프라이즈 소유자는 **Enabled**(모든 조직에서 강제 활성화), **Disabled**(모든 조직에서 강제 비활성화), **Let organizations decide**(각 조직 소유자에게 설정 권한 위임) 중 하나를 선택합니다. 엔터프라이즈에서 `Enabled` 또는 `Disabled`를 강제하면 조직 소유자에게 잠긴 설정이 표시되며 재정의할 수 없습니다.
- **엔터프라이즈에서 할당한 좌석**: 조직이 아닌 엔터프라이즈 수준에서 직접 Copilot을 부여받은 사용자는 "Let organizations decide"의 적용을 받지 않습니다. 대신 엔터프라이즈 설정인 **Policies for enterprise-assigned users**가 해당 사용자의 기본 상태를 정의합니다.
- **여러 조직 및 여러 엔터프라이즈 간 충돌**: 개발자가 *같은* 엔터프라이즈 내 여러 조직에서 Copilot 좌석을 보유하고 해당 조직들이 상충하는 정책을 설정한 경우, 문서화된 예외를 제외하면 일반적으로 **가장 제한이 적은** 정책이 적용됩니다. 반대로 사용자가 *서로 다른* 엔터프라이즈에서 좌석을 받으면 거의 항상 엔터프라이즈 전반에서 **가장 제한적인** 정책이 적용됩니다. 개인 구독자가 Business 또는 Enterprise 플랜에 추가되면 개인 플랜이 취소되므로 개인 설정으로 회사 정책을 우회할 수 없습니다.

### Copilot 코드 검토 정책 활성화

조직은 **Organization Settings > Copilot > Policies**에서 **Copilot code review**를 활성화할 수 있습니다. 단, 엔터프라이즈에서 잠근 경우에는 활성화할 수 없습니다. 선택적으로 Copilot 라이선스가 없는 PR 작성자의 검토도 허용할 수 있습니다.

1. 조직 또는 엔터프라이즈에 Copilot 플랜과 결제 수단이 등록되어 있는지 확인합니다. 조직 결제 코드 검토를 활성화하는 데 유료 Copilot 좌석 할당은 반드시 필요하지 않습니다.
2. **Billing**에서 **AI credit paid usage**를 **Enabled**로 설정하거나, **Enabled for selected products**로 설정하고 Copilot AI Credits 유료 사용을 선택합니다.
3. **Copilot code review**를 **Enabled**로 설정합니다.
4. **Choose how members with a Copilot license are billed**를 **Organization**으로 설정합니다. 그러면 개발자의 개인 Pro 크레딧이 소진되어도 검토가 중단되지 않습니다.
5. **Allow reviews without a Copilot license**를 활성화하면 라이선스가 없는 조직 기여자가 작성한 PR도 조직의 AI Credits로 비용을 지불해 AI 검토를 받을 수 있습니다.

### IDE와 GitHub.com 전반의 기능 사용 가능성 관리

별도의 정책이 서로 다른 Copilot 표면과 기능을 관리합니다.

- **IDE 및 편집기 기능**: 정책으로 **Editor preview features**, **Suggestions matching public code**, **MCP servers in Copilot**(기본적으로 비활성화), **Configure models / custom models**, **Copilot Memory**, **Copilot CLI**, **The GitHub Copilot app**을 제어합니다. Copilot CLI와 GitHub Copilot 앱은 서로 별개의 정책입니다.
- **GitHub.com 및 모바일**: **Copilot in GitHub.com**은 웹 채팅과 리포지토리 지원을 제어합니다. 이를 활성화하면 Business 및 Enterprise에서 두 가지 추가 토글인 **Opt in to user feedback collection**과 **Opt in to preview features**를 사용할 수 있습니다. **Copilot in the cloud**는 클라우드 에이전트 세션(클라우드 샌드박스 및 GitHub Actions)을 제어합니다. 여기에는 하위 정책인 **Copilot in GitHub Mobile**이 있으며, 모바일 액세스가 작동하려면 상위 클라우드 정책과 모바일 하위 정책을 모두 활성화해야 합니다.
- **표면별 적용 범위 차이**: 모든 정책이 모든 표면에 똑같이 적용되는 것은 아닙니다. 예를 들어 Copilot in the cloud는 클라우드 샌드박스(대화형 세션의 기본 환경)와 GitHub Actions(이슈를 할당하거나 PR에서 `@Copilot`을 멘션할 때 사용)를 지원합니다. MCP 인증 커넥터는 클라우드 샌드박스에서는 작동하지만 GitHub Actions 세션에서는 작동하지 않습니다.

| 거버넌스 요구 사항 | 정책 수준 및 설정 | 개발자에게 미치는 영향 |
| --- | --- | --- |
| 회사 전체에서 공개 코드 일치 차단 | Enterprise: `Suggestions matching public code` = `Disabled` (차단됨) | 모든 조직에서 설정이 잠기며 조직 소유자는 일치 항목을 허용할 수 없음 |
| 한 조직에서만 MCP 테스트 허용 | Enterprise: `MCP servers in Copilot` = `Let organizations decide`; `sandbox-labs` = `Enabled` | `sandbox-labs` 구성원만 MCP 서버에 연결 가능 |
| GitHub Mobile에서 Copilot 활성화 | Enterprise/Org: `Copilot in the cloud` = `Enabled` AND `Copilot in GitHub Mobile` = `Enabled` | 상위 및 하위 정책 모두에서 액세스를 허용해야 함 |
| 검증되지 않은 IDE 및 웹 베타 기능 차단 | Org: `Editor preview features` = `Disabled`; `Opt in to preview features` 선택 해제 | 사용자는 정식 출시된 기능만 볼 수 있음 |
| 라이선스가 없는 작성자의 PR 검토 | Org: `Copilot code review` = `Enabled`, 청구 대상은 `Organization`, `Allow reviews without a Copilot license` = 켜짐 | 조직 AI Credits로 모든 PR 검토 비용을 지불 |

## 실제 작동 방식

Enterprise AI controls에서 조직 정책까지 순서대로 설정해 엔터프라이즈 시나리오를 구현합니다.

먼저 **Enterprise** 수준(**Enterprise > AI controls > Copilot > Policies**)에서 다음을 설정합니다.

1. **Suggestions matching public code**를 **Disabled**로 설정해 공개 코드 일치를 차단합니다. 이렇게 하면 어떤 조직도 지식 재산 보호 설정을 완화할 수 없습니다.
2. **MCP servers in Copilot**을 **Let organizations decide**로 설정해 `core-payments`에서는 비활성화된 상태를 유지하고 `sandbox-labs`에서는 활성화할 수 있도록 합니다.
3. **Editor preview features**를 **Disabled**로 설정합니다. `sandbox-labs`에서만 프리뷰를 시험 운영하려면 **Let organizations decide**로 설정합니다.

그다음 `core-payments`(**Organization Settings > Copilot > Policies**)를 구성합니다.

1. **MCP servers in Copilot**이 **Disabled**인지 확인합니다.
2. **Copilot in GitHub.com**이 **Enabled**인지 확인하고 **Opt in to preview features**는 선택 해제합니다.
3. **Billing**에서 **AI credit paid usage**와 **Copilot code review**를 활성화하고, 라이선스가 있는 구성원의 결제 대상을 **Organization**으로 설정한 다음 **Allow reviews without a Copilot license**를 켭니다.
4. **Copilot > Models**에서 승인된 프로덕션 모델만 허용하고 승인되지 않은 실험용 모델은 비활성화합니다.

마지막으로 `core-payments`의 테스트 계정으로 정책 상속을 확인합니다. VS Code를 열어 프리뷰 기능과 MCP 도구를 사용할 수 없는지 확인하고, 라이선스가 없는 팀원이 작성한 pull request에도 Copilot 코드 검토가 실행되는지 확인합니다.

:::predict `core-payments`에서는 엔터프라이즈가 공개 코드 일치 설정을 Disabled로 강제하고 있습니다. `sandbox-labs`는 MCP를 테스트해야 하며, 프로덕션 팀에는 편집기 미리 보기 기능이 표시되면 안 됩니다. 엔터프라이즈 수준에서 설정할 항목과 조직별 선택으로 남길 항목은 무엇입니까?

**답변:** 조직이 공개 코드 일치 제한을 완화할 수 없도록 엔터프라이즈 수준에서 Disabled로 유지합니다. MCP는 Let organizations decide로 설정한 다음, `core-payments`에서는 Disabled로 두고 `sandbox-labs`에서만 활성화합니다. 프로덕션 조직에서는 편집기 미리 보기 기능을 비활성화합니다.
:::

:::warning 일반적인 실수
- **`Copilot in the cloud`가 Disabled인 상태에서 `Copilot in GitHub Mobile`을 Enabled로 설정**: Mobile은 `Copilot in the cloud`의 하위 정책이므로 두 정책을 모두 활성화하지 않으면 사용자는 모바일 액세스 권한을 잃습니다.
- **조직 소유자가 엔터프라이즈의 `Enabled` 또는 `Disabled` 선택을 재정의할 수 있다고 예상**: `Let organizations decide`만 조직 수준에서 설정을 맞춤화할 수 있게 합니다.
- **`Copilot CLI` 정책이 `The GitHub Copilot app`도 제어한다고 가정**: GitHub는 이 두 표면을 별도의 정책으로 관리합니다.
- **Copilot 코드 검토 비용을 개인 라이선스에 청구하도록 설정**: 구성원이 개인 크레딧을 사용하거나 Copilot 라이선스가 없으면 크레딧 소진 시 검토가 중단되거나, 조직이 비용을 지불하고 라이선스 없는 검토를 활성화하지 않는 한 라이선스가 없는 작성자의 PR은 검토에서 제외됩니다.
- **같은 엔터프라이즈의 두 조직에서 가장 엄격한 설정이 적용된다고 가정**: 같은 엔터프라이즈 내에서 충돌하는 조직 정책은 보통 *가장 제한이 적은* 설정으로 해결됩니다. 엔터프라이즈 간 충돌은 *가장 제한적인* 설정으로 해결됩니다.
:::

:::exam-lens 시험 중점 사항
- 엔터프라이즈 정책 옵션 세 가지(**Enabled**, **Disabled**, **Let organizations decide**)와 충돌 해결 규칙을 알아둡니다. 같은 엔터프라이즈 내 조직 간에는 가장 제한이 적은 설정이 적용되고, 서로 다른 엔터프라이즈 간에는 가장 제한적인 설정이 적용됩니다.
- 모든 PR에서 **Copilot code review**를 활성화하는 순서를 숙지합니다. 여기에는 AI credit paid usage 활성화, 조직에 비용 청구, **Allow reviews without a Copilot license** 켜기가 포함됩니다.
- 표면별 정책을 구분합니다. 여기에는 `Copilot in GitHub.com`, `Opt in to preview features`, `Opt in to user feedback collection`, `Copilot in the cloud`와 그 하위 정책인 `Copilot in GitHub Mobile`, `MCP servers in Copilot`, 별도 정책으로 관리되는 CLI와 앱이 포함됩니다.
- 정책이 적용되는 표면을 판단할 때 지원 표면 표를 확인합니다. IDE, 클라우드 샌드박스, GitHub Actions, CLI, Copilot 앱, 코드 검토를 확인합니다.
:::

## 요약

- 엔터프라이즈 정책은 조직 정책보다 우선하며 기능을 전역적으로 잠그거나 `Let organizations decide`를 통해 설정 권한을 위임할 수 있습니다.
- 조직은 AI credit paid usage와 조직 청구를 활성화해 라이선스가 없는 PR 검토를 포함한 Copilot 코드 검토를 사용할 수 있습니다.
- IDE, CLI, Copilot 앱, GitHub.com, 클라우드 샌드박스 및 Actions, GitHub Mobile, MCP 서버, 모델, 프리뷰는 각각 별도의 정책으로 관리됩니다.
- 하나의 엔터프라이즈 내 조직 간 정책 충돌은 가장 제한이 적은 설정으로 해결되며, 서로 다른 엔터프라이즈 간 충돌은 가장 제한적인 설정으로 해결됩니다.
