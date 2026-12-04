---
id: saa-l-1.3c
exam: saa-c03
lang: ko
title: "데이터 보호, 거버넌스 및 복구: S3 제어, Object Lock, Backup 및 규정 준수"
summary: "규정 준수 및 복구 요구 사항을 충족하기 위해 데이터 액세스, 보존, 분류, 백업 및 복제 제어를 적용합니다."
---

## 시나리오

한 지역 은행은 대출 기록을 7년 동안 변경 없이 보관하고, 관리자를 포함한 누구도 기록을 수정하지 않았음을 증명해야 합니다. 또한 실수로 업데이트한 후 지난 35일 이내의 어느 시점으로든 데이터베이스를 복원할 수 있어야 하며, 중요 데이터의 사본을 두 번째 리전에 보관해야 합니다. 은행 감사자를 위해 AWS가 자체 제어에 대해 발행하는 규정 준수 보고서도 필요합니다. 설계는 보존 규칙, 액세스 제어 및 복구를 서로 연계해야 합니다.

## 알아야 할 핵심 내용

### 데이터 분류 및 거버넌스

거버넌스는 보유한 데이터가 무엇인지 파악하는 데서 시작합니다. 데이터를 민감도(공개, 내부, 기밀, 규제 대상)에 따라 분류하고 태그로 레이블을 지정하여 정책이 태그를 따르도록 합니다. Amazon Macie는 S3에서 민감한 데이터를 찾습니다. 태그 기반 액세스 제어(ABAC)를 사용하면 IAM 정책이 보안 주체 태그와 리소스 태그를 비교할 수 있습니다. AWS Lake Formation은 데이터 레이크에 열 및 행 수준 권한을 추가합니다. AWS Organizations 태그 정책은 태그를 일관되게 유지합니다. AWS Config와 Security Hub는 버킷 및 볼륨이 암호화되어 있고 퍼블릭 상태가 아닌지 확인합니다.

### S3 데이터에 대한 액세스 제어

S3는 함께 평가되는 여러 계층을 제공합니다.

- 계정 및 버킷 수준의 **Block Public Access**는 퍼블릭 ACL 및 정책을 재정의합니다. 버킷이 반드시 퍼블릭이어야 하는 경우가 아니라면 모든 계정에 활성화합니다.
- **버킷 정책**은 교차 계정 및 조건부 액세스(`aws:SourceVpce`, `aws:PrincipalOrgID`, `aws:SecureTransport`)에 사용합니다.
- **Object Ownership**을 "버킷 소유자 강제 적용(bucket owner enforced)"으로 설정하면 ACL이 비활성화되어 정책이 유일한 액세스 제어가 됩니다.
- **액세스 포인트**는 공유 버킷에 대해 각 애플리케이션에 고유한 이름과 정책을 제공합니다.
- **미리 서명된 URL**은 단일 객체에 대해 시간 제한이 있는 액세스를 제공합니다.
- **MFA Delete**(버전 관리와 함께 사용)는 버전을 삭제하거나 버전 관리를 변경할 때 MFA를 요구합니다.

### 보존 및 불변성

**S3 Versioning**은 객체의 모든 버전을 보관하므로 덮어쓰기나 삭제를 실행 취소할 수 있습니다. 삭제는 데이터를 제거하는 대신 삭제 마커를 추가합니다. **S3 Object Lock**은 WORM(Write Once, Read Many) 보호를 제공하며 버전 관리가 활성화된 버킷에서 작동합니다. 두 가지 보존 모드가 있습니다.

| 모드 | 종료 전에 보호를 제거할 수 있는 주체 | 일반적인 용도 |
|---|---|---|
| Governance | 특별 권한(`s3:BypassGovernanceRetention`)이 있는 사용자 | 예외 처리가 가능한 내부 보존 규칙 |
| Compliance | 루트 사용자를 포함한 누구도 불가. 보존 기간을 단축할 수 없습니다. | 불변성을 요구하는 규정 |

**법적 보존(legal hold)**은 보존 기간과 별개입니다. 제거될 때까지 삭제를 방지하며 만료 날짜가 없습니다. **S3 Glacier Vault Lock**은 S3 Glacier 볼트에 대해 유사한 잠금을 제공합니다. S3 **수명 주기 규칙**은 보존 기간이 끝날 때 데이터가 삭제되도록 객체를 이동하고 만료시킵니다.

### 백업 및 복제

**AWS Backup**은 EC2 및 EBS, RDS 및 Aurora, DynamoDB, EFS, FSx, S3, DocumentDB, Neptune, Storage Gateway 등 여러 서비스에 걸친 백업 정책을 위한 중앙 서비스입니다. **백업 계획**은 일정, 기간, 수명 주기(콜드 스토리지로 전환 및 만료) 및 복사 규칙을 정의합니다. 백업은 **백업 볼트**에 저장되며 **Vault Lock**(WORM)으로 잠글 수 있고 교차 리전 및 교차 계정으로 복사할 수 있습니다. Backup은 **Backup Audit Manager**를 통해 조직 전체 정책 및 감사 프레임워크를 지원합니다.

서비스별 기본 옵션도 중요합니다.

