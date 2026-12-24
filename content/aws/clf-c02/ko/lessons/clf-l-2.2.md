---
id: clf-l-2.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.2]
lang: ko
title: "AWS compliance, encryption, audit evidence"
summary: "Artifact, KMS, CloudTrail, Config의 목적과 audit evidence를 구분합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact? (AWS documentation)"
    checked: 2026-11-24
    expect: ["on-demand downloads of aws security and compliance documents"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS documentation)"
    checked: 2026-11-24
    expect: ["create and control the keys used to encrypt and sign your data"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What Is AWS CloudTrail? (AWS documentation)"
    checked: 2026-11-24
    expect: ["auditing"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What Is AWS Config? (AWS documentation)"
    checked: 2026-11-24
    expect: ["configuration"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["evidence"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/view-cloudtrail-events.html
    title: "Working with CloudTrail event history"
    checked: 2026-12-24
    expect: ["past 90 days", "management events", "data events"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
    title: "AWS Config terminology and concepts"
    checked: 2026-12-24
    expect: ["configuration history", "AWS Config rule", "COMPLIANT"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/data-protection.html
    title: "Data protection in AWS KMS"
    checked: 2026-12-24
    expect: ["Encryption at rest", "Encryption in transit"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudtrail/lookup-events.html
    title: "lookup-events (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["within the last 90 days", "--lookup-attributes", "--region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/configservice/get-resource-config-history.html
    title: "get-resource-config-history (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["--resource-type", "--resource-id", "configurationItems"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 연례 PCI DSS 평가 checklist
감사 담당자는 규정 준수 문서, 암호화 설정, API 변경 기록, resource 구성 평가를 서로 다른 근거로 수집해야 합니다. 각 AWS service가 어떤 질문에 답하는지 구분하고 scope를 기록합니다.
:::

한 결제 회사가 연간 PCI DSS 평가를 준비합니다. 평가자는 세 가지 항목이 담긴 목록을 보냅니다. 첫째, 회사가 쓰는 인프라에 대해 AWS 자체가 PCI DSS를 충족한다는 증거입니다. 둘째, 저장된 카드 데이터가 암호화되어 있고 회사가 키를 통제한다는 증거입니다. 셋째, 지난달 14일에 결제 API 앞의 보안 그룹을 누가 변경했는지, 그리고 변경 전후에 그 그룹이 어떻게 보였는지에 대한 기록입니다. 규정 준수 관리자는 이 목록을 클라우드 팀에 전달하면서 메모를 붙입니다. "각 답변을 어떤 AWS 서비스로 얻을 수 있는지 알려 주세요. 그리고 내년에는 오후 한나절이면 끝나도록 설정해 주세요."

## 알아야 할 핵심 내용

### 규정 준수 문서: AWS Artifact

**AWS Artifact**는 ISO 인증, PCI DSS 인증서, SOC 보고서처럼 AWS의 보안 및 규정 준수 문서를 필요할 때 내려받을 수 있게 합니다. 이 문서들은 AWS가 운영하는 통제에 대해 독립적인 감사인이 작성한 보고서입니다. Artifact는 계정이나 조직에 대한 AWS 계약을 검토하고 동의하는 곳이기도 합니다. 예를 들어 건강 데이터를 위한 비즈니스 제휴 부록이 여기에 해당합니다. 콘솔에서 접근하며 무료입니다.

Artifact는 **AWS**가 책임지는 부분을 증명합니다. 여러분의 구성이 규정을 준수한다는 것을 증명하지는 않습니다. 여러분의 몫은 여러분의 증거로 보여 줘야 하며, 이는 다시 공동 책임 모델의 이야기입니다.

### 규정 준수 프로그램은 서비스마다 다릅니다

AWS는 많은 규정 준수 프로그램에 참여하며, 각 프로그램은 적용 범위에 포함된 서비스를 나열합니다. 규제 대상 데이터를 어떤 서비스에 넣기 전에, 그 서비스가 해당 프로그램의 범위에 들어 있는지 확인하십시오. 일반 데이터에는 괜찮은 서비스라도, 여러분의 리전에서는 특정 프레임워크의 범위에 아직 포함되지 않았을 수 있습니다.

### 전송 중과 저장 시 암호화

- **전송 중**: 클라이언트와 AWS 엔드포인트 사이를 오가는 데이터는 TLS를 사용합니다. 여러분의 구성 요소 사이에서도 TLS를 사용합니다. 예를 들어 애플리케이션에서 데이터베이스까지입니다.
- **저장 시**: 대부분의 AWS 스토리지 및 데이터베이스 서비스는 디스크에 있는 데이터를 암호화할 수 있습니다. 이제 많은 서비스가 기본값으로 이를 수행합니다. 예를 들어 Amazon S3는 새 객체를 기본적으로 암호화합니다.

### AWS Key Management Service

**AWS KMS**를 사용하면 데이터를 암호화하고 서명하는 데 쓰는 키를 생성하고 통제할 수 있습니다. 키는 하드웨어 보안 모듈로 보호되며, 평문 상태로 KMS 밖으로 나가지 않습니다. Amazon S3, Amazon EBS, Amazon RDS 같은 다른 서비스는 데이터 키를 보호하기 위해 KMS를 호출합니다.

| 키 유형 | 관리 주체 | 일반적인 용도 |
|---|---|---|
| **AWS 소유 키** | AWS, 여러 계정에서 공유 | 키를 보거나 관리할 필요가 없는 경우의 기본 암호화 |
| **AWS 관리형 키** | AWS, 여러분의 계정 안에서 한 서비스용 | 계정에서 볼 수 있고 감사할 수 있는 키로 암호화 |
| **고객 관리형 키** | 여러분 | 직접 정의하는 키 정책, 교체 설정, 키를 비활성화할 수 있는 옵션 |

**키 정책**은 각 키를 누가 사용하고 관리할 수 있는지 결정합니다. 평가자에게 고객 관리형 키는 회사가 카드 데이터 키에 대한 접근을 통제한다는 것을 보여 주며, 키의 모든 사용은 CloudTrail에 기록됩니다.

### 활동, 구성, 증거 기록하기

여러 서비스가 서로 다른 감사 질문에 답합니다. 한 묶음으로 익혀 두십시오.

| 서비스 | 답하는 질문 | 예시 |
|---|---|---|
| **AWS CloudTrail** | 누가, 언제, 어디서 무엇을 했는가? | 사용자 dana가 22:41에 호출한 `AuthorizeSecurityGroupIngress` |
| **AWS Config** | 이 리소스는 시간에 따라 어떻게 보였고, 내 규칙을 따르는가? | 변경 전후의 보안 그룹, 그리고 전 세계에 22번 포트가 열린 것을 표시하는 규칙 |
| **Amazon CloudWatch** | 성능은 어떤가, 누군가에게 알림을 보내야 하는가? | 결제 API의 지표, 로그, 알람 |
| **AWS Audit Manager** | 증거를 어떻게 수집하고 프레임워크에 어떻게 대응시키는가? | PCI DSS 통제를 위해 지속적으로 수집되는 증거 |
| **AWS Security Hub** | 보안 발견 사항은 어디에 있고, 표준에 비추어 어떻게 점수가 나오는가? | 여러 계정의 발견 사항을 한 화면에서 보기 |

### CloudTrail 자세히 보기

CloudTrail은 계정의 API 활동을 기록합니다. 콘솔 작업, CLI와 SDK 호출, 그리고 AWS 서비스가 여러분을 대신해 수행한 호출이 포함됩니다. 콘솔의 **Event history**는 추가 비용 없이 최근 90일 동안의 관리 이벤트를 보여 줍니다. 더 긴 보존 기간이 필요하면 로그 파일을 S3 버킷으로 전송하는 **trail**을 만들거나, CloudTrail Lake를 사용해 이벤트를 조회합니다.

### Config 자세히 보기

AWS Config는 지원되는 리소스의 구성을 기록하고 변경 이력을 보관합니다. **Config 규칙**은 리소스를 원하는 설정과 비교 평가합니다. 예를 들어 "모든 EBS 볼륨 암호화"나 "어디서든 SSH를 허용하는 보안 그룹 없음" 같은 규칙입니다. 그리고 각 리소스를 준수 또는 미준수로 표시합니다. **적합성 팩**은 프레임워크를 위한 규칙을 묶습니다.

### 대규모 거버넌스

규모가 큰 회사는 **AWS Organizations**와 서비스 제어 정책을 함께 써서 모든 멤버 계정에서 특정 작업을 막습니다. 또한 **AWS Control Tower**로 가드레일이 있는 다중 계정 환경을 설정합니다. 이 내용은 접근 관리와 결제를 다루는 수업에서 다시 나옵니다.

## 감사 증거와 구성 평가 구분하기

감사자는 `sg-0123456789abcdef0` Security Group에 대해 두 가지를 묻습니다. 누가 API를 호출해 변경했으며, 호출 전후 리소스 상태는 어떠했나요? CloudTrail은 event time, actor, source address, API operation과 request detail을 포함할 수 있는 활동 기록입니다. AWS Config는 기록된 resource configuration과 rule 평가를 제공합니다. Config 결과만으로 변경자를 확인할 수는 없습니다. 같은 Region에서 시간과 resource ID를 맞춰 두 증거를 비교하세요.

CloudTrail Event History는 한 Region의 management event를 최대 90일 보여 주며, S3 object read 같은 data event를 포함하지 않습니다. 6개월 전 변경을 확인하려면 해당 기간과 event type에 맞는 trail 또는 event data store가 미리 설정되어 있어야 합니다. 기록 설정 전 사건은 소급 수집되지 않습니다. AWS Config도 관련 resource type과 Region의 recorder가 사건 당시 활성화되어야 합니다. 설정되지 않았다면 이력 부재를 준수 증거로 해석하지 마세요.

아래 명령은 eu-west-1의 가상 Security Group에 대한 management activity와 Config history만 읽습니다. 리소스를 변경하지 않습니다. 날짜와 ID는 교육용 예시이므로 승인된 account에서 허가된 범위로 바꿔 실행합니다. 빈 CloudTrail 결과라면 Region, event name, 기간과 90일 제한을 확인하세요. Config history가 없다고 나오면 recorder가 `AWS::EC2::SecurityGroup`을 기록했는지 account owner에게 확인합니다. AccessDenied가 나오면 오류를 보존하고 읽기 전용 audit role을 요청합니다.

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress \
  --start-time 2026-11-14T00:00:00Z --end-time 2026-11-14T23:59:59Z \
  --region eu-west-1 --max-items 20 \
  --query 'Events[].{Time:EventTime,User:Username,Event:EventName,Resources:Resources}' \
  --output table

aws configservice get-resource-config-history \
  --resource-type AWS::EC2::SecurityGroup --resource-id sg-0123456789abcdef0 \
  --region eu-west-1 --max-items 20 \
  --query 'configurationItems[].{CapturedAt:configurationItemCaptureTime,Status:configurationItemStatus}' \
  --output table
```

AWS Artifact는 AWS의 control report와 agreement를 제공합니다. 고객 application의 준수 상태를 증명하지는 않습니다. KMS key를 생성해도 모든 S3 bucket, EBS volume, RDS database에 자동 적용되지는 않으므로 실제 암호화 설정과 key policy, service permission을 따로 확인합니다. 6개월 audit packet에는 원래 요청, account와 Region, CloudTrail event 또는 archive 결과, Config timeline과 rule 결과, EBS 암호화 증거를 보관합니다.

## 흔한 실수

- **"그 모습이 어땠는가"에 답하려고 CloudTrail을 쓰기.** CloudTrail은 API 호출을 기록합니다. Config는 그 결과로 생긴 구성과 준수 상태를 기록합니다.
- **Artifact가 여러분의 규정 준수를 증명한다고 생각하기.** Artifact는 AWS 통제만 다룹니다. 여러분의 통제에는 여러분의 증거가 필요합니다.
- **Event history의 90일에 의존하기.** 감사에는 흔히 1년 이상이 필요합니다. S3로 가는 trail을 만드십시오.
- **모든 서비스가 모든 프로그램의 범위에 있다고 가정하기.** 프레임워크의 적용 범위 서비스 목록을 확인하십시오.
- **CloudWatch를 감사 로그로 취급하기.** CloudWatch는 지표, 로그, 알람을 위한 것입니다. API 작업의 기록은 CloudTrail입니다.

## 시험 핵심 포인트

- AWS Artifact가 AWS 규정 준수 보고서와 계약을 필요할 때 제공한다는 점을 압니다.
- CloudTrail(누가 무엇을 했는가), Config(리소스 상태와 규칙), CloudWatch(성능과 알람)를 구분합니다.
- 전송 중과 저장 시 암호화를 설명하고, 키 관리에서 AWS KMS의 역할을 설명합니다.
- 프레임워크에 대응하는 지속적 증거 수집을 위한 AWS Audit Manager를 알아봅니다.
- 규정 준수 요건은 서비스와 프로그램마다 다르다는 점을 이해합니다.

## 요약

- AWS Artifact는 AWS 감사 보고서를 무료로 내려받게 하고, 계약에 동의할 수 있게 합니다.
- AWS KMS는 암호화 키를 만들고 통제하며, 키 정책이 키의 사용을 통제합니다.
- CloudTrail은 API 활동을 기록합니다. Event history는 90일을 다루고, trail은 로그를 더 오래 보관합니다.
- AWS Config는 구성 이력을 기록하고 이를 규칙과 비교합니다.
- Audit Manager는 프레임워크를 위한 증거를 수집하고, Security Hub는 발견 사항을 한 화면에 모읍니다.

## audit 증거와 구성 평가를 분리하기

CloudTrail은 API activity를 기록하고 Config는 resource configuration과 rule 평가를 추적합니다. Artifact는 compliance report와 agreement를 제공하지만 개별 workload의 구성을 증명하지 않습니다. encryption in transit와 at rest는 서로 다른 control입니다. AWS KMS key type과 key policy도 별도 검토합니다.

작업 요청에 필요한 evidence만 읽습니다. EC2 security group 변경 history는 Config resource timeline으로, 해당 API actor/time은 CloudTrail event history 또는 trail로 확인합니다. EBS 암호화 규칙 준수는 Config rule evaluation으로 확인합니다. 기록이 없으면 Config recording/trail 범위를 확인하고, 미수집 기간을 과거 evidence라고 주장하지 않습니다.

:::predict 확인 전 예측: 감사자가 최근 6개월간 EC2 security group의 기록된 변경 이력과 EBS 암호화 규칙 평가를 요구합니다. 두 질문에 답하는 AWS service는 무엇인가요?
AWS Config입니다. Recorder가 해당 resource type, Region, 기간을 기록했어야 합니다. Config history는 저장된 상태를 보여 주고 rule은 EBS 암호화 준수 여부를 평가합니다. API 호출자를 찾아야 한다면 CloudTrail을 확인합니다.
:::
:::warning Compliance 및 audit 시험 함정
- AWS Artifact는 AWS 관리 인프라 증거를 제공하며 고객 애플리케이션의 준수 상태를 증명하지 않습니다. 서비스 범위 목록도 확인하세요.
- CloudTrail은 누가 어떤 API를 호출했는지, Config는 resource 상태와 rule 평가, CloudWatch는 운영 metric과 log 및 alarm을 보여 줍니다.
- CloudTrail Event History는 한 Region의 management event를 최대 90일 보관합니다. 장기 audit에는 사전에 trail이나 event data store를 구성해야 합니다.
:::
:::exam-lens CLF-C02 Domain 2 (clf-2.2) 확인 항목
Artifact는 AWS compliance report와 agreement, Audit Manager는 framework별 audit evidence 수집에 사용합니다. CloudTrail은 API 활동, AWS Config는 configuration history와 compliance rule, CloudWatch는 운영 metric/log/alarm을 담당합니다. KMS는 encryption key를 관리하고 TLS는 전송 중 데이터를 보호합니다.
:::
