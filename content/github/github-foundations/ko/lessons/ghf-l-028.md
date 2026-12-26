---
id: ghf-l-028
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-6.3
lang: ko
title: 관리형 ID와 Copilot 정책 관리
summary: ID 경계가 필요한 경우 Enterprise Managed Users를 선택하고, 엔터프라이즈 및 조직 Copilot 정책이 어떻게 결합되는지 추적합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/concepts/enterprise-fundamentals/choose-an-enterprise-type
  title: Choosing an enterprise type for GitHub Enterprise Cloud
  checked: '2026-12-13'
  expect:
  - Enterprise Managed Users
  - personal accounts
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/managing-iam/understanding-iam-for-enterprises/abilities-and-restrictions-of-managed-user-accounts
  title: Abilities and restrictions of managed user accounts
  checked: '2026-12-13'
  expect:
  - identity provider
  - private and internal repositories
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-organization/manage-policies
  title: Managing policies and features for GitHub Copilot in your organization
  checked: '2026-12-13'
  expect:
  - cannot override
  - organization owners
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
지역 은행이 엔지니어링 팀을 GitHub Enterprise Cloud로 이전하고 있습니다. ID 팀은 회사가 관리하는 계정을 요구하지만, 두 팀은 여전히 공개 오픈 소스 프로젝트에 기여합니다. 별도로 보안팀은 조직 설정이 엔터프라이즈 결정을 약화하지 않으면서 파일럿 그룹에 Copilot 기능을 사용하도록 설정하려고 합니다.
:::

## 알아야 할 내용

### Enterprise Managed Users는 ID 경계를 설정합니다

Enterprise Managed Users(EMU)를 사용하면 엔터프라이즈가 ID 공급자(IdP)를 통해 구성원 계정을 관리할 수 있습니다. ID 공급자는 사용자 수명 주기와 인증을 제어합니다. 이 설계는 ID를 중앙에서 관리해야 하고 엔터프라이즈 멤버십을 통해 해당 ID가 기여할 수 있는 범위를 정하려는 조직에 적합합니다.

관리형 계정에는 상당한 제약이 있습니다. 엔터프라이즈 내의 비공개 및 내부 리포지토리와 자체 비공개 리포지토리에 기여할 수 있습니다. 더 넓은 GitHub 커뮤니티에는 읽기 전용으로 접근할 수 있습니다. 엔터프라이즈 외부의 조직이나 리포지토리에 초대될 수 없습니다. 또한 공개 리포지토리, gist 또는 외부에 공개되는 GitHub Pages 사이트를 만들 수 없습니다. 이러한 제약은 로그인뿐 아니라 협업 계획에도 영향을 줍니다.

따라서 공개 기여 요건은 설계 점검 항목입니다. 관리형 계정에 관련 없는 공개 리포지토리 접근 권한을 단순히 부여할 수는 없습니다. 회사에서 관리하는 업무와 외부 협업을 모두 수행해야 하는 개발자에게는 명확한 계정 전환 및 데이터 처리 절차와 함께 별도의 개인 계정이 필요할 수 있습니다. 엔터프라이즈 유형 선택에는 마이그레이션 관련 영향도 있습니다. 개인 계정을 사용하는 기존 엔터프라이즈를 현재 상태 그대로 EMU로 전환할 수는 없습니다. EMU를 도입하려면 새 엔터프라이즈 계정과 마이그레이션 계획이 필요합니다.

EMU를 사용한다고 해서 모든 엔터프라이즈 설정이 자동으로 안전해지는 것은 아닙니다. 엔터프라이즈 소유자는 여전히 ID, 조직 멤버십, 리포지토리 공개 범위 및 접근 정책을 구성해야 합니다. 이 계정 유형을 선택하기 전에 의도한 협업 모델을 평가하세요. 제한은 실수로 인한 정보 공개를 막을 수 있지만, 팀이 공개 리포지토리, 외부 포크 또는 커뮤니티 참여에 의존한다면 정당한 작업 흐름도 차단할 수 있습니다.

### Copilot 정책에는 엔터프라이즈 계층과 조직 계층이 있습니다

GitHub Copilot 사용 가능 여부는 엔터프라이즈 및 조직 수준에서 관리할 수 있습니다. 요금제가 조직 관리를 지원하는 경우 조직 소유자는 해당 조직의 정책과 기능을 구성할 수 있습니다. 그러나 조직은 엔터프라이즈 소유자가 선택한 특정 정책을 재정의할 수 없습니다. 엔터프라이즈에서 기능을 사용하도록 설정하거나, 사용하지 않도록 설정하거나, 선택한 조직에서만 사용하도록 설정하면 하위 수준의 조직 제어는 그 결정을 거스를 수 없습니다.

