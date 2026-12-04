---
id: saa-l-1.1c
exam: saa-c03
lang: ko
title: "다중 계정 보안: Organizations, SCP, Control Tower, Identity Center 및 페더레이션"
summary: "AWS Organizations, 서비스 제어 정책, Control Tower, IAM Identity Center 및 디렉터리 페더레이션을 사용하여 다수의 AWS 계정을 위한 보안 전략을 설계합니다."
---

## 시나리오

한 핀테크 기업이 2년 만에 3개에서 40개의 AWS 계정으로 성장했습니다. 각 계정에는 자체 IAM 사용자가 있습니다. 일부 팀은 비용을 절약하려고 CloudTrail을 껐고, 한 계정은 승인되지 않은 리전에서 실행 중이며, 감사 팀은 누가 무엇에 접근할 수 있는지 목록조차 얻을 수 없습니다. CISO는 새 계정이 생성될 때 이미 가드레일이 적용되어 있고, 직원은 한 번만 로그인하며, 계정 관리자를 포함한 모든 사용자에게 특정 작업이 차단되는 구조를 요구하고 있습니다.

## 알아야 할 핵심 내용

### 다중 계정을 사용하는 이유

AWS 계정은 권한, 할당량, 결제 및 영향 반경(blast radius)을 분리하는 가장 강력한 격리 경계입니다. 기업은 환경별(운영, 테스트), 워크로드별, 팀별 및 기능별(보안, 로깅, 공유 서비스)로 계정을 분리합니다. 한 계정에서 발생한 침해나 실수가 다른 계정으로 번지지 않습니다. 그 대가로 관리 오버헤드가 발생하는데, AWS Organizations, Control Tower 및 IAM Identity Center가 이를 제거하기 위해 설계되었습니다.

### AWS Organizations

AWS Organizations를 사용하면 최상위에 **관리 계정(management account)**을 두고 여러 계정을 하나의 **조직(organization)**으로 생성하거나 초대할 수 있습니다. 계정은 중첩할 수 있는 **조직 단위(OU)**에 배치됩니다. 루트, OU 또는 계정에 정책을 연결하면 하위 계층으로 상속됩니다. Organizations는 통합 결제도 제공하므로 하나의 지불 계정이 통합 청구서를 받고 계정 전반에 걸쳐 볼륨 할인이 적용됩니다. Organizations는 서비스 제어 정책, 태그 정책, 백업 정책, AI 서비스 옵트아웃 정책 등 여러 정책 유형을 지원합니다.

일반적인 구조에는 Security, Infrastructure, Workloads(하위에 Prod와 NonProd 배치), Sandbox, Suspended 같은 OU가 포함됩니다. 관리 계정에는 워크로드를 두지 않아야 합니다. 결제와 조직 관리 전용으로 유지합니다.

### 서비스 제어 정책(SCP)

SCP는 멤버 계정의 IAM 사용자와 역할이 사용할 수 있는 최대 권한을 제한하는 가드레일입니다. 중요한 특징은 다음과 같습니다.

- SCP는 권한을 부여하지 않습니다. 자격 증명에는 자체 정책의 허용과 SCP에서의 미차단이 모두 필요합니다.
- SCP는 계정의 루트 사용자를 포함해 멤버 계정의 모든 보안 주체에 적용됩니다. 관리 계정에는 적용되지 않습니다.
- 서비스 연결 역할에는 영향을 주지 않습니다.
- 유효 권한은 루트에서 계정까지 모든 수준의 SCP가 이루는 교집합입니다.
- 두 가지 일반적인 전략이 있습니다. **거부 목록(deny list)** 전략은 기본 `FullAWSAccess` 정책을 유지하고 명시적 거부를 추가합니다. **허용 목록(allow list)** 전략은 `FullAWSAccess`를 제거하고 허용된 서비스만 나열합니다. 거부 목록이 유지 관리가 더 간단합니다.

