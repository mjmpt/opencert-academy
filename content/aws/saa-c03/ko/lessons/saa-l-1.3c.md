---
id: saa-l-1.3c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: ko
title: "데이터 보호, 거버넌스 및 복구: S3 제어, Object Lock, Backup 및 규정 준수"
summary: "규정 준수와 복구 요구 사항을 충족하기 위해 데이터 액세스, 보존, 분류, 백업 및 복제 제어를 적용합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
    title: "Locking objects with Object Lock"
    checked: 2026-12-23
    expect: ["object lock", "compliance mode"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/Versioning.html
    title: "Retaining multiple versions of objects with S3 Versioning"
    checked: 2026-12-23
    expect: ["versioning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
    title: "Replicating objects within and across Regions"
    checked: 2026-12-23
    expect: ["replication"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup?"
    checked: 2026-12-23
    expect: ["backup plan", "vault"]
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact?"
    checked: 2026-12-23
    expect: ["compliance"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-object-lock-configuration.html
    title: "Get the Object Lock configuration with AWS CLI"
    checked: 2026-12-23
    expect: ["get-object-lock-configuration", "defaultretention"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock-configure.html
    title: "Configuring S3 Object Lock"
    checked: 2026-12-23
    expect: ["existing s3 bucket", "object lock"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/point-in-time-recovery.html
    title: "Continuous backups and point-in-time recovery"
    checked: 2026-12-23
    expect: ["snapshot backups", "point-in-time recovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## 시나리오

한 지역 은행은 대출 기록을 7년간 변경 없이 보관하고, 관리자를 포함해 아무도 변경하지 않았음을 증명하며, 잘못된 업데이트 후 지난 35일 내 어느 시점으로든 데이터베이스를 복원하고, 중요 데이터의 사본을 두 번째 리전에 보관해야 합니다. 감사자를 위해 AWS가 자체 제어에 대해 발행하는 규정 준수 보고서도 필요합니다. 설계는 보존 규칙, 액세스 제어 및 복구를 연결해야 합니다.

## 알아야 할 내용

### 데이터 분류 및 거버넌스

거버넌스는 어떤 데이터를 보유하고 있는지 아는 것에서 시작합니다. 민감도(공개, 내부, 기밀, 규제)에 따라 데이터를 분류하고 정책이 태그를 따라가도록 태그로 레이블을 지정하십시오. Amazon Macie는 S3의 민감 데이터를 찾습니다. 태그 기반 액세스 제어(ABAC)를 사용하면 IAM 정책이 보안 주체 태그와 리소스 태그를 비교할 수 있습니다. AWS Lake Formation은 데이터 레이크에 열 및 행 수준 권한을 추가합니다. AWS Organizations 태그 정책은 태그 일관성을 유지하고, AWS Config와 Security Hub는 버킷과 볼륨이 암호화되어 있고 비공개인지 점검합니다.

### S3 데이터 액세스 제어

S3는 함께 평가되는 여러 계층을 제공합니다.

- 계정 및 버킷 수준의 **Block Public Access**는 공개 ACL과 정책을 재정의합니다. 버킷이 공개되어야 하는 경우가 아니면 모든 계정에서 활성화하십시오.
- 교차 계정 및 조건부 액세스용 **버킷 정책**(`aws:SourceVpce`, `aws:PrincipalOrgID`, `aws:SecureTransport`).
- "bucket owner enforced"로 설정된 **Object Ownership**은 ACL을 비활성화해 정책만 유일한 액세스 제어 수단으로 만듭니다.
- 공유 버킷에서 각 애플리케이션에 고유 이름과 정책을 부여하는 **Access points**.
- 단일 객체에 기간 한정 액세스를 제공하는 **사전 서명 URL**.
- 버전 삭제 또는 버전 관리 변경 시 MFA를 요구하는 **MFA Delete**(버전 관리와 함께 사용).

### 보존 및 불변성

**S3 Versioning**은 객체의 모든 버전을 보관하므로 덮어쓰기나 삭제를 되돌릴 수 있습니다. 삭제는 데이터를 없애는 대신 삭제 마커를 추가합니다. **S3 Object Lock**은 버전 관리 버킷에서 WORM(write once, read many) 보호를 제공하며 두 가지 보존 모드를 가집니다.

| 모드 | 종료 전 보호를 해제할 수 있는 대상 | 일반적 사용 |
|---|---|---|
| Governance | 특별 권한(`s3:BypassGovernanceRetention`)을 가진 사용자 | 예외 경로가 있는 내부 보존 규칙 |
| Compliance | 루트 사용자를 포함해 누구도 불가. 보존 기간 단축 불가. | 불변성을 요구하는 규정 |

**법적 보존(legal hold)**은 보존 기간과 별개입니다. 해제될 때까지 삭제를 방지하며 만료일이 없습니다. **S3 Glacier Vault Lock**은 S3 Glacier 볼트에 유사한 잠금을 제공합니다. S3 **수명 주기 규칙**은 객체를 전환하고 적격 버전을 만료시킬 수 있습니다. 현재 버전 만료는 삭제 마커를 생성할 수 있습니다. 보호된 버전은 보존 기간과 법적 보존이 삭제를 허용할 때까지 버전 ID로 복구 가능합니다.

### 백업 및 복제

**AWS Backup**은 EC2와 EBS, RDS와 Aurora, DynamoDB, EFS, FSx, S3, DocumentDB, Neptune, Storage Gateway 등 여러 서비스의 중앙 백업 정책 서비스입니다. **백업 계획**은 일정, 창, 수명 주기(콜드 스토리지 전환 및 만료) 및 복사 규칙을 정의합니다. 백업은 **백업 볼트**에 저장되며 **Vault Lock**(WORM)으로 잠그고 교차 리전 및 교차 계정으로 복사할 수 있습니다. **Backup Audit Manager**를 통해 조직 전체 정책과 감사 프레임워크를 지원합니다.

서비스 기본 옵션도 중요합니다.

- **RDS 자동 백업**은 보존 기간(1~35일) 내 특정 시점 복구를 제공하며 **수동 스냅샷**은 삭제 전까지 유지됩니다.
- **EBS 스냅샷**은 증분 방식으로 S3에 저장되며 Amazon Data Lifecycle Manager로 자동화합니다.
- **DynamoDB**는 온디맨드 백업과 1~35일 구성 가능 창에서의 특정 시점 복구를 제공합니다.
- **S3 복제**: CRR(Cross-Region Replication)과 SRR(Same-Region Replication)은 새 객체를 비동기로 복사하며 두 버킷 모두 버전 관리가 필요합니다. 기존 객체는 Batch Replication으로 복사합니다. Replication Time Control은 대부분 객체의 15분 복제 목표를 추가합니다.

### 규정 준수 요구 사항 충족

AWS는 공동 책임 모델을 따릅니다. AWS가 인프라를 인증하고 고객은 워크로드를 구성해야 합니다. **AWS Artifact**는 AWS 규정 준수 보고서(SOC, PCI, ISO) 및 계약 포털입니다. **AWS Audit Manager**는 자체 제어에 대한 증적을 수집합니다. **Config 적합성 팩**과 Security Hub 표준은 구성을 점검합니다. 리전 선택과 리전을 제한하는 SCP는 데이터 상주 요구 사항에 도움이 됩니다.

## 실제 작동 방식

은행용 설계:

1. 새 범용 버킷에서 버전 관리와 Object Lock을 활성화하거나 기존 버킷용 문서 절차를 평가합니다. Compliance 모드로 기본 보존 기간을 7년으로 설정합니다.
2. Block Public Access, bucket-owner-enforced 소유권 및 고객 관리형 키를 사용한 SSE-KMS를 활성화합니다.
3. 두 번째 리전의 버킷으로 CRR을 구성하고 해당 리전에 복제 키를 둡니다.
4. 90일 후 수명 주기 전환을 구성하고 비최신 버전 만료를 별도로 정의합니다. 보존된 버전과 법적 보존이 수명 주기 정책에서도 유지되는지 확인합니다.
5. 지원되는 원본 데이터베이스에 35일 보존의 연속 백업을 사용합니다. 일일 스냅샷 백업 규칙을 추가해 복구 리전의 잠긴 볼트로 복사합니다. 사본은 개별 복구 지점으로 취급합니다.
6. 감사자를 위해 AWS Artifact에서 AWS SOC 및 PCI 보고서를 다운로드하고 Audit Manager에서 은행 자체 제어를 매핑합니다.

AWS CLI `get-object-lock-configuration` 예제에서 조정되었습니다. Object Lock이 이미 활성화된 버전 관리 범용 학습 버킷을 사용하고 실제 계정 ID를 지정하십시오. 이 명령은 보존 기간을 바꾸거나 개별 객체에 접근하지 않고 버킷 기본값만 표시합니다.

```bash
aws s3api get-object-lock-configuration \
  --bucket amzn-s3-demo-bucket \
  --expected-bucket-owner 111122223333 \
  --query 'ObjectLockConfiguration.{Enabled:ObjectLockEnabled,Mode:Rule.DefaultRetention.Mode,Years:Rule.DefaultRetention.Years}' \
  --output json
```

은행 구성에서는 `Enabled`, `COMPLIANCE`, `7`을 기대합니다. 기본 필드가 누락되면 검토자가 버킷 규칙을 조사해야 합니다. 명시적 버전 수준 설정이 우선할 수 있으므로 개별 객체 버전도 별도로 확인하십시오. 규정 확인, 단기 데이터 테스트 및 전체 보존 기간 동안 복제본 암호화 키를 제어하는 담당자 확인이 끝난 뒤에만 적용 변경을 승인하십시오.

복구 리허설에서는 선택한 타임스탬프, 실제 완료 시간 및 처음 확인된 정상 트랜잭션을 기록하십시오. 복사된 스냅샷이 01:00이고 잘못된 업데이트가 14:00에 발생했다면 원본을 사용할 수 있을 때 원본 연속 백업으로 14:00 이전의 유효 시점으로 복원합니다. 원본 리전을 사용할 수 없으면 01:00 사본은 다른 복구 지점을 가집니다. 두 복구 경로를 모두 테스트하고 측정 결과를 각각 기록하십시오.

## 흔한 실수

- **규제 기관이 불변성을 요구할 때 Governance 모드 선택.** 누구도 우회할 수 없는 모드는 Compliance입니다.
- **계획 없이 버킷 생성 후 Object Lock 활성화.** 버전 관리가 필요하므로 데이터를 올리기 전에 계획해야 합니다.
- **복제가 삭제나 기존 객체를 자동으로 복사한다고 기대.** 기존 객체는 Batch Replication이 필요하며 삭제 마커는 기본적으로 복제되지 않습니다.
- **같은 계정과 리전에만 백업 보관.** 계정 침해나 리전 장애 시 백업도 함께 사라집니다. 교차 계정·교차 리전으로 복사하십시오.
- **Artifact와 Audit Manager 혼동.** Artifact는 AWS 보고서를 제공하고, Audit Manager는 자체 증적을 수집합니다.
- **ACL 의존.** bucket owner enforced로 비활성화하고 정책을 사용하십시오.

## 시험 핵심

- 보존 요구 사항에 따라 Object Lock 모드, 법적 보존 및 Vault Lock을 선택하십시오.
- 삭제 방지를 위해 버전 관리, MFA Delete 및 복제를 결합하십시오.
- 중앙 정책 기반 백업에는 AWS Backup을, 특정 시점 복구에는 기본 기능을 선택하십시오.
- AWS 규정 준수 문서에는 Artifact를, 거버넌스에는 Macie, Config 및 Lake Formation을 사용하십시오.
- 복구용 교차 리전 및 교차 계정 사본을 설계하십시오.

## 요약

- 데이터를 분류하고 태그 지정한 뒤 정책, Block Public Access 및 태그로 액세스를 강제합니다.
- 버전 관리는 덮어쓰기와 삭제를 방지하고 Object Lock은 Governance 또는 Compliance 모드로 WORM 보존을 제공합니다.
- AWS Backup은 백업 계획, 볼트, 교차 리전 복사 및 Vault Lock을 중앙화합니다.
- S3 복제는 버전 관리가 필요하며 기본적으로 새 객체를 대상으로 합니다.
- RDS와 DynamoDB는 최대 35일의 특정 시점 복구를 제공합니다.
- Artifact는 AWS 규정 준수 보고서를 제공하고 Audit Manager는 자체 제어 증적을 수집합니다.
