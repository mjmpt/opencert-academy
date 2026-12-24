---
id: clf-l-2.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.1]
lang: ko
title: "AWS Shared Responsibility Model"
summary: "Security OF/IN the Cloud 경계와 EC2, RDS, Lambda, S3별 책임을 구분합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-risk-and-compliance/shared-responsibility-model.html
    title: "Shared responsibility model (AWS Risk and Compliance whitepaper)"
    checked: 2026-11-24
    expect: ["security of the cloud", "security in the cloud"]
  - url: https://aws.amazon.com/compliance/shared-responsibility-model/
    title: "Shared Responsibility Model (AWS compliance page)"
    checked: 2026-11-24
    expect: ["Security in the Cloud"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/sec-shared-responsibility.html
    title: "The shared responsibility model for security (AWS Well-Architected)"
    checked: 2026-12-24
    expect: ["guest operating system", "database engine", "Customers are responsible for managing their data"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/runtime-management-configure-settings.html
    title: "Managing Lambda runtime updates (AWS Lambda Developer Guide)"
    checked: 2026-12-24
    expect: ["Auto runtime update mode", "publishing updated base images"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.BackupRetention.html
    title: "Backup retention period (Amazon RDS User Guide)"
    checked: 2026-12-24
    expect: ["backup retention period", "can't disable automated backups"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring default encryption (Amazon S3 User Guide)"
    checked: 2026-12-24
    expect: ["new objects are automatically encrypted", "AWS Key Management Service"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief fintech 보안 감사 시작
금융 기술팀은 AWS와 고객의 책임을 service별로 나누고, 감사 질문에 실제 근거로 답해야 합니다. AWS가 관리하는 infrastructure와 고객이 구성하는 data, identity, network control을 구분합니다.
:::

한 핀테크 스타트업을 검토하는 감사인이 착수 회의에서 세 가지 질문을 합니다. EC2 웹 서버의 운영 체제 패치는 누가 적용합니까? Amazon RDS 인스턴스 뒤의 데이터베이스 엔진 패치는 누가 적용합니까? 고객 명세서가 들어 있는 S3 버킷을 공개할지는 누가 결정합니까? 스타트업의 보안 책임자에게는 서면 답변을 보낼 시간이 일주일 있으며, 감사인은 "AWS가 보안을 담당합니다"라는 말은 답이 아니라고 분명히 했습니다. 책임자는 회사가 쓰는 서비스마다 AWS와 스타트업 사이의 경계를 그어야 합니다.

## AWS service별 shared responsibility 경계

```oca-walkthrough
{
  "id": "clf-l-2-1-shared-resp-flow",
  "mode": "flow",
  "platform": "AWS Shared Responsibility Model",
  "title": "AWS service에 따라 Security OF와 Security IN the Cloud 책임이 어떻게 달라지는가",
  "caption": "Amazon EC2에서 RDS, Lambda, S3로 이동할수록 AWS가 관리하는 계층이 늘지만 customer data, IAM access, encryption 선택은 계속 고객 책임입니다.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "ec2",
      "role": "인프라 (IaaS)",
      "label": "Amazon EC2"
    },
    {
      "id": "rds",
      "role": "관리형 DB",
      "label": "Amazon RDS"
    },
    {
      "id": "lam",
      "role": "서버리스",
      "label": "AWS Lambda"
    },
    {
      "id": "s3",
      "role": "추상화된 storage",
      "label": "Amazon S3"
    }
  ],
  "edges": [
    {
      "from": "ec2",
      "to": "rds",
      "label": "AWS가 OS와 DB engine을 관리"
    },
    {
      "from": "rds",
      "to": "lam",
      "label": "AWS가 runtime과 scaling을 관리"
    },
    {
      "from": "lam",
      "to": "s3",
      "label": "AWS가 storage 계층을 관리"
    }
  ],
  "steps": [
    {
      "label": "1. Amazon EC2: 고객이 guest OS를 patch하고 Security Group을 설정",
      "note": "AWS는 물리 data center, host hardware, hypervisor를 보호합니다. 고객은 Linux/Windows guest OS를 patch하고 Security Group, IAM, data encryption을 관리합니다.",
      "activeNodes": [
        "ec2"
      ],
      "states": {
        "ec2": "guest OS = 고객"
      },
      "badge": "유연성이 가장 높고 고객 운영 책임도 가장 큼"
    },
    {
      "label": "2. Amazon RDS: AWS가 정한 maintenance window에 host OS와 DB engine을 patch",
      "note": "AWS는 engine update와 활성화된 자동 backup을 운영합니다. 고객은 maintenance window와 backup 보존 기간을 검토하고 restore를 시험하며 DB user, Security Group, encryption 설정, data를 관리합니다.",
      "activeNodes": [
        "ec2",
        "rds"
      ],
      "activeEdge": "ec2->rds",
      "states": {
        "rds": "DB engine = AWS"
      },
      "badge": "DB firewall rule, encryption, user는 계속 고객 책임"
    },
    {
      "label": "3. AWS Lambda: AWS가 platform과 관리형 runtime을 유지",
      "note": "AWS는 기반 host를 운영합니다. 이 function은 Auto mode의 managed runtime을 사용합니다. container 기반 function은 업데이트된 image로 rebuild/redeploy해야 합니다. application code, dependency, IAM, data는 고객 책임입니다.",
      "activeNodes": [
        "rds",
        "lam"
      ],
      "activeEdge": "rds->lam",
      "states": {
        "lam": "code와 IAM = 고객"
      },
      "badge": "server patch는 없지만 code와 IAM 권한은 고객 책임"
    },
    {
      "label": "4. Amazon S3: Bucket Policy, Block Public Access, data는 고객 책임",
      "note": "AWS는 storage를 운영하고 새 object를 저장 시 암호화합니다. 고객은 S3 Block Public Access와 bucket policy를 검토하고 필요한 AWS KMS key를 선택하며 data를 분류합니다.",
      "activeNodes": [
        "lam",
        "s3"
      ],
      "activeEdge": "lam->s3",
      "states": {
        "s3": "data와 access = 항상 고객 책임"
      },
      "badge": "data, access(IAM), encryption 선택은 AWS로 이전되지 않음"
    }
  ]
}
```

## 알아야 할 핵심 내용

### 하나의 모델의 두 측면

AWS는 보안과 규정 준수를 두 부분으로 나눕니다.

- **AWS는 클라우드의 보안을 책임집니다.** 모든 AWS 서비스를 실행하는 인프라를 다룹니다. 시설, 물리 호스트, 네트워크, 가상화 계층, 그리고 각 서비스의 관리형 부분을 실행하는 소프트웨어가 포함됩니다.
- **고객은 클라우드에서의 보안을 책임집니다.** 여러분이 AWS에 올리는 것과 그 구성 방식을 다룹니다. 데이터, ID와 접근 설정, 직접 관리하는 운영 체제, 네트워크 규칙, 애플리케이션 코드, 암호화 선택이 포함됩니다.

이 모델은 AWS가 물리 계층과 인프라 계층을 맡기 때문에 고객의 작업량을 줄여 줍니다. 그러나 고객의 작업을 없애지는 않습니다. 잘못 구성된 버킷은 AWS 하드웨어에서 돌아가더라도 고객의 문제입니다.

### AWS가 담당하는 범위

- **데이터 센터의 물리적 보안**: 출입 통제, 경비, 카메라, 환경 제어.
- **하드웨어와 인프라**: 서버, 스토리지 장치, 네트워크 장비, 그리고 이들의 유지 관리와 폐기.
- **글로벌 인프라**: 리전, 가용 영역, 엣지 로케이션.
- **가상화 계층**: 한 고객의 인스턴스를 다른 고객의 인스턴스와 분리하는 하이퍼바이저.
- **관리형 서비스 소프트웨어**: 예를 들어 Amazon RDS의 데이터베이스 엔진 패치나 AWS Lambda의 런타임.

### 고객이 담당하는 범위

- **고객 데이터**: 무엇을 저장하는지, 누가 읽을 수 있는지, 암호화되는지.
- **ID 및 접근 관리(IAM)**: 사용자, 역할, 정책, MFA.
- **게스트 운영 체제**와 직접 관리하는 인스턴스의 소프트웨어, 패치 포함.
- **네트워크와 방화벽 구성**: 보안 그룹, 네트워크 ACL, 라우팅.
- **클라이언트 측 및 서버 측 암호화 선택**과 네트워크 트래픽 보호.

### 경계는 서비스에 따라 움직입니다

AWS가 더 많이 관리할수록 AWS가 맡는 스택도 커집니다. 그러나 고객 쪽 책임이 0이 되는 일은 없습니다.

| 서비스 | AWS가 담당하는 부분 | 고객이 담당하는 부분 |
|---|---|---|
| **Amazon EC2** (서비스로서의 인프라) | 물리 호스트, 하이퍼바이저, 네트워크 | 게스트 OS 패치, 설치된 소프트웨어, 보안 그룹, IAM, 데이터 |
| **Amazon RDS** (관리형 데이터베이스) | 호스트, OS, 데이터베이스 엔진 패치, 자동 백업 | 데이터베이스 사용자와 권한, 네트워크 접근, 암호화 설정, 데이터 |
| **AWS Lambda** (서버리스) | 서버, OS, 런타임 패치, 확장 | 함수 코드, 함수 권한, 함수가 처리하는 데이터 |
| **Amazon S3** (객체 스토리지) | 스토리지 인프라, 내구성 | 버킷 정책, Block Public Access 설정, 암호화 선택, 데이터 |

### 공유 통제

일부 통제에는 양쪽 모두의 역할이 있습니다. AWS는 이를 공유 통제라고 부릅니다.

- **패치 관리**: AWS는 인프라를 패치하고, 여러분은 게스트 운영 체제와 애플리케이션을 패치합니다.
- **구성 관리**: AWS는 인프라 장치를 구성하고, 여러분은 운영 체제, 데이터베이스, 애플리케이션을 구성합니다.
- **보안 인식과 교육**: AWS는 자사 직원을 교육하고, 여러분은 직원을 교육합니다.

AWS로부터 고객이 완전히 물려받는 **상속 통제**도 있습니다. 물리 및 환경 통제가 그 예입니다. 고객은 데이터 센터 출입문의 잠금 장치를 직접 시험하지 않으며, 이를 위해서는 AWS 규정 준수 보고서에 의존합니다.

### 항상 고객의 몫인 것

서비스가 무엇이든 세 가지는 고객에게 남습니다. **데이터**, 그 데이터에 누가 **접근**할 수 있는지, 그리고 서비스가 선택지를 제공할 때 **암호화**할지 여부입니다. 이 모델을 가장 짧게 기억하는 방법입니다.

## 실무 작동 방식

보안 책임자는 감사인을 위한 답변을 책임 매트릭스로 작성합니다.

```text
Responsibility matrix: statements platform

Control                         EC2 web tier   RDS database   S3 statements
Physical datacenter security    AWS            AWS            AWS
Host hardware and hypervisor    AWS            AWS            AWS
Operating system patching       Startup        AWS            n/a
Database engine patching        n/a            AWS            n/a
Maintenance window choice       n/a            Startup        n/a
Network rules (security groups) Startup        Startup        n/a
Public access to data           Startup        Startup        Startup
Encryption at rest setting      Startup        Startup        Startup
IAM users, roles, MFA           Startup        Startup        Startup
Data classification             Startup        Startup        Startup
```

### 세 가지 질문에 답하기

1. **EC2 운영 체제 패치**: 스타트업이 담당합니다. 자동 패치 기준선과 주간 변경 기간을 사용하고, 보고서를 증거로 보관합니다.
2. **RDS 엔진 패치**: 스타트업이 선택한 유지 관리 기간 안에서 AWS가 적용합니다. 스타트업의 몫은 기간을 고르고 엔진 버전이 지원 범위에 있도록 유지하는 것입니다.
3. **S3 버킷 접근**: 스타트업이 담당합니다. 계정 수준에서 Block Public Access가 켜져 있고, 버킷 정책은 statements 애플리케이션 역할에서만 읽기를 허용합니다.

### S3 설정 확인하기

S3 콘솔은 계정 수준과 버킷 수준의 Block Public Access를 보여 줍니다. 보안 책임자는 CLI에서 계정 설정을 증거 폴더에 저장합니다.

```text
aws s3control get-public-access-block --account-id 111122223333
```

출력에는 네 가지 설정이 나오며, 모두 true로 되어 있어야 합니다. 이를 켜는 것은 고객의 결정입니다. 이 명령 하나가 공동 책임 모델을 그대로 보여 줍니다.

### AWS 통제에 AWS 증거 사용하기

매트릭스의 AWS 쪽은 책임 매트릭스에 맞춰 AWS Artifact에서 관련 AWS 규정 준수 보고서를 내려받아 첨부합니다. 감사인은 AWS에서 상속받는 물리 및 인프라 통제에 대해 이 보고서를 받아들입니다.

## 흔한 실수

- **AWS가 EC2 게스트 운영 체제를 패치한다고 생각하기.** EC2에서 운영 체제는 여러분의 몫입니다. AWS는 호스트와 하이퍼바이저만 패치합니다.
- **관리형 서비스를 쓰면 데이터 책임도 AWS로 넘어간다고 생각하기.** 데이터, 접근, 암호화 선택은 모든 서비스에서 고객의 몫으로 남습니다.
- **S3 공개 접근을 AWS 설정으로 취급하기.** 버킷 정책과 Block Public Access는 고객이 구성하는 설정입니다.
- **공유 통제를 잊기.** 패치, 구성, 교육에는 각각 AWS 부분과 고객 부분이 있습니다.
- **모든 서비스에서 경계가 같다고 가정하기.** 경계는 움직입니다. EC2는 RDS보다, RDS는 Lambda보다 더 많은 부분을 여러분에게 맡깁니다.

## 시험 핵심 포인트

- 작업을 AWS나 고객에게 배정합니다. 예를 들어 물리 보안은 AWS에, 보안 그룹 규칙은 고객에게 배정합니다.
- EC2, RDS, Lambda, S3 사이에서 책임이 어떻게 옮겨 가는지 설명합니다.
- 패치 관리와 구성 관리 같은 공유 통제를 알아봅니다.
- 고객 데이터, IAM, 암호화 선택은 항상 고객에게 남는다는 점을 압니다.
- "클라우드의 보안"과 "클라우드에서의 보안"이라는 표현을 바르게 사용합니다.

## 요약

- AWS는 클라우드의 보안을 책임집니다. 시설, 하드웨어, 네트워크, 하이퍼바이저, 관리형 서비스 소프트웨어가 여기에 해당합니다.
- 고객은 자신이 클라우드에 올리는 것의 보안을 책임집니다. 데이터, ID, 구성, 게스트 OS, 코드가 여기에 해당합니다.
- 서비스가 더 많이 관리될수록 AWS가 맡는 부분이 늘지만, 고객 데이터와 접근 결정은 여전히 고객의 몫입니다.
- 패치 관리, 구성 관리, 교육은 공유 통제입니다.
- AWS Artifact의 AWS 규정 준수 보고서는 고객이 AWS로부터 상속받는 통제를 다룹니다.

:::predict 확인 전 예측: Ubuntu를 실행하는 Amazon EC2와 PostgreSQL을 실행하는 Amazon RDS를 배포했습니다. EC2의 Linux 보안 패치와 RDS PostgreSQL 엔진 패치는 각각 누가 적용하나요?
고객이 EC2의 Ubuntu 게스트 OS를 패치합니다. AWS는 고객이 선택한 유지 관리 기간에 RDS PostgreSQL 엔진 패치를 적용합니다.
:::
:::warning Shared Responsibility Model 시험 함정
- AWS는 EC2 hypervisor까지 관리하지만 게스트 OS 패치는 고객 책임입니다.
- S3 public access와 bucket policy 설정은 고객이 결정하고 검토합니다.
- Patch management, configuration management, awareness and training은 AWS와 고객이 각 계층에서 나누어 수행합니다.
:::
:::exam-lens CLF-C02 Domain 2 (clf-2.1) 확인 항목
AWS는 물리 시설, 하드웨어, 글로벌 인프라, hypervisor와 managed service 계층을 보호합니다. 고객은 data, IAM, guest OS, Security Groups/NACLs와 encryption 선택을 관리합니다. Patch management, configuration management, awareness and training은 공유 통제입니다.
:::