일반적인 SCP 활용 사례로는 조직 이탈 차단, CloudTrail이나 GuardDuty 또는 Config 비활성화 방지, `aws:RequestedRegion`을 사용한 리전 제한, 암호화 필수 적용, 액세스 키를 가진 IAM 사용자 생성 차단 등이 있습니다.

### AWS Control Tower

Control Tower는 모범 사례 청사진을 사용하여 **랜딩 존(landing zone)**이라고 부르는 다중 계정 환경을 구축하고 거버넌스를 적용합니다. OU 구조, 로그 아카이브 계정 및 감사 계정을 생성하고, 여러 계정에 걸쳐 CloudTrail과 Config를 활성화하며, IAM Identity Center를 설정합니다. **제어(Controls)**(이전 명칭: 가드레일)에는 예방적(SCP 또는 리소스 제어 정책으로 구현), 탐지적(AWS Config 규칙으로 구현), 사전 예방적(CloudFormation 훅) 유형이 있습니다. **Account Factory**는 기준선을 따르는 새 계정을 프로비저닝합니다. 직접 구축하지 않고 거버넌스가 적용된 기준선을 원할 때는 Control Tower를 선택하고, 사용자 지정 구조가 필요하며 코드로 기준선을 관리할 때는 Organizations만 단독으로 선택합니다.

### IAM Identity Center

IAM Identity Center는 직원에게 AWS 계정과 애플리케이션에 대한 Single Sign-On(SSO) 액세스를 제공하는 권장 방식입니다. Organizations 위에 위치합니다. 내장 Identity Center 디렉터리, Active Directory(AWS Managed Microsoft AD 또는 AD Connector 사용) 또는 SCIM 프로비저닝이 가능한 SAML 2.0 외부 자격 증명 공급자 같은 자격 증명 소스를 연결합니다. 그런 다음 정책 템플릿인 **권한 세트(permission sets)**를 생성하고 사용자나 그룹을 권한 세트와 함께 계정에 할당합니다. Identity Center는 각 대상 계정에 역할을 생성하며, 사용자는 액세스 포털이나 CLI(`aws sso login`)를 통해 단기 자격 증명을 받습니다.

### 페더레이션 및 디렉터리 서비스

자격 증명이 이미 기업 디렉터리에 있는 경우 페더레이션을 사용합니다. 두 가지 경로가 있습니다.

| 요구 사항 | 선택 |
|---|---|
| 여러 계정과 앱에 대한 직원 액세스 | 기업 IdP 또는 AD와 연동된 IAM Identity Center |
| 단일 계정, 기존 SAML IdP, Identity Center 미사용 | IAM SAML 자격 증명 공급자와 그룹별 역할 |
| AWS 내 Windows 워크로드에 Active Directory 필요 | AWS Managed Microsoft AD(필요 시 온프레미스 AD와 트러스트 구성) |
| 데이터를 복사하지 않고 기존 온프레미스 AD로 로그인 프록시 | AD Connector |
| 앱의 최종 고객 로그인 | Amazon Cognito(직원 액세스와는 다른 문제) |

### 계정 간 리소스 공유

AWS Resource Access Manager(RAM)는 VPC 서브넷, Transit Gateway 연결, Route 53 Resolver 규칙, License Manager 구성 등의 리소스를 복사하지 않고 다른 계정이나 OU와 공유합니다. 조직 내부 공유는 한 번만 활성화하면 되며 초대가 필요하지 않습니다. 공유 서비스 계정이 VPC를 소유하고 서브넷을 워크로드 계정과 공유하면, 각 팀은 자신이 소유하지 않은 서브넷에 리소스를 시작합니다.

## 실무 작동 방식