이 계층 구조는 문제 해결 시 중요합니다. 조직 설정에서 Copilot 옵션을 사용할 수 없다면 먼저 엔터프라이즈 정책이 이를 제어하는지 확인합니다. 그런 다음 조직의 요금제, 할당된 라이선스 및 조직 수준 정책을 확인합니다. 한 수준에서 설정이 보인다고 해서 그 수준에 최종 결과를 변경할 권한이 있다는 뜻은 아닙니다.

정책 범위는 기능마다 다릅니다. GitHub의 조직 정책 페이지에서는 기능 사용 가능 여부와 모델 사용 가능 여부를 구분합니다. 기능 정책은 적격 라이선스를 보유한 사용자가 해당 기능을 사용할 수 있는지 제어합니다. 모델 제어는 어떤 모델을 사용할 수 있는지 지정합니다. 클라우드에서 Copilot을 사용하는 경우 리포지토리 접근 설정으로 포함되는 리포지토리를 추가로 제한할 수 있습니다. 팀에 라이선스가 있더라도 정책에 따라 특정 기능이나 리포지토리에 대한 접근은 제한될 수 있습니다.

### ID, 라이선스 및 권한 부여 문제를 구분합니다

사용자가 작업 흐름이 차단되었다고 보고하면 설정을 변경하기 전에 제어 항목을 분류합니다. 인증은 사용자가 누구인지 확인합니다. EMU는 해당 ID의 수명 주기를 IdP에 연결합니다. 라이선스는 사용자에게 적격 Copilot 제품이 할당되었는지 결정합니다. 엔터프라이즈 및 조직 정책은 어떤 기능을 사용할 수 있는지 결정합니다. 리포지토리 권한은 사용자가 대상 리포지토리를 읽거나 쓸 수 있는지 제어합니다. 이러한 제어 항목은 서로 다른 질문에 답하며 서로를 대체하지 않습니다.

예를 들어 리포지토리에 쓰기 권한을 부여해도 Copilot 라이선스가 생기지는 않습니다. 라이선스를 할당해도 엔터프라이즈에서 사용하지 않도록 설정한 기능을 사용할 수 있게 되는 것은 아닙니다. Copilot 기능을 사용하도록 설정해도 사용자의 리포지토리 권한이 확대되지는 않습니다. 이러한 확인을 각각 수행하면 상위 수준 정책으로 인해 발생한 문제를 해결하려고 관리자가 접근 범위를 확대하는 일을 방지할 수 있습니다.

## 실제 작동 방식

은행은 출시 전에 두 집단을 문서화합니다. 엔터프라이즈 리포지토리에서만 작업하는 직원과 공개 프로젝트에 기여하는 관리자입니다. ID 팀은 두 번째 집단이 승인된 절차에 따라 별도의 개인 계정을 사용할 수 있는지 확인합니다. 공개 기여에 동일한 관리형 ID를 사용해야 한다면 EMU는 해당 요건에 부합하지 않습니다. 계정을 프로비저닝하기 전에 아키텍처 결정을 기록합니다.

Copilot의 경우 관리자는 엔터프라이즈 정책부터 확인하고 파일럿 기능에 대한 유효한 결정을 기록합니다. 그런 다음 조직 소유자가 조직 정책 페이지를 확인해 엔터프라이즈 결정과 일치하는지 확인합니다. 팀은 파일럿 대상 사용자에게 라이선스가 있고 리포지토리 접근 범위에 승인된 리포지토리만 포함되는지 검증합니다.

```text
Enterprise policy: Copilot feature enabled for selected organizations
Organization policy: Copilot feature enabled
Organization license: assigned to pilot developers
Repository access: selected repositories only

Effective review:
1. Is this organization included by the enterprise policy?
2. Is the user assigned an eligible license?
3. Is the feature enabled at the organization level?
4. Is the repository included and accessible to the user?
```

관리자는 조직으로 이동해 **Settings**를 열고 **Code, planning, and automation** 아래에서 **Copilot**을 선택합니다. **Policies**는 기능과 개인정보 보호 관련 정책 옵션을 제어하고, **Models**는 모델 사용 가능 여부를 제어합니다. 클라우드 기능의 경우 관련 정책 페이지에서 리포지토리 접근 옵션도 제공할 수 있습니다. 레이블은 시간이 지나면서 바뀔 수 있으므로 운영자는 최신 GitHub Docs 페이지를 따르고 스크린샷만이 아니라 정책 결정을 기록합니다.

