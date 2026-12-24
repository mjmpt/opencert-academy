---
id: clf-l-4.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.3]
lang: ko
title: "AWS Support와 technical resource"
summary: "현재 Support plan, AWS Health, Trusted Advisor와 case evidence를 구분합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/awssupport/latest/user/aws-support-plans.html
    title: "AWS Support plans (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["AWS Business Support+", "AWS Enterprise Support", "AWS Unified Operations", "24x7 phone, web, and chat"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/support-plans-eos.html
    title: "Developer, Business, and Enterprise On-Ramp end of support (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["January 1, 2027", "throughout 2026", "AWS GovCloud (US) Region"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["save money", "Service Limits category", "all Trusted Advisor checks"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Health Dashboard", "Amazon EventBridge", "AWS Health API"]
  - url: https://docs.aws.amazon.com/health/latest/ug/cloud-watch-events-integration.html
    title: "Configuring Amazon EventBridge for AWS Health (AWS documentation)"
    checked: 2026-12-24
    expect: ["specific AWS Health events", "when events change"]
  - url: https://docs.aws.amazon.com/marketplace/latest/buyerguide/what-is-marketplace.html
    title: "What is AWS Marketplace? (AWS documentation)"
    checked: 2026-12-24
    expect: ["third-party software"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["AWS Support plans", "AWS knowledge center", "AWS Trust and Safety team"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/support/describe-services.html
    title: "AWS CLI reference: describe-services"
    checked: 2026-12-24
    expect: ["--service-code-list", "SubscriptionRequiredException"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 새벽 3시 checkout 장애
checkout 장애를 triage하며 AWS Health event, Trusted Advisor recommendation, technical Support case를 구별합니다. 정확한 시간, Region, resource ID, 영향과 현재 plan entitlement를 확인합니다.
:::

한 소매 체인은 결제 시스템을 AWS에서 운영합니다. 지난달 새벽 3시에 데이터베이스 문제가 생겼지만 아침까지 기다려야 했습니다. 회사는 Basic Support만 가지고 있었고, 기술 케이스를 처리할 AWS 담당자와 연결할 수 없었기 때문입니다. 매장들은 4시간 동안 카드 결제를 받지 못했습니다. CTO는 이제 운영 환경을 위한 24시간 기술 지원, 연휴 시즌 전 아키텍처 검토를 위한 지정 담당자, 회사 리소스에 영향을 주는 AWS 측 장애를 확인할 방법, 그리고 엔지니어가 케이스를 열기 전에 먼저 확인할 곳의 목록을 원합니다. 클라우드 관리자가 이 티켓을 받습니다.

## 알아야 할 핵심 내용

### AWS Support 플랜(현재 라인업)

| 플랜 | 주요 기능 |
|---|---|
| **Basic** | 모든 계정에 포함됩니다. 계정 및 청구 도움말, 서비스 할당량 증가, 문서, 백서, AWS re:Post, 핵심 Trusted Advisor 검사, AWS Health Dashboard |
| **AWS Business Support+** | 환경을 이해하는 AI 기반 도움과 AWS 엔지니어 접근을 포함한 24시간 기술 지원. 전체 Trusted Advisor 검사 |
| **AWS Enterprise Support** | 위의 모든 것에 더해 지정된 **기술 계정 관리자(TAM)**, 비즈니스에 중요한 케이스에 대한 더 빠른 응답, AWS Security Incident Response 포함 |
| **AWS Unified Operations** | 최상위 등급. 가장 밀접하게 지원받아야 하는 미션 크리티컬 운영용 |

AWS는 이전의 **Developer**, **Business**, **Enterprise On-Ramp** 플랜이 2027년 1월 1일에 종료된다고 발표했습니다. 이 플랜을 나열하는 이전 학습 자료는 신규 고객에게는 최신 내용이 아닙니다.

### 플랜 고르기

| 필요 | 맞는 가장 낮은 플랜 |
|---|---|
| 청구 문의와 할당량 증가만 필요 | Basic |
| 운영 환경을 위한 24시간 기술 케이스 | Business Support+ |
| 지정된 TAM과 선제적 검토 | Enterprise Support |
| 가장 밀접한 지원이 필요한 미션 크리티컬 운영 | Unified Operations |

### AWS Trusted Advisor

**AWS Trusted Advisor**는 AWS 환경을 검사하고, 비용을 절감하거나 시스템 가용성과 성능을 개선하거나 보안 격차를 메울 기회가 있을 때 권장 사항을 제시합니다. 범주에는 비용 최적화, 성능, 보안, 장애 허용성, 서비스 제한(할당량), 운영 우수성이 있습니다. Basic에는 핵심 검사 세트가 포함됩니다. Business Support+ 이상은 모든 검사를 받을 수 있으며, AWS Support API를 통해 사용할 수도 있습니다.

### AWS Health

**AWS Health**는 리소스와 사용 중인 AWS 서비스의 상태를 지속적으로 보여 줍니다. **AWS Health Dashboard**는 계정에 영향을 주는 이벤트를 보여 줍니다. 예를 들어 한 AZ의 장애, 예정된 유지 관리, 필요한 조치, 일반적인 서비스 상태입니다. **AWS Health API**를 사용하면 대응을 자동화할 수 있습니다. 예를 들어 이벤트를 Amazon EventBridge로 보내고, 거기서 다시 채팅 채널로 보낼 수 있습니다.

### 케이스를 열기 전에 답 찾기

| 리소스 | 제공 내용 |
|---|---|
| **AWS 문서**와 **백서** | 모든 서비스의 공식 참고 자료와 아키텍처 지침 |
| **AWS Prescriptive Guidance** | 마이그레이션과 아키텍처를 위한 검증된 전략, 가이드, 패턴 |
| **AWS Knowledge Center** | 가장 자주 묻는 지원 질문에 대한 답변 |
| **AWS re:Post** | AWS 전문가가 참여하는 커뮤니티 질문과 답변 |
| **AWS 블로그**와 **AWS Skill Builder** | 뉴스, 예제, 교육 |

### 파트너와 Marketplace

- **AWS Partner Network(APN)**에는 설계, 마이그레이션, 워크로드 운영을 맡는 컨설팅 파트너인 **시스템 통합업체**와, AWS에서 실행되거나 AWS와 통합되는 소프트웨어를 판매하는 **독립 소프트웨어 벤더(ISV)**가 포함됩니다. 파트너는 교육, 인증 및 기타 혜택을 받습니다.
- **AWS Marketplace**는 서드파티 소프트웨어, 데이터, 서비스를 찾고, 구매하고, 배포하고, 관리할 수 있는 큐레이션된 디지털 카탈로그입니다. 요금은 AWS 청구서에 나타나며, 비용 관리, 거버넌스, 권한 관리를 위한 도구를 제공합니다.
- **AWS Professional Services**와 **AWS 솔루션즈 아키텍트**는 규모가 큰 프로젝트와 설계 지침을 위한 AWS 자체 전문가입니다.

### 악용 신고

AWS 리소스가 스팸, 포트 스캔, 서비스 거부 공격, 불법 콘텐츠 같은 악용에 쓰인다면, 리소스가 자신의 것이든 다른 고객의 것이든 **AWS Trust and Safety 팀**에 신고합니다.

## 현재 AWS Support plan과 service catalog를 확인

```bash
aws support describe-services \
  --region us-east-1 \
  --query 'services[].{Name:name,Code:code,Categories:categories[].code}' \
  --output json
```

2026년 12월 확인 기준 일반 상용 Region의 현재 plan은 Basic, AWS Business Support+, AWS Enterprise Support, AWS Unified Operations입니다. 기존 Developer/Business 사용자는 2027-01-01 전에 계속 사용하거나 upgrade할 수 있습니다. Enterprise On-Ramp는 2026년 renewal/batch 전환 대상이며 사전 통지가 제공됩니다. GovCloud (US)에는 legacy Developer, Business, Enterprise On-Ramp 이용 예외가 있습니다. 상용 Region 신규 선택지로 legacy plan을 제시하지 않습니다.

## 실무 작동 방식

클라우드 관리자가 지원에 관한 결정을 작성합니다.

요구                                     답
결제용 24x7 기술 지원                    AWS Business Support+ (최소)
아키텍처 검토용 지정 담당자              AWS Enterprise Support (TAM)
자사 리소스에 영향을 주는 AWS 측 장애    AWS Health Dashboard, 이벤트를 EventBridge로 전송
비용, 보안, 제한에 대한 상태 점검        Trusted Advisor, 유료 플랜의 전체 검사
결정: 운영 계정에 Enterprise Support 적용

### 새벽 3시 장애에서 지원 경로 확인

당직 엔지니어는 먼저 AWS Health Dashboard에서 해당 계정과 RDS resource에 영향이 있는 event를 찾습니다. AWS 쪽 event가 없으면 application health check, database endpoint, 최근 배포와 network 경로를 계속 확인합니다. 기술 지원 case가 허용되는 current paid plan인지 확인하고, 영향받는 service와 category를 위의 읽기 전용 `describe-services` 결과에서 고릅니다. 티켓에는 Region, RDS identifier, UTC 시작 시각, 마지막 정상 요청, 오류, 최근 변경 및 고객 영향을 남깁니다. 이 예제는 case를 제출하거나 AWS 계정을 변경하지 않습니다.

### AWS Health 이벤트 라우팅하기

팀은 RDS와 EC2에 대한 AWS Health 이벤트를 일치시키는 EventBridge 규칙을 만들고, 이를 당직 채널용 SNS 주제로 보냅니다. AWS가 데이터베이스 호스트의 유지 관리를 예약하면, 팀은 장애가 발생한 도중이 아니라 며칠 전에 이를 확인합니다.

### 엔지니어의 첫 번째 확인 목록

케이스를 열기 전에 엔지니어는 AWS 측 이벤트가 있는지 AWS Health Dashboard를 확인합니다. 그다음 오류 메시지를 찾으려고 Knowledge Center와 AWS 문서를 보고, 마지막으로 re:Post를 확인합니다. 연휴 아키텍처 검토는 TAM과 함께 예약되며, TAM은 Trusted Advisor 검토 결과도 함께 준비합니다.

## 흔한 실수

- **Basic에서 기술 케이스를 기대하는 것.** Basic은 계정과 청구 도움말을 다루며, 기술 지원에는 유료 플랜이 필요합니다.
- **Business Support+에서 TAM을 기대하는 것.** 지정된 TAM은 Enterprise Support 이상에 포함됩니다.
- **오래된 플랜 이름을 쓰는 것.** Developer, Business, Enterprise On-Ramp는 종료되고 있으므로 현재 라인업을 익히십시오.
- **Trusted Advisor와 AWS Health를 혼동하는 것.** Trusted Advisor는 구성을 검사하고, AWS Health는 계정에 영향을 주는 AWS 이벤트를 보고합니다.
- **지원 케이스로만 악용을 신고하는 것.** 악용 신고는 AWS Trust and Safety 팀에 보내야 합니다.

## 시험 핵심 포인트

- 현재 AWS Support 플랜을 비교하고, 필요를 충족하는 가장 낮은 플랜을 고릅니다.
- Trusted Advisor가 무엇을 검사하는지, 어느 플랜이 전체 검사를 받는지 압니다.
- 리소스에 영향을 주는 이벤트를 위해 AWS Health Dashboard와 AWS Health API를 알아봅니다.
- 문서, Prescriptive Guidance, Knowledge Center, re:Post를 스스로 찾는 자료로 식별합니다.
- APN, 시스템 통합업체, ISV, AWS Marketplace, Trust and Safety 팀의 역할을 설명합니다.

## 요약

- 현재 플랜은 Basic, Business Support+, Enterprise Support, Unified Operations입니다.
- Business Support+는 24시간 기술 지원을 추가하고, Enterprise Support는 지정된 TAM을 추가합니다.
- Trusted Advisor는 비용, 성능, 보안, 장애 허용성, 제한에 대한 변경을 권장합니다.
- AWS Health는 계정에 영향을 주는 AWS 이벤트를 보여 주며 자동화에 활용할 수 있습니다.
- 파트너, Marketplace, 문서, re:Post, Trust and Safety 팀이 나머지 리소스를 이룹니다.

## checkout 사례에 escalation 경로 적용

AWS Health는 scheduled service/resource event, Trusted Advisor는 configuration/cost/security recommendation, Support case는 plan entitlement가 허용하는 engineer response입니다. event나 finding이 실제 root cause를 증명하지는 않습니다. ticket에 account/Region, resource, 시간대, 최근 변경, error rate와 복구 상태를 기록하고 secret/customer payment data는 첨부하지 않습니다. 공식 Docs와 Knowledge Center를 먼저 확인한 뒤 적절한 severity로 case를 엽니다.
:::predict 확인 전 예측: RDS 예정 변경 alert와 unencrypted storage recommendation은 무엇으로 확인하나요? technical case를 열려면 무엇을 확인해야 하나요?
AWS Health event와 Trusted Advisor check를 각각 확인하고, technical response entitlement는 현재 Support plan을 확인합니다.
:::
:::warning event, finding, engineer response를 혼동하지 않기
각각 AWS Health, Trusted Advisor, AWS Support case의 역할입니다. account/Region scope와 evidence 시점을 기록합니다.
:::
:::exam-lens CLF-C02 objective clf-4.3
Support plan, AWS Health, Trusted Advisor, official help resource를 구분하고 legacy transition/GovCloud exception을 확인합니다.
:::