- **RDS 자동 백업**은 보존 기간(1~35일) 내에서 특정 시점 복구를 제공하며, **수동 스냅샷**은 삭제될 때까지 유지됩니다.
- **EBS 스냅샷**은 증분 방식이며 내부적으로 S3에 저장됩니다. Amazon Data Lifecycle Manager가 이를 자동화합니다.
- **DynamoDB**는 온디맨드 백업과 지난 35일 동안의 특정 시점 복구를 제공합니다.
- **S3 Replication**: 교차 리전 복제(CRR)와 동일 리전 복제(SRR)는 새 객체를 비동기적으로 복사하며 양쪽 버킷 모두에 버전 관리가 필요합니다. 기존 객체는 Batch Replication으로 복사합니다. Replication Time Control은 대부분 객체의 복제에 15분 목표를 추가합니다.

### 규정 준수 요구 사항 충족

AWS는 책임을 공유합니다. AWS는 인프라를 인증하고, 사용자는 워크로드를 구성해야 합니다. **AWS Artifact**는 AWS 규정 준수 보고서(SOC, PCI, ISO) 및 계약을 위한 포털입니다. **AWS Audit Manager**는 사용자 자체 제어에 대한 증거를 수집합니다. **Config 적합성 팩**과 Security Hub 표준은 구성을 검사합니다. 리전 선택과 리전을 제한하는 서비스 제어 정책(SCP)은 데이터 상주 요구 사항을 충족하는 데 도움이 됩니다.

## 실무 작동 방식

은행을 위한 설계는 다음과 같습니다.

1. 생성 시점에 버전 관리와 Object Lock을 활성화하여 버킷을 생성합니다. Compliance 모드로 기본 보존 기간을 7년으로 설정합니다.
2. Block Public Access, 버킷 소유자 강제 적용 소유권 및 고객 관리형 키를 사용한 SSE-KMS를 켭니다.
3. 두 번째 리전의 버킷으로 CRR을 구성하고 해당 리전에 복제본 키를 둡니다.
4. 90일 후 객체를 S3 Glacier Flexible Retrieval로 이동하고 보존 기간이 끝난 후 현재 버전을 만료시키는 수명 주기 규칙을 추가합니다.
5. RDS 데이터베이스용 AWS Backup 계획을 생성합니다. 35일 보존 기간의 일일 백업, 다른 리전의 볼트로 복사 및 잠긴 볼트를 설정합니다.
6. 감사자를 위해 AWS Artifact에서 AWS SOC 및 PCI 보고서를 다운로드하고 Audit Manager에서 은행 자체 제어를 매핑합니다.

CLI에서 기본 보존 기간을 설정할 수 있습니다.

```bash
aws s3api put-object-lock-configuration --bucket loan-records-prod \
  --object-lock-configuration '{"ObjectLockEnabled":"Enabled","Rule":{"DefaultRetention":{"Mode":"COMPLIANCE","Years":7}}}'
```

실수로 업데이트한 항목의 특정 시점 복원은 다음과 같습니다.

```bash
aws rds restore-db-instance-to-point-in-time --source-db-instance-identifier loans-db \
  --target-db-instance-identifier loans-db-restore --restore-time 2026-11-20T09:15:00Z
```

## 흔한 실수

- **규제 기관이 불변성을 요구할 때 Governance 모드를 선택하는 실수.** 누구도 우회할 수 없는 것은 Compliance 모드입니다.
- **계획 없이 버킷이 이미 존재한 후에 Object Lock을 활성화하려는 실수.** 버전 관리가 필요하며 데이터를 로드하기 전에 계획해야 합니다.
- **복제가 삭제나 기존 객체를 자동으로 복사할 것이라고 기대하는 실수.** 기존 객체에는 Batch Replication이 필요하며 삭제 마커는 기본적으로 복제되지 않습니다.
- **백업을 동일한 계정과 리전에만 보관하는 실수.** 계정 침해나 리전 장애가 발생하면 백업도 손실됩니다. 교차 계정 및 교차 리전으로 복사하십시오.
- **Artifact와 Audit Manager를 혼동하는 실수.** Artifact는 AWS의 보고서를 제공합니다. Audit Manager는 사용자의 증거를 수집합니다.
- **ACL에 의존하는 실수.** 버킷 소유자 강제 적용으로 ACL을 비활성화하고 정책을 사용하십시오.

## 시험 핵심 포인트

- 보존 요구 사항에 따라 Object Lock 모드, 법적 보존 및 Vault Lock을 선택합니다.
- 삭제 방지를 위해 버전 관리, MFA Delete 및 복제를 결합합니다.
- 중앙 집중식 정책 기반 백업에는 AWS Backup을, 특정 시점 복구에는 네이티브 기능을 선택합니다.
- AWS 규정 준수 문서에는 Artifact를, 거버넌스에는 Macie, Config 및 Lake Formation을 사용합니다.
- 복구를 위해 교차 리전 및 교차 계정 사본을 설계합니다.

## 요약

- 데이터를 분류하고 태그를 지정한 다음 정책, Block Public Access 및 태그로 액세스를 강제합니다.
- 버전 관리는 덮어쓰기와 삭제로부터 보호합니다. Object Lock은 Governance 또는 Compliance 모드에서 WORM 보존을 제공합니다.
- AWS Backup은 백업 계획, 볼트, 교차 리전 복사 및 Vault Lock을 중앙화합니다.
- S3 복제에는 버전 관리가 필요하며 기본적으로 새 객체를 대상으로 합니다.
- RDS와 DynamoDB는 최대 35일 동안 특정 시점 복구를 제공합니다.
- Artifact는 AWS 규정 준수 보고서를 제공하고, Audit Manager는 사용자 제어에 대한 증거를 수집합니다.
