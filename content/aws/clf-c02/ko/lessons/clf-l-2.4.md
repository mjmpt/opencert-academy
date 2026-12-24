---
id: clf-l-2.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.4]
lang: ko
title: "AWS security service와 방어적 incident triage"
summary: "Shield/WAF/GuardDuty/Inspector/Macie/Security Hub의 역할과 evidence source를 구분합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html
    title: "AWS Shield (AWS documentation)"
    checked: 2026-11-24
    expect: ["DDoS"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS documentation)"
    checked: 2026-11-24
    expect: ["web application firewall"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty? (AWS documentation)"
    checked: 2026-11-24
    expect: ["threat detection"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector? (AWS documentation)"
    checked: 2026-11-24
    expect: ["vulnerability", "Amazon EC2 instances", "container images in Amazon ECR", "Lambda functions"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "What is AWS Security Hub? (AWS documentation)"
    checked: 2026-11-24
    expect: ["security posture"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-11-24
    expect: ["close security gaps"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-are-securityhub-services.html
    title: "What are Security Hub and Security Hub CSPM?"
    checked: 2026-12-24
    expect: ["Security Hub CSPM", "Security Hub", "GuardDuty", "Inspector"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-24
    expect: ["sensitive data", "Amazon S3"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 나쁜 한 주의 incident response 계획
티켓 판매 기업은 DDoS traffic, 유출된 credential, EC2의 오래된 library CVE를 차례로 발견했습니다. 각 문제의 최초 evidence를 제공하는 방어 서비스와 중앙 집계 역할을 구분합니다.
:::

한 온라인 티켓 판매 회사에 힘든 한 주가 찾아옵니다. 화요일에는 큰 공연 판매 중에 트래픽 폭주가 사이트를 덮칩니다. 수요일에는 로그에 공격으로 알려진 IP 대역에서 오는 API 호출이 나타나는데, 사무실에서만 써야 하는 액세스 키를 사용하고 있습니다. 목요일 스캔에서는 EC2 인스턴스 두 대에 알려진 취약점이 있는 오래된 라이브러리가 보고됩니다. 금요일에 CISO는 운영 책임자에게 계획을 요청합니다. 각 문제를 어떤 AWS 서비스가 맡는지, 팀이 모든 발견 사항을 한곳에서 어떻게 볼 수 있는지, 다음번에는 어디서 도움을 얻을 수 있는지를 담아 달라는 것입니다.

## 경계 보호부터 통합 가시성까지 AWS 보안 서비스 연결

```oca-walkthrough
{
  "id": "clf-l-2-4-security-pipeline",
  "mode": "flow",
  "platform": "AWS Layered Security Architecture",
  "title": "DDoS, 웹 공격, 활성 위협, CVE에 맞는 AWS 보안 서비스 찾기",
  "caption": "Shield는 DDoS 트래픽을 흡수하고, WAF는 악성 HTTP 요청을 걸러내며, GuardDuty는 로그에서 활성 위협을 탐지합니다. Inspector는 소프트웨어 취약점을 검사하고 Security Hub는 발견 항목을 모읍니다.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "sh",
      "role": "DDoS 방어",
      "label": "AWS Shield"
    },
    {
      "id": "waf",
      "role": "L7 HTTP 필터",
      "label": "AWS WAF"
    },
    {
      "id": "gd",
      "role": "위협 탐지",
      "label": "Amazon GuardDuty"
    },
    {
      "id": "insp",
      "role": "CVE 검사",
      "label": "Amazon Inspector"
    },
    {
      "id": "hub",
      "role": "통합 현황",
      "label": "AWS Security Hub"
    }
  ],
  "edges": [
    {
      "from": "sh",
      "to": "waf",
      "label": "정상 L3/L4 트래픽"
    },
    {
      "from": "waf",
      "to": "gd",
      "label": "실행 로그"
    },
    {
      "from": "gd",
      "to": "hub",
      "label": "위협 발견 항목"
    },
    {
      "from": "insp",
      "to": "hub",
      "label": "CVE 발견 항목"
    }
  ],
  "steps": [
    {
      "label": "1. 경계에서 대량 DDoS 트래픽 흡수 (AWS Shield)",
      "note": "Shield Standard는 모든 AWS 계정에서 자동으로 제공되는 무료 L3/L4 보호 기능입니다. CloudFront와 Route 53을 보호합니다. 유료 Shield Advanced는 강화된 완화 기능, Shield Response Team (SRT) 접근, DDoS 확장 비용 보호를 추가합니다.",
      "activeNodes": [
        "sh"
      ],
      "states": {
        "sh": "DDoS 완화"
      },
      "badge": "Shield는 대량 트래픽을 막고 WAF는 HTTP 내용을 검사합니다."
    },
    {
      "label": "2. 악성 HTTP 요청과 봇 필터링 (AWS WAF)",
      "note": "CloudFront, Application Load Balancer 또는 API Gateway에 연결하여 SQL injection, XSS, 악성 봇, 지리적 차단 및 과도한 수집 트래픽을 차단합니다.",
      "activeNodes": [
        "sh",
        "waf"
      ],
      "activeEdge": "sh->waf",
      "states": {
        "waf": "SQLi / 속도 규칙"
      },
      "badge": "AWS Firewall Manager로 Organizations 전체에 WAF/Shield 규칙을 적용할 수 있습니다."
    },
    {
      "label": "3. 로그에서 활성 침해 탐지 (Amazon GuardDuty)",
      "note": "GuardDuty는 CloudTrail, VPC Flow Logs, DNS 로그와 위협 정보를 분석하여 침해된 키, 암호화폐 채굴, 악성 IP 신호를 에이전트 없이 탐지합니다.",
      "activeNodes": [
        "gd"
      ],
      "states": {
        "gd": "탈취 키 탐지"
      },
      "badge": "Regional service입니다. 사용하는 각 Region에서 GuardDuty를 활성화하세요."
    },
    {
      "label": "4. EC2, ECR 이미지, Lambda의 CVE 검사 (Amazon Inspector)",
      "note": "Inspector는 EC2 인스턴스, ECR 컨테이너 이미지, Lambda 함수에서 알려진 소프트웨어 취약점과 의도하지 않은 네트워크 노출을 계속 검사하고 새 CVE가 공개되면 다시 검사합니다.",
      "activeNodes": [
        "insp"
      ],
      "states": {
        "insp": "오래된 라이브러리 CVE"
      },
      "badge": "S3의 민감한 PII 검색에는 Amazon Macie를 함께 사용하세요."
    },
    {
      "label": "5. 발견 항목과 보안 상태를 모아서 보기 (AWS Security Hub)",
      "note": "Security Hub는 GuardDuty, Inspector, Macie와 파트너 도구의 발견 항목을 교차 계정 대시보드에 모아 보안 표준과 비교합니다. Amazon Detective는 원인 조사를 돕습니다.",
      "activeNodes": [
        "gd",
        "insp",
        "hub"
      ],
      "activeEdge": "insp->hub",
      "states": {
        "hub": "통합 보안 현황"
      },
      "badge": "흩어진 경고를 우선순위가 있는 한 가지 작업 대기열로 모읍니다."
    }
  ]
}
```

## 알아야 할 핵심 내용

### 보호, 탐지, 발견, 대응

AWS 보안 서비스는 몇 가지 묶음으로 나뉩니다. 먼저 묶음을 익히면 올바른 답을 더 쉽게 알아볼 수 있습니다.

| 묶음 | 질문 | 서비스 |
|---|---|---|
| **보호** | 공격이 앱에 닿기 전에 어떻게 차단하는가? | AWS Shield, AWS WAF, AWS Firewall Manager, 보안 그룹, 네트워크 ACL |
| **탐지** | 지금 의심스러운 일이 일어나고 있는가? | Amazon GuardDuty |
| **취약점 발견** | 우리 환경에서 무엇이 취약하거나 노출되어 있는가? | Amazon Inspector, Amazon Macie, AWS Trusted Advisor |
| **집계** | 모든 것을 한곳에서 어떻게 보는가? | AWS Security Hub |
| **조사** | 이 발견 사항의 원인은 무엇인가? | Amazon Detective |

### AWS Shield

**AWS Shield**는 분산 서비스 거부(DDoS) 공격으로부터 보호합니다. **Shield Standard**는 자동으로 작동하며 모든 AWS 고객에게 추가 비용 없이 포함됩니다. Amazon CloudFront나 Amazon Route 53 같은 서비스에 대한 가장 흔한 네트워크 및 전송 계층 공격을 방어합니다. **Shield Advanced**는 유료 서비스로, 더 많은 탐지와 완화 기능, 공격에 대한 가시성, AWS Shield Response Team 접근, 그리고 공격으로 인해 발생한 확장 비용에 대한 비용 보호를 추가합니다.

### AWS WAF

**AWS WAF**는 웹 애플리케이션 방화벽입니다. HTTP와 HTTPS 요청을 검사하여 허용, 차단 또는 집계하는 규칙을 직접 작성하거나 관리형 규칙 그룹을 사용합니다. 규칙은 SQL 인젝션, 크로스 사이트 스크립팅 같은 흔한 공격을 막고, 요청 속도를 제한하고, 나쁜 봇을 차단하거나 국가별로 걸러낼 수 있습니다. WAF는 Amazon CloudFront 배포, Application Load Balancer, Amazon API Gateway API 같은 리소스에서 실행됩니다. Shield는 폭주를 막고, WAF는 요청의 내용으로 거릅니다.

### Amazon GuardDuty

**Amazon GuardDuty**는 위협 탐지 서비스입니다. AWS CloudTrail 이벤트, VPC 흐름 로그, DNS 로그 같은 데이터 소스를 분석하고, 위협 인텔리전스와 머신 러닝을 사용해 발견 사항을 생성합니다. 예를 들어 알려진 악성 IP 주소에서 온 API 호출, 암호화폐 채굴 풀과 통신하는 인스턴스, 평소와 다른 위치에서 사용된 자격 증명이 있습니다. 리전별로 켜며, 핵심 데이터 소스에는 설치할 에이전트가 없습니다.

### Amazon Inspector

**Amazon Inspector**는 자동화된 취약점 관리 서비스입니다. Amazon EC2 인스턴스, Amazon ECR의 컨테이너 이미지, AWS Lambda 함수를 스캔하여 알려진 소프트웨어 취약점과 의도하지 않은 네트워크 노출을 찾고, 각 발견 사항에 점수를 매깁니다. 새로운 취약점이 공개되면 다시 스캔합니다.

### Amazon Macie와 Amazon Detective

- **Amazon Macie**는 Amazon S3에서 개인 정보 같은 민감한 데이터를 찾아내고, 공개되었거나 암호화되지 않은 버킷을 보고합니다.
- **Amazon Detective**는 관련 활동의 그래프를 만들어 발견 사항의 근본 원인을 조사하도록 돕습니다.

### AWS Security Hub

**AWS Security Hub**는 여러 계정에 걸친 보안 상태를 한눈에 보여 줍니다. GuardDuty, Inspector, Macie와 파트너 도구의 발견 사항을 한곳에 모으고, 보안 표준과 모범 사례에 대해 자동 점검을 실행합니다. 운영 책임자가 힘든 한 주의 나흘 치 사건을 모두 함께 보는 곳이 바로 여기입니다.

### 네트워크 수준 통제

- **보안 그룹**은 인스턴스와 네트워크 인터페이스에 적용되는 상태 저장(stateful) 방화벽이며, 허용 규칙만 가집니다.
- **네트워크 ACL**은 서브넷에 적용되는 상태 비저장(stateless) 규칙이며, 허용 규칙과 거부 규칙을 모두 가집니다.
- **AWS Firewall Manager**는 조직 안의 여러 계정에 WAF 규칙, Shield Advanced 보호, 보안 그룹 정책을 적용합니다.

### 보안 도움을 얻는 곳

- **AWS Trusted Advisor**는 환경을 점검하고, 비용 절감, 가용성과 성능 향상, 또는 열린 포트나 MFA가 없는 루트 사용자처럼 보안 공백을 메우기 위한 변경을 권장합니다. 모든 점검은 Business Support+ 이상이 필요하며, Basic에서는 핵심 점검 세트만 제공됩니다.
- **AWS Marketplace**는 방화벽이나 엔드포인트 보호 같은 서드파티 보안 제품을 나열하며, 이를 구매해 AWS에 배포할 수 있습니다.
- **AWS 문서**, **AWS Knowledge Center**, **AWS Security Center**, **AWS Security Blog**는 공식 지침과 예시를 제공합니다.

## 실무 작동 방식

운영 책임자는 계획을 문제와 통제를 담은 하나의 표로 작성한 뒤 설정 단계를 적습니다.

문제                           서비스              조치
화요일: 트래픽 폭주             Shield Standard     이미 켜져 있음, 자동 작동
                                Shield Advanced     판매일에 맞춰 평가
                                AWS WAF             CloudFront에 속도 기반 규칙 적용
수요일: 악성 IP에서 온 호출     GuardDuty           사용 중인 모든 리전에서 켜기
                                IAM                 키 교체, 역할로 이전
목요일: 취약한 라이브러리       Inspector           EC2 및 ECR 스캔 켜기
                                Systems Manager     다음 변경 기간에 패치
금요일: 한눈에 보기             Security Hub        켜기, GuardDuty 및 Inspector 추가

### 탐지 켜기

CLI에서 팀은 주 리전에서 GuardDuty를 켭니다.

```bash
aws guardduty create-detector --enable --region eu-west-1
```

발견 사항은 GuardDuty 콘솔에 심각도, 영향을 받는 리소스, 권장 조치와 함께 나타납니다. 이후 Security Hub가 Inspector 발견 사항과 함께 이를 보여 줍니다.

### AWS WAF의 속도 규칙

팀은 CloudFront 배포의 웹 ACL에 속도 기반 규칙을 추가합니다. 5분 기간 동안 설정된 요청 수를 넘기는 단일 IP 주소를 차단하는 규칙입니다. 정상적인 팬들은 많은 주소에 흩어져 있으므로 통과하고, 소란스러운 단일 출처만 차단됩니다.

### GuardDuty 발견 사항에 대응하기

발견 사항에 나타난 액세스 키는 즉시 비활성화되고, 그 키로 이루어진 모든 호출은 CloudTrail에서 확인합니다. 그 키를 쓰던 스크립트는 IAM 역할로 옮겨 가므로, 훔칠 수 있는 장기 키가 남지 않습니다.

## 흔한 실수

- **볼류메트릭 DDoS에 WAF를 선택하기.** DDoS는 Shield가 처리합니다. WAF는 내용과 속도로 요청을 거릅니다. 둘은 함께 작동합니다.
- **GuardDuty와 Inspector를 혼동하기.** GuardDuty는 로그에서 활성 위협을 탐지합니다. Inspector는 소프트웨어 취약점과 노출을 찾습니다.
- **Shield Standard에 추가 비용이 든다고 생각하기.** 자동으로 작동하며 모든 고객에게 포함됩니다. 유료 등급은 Shield Advanced입니다.
- **취약점을 찾는 데 Macie를 쓰기.** Macie는 S3에서 민감한 데이터를 찾고, Inspector는 취약점을 찾습니다.
- **한 리전에서만 서비스를 켜기.** GuardDuty와 Security Hub는 리전별 서비스입니다. 워크로드를 실행하는 모든 곳에서 켜십시오.

## 시험 핵심 포인트

- 위협을 알맞은 서비스와 연결합니다. DDoS는 Shield, 요청 필터링은 WAF, 위협 탐지는 GuardDuty, 취약점은 Inspector입니다.
- Shield Standard와 Shield Advanced의 차이를 압니다.
- Security Hub를 발견 사항과 보안 상태 점검을 모아 보는 중앙 화면으로 인식합니다.
- 보안 정보를 찾는 곳을 식별합니다. Trusted Advisor, Knowledge Center, Security Center, 문서, Marketplace입니다.
- 보안 그룹과 네트워크 ACL을 네트워크 수준 통제로 분류합니다.

## 요약

- Shield는 DDoS를 막습니다. Standard는 무료이고 자동이며, Advanced는 대응 지원과 비용 보호를 추가합니다.
- WAF는 CloudFront, 로드 밸런서, API Gateway에서 규칙으로 웹 요청을 거릅니다.
- GuardDuty는 로그에서 위협을 탐지하고, Inspector는 취약점을 찾으며, Macie는 민감한 데이터를 찾습니다.
- Security Hub는 발견 사항을 모으고, 표준에 비추어 보안 상태를 점검합니다.
- Trusted Advisor, AWS 문서, Marketplace가 보안 도움과 제품을 얻는 주요 장소입니다.

## evidence가 답해야 할 질문에 따라 incident 분류

Shield Standard는 자동 DDoS 보호, WAF는 HTTP/HTTPS request 조건과 rate rule을 적용합니다. GuardDuty는 CloudTrail/VPC Flow Logs/DNS signal에서 의심 활동 finding을 만들지만 app patch나 사용자 신원 확인을 대신하지 않습니다. Inspector는 지원되는 EC2, ECR image, Lambda의 CVE와 network exposure를 탐지하며 모든 dependency가 검사됐다는 보증은 아닙니다. Macie는 S3의 민감 데이터 발견을 돕습니다. finding ID, account, Region, principal/resource, 시각과 severity를 기록하고 승인된 response 절차를 따릅니다.

AWS Security Hub는 finding 우선순위와 대응을 한 곳에서 지원하며 Security Hub CSPM은 기준에 따른 security posture 평가 역할이 있습니다. 실제 운영 ticket에는 정확한 console service/feature를 씁니다. Security Hub는 GuardDuty/Inspector/Macie의 대체 탐지기가 아닙니다.
:::predict 확인 전 예측: EC2/ECR의 알려진 CVE와 S3의 민감 PII를 각각 자동 발견하려면 어떤 service 두 개를 사용하나요?
**Amazon Inspector**와 **Amazon Macie**입니다.
:::
:::warning 보안 service 혼동
- DDoS는 Shield, HTTP content/rate filtering은 WAF입니다.
- GuardDuty는 active threat detection, Inspector는 software vulnerability scan입니다.
- Shield Standard는 자동 제공되고 Shield Advanced는 유료 tier입니다.
:::
:::exam-lens CLF-C02 objective clf-2.4
Shield/WAF 보호, GuardDuty threat detection, Inspector CVE, Macie S3 sensitive data, Detective investigation, Security Hub aggregation을 구분합니다.
:::
