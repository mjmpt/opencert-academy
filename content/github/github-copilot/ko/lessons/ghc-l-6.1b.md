---
id: ghc-l-6.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.1
lang: ko
title: 출력물의 소유권, 계약상 보호 및 제한 사항
summary: GitHub Copilot 제안의 소유권, 생성된 코드에 대한 고객의 책임, Copilot Copyright Commitment의 적용 요건을 알아봅니다.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/training/modules/github-copilot-management-and-customizations/
  title: Management and customization considerations with GitHub Copilot (Microsoft Learn)
  checked: 2026-12-18
  expect:
  - contractual protections in github copilot
  - disabling matching public code
  - github copilot plans
- url: https://docs.github.com/en/site-policy/github-terms/github-terms-for-additional-products-and-features
  title: GitHub Terms for Additional Products and Features (GitHub Docs)
  checked: 2026-12-18
  expect:
  - github generative ai services terms
  - microsoft's product terms
  - section j
- url: https://docs.github.com/en/copilot/responsible-use/inline-suggestions
  title: 'Application card: GitHub Copilot inline suggestions (GitHub Docs)'
  checked: 2026-12-18
  expect:
  - public code matching
  - limitations
  - human review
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
엔터프라이즈 소프트웨어 공급업체의 법률 고문이 회사 전체에 Copilot Business를 도입하기 전에 배포 내용을 검토하고 있습니다. 고문은 다음 세 가지를 직접 묻습니다. GitHub가 Copilot 제안을 사용해 만든 코드에 대해 저작권이나 라이선스 소유권을 주장하는지, 오픈소스 작성자가 Copilot이 자신의 저장소와 유사한 코드를 생성했다고 주장하면 어떻게 되는지, 조직이 계약상 IP 보호를 유지하려면 어떤 기술 설정을 계속 켜 두어야 하는지입니다. 출력물의 소유권, 고객의 책임, 계약상 보호를 정확히 설명해야 합니다.
:::

## 알아야 할 내용

### Copilot 출력물의 소유권과 책임

모든 GitHub Copilot 플랜에는 GitHub 약관의 두 가지 기본 원칙이 적용됩니다.

1. **사용자는 자신이 작성한 코드와 수락한 제안의 소유권을 유지합니다**: GitHub는 Copilot 제안이나 사용자의 저장소에 포함된 결과 코드의 소유권을 **주장하지 않습니다**. 프롬프트에 대한 응답으로 생성되어 프로젝트에 포함된 출력물은 사용자에게 귀속됩니다. 단, 해당 출력물에는 적용되는 GitHub Generative AI Services Terms, Microsoft를 통해 구매한 경우의 Microsoft Product Terms 또는 개인 플랜에 적용되는 GitHub Terms of Service의 Section J가 적용됩니다.
2. **배포하는 결과물에 대한 책임은 사용자에게 있습니다**: 생성형 출력물은 확률적으로 생성되고 최종 코드베이스는 사용자가 소유하므로, 소프트웨어를 병합하거나 배포하기 전에 코드의 정확성, 보안, 라이선스 호환성 및 프로젝트 요구사항 준수 여부를 확인할 **전적인 책임은 사용자에게 있습니다**.

### 계약상 보호와 Copilot Copyright Commitment

Microsoft와 GitHub의 **Copilot Copyright Commitment**는 상용 Copilot 서비스에 대한 계약상 IP 면책 보호의 일부입니다.

- **보호 범위**: 제3자가 GitHub Copilot 또는 Copilot이 생성한 출력물의 사용을 근거로 적격 상용 고객을 저작권 침해 또는 보장 대상 IP 침해로 고소하는 경우, 적용되는 상용 약관에 따라 GitHub/Microsoft는 고객을 변호하고 그 결과로 발생한 불리한 판결이나 합의금을 부담합니다.
- **적격 대상**: 보호는 상용 생성형 AI 또는 제품 약관이 적용되는 **유료 상용 및 엔터프라이즈 플랜**(예: **Copilot Business** 및 **Copilot Enterprise**)에 적용됩니다. Copilot Free와 같은 무료 플랜이나 상용 약관이 적용되지 않는 비관리형 소비자 사용은 보호 대상이 아닙니다.
- **필수 완화 조치(보호 장치를 계속 켜 두어야 함)**: IP 면책 보호를 계속 받으려면 고객은 기본 제공 안전 필터와 필수 완화 조치를 **비활성화해서는 안 됩니다**. 특히 **Suggestions matching public code** 필터를 활성화된 상태로 유지(`Block`)하고, 콘텐츠 필터를 준수해야 합니다. 또한 Copilot에 저작권이 있는 제3자 저작물을 복제하도록 의도적으로 프롬프트를 입력하거나, 사용 권한이 없는 입력을 제공해서는 **안 됩니다**.

### 출력물의 실제 한계와 법적 보호 조치

상용 플랜에서 계약상 IP 보호를 받더라도 엔지니어링 팀은 출력물의 실제 한계를 이해해야 합니다.

