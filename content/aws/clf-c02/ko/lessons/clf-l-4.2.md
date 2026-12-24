---
id: clf-l-4.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.2]
lang: ko
title: "AWS billing 도구: estimate, alert, analyze, allocate"
summary: "Pricing Calculator, Budgets, Cost Explorer, read-only budget 확인과 screenshot workflow를 다룹니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
    title: "Managing your costs with AWS Budgets (AWS documentation)"
    checked: 2026-12-24
    expect: ["actual", "forecasted", "budgeted amount"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing your costs and usage with AWS Cost Explorer (AWS documentation)"
    checked: 2026-12-24
    expect: ["view and analyze your costs and usage", "forecasted costs"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/pricing-calculator.html
    title: "Generating estimates with Pricing Calculator (AWS documentation)"
    checked: 2026-12-24
    expect: ["estimate your planned cloud costs", "purchase commitments"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-controls.html
    title: "Configuring budget actions (AWS documentation)"
    checked: 2026-12-24
    expect: ["run an action on your behalf", "manual approval"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/activating-tags.html
    title: "Activating user-defined cost allocation tags (AWS documentation)"
    checked: 2026-12-24
    expect: ["management account", "up to 24 hours"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/consolidated-billing.html
    title: "Consolidated billing for AWS Organizations (AWS documentation)"
    checked: 2026-12-24
    expect: ["consolidated billing"]
  - url: https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html
    title: "Control Your AWS Costs (AWS tutorial)"
    checked: 2026-12-24
    expect: ["Monthly cost budget", "budgeted amount"]
  - url: https://aws.amazon.com/terms/
    title: "AWS Site Terms"
    checked: 2026-12-24
    expect: ["CC-BY-SA-4.0"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["billing", "budget", "cost management"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/budgets/describe-budget.html
    title: "AWS CLI reference: describe-budget"
    checked: 2026-12-24
    expect: ["--account-id", "--budget-name"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 연구 보조금 비용 급증
대학은 연구 보조금별로 AWS member account 30개를 운영합니다. 연휴 주말이 지나자 한 연구실에서 실험 GPU 작업이 예상보다 오래 실행된 것을 발견했습니다. 재무팀은 계획된 대체 환경의 비용을 추정하고, 초과 전에 연구실에 알리고, 월말 이후 청구 원인을 설명하고, 보조금별 비용을 배분해야 합니다. 질문마다 적합한 도구가 다릅니다. 이번 학습은 읽기 전용 검토와 안전한 연습을 다루며, 실제 예산 생성, action 연결, 계정 결제 설정 변경을 수행하지 않습니다.
:::

## 알아야 할 핵심 내용

### 구축 전, 진행 중, 사후

비용 도구는 단순한 시간 순서에 맞춰 쓰입니다. 어떤 도구가 어느 시점에 맞는지 알아 두십시오.

| 시점 | 질문 | 도구 |
|---|---|---|
| **구축 전** | 이것은 비용이 얼마나 들까? | **AWS Pricing Calculator** |
| **월 중** | 곧 초과 지출하게 되는가? | **AWS Budgets** |
| **사후** | 돈이 어디에 쓰였고 추세는 어떤가? | **AWS Cost Explorer** |
| **분석용 상세 내역** | 모든 항목, 자체 보고서용 | **AWS Cost and Usage Report** 및 데이터 내보내기 |
| **구조** | 계정을 어떻게 묶고 청구서를 어떻게 나눌 것인가? | **AWS Organizations**, 비용 할당 태그, 비용 범주 |

### AWS Pricing Calculator

**AWS Pricing Calculator**는 계획된 아키텍처에 대한 **추정치**를 만듭니다. 서비스를 추가하고, 리전을 고르고, 사용량을 입력하면 월간 및 연간 비용을 보여 줍니다. 항목을 묶고, 추정치를 저장하고, 링크로 공유할 수 있습니다. 공개 가격을 사용하므로 리소스가 아직 없어도 사용할 수 있습니다. 각 연구 제안서에는 추정치가 첨부됩니다.

### AWS Budgets

**AWS Budgets**를 사용하면 비용 또는 사용량 금액을 설정하고, 실제 지출이나 **예측** 지출이 임계값(예: 월 금액의 80퍼센트)을 넘을 때 이메일 또는 Amazon SNS로 **알림**을 받을 수 있습니다. 예산 유형에는 비용, 사용량, Savings Plans, 예약 인스턴스 예산이 있습니다. **예산 작업**은 자동으로 대응할 수 있습니다. 예를 들어 제한적인 IAM 정책을 적용하거나 특정 EC2 인스턴스를 중지합니다. 예측 알림이 있었다면 GPU 클러스터를 첫날에 잡아낼 수 있었을 것입니다.

### AWS Cost Explorer

**Cost Explorer**는 과거의 비용과 사용량을 차트와 표로 보여 주며, 서비스, 계정, 리전, 태그 등으로 필터링하고 그룹화할 수 있습니다. 앞으로의 지출을 예측하고, 적정 규모 조정과 Savings Plans 추천을 제공합니다. "청구액이 왜 늘었는가"와 "어느 계정이나 태그가 가장 많이 썼는가"에 답할 때 사용하십시오.

### 상세 청구 데이터

**AWS Cost and Usage Report(CUR)**는 가장 상세한 비용과 사용량 데이터를 항목별로 S3 버킷에 전달합니다. 팀은 이를 Amazon Athena로 쿼리하거나, 자체 보고서를 위해 Amazon Quick 같은 BI 도구에 불러옵니다.

### AWS Organizations와 통합 결제

**AWS Organizations**는 계정들을 하나의 **관리 계정** 아래에 묶습니다.

- **통합 결제**는 모든 멤버 계정에 대해 하나의 청구서와 하나의 결제 수단을 제공합니다. 사용량은 볼륨 가격 구간을 위해 합산되며, 예약 인스턴스와 Savings Plans 할인을 공유할 수 있습니다.
- **조직 단위(OU)**는 계정을 묶습니다. 예를 들어 "Research"와 "Teaching"입니다.
- **서비스 제어 정책(SCP)**은 OU의 계정이 가질 수 있는 최대 권한을 설정합니다. 예를 들어 "Teaching OU에서는 GPU 인스턴스 패밀리를 허용하지 않음"입니다.

### 비용 할당 태그

**태그**는 `project=genomics-lab` 같은 키와 값의 쌍으로 된 라벨입니다. 청구에서 태그를 쓰려면 Billing and Cost Management 콘솔에서 **비용 할당 태그**로 **활성화**해야 합니다. 활성화된 태그는 Cost Explorer와 Cost and Usage Report에 나타납니다. 태그에는 두 종류가 있습니다.

- `aws:createdBy` 같은 **AWS 생성** 태그
- 직접 만들어 적용하는 **사용자 정의** 태그

태그는 과거 비용에는 적용되지 않으므로 일찍 활성화하십시오. **비용 범주**는 규칙에 따라 비용을 묶습니다. 예를 들어 한 학부에 속한 모든 계정과 태그를 하나로 묶습니다.

## budget alert control을 화면에서 확인

이 walkthrough는 **Use a template (simplified)**와 **Monthly cost budget**을 확인하는 화면 실습이며 저장하지 않습니다. $100.00은 예시값이지 spend cap, grant cap, 지출 승인액이 아닙니다. 화면에는 actual 85%/100%, forecasted 100% 알림이 보입니다. Budget 데이터는 즉시 반영되지 않을 수 있고 threshold 후에도 비용이 더 누적될 수 있습니다.

```oca-walkthrough
{
  "id": "clf-l-4-2-monthly-budget-template",
  "mode": "screen",
  "platform": "AWS Billing and Cost Management: AWS Budgets",
  "title": "저장하지 않고 월간 비용 예산 템플릿 읽기",
  "trademark": "AWS Control Your AWS Costs tutorial의 screenshot에서 console header와 vendor mark를 제거한 crop입니다. CC BY-SA 4.0에 따라 수정했습니다. Copyright Amazon Web Services. AWS 및 AWS Budgets는 Amazon.com, Inc. 또는 affiliates의 상표입니다. OpenCert Academy는 AWS와 독립적입니다.",
  "steps": [
    {
      "label": "간소화 템플릿 경로 확인",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "Use a template (simplified) 옵션이 선택된 예산 설정 화면",
      "hotspots": [
        {
          "x": 2.31,
          "y": 13.55,
          "w": 47.06,
          "h": 17.29
        }
      ],
      "note": "선택된 Use a template (simplified) 항목을 읽습니다. 이 화면 안내는 시각 자료이며 예산을 만들거나 저장하지 않습니다."
    },
    {
      "label": "Monthly cost budget 찾기",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "AWS 예산 템플릿 가운데 선택된 Monthly cost budget",
      "hotspots": [
        {
          "x": 50.63,
          "y": 58.64,
          "w": 47.06,
          "h": 17.52
        }
      ],
      "note": "Monthly cost budget 템플릿은 반복되는 월간 비용 목표에 사용합니다. 이미지의 선택 상태는 계정 설정을 변경하지 않습니다."
    },
    {
      "label": "금액 입력란 읽기",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "예시 값 100.00이 보이는 예산 금액 입력란",
      "hotspots": [
        {
          "x": 2.31,
          "y": 40.84,
          "w": 62.71,
          "h": 6.3
        }
      ],
      "note": "표시된 100.00은 튜토리얼의 예시입니다. 지출 상한이나 지출 승인이 아닙니다."
    },
    {
      "label": "기본 알림 임계값 확인",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "실제 비용과 예측 비용 알림 임계값 요약",
      "hotspots": [
        {
          "x": 2.42,
          "y": 82.63,
          "w": 95.06,
          "h": 13.74
        }
      ],
      "note": "템플릿 요약에는 실제 비용 85% 및 100%, 예측 비용 100% 알림이 표시됩니다. 알림은 지출을 강제로 중단하지 않습니다."
    }
  ]
}
```

공식 tutorial: [AWS Control Your AWS Costs tutorial](https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html). 원본 vendor PNG: [name-cost-budget.png](https://docs.aws.amazon.com/images/hands-on/latest/control-your-costs-free-tier-budgets/images/name-cost-budget.png). 두 crop은 console header와 vendor mark를 제거했으며 control은 변경하지 않았습니다. Copyright Amazon Web Services. CC BY-SA 4.0 [license](https://creativecommons.org/licenses/by-sa/4.0/) 및 [AWS Site Terms](https://aws.amazon.com/terms/) 조건으로 수정했습니다. AWS와 AWS Budgets는 Amazon.com, Inc. 또는 affiliates의 상표입니다. OpenCert Academy는 AWS와 독립적입니다.

:::predict 확인 전 예측: Aurora 배포 비용을 미리 추정하고, 실제 또는 예측 지출이 보조금 임계값을 넘으면 재무팀에 알리고, 지난달 증가 원인을 계정과 service별로 설명해야 합니다. 각 요청에 어떤 AWS 도구를 고르나요?
AWS Pricing Calculator는 배포 전 추정, AWS Budgets는 실제/예측 임계값 알림, Cost Explorer는 기간·계정·service별 사후 분석에 사용합니다. 예산 알림은 지출을 막는 hard cap이 아닙니다.
:::
:::warning 예산 알림은 지출 상한이 아니다
AWS Budgets는 임계값 알림을 제공하지만 지출을 자동으로 멈추지는 않습니다. 예산 데이터 갱신은 지연될 수 있고, 별도 Budget action도 권한과 target을 검토한 뒤 승인해야 합니다.
:::
:::exam-lens CLF-C02 objective clf-4.2: 청구와 비용 도구 구분
Pricing Calculator는 사전 추정, Budgets는 임계값 알림, Cost Explorer는 사용량 분석, CUR/데이터 내보내기는 상세 청구 항목 분석에 맞습니다.
:::

## budget 설정을 read-only로 되돌아보기

```bash
aws budgets describe-budget \
  --account-id 111122223333 \
  --budget-name research-training-monthly \
  --query 'Budget.{Name:BudgetName,Limit:BudgetLimit,Period:TimeUnit}' \
  --output json
```

```json
{
  "Name": "research-training-monthly",
  "Limit": {"Amount": "2000", "Unit": "USD"},
  "Period": "MONTHLY"
}
```

## 승인된 예산 설정을 읽기 전용으로 검증

연구 보조금 ticket에는 예산 이름, 월간 기간, 금액, 계정 또는 payer 범위, grant-id 필터, 알림 수신자와 threshold type을 기록합니다. `describe-budget` 결과가 금액과 기간을 보여 주더라도 필터와 알림 구독까지 검증한 것은 아닙니다. 승인된 변경을 수행한 담당자는 console에서 실제 scope와 수신자를 별도로 확인하고, 저장 후 읽기 전용 조회와 비교해야 합니다.

예산 알림은 지출을 차단하는 hard cap이 아닙니다. 비용 데이터의 갱신 지연 때문에 threshold를 넘긴 뒤 알림이 도착할 수 있고, AWS Budget action을 별도로 구성하더라도 target, role, 정책을 검토해야 합니다. 잘못된 계정 범위, 활성화되지 않은 cost allocation tag, 잘못된 이메일이 발견되면 rollout을 멈추고 승인된 설정을 수정합니다. 비용 증가 원인은 Cost Explorer에서 기간과 account/service/tag 기준을 고정해 조사하고, GPU 실험이 끝난 뒤에도 worker가 남았는지 확인합니다.

### 청구서 나누기

재무팀은 통합된 청구서 하나를 받습니다. `grant-id`로 묶은 Cost Explorer 보고서는 각 보조금의 몫을 보여 주고, CUR 쿼리는 감사인이 요청하는 항목별 내역을 제공합니다. 태그가 없는 리소스는 "No tag"로 나타나며, IT 관리자가 매달 이를 확인합니다.

## 흔한 실수

- **Cost Explorer로 초과 지출을 막으려는 것.** 과거 지출을 분석하는 도구입니다. Budgets는 돈이 모두 나가기 전에 알리고 조치합니다.
- **Pricing Calculator가 실제 비용을 보여 줄 것이라고 기대하는 것.** 계획된 비용을 추정합니다. 실제 비용은 Cost Explorer와 청구서에 있습니다.
- **태그를 붙이고 활성화하지 않는 것.** 활성화된 비용 할당 태그만 청구 도구에 나타납니다.
- **관리 계정에서 워크로드를 실행하는 것.** 관리 계정은 청구와 거버넌스를 위해 그대로 두십시오.
- **통합 결제가 계정을 합친다고 생각하는 것.** 계정은 분리된 상태로 남고, 청구와 할인만 합쳐집니다.

## 시험 핵심 포인트

- 설명된 필요에 맞춰 Pricing Calculator, Budgets, Cost Explorer, Cost and Usage Report 중에서 고릅니다.
- AWS Organizations에서 통합 결제, 볼륨 할인, 공유 절감을 설명합니다.
- 비용 할당 태그는 청구 도구에 나타나려면 활성화해야 한다는 점을 압니다.
- 실제 지출과 예측 지출에 대한 예산 알림, 그리고 예산 작업을 알아봅니다.
- SCP를 조직 안 계정이 할 수 있는 일을 제한하는 방법으로 식별합니다.

## 요약

- Pricing Calculator는 구축 전에 추정하고, Budgets는 월 중에 알리며, Cost Explorer는 사후에 분석합니다.
- Cost and Usage Report는 가장 상세한 항목별 데이터를 제공합니다.
- AWS Organizations는 하나의 청구서, 합산된 볼륨 가격, 계정 간 공유 할인을 제공합니다.
- 활성화된 비용 할당 태그는 프로젝트, 팀, 보조금별로 비용을 나눕니다.
- SCP와 예산 작업은 청구서가 오기 전에 초과 지출을 막는 가드레일을 추가합니다.