다음은 글로벌 서비스를 예외로 두고 승인된 두 리전 외부의 작업을 차단하며 보안 서비스가 꺼지지 않도록 보호하는 SCP 예시입니다. 이 정책은 Workloads OU에 연결됩니다.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyOutsideApprovedRegions",
      "Effect": "Deny",
      "NotAction": ["iam:*", "organizations:*", "route53:*", "cloudfront:*", "support:*", "sts:*"],
      "Resource": "*",
      "Condition": {
        "StringNotEquals": { "aws:RequestedRegion": ["eu-west-1", "eu-central-1"] }
      }
    },
    {
      "Sid": "ProtectSecurityServices",
      "Effect": "Deny",
      "Action": ["cloudtrail:StopLogging", "cloudtrail:DeleteTrail", "guardduty:DeleteDetector", "config:StopConfigurationRecorder"],
      "Resource": "*"
    }
  ]
}
```

적용 단계는 다음과 같습니다.

1. 관리 계정에서 Control Tower를 활성화하고 홈 리전과 거버넌스 대상 리전을 선택합니다.
2. 기존 계정을 새 OU로 이동(등록)하여 기준선을 적용받도록 합니다.
3. 기업 자격 증명 공급자를 IAM Identity Center에 연결하고 그룹 동기화를 위해 SCIM을 활성화합니다.
4. 권한 세트(ReadOnly, Developer, Admin)를 생성하고 그룹을 계정에 할당합니다.
5. Sandbox OU에서 테스트한 후 Workloads OU에 SCP를 연결합니다. 잘못된 SCP는 전체 계정을 잠글 수 있습니다.
6. SSO 액세스를 확인한 후 기존 IAM 사용자를 삭제합니다.

## 흔한 실수

- **SCP가 액세스를 부여할 것으로 기대.** SCP는 제한만 합니다. IAM에 허용이 없으면 아무것도 작동하지 않습니다.
- **루트에 엄격한 SCP를 먼저 연결.** Sandbox OU에서 테스트해야 합니다. 잘못된 거부는 그 아래의 모든 계정을 차단합니다.
- **SCP가 관리 계정을 건너뛴다는 점을 망각.** 관리 계정에는 워크로드를 두지 않습니다.
- **Identity Center 대신 각 계정에 IAM 사용자 생성.** 자격 증명과 감사 작업이 배로 늘어납니다.
- **Cognito와 Identity Center 혼동.** Cognito는 애플리케이션의 고객용이고, Identity Center는 직원용입니다.
- **서비스가 부족한 허용 목록 SCP.** 새 서비스가 조용히 실패하게 됩니다. 규정 준수 체계가 허용 목록을 강제하지 않는 한 거부 목록을 선호합니다.

## 시험 핵심 포인트

- 조직 전체 가드레일을 위해 OU 및 SCP가 포함된 Organizations를 권장합니다.
- 거버넌스가 적용된 랜딩 존에는 Control Tower를, 새 계정 생성에는 Account Factory를 선택합니다.
- 직원 SSO에는 IAM Identity Center를 선택하고 상황에 맞는 디렉터리 옵션(Managed AD, AD Connector, 외부 IdP)을 고릅니다.
- 유효 권한을 IAM 정책과 SCP의 교집합으로 예측합니다.
- 서브넷 같은 리소스를 복사 없이 공유하려면 RAM을 선택합니다.

## 요약

- 다중 계정은 격리를 제공합니다. Organizations는 구조, 통합 결제 및 정책을 추가합니다.
- SCP는 루트를 포함해 멤버 계정의 모든 보안 주체에 대해 권한을 제한하지만 절대 권한을 부여하지 않습니다.
- Control Tower는 예방적, 탐지적 및 사전 예방적 제어를 갖춘 랜딩 존을 구축하고 관리합니다.
- IAM Identity Center는 계정 전반에 걸쳐 권한 세트를 통한 직원 SSO를 제공합니다.
- 기존 자격 증명 시스템에 맞는 디렉터리 옵션을 선택합니다.
- RAM은 중복 없이 계정 간에 리소스를 공유합니다.