- **짧은 코드 조각의 독창성은 보장되지 않습니다**: 표준 관용구(예: 5줄짜리 `for` 루프 또는 일반적인 정렬 비교 함수)는 수천 개의 프로젝트에서 동일하게 나타나는 경우가 많습니다. 약 150자 중복 필터는 사소한 표현이 아니라 상당한 분량의 완전 일치 또는 거의 완전히 일치하는 코드를 대상으로 합니다.
- **필터가 적용되지 않는 환경 또는 차단 기능을 비활성화한 경우**: 조직에서 `Suggestions matching public code`를 `Allow`로 변경하거나 `Block` 모드가 적용되지 않는 환경 또는 도구를 사용하는 경우, 개발자는 `[Public Code References]` 인용 정보를 검토하고 일치하는 코드 블록을 수락하기 전에 라이선스 호환성을 확인해야 합니다(예: GPL과 MIT/Apache 간 호환성).
- **저작권법은 관할권마다 다릅니다**: GitHub는 출력물에 대한 권리를 주장하지 않지만, 인간의 저작 기여가 충분하지 않은 순수 AI 생성 텍스트는 저작권 등록과 관련해 관할권별로 다르게 취급될 수 있습니다. 인간 엔지니어의 설계, 편집, 선별 작업은 여전히 핵심입니다.

| 항목 | 상용 Business / Enterprise | 개인용 Free / Pro | 운영상 요구사항 |
| --- | --- | --- | --- |
| GitHub가 Copilot 출력물을 소유하는가? | 아니요. 고객이 "Your Code"를 소유합니다 | 아니요. 사용자가 "Your Code"를 소유합니다 | 사용자/조직은 검토 및 QA에 대한 책임을 계속 부담합니다 |
| Copilot Copyright Commitment / IP 면책 | 상용 약관에 따라 보호 대상 | 상용 엔터프라이즈 면책 보호 대상이 아님 | Business/Enterprise 상용 계약을 통해 구매해야 함 |
| 공개 코드 일치 필터(`Block`) | 면책 보호를 위한 필수 완화 조치 | 사용자가 설정할 수 있음(독점 코드 작업에는 `Block` 권장) | 엔터프라이즈/조직 정책 수준에서 `Block`으로 유지 |
| 고의적 침해 / 악의적 입력 | 보호 대상에서 제외 | Acceptable Use / Terms에서 금지 | 개발자에게 저작권이 있는 코드를 그대로 출력하도록 프롬프트하지 않도록 교육 |

## 실제 적용 방법

다음 네 가지 구체적인 거버넌스 조치로 조직의 계약상 보호와 명확한 소유권 기록을 유지합니다.

1. **엔터프라이즈 수준에서 `Suggestions matching public code`를 `Blocked`로 고정**: **Enterprise > AI controls > Copilot > Policies**를 열고 **Disabled**를 선택합니다. 이는 공개 코드 일치 항목이 차단되며 개별 조직에서 허용할 수 없다는 뜻입니다. 이 설정으로 모든 좌석에서 필수 완화 조치가 계속 적용되도록 합니다.
2. **안전 필터와 콘텐츠 필터를 그대로 유지**: 프록시 또는 유해성 필터를 우회하려 하지 말고, 프롬프트를 GitHub가 관리하는 Copilot 보호 장치 외부로 전달하는 승인되지 않은 제3자 래퍼를 사용하지 않습니다.
3. **허용 가능한 프롬프트 작성 방법을 개발자에게 교육**: 내부 엔지니어링 지침에 엔지니어가 사용 라이선스가 없는 제3자의 독점 코드를 붙여넣거나 Copilot에 "library X를 그대로 재현해"라고 요청해서는 안 된다고 명시합니다.
4. **오픈소스 샌드박스에서 `Allow`를 테스트할 때 라이선스 노출을 확인**: 별도의 오픈소스 랩 조직에서 의도적으로 `Allow` 모드를 사용하는 경우, 엔지니어가 `[Public Code References]` 로그를 검토하고 제안된 코드 블록을 커밋하기 전에 라이선스 호환성을 확인하도록 합니다.

보안 및 법무 승인 메모에 이 네 가지 통제를 기록하고, 청구 경로에 따라 적용되는 정확한 약관 링크(`GitHub Generative AI Services Terms` 또는 `Microsoft Product Terms`)와 엔터프라이즈 정책 감사 스냅샷(`action:copilot`)을 함께 참조합니다.

### 진단 예시: 출력물 소유권과 검토 책임 구분하기

Copilot이 변경에 기여할 때 팀은 두 가지를 구분해야 한다. 적용되는 약관에 따라 수락한 코드를 누가 소유하는지, 배포 전에 누가 검증할 책임이 있는지다. 출력물 소유권과 개발자 책임은 별개의 원칙이다. 사용자가 출력물을 소유한다고 해서 코드가 정확하거나 안전하고 프로젝트 라이선스와 호환되거나 배포에 적합한 것은 아니다. 검토가 도구로 소유권을 이전하지도 않는다.