더 큰 그룹에 사용하도록 설정하기 전에 은행은 파일럿 계정 하나로 승인된 리포지토리 하나와 제외된 리포지토리 하나를 대상으로 테스트합니다. 사용자가 허용된 맥락에서만 의도한 기능에 접근할 수 있는지 확인합니다. 이 테스트는 라이선스 문제와 정책 및 리포지토리 접근 문제를 구분합니다. 변경 기록에는 설정을 되돌릴 수 있는 소유자와 해당 설정을 제한하는 엔터프라이즈 정책을 명시합니다.

| 제어 항목 | 답하는 질문 | 관리 점검 예시 |
|---|---|---|
| ID 공급자 및 EMU | 어떤 엔터프라이즈 관리 ID로 로그인하고 있나요? | 계정이 엔터프라이즈에 속하며 IdP 수명 주기를 따르는지 확인합니다. |
| Copilot 라이선스 | 사용자에게 적격 Copilot 요금제가 할당되어 있나요? | 파일럿 사용자의 라이선스 할당을 확인합니다. |
| 엔터프라이즈 정책 | 조직 수준에서 어떤 선택이 허용되나요? | 조직이 포함되어 있는지, 어떤 값이 의무화되었는지 확인합니다. |
| 조직 정책 | 어떤 기능과 모델이 로컬에서 사용 설정되어 있나요? | 조직의 Copilot Policies 및 Models 페이지를 검토합니다. |
| 리포지토리 권한 및 범위 | 사용자가 이 리포지토리에 접근할 수 있으며, 이 리포지토리는 기능 범위에 포함되나요? | 리포지토리 접근을 파일럿 및 제외된 리포지토리 테스트와 비교합니다. |

:::predict 증거: 시범 사용자는 적격 Copilot 라이선스가 있고 승인된 repository를 읽을 수 있지만 enterprise 정책은 해당 조직에서 기능을 제외합니다. organization 설정에는 기능이 켜져 있습니다. 어떤 제어가 결과를 설명하며 organization이 이를 재정의할 수 있습니까?
답변: enterprise 정책이 유효 기능 사용 여부를 제어하며 organization은 해당 enterprise 결정을 재정의할 수 없습니다. 하위 설정을 바꾸기 전에 enterprise 정책에서 조직이 포함되었는지 확인합니다.
:::

:::warning 흔히 발생하는 문제
- **중앙 집중식 로그인이 필요하다는 이유만으로 EMU를 선택합니다.** 엔터프라이즈 유형을 선택하기 전에 공개 기여, 외부 협업, gist 및 Pages 요구 사항을 파악합니다.
- **관리형 계정이 일반 개인 계정과 같다고 가정합니다.** 엔터프라이즈 내부 기여에만 적용되는 제한을 확인하고 외부 작업이 필요한 경우 계정 전환을 계획합니다.
- **엔터프라이즈 정책을 거스르려고 조직 설정을 변경합니다.** 특정 엔터프라이즈 선택은 하위 수준에서 재정의할 수 없으므로 먼저 엔터프라이즈 소유자의 결정을 확인합니다.
- **Copilot 라이선스만으로 권한 부여가 완료된다고 여깁니다.** 정책 범위와 리포지토리 접근을 별도의 제어 항목으로 확인합니다.
- **사용자 한 명의 문제를 해결하려고 정책을 사용하지 않도록 설정합니다.** 먼저 사용자의 라이선스, 조직 멤버십, 리포지토리 권한 및 유효한 엔터프라이즈 정책을 비교합니다.
:::

:::exam-lens 시험 핵심 내용
- EMU가 ID 공급자가 관리하는 계정이며 엔터프라이즈 범위의 협업 제약이 있음을 알아봅니다.
- 공개 또는 외부 협업이 관리형 계정 제한과 충돌하는 경우를 파악합니다.
- 특정 엔터프라이즈 Copilot 정책이 조직 설정에 우선함을 설명합니다.
- 기능 정책, 모델 사용 가능 여부, 라이선스 할당 및 리포지토리 접근을 구분합니다.
- 조직 수준 설정을 변경하기 전에 유효한 정책을 추적합니다.
:::

## 요약

- EMU는 엔터프라이즈 구성원 계정을 ID 공급자에 연결하고 기여 가능한 범위를 제한합니다.
- EMU를 사용하는 경우 공개 기여와 외부 협업을 신중하게 설계해야 합니다.
- 엔터프라이즈 Copilot 선택은 조직이 구성할 수 있는 항목을 제한합니다.
- 라이선스, 정책 및 리포지토리 권한은 각각 별도로 확인해야 합니다.
- Copilot 출시 범위를 확대하기 전에 허용된 리포지토리와 제외된 리포지토리를 모두 테스트합니다.