상업용 플랜 관련 질문에는 Copyright Commitment를 적용하기 전에 플랜과 적용 약관을 확인한다. 공개 코드 일치 완화 조치 및 명시된 다른 안전 장치가 계속 활성화되어 있는지 확인하고 법률 해석은 지정된 조직 법률 자문에게 전달한다. 이 약정이 모든 출력, 플랜, 관할 지역, 분쟁을 보장한다고 약속하지 않는다. 플랜 유형, 정책 상태, 검토 근거, 약관 참조 등 운영 기록을 사실에 기반해 작성한다. 추정을 계약상 보장처럼 기록하지 않는다.

그다음 코드 검토는 산출물에 집중할 수 있다. diff, 생성된 테스트, 종속성, 공개 코드 참조(제공되는 경우), 보안 결과를 검사한다. 테스트로 뒷받침되지 않는 동작은 작성자에게 설명을 요청한다. 오픈 소스 샌드박스에서 Allow를 의도적으로 실험한다면 해당 활동을 독점 코드 작업과 분리하고 라이선스 검토 절차를 따른다. 계약상 제어와 사람의 엔지니어링 확인을 연결하되 어느 하나도 다른 하나의 대체물로 취급하지 않는다.

:::predict 근거: 상업용 좌석에서 공개 코드 필터를 차단했지만 diff에는 권한 부여 분기 테스트가 없다. 작성자는 회사가 코드를 소유하므로 준비가 끝났다고 말한다. 어떤 결론이 근거로 뒷받침되는가?
정책 근거는 명시된 완화 조치를 다루지만 정확성이나 준비 완료를 입증하지 않는다. 병합 전에 권한 부여 동작과 테스트를 검토한다. 소유권과 계약상 보호가 개발자의 코드 검증 책임을 대신하지 않는다.
:::

:::warning 흔히 저지르는 실수
- **상용 Business/Enterprise 조직에서 `Suggestions matching public code`를 `Allow`로 설정하면서 IP 면책이 무조건 적용된다고 가정**: 필수 공개 코드 필터를 비활성화하면 Copilot Copyright Commitment의 핵심 조건을 충족하지 못합니다.
- **상용 제품 작업에 Copilot Free 또는 개인용 Pro 좌석을 사용**: 무료 및 소비자 플랜에는 엔터프라이즈 관리 제어 기능과 상용 계약상 IP 면책이 없습니다.
- **GitHub가 Copilot 생성 코드를 소유한다고 생각**: GitHub는 생성된 제안에 대한 소유권을 명시적으로 부인합니다. 테스트, 라이선스 확인, 배포에 대한 책임은 고객에게 있습니다.
- **Copilot Copyright Commitment가 고의적 침해까지 보호한다고 가정**: Copilot에 특정 저작권 보호 코드베이스를 복사하도록 프롬프트하거나 라이선스가 없는 입력을 제공하면 보호 대상에서 제외됩니다.
- **`Allow`가 활성화된 환경에서 라이선스 인용을 무시**: 표시된 GPL-3.0 일치 코드를 독점 비공개 저장소에 수락하면 피할 수 있는 라이선스 오염이 발생합니다.
:::

:::exam-lens 시험 대비 핵심 내용
- **고객은** Copilot 생성 코드의 **소유권**을 유지하며, 해당 코드를 검증하고 테스트하고 배포할 **전적인 책임**을 부담한다는 점을 알아둡니다.
- **Copilot Copyright Commitment** 및 계약상 IP 보호를 이해합니다. 이 보호는 유료 상용 플랜(**Copilot Business** 및 **Copilot Enterprise**)에 적용되며 무료/소비자 플랜에는 적용되지 않습니다. 내장 안전 완화 조치, 특히 공개 코드 일치 제안을 차단하는 설정을 유지하고 의도적인 오용을 하지 않아야 합니다.
- 플랜별로 어떤 약관이 적용되는지 파악합니다(`GitHub Generative AI Services Terms`, `Microsoft Product Terms`, GitHub Terms of Service의 `Section J`).
:::

## 요약

- GitHub는 Copilot 제안이나 그 결과로 생성된 코드의 소유권을 주장하지 않습니다. 개발자와 조직은 배포하는 모든 코드에 대한 책임을 계속 부담합니다.
- Copilot Business와 Enterprise 같은 상용 플랜은 필수 보호 장치가 활성화되어 있을 때 Copilot Copyright Commitment에 따른 계약상 IP 보호를 포함합니다.
- 공개 코드 일치 설정을 `Block`으로 유지하고 고의적인 침해를 피하는 것은 면책 보호를 받기 위한 필수 조건입니다.
- 계약상 보호에는 콘텐츠 제외, CodeQL, 종속성 검토, 동료의 수동 검토와 같은 기술적 통제를 항상 함께 적용합니다.
