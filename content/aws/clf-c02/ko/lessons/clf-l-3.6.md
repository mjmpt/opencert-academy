---
id: clf-l-3.6
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.6]
lang: ko
title: "AWS storage: S3, EBS, file system, lifecycle, backup"
summary: "storage type, S3 class, lifecycle, versioning, retention과 backup 근거를 구분합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes (AWS documentation)"
    checked: 2026-11-24
    expect: ["S3 Standard", "S3 Intelligent-Tiering", "S3 Glacier Deep Archive", "S3 One Zone-IA"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (AWS documentation)"
    checked: 2026-11-24
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/what-is-ebs.html
    title: "What is Amazon EBS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["block storage"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes (AWS documentation)"
    checked: 2026-12-23
    expect: ["synchronously replicates", "standby replica"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
    title: "What is Amazon Elastic File System? (AWS documentation)"
    checked: 2026-11-24
    expect: ["file system"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Windows File Server"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup? (AWS documentation)"
    checked: 2026-11-24
    expect: ["centralize"]
  - url: https://docs.aws.amazon.com/filegateway/latest/files3/what-is-file-s3.html
    title: "What is Amazon S3 File Gateway? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Storage Gateway"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-versioning.html
    title: "get-bucket-versioning (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the versioning state of a bucket"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "get-bucket-lifecycle-configuration (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the lifecycle configuration information set on the bucket"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Windows 파일과 장기 보관 스토리지 계획
한 법률 사무소가 서버실을 없애고 있습니다. 변호사들은 스캔 계약서를 첫 달에는 자주 열고 이후에는 드물게 접근하지만 10년 보관해야 합니다. 문서 앱에는 EC2의 빠른 disk가 필요하고 Windows 사용자는 기존 folder permission이 유지되는 공유 drive를 원합니다. 느린 회선의 두 지점은 최근 파일을 local로 열어야 합니다. IT 책임자는 용도별 storage와 계약서 비용 및 backup 계획을 비교합니다.
:::

## 알아야 할 핵심 내용

### 세 가지 스토리지 종류

| 종류 | 데이터 저장 방식 | AWS 서비스 | 접근 방식 |
|---|---|---|---|
| **객체** | 평면 버킷에 메타데이터와 함께 저장되는 객체 전체 | **Amazon S3** | 권한이 있다면 어디서든 HTTP API로 접근 |
| **블록** | 하드 드라이브처럼 볼륨에 저장되는 고정 크기 블록 | **Amazon EBS**, 인스턴스 스토어 | EC2 인스턴스에 연결됨 |
| **파일** | 공유 파일 시스템에 있는 파일과 폴더 | **Amazon EFS**, **Amazon FSx** | NFS나 SMB로 여러 서버가 마운트 |

### Amazon S3

**Amazon Simple Storage Service(Amazon S3)**는 **버킷**에 객체를 저장합니다. 각 객체는 키(이름), 데이터, 메타데이터를 가집니다. S3는 계획해야 할 제한 없이 확장되며, 데이터를 여러 곳에 중복 저장하여 매우 높은 내구성을 갖도록 설계되어 있습니다. 백업, 데이터 레이크, 정적 웹사이트, 미디어, 애플리케이션 파일에 사용됩니다. 접근은 IAM 정책, 버킷 정책, Block Public Access 설정으로 제어합니다.

### S3 스토리지 클래스

| 클래스 | 적합한 용도 | 참고 |
|---|---|---|
| **S3 Standard** | 자주 접근하는 데이터 | 검색 요금이 없습니다 |
| **S3 Intelligent-Tiering** | 접근 패턴을 알 수 없거나 바뀌는 데이터 | 객체를 접근 계층 사이에서 자동으로 옮깁니다 |
| **S3 Standard-IA** | 드물게 접근하지만 빨리 읽어야 하는 데이터 | 저장 요금이 낮고, 검색 요금이 있습니다 |
| **S3 One Zone-IA** | 드물게 접근하며 다시 만들 수 있는 데이터 | 가용 영역 하나에만 저장됩니다 |
| **S3 Express One Zone** | 한 AZ에서 자주 쓰는 데이터를 매우 짧은 지연 시간으로 접근 | 고성능 클래스 |
| **S3 Glacier Instant Retrieval** | 분기에 한 번 정도 읽히며 밀리초 단위 접근이 필요한 아카이브 데이터 | 아카이브 요금, 즉시 접근 |
| **S3 Glacier Flexible Retrieval** | 드물게 읽히며 몇 분에서 몇 시간의 대기가 허용되는 아카이브 | 낮은 비용 |
| **S3 Glacier Deep Archive** | 1년에 한두 번 읽히며 몇 시간의 대기가 허용되는 장기 보관 | 가장 낮은 비용 |

### S3 수명 주기

**S3 수명 주기** 규칙은 객체가 오래되면 더 저렴한 클래스로 옮기고(**전환 작업**), 더 이상 필요 없으면 삭제합니다(**만료 작업**). 규칙은 버킷 전체, 접두사, 태그가 붙은 객체에 적용할 수 있습니다. 누구도 파일을 손으로 옮기지 않아도 계약서 계획이 이렇게 동작합니다.

### Amazon EBS와 인스턴스 스토어

**Amazon Elastic Block Store(Amazon EBS)**는 EC2 인스턴스에 블록 스토리지 볼륨을 제공합니다. Single-AZ 볼륨은 같은 가용 영역의 EC2 인스턴스에 연결합니다. EBS Multi-AZ는 지원되는 gp3 및 io2 볼륨을 동일한 리전의 두 번째 가용 영역에 동기 복제합니다. 대기 복제본은 장애 조치 후 읽기와 쓰기를 처리할 수 있습니다. 인스턴스를 중지해도 데이터는 유지됩니다. **스냅샷**은 AWS가 저장하는 볼륨의 특정 시점 백업이며, 다른 리전으로 복사할 수 있습니다. 볼륨 유형은 범용 SSD에서 까다로운 데이터베이스용 프로비저닝 IOPS SSD까지 성능과 가격이 다릅니다.

**인스턴스 스토어**는 호스트에 물리적으로 연결된 임시 디스크입니다. 인스턴스를 중지하거나 종료하면 데이터가 사라집니다. 캐시와 임시 데이터에만 사용하십시오.

### 파일 스토리지: Amazon EFS와 Amazon FSx

- **Amazon EFS**는 NFS를 통해 Linux 워크로드에 쓰는 서버리스 탄력 파일 시스템입니다. 여러 가용 영역의 많은 인스턴스가 동시에 마운트할 수 있으며, 크기가 자동으로 늘고 줄어듭니다.
- **Amazon FSx**는 널리 쓰이는 파일 시스템을 기반으로 한 완전 관리형 파일 시스템을 제공합니다. **FSx for Windows File Server**(SMB, Active Directory 통합, Windows 권한), **FSx for Lustre**(고성능 컴퓨팅), **FSx for NetApp ONTAP**, **FSx for OpenZFS**가 있습니다.

### 하이브리드 스토리지: AWS Storage Gateway

**AWS Storage Gateway**는 온프레미스 애플리케이션이 클라우드 스토리지에 접근하게 합니다. **Amazon S3 File Gateway**는 S3 버킷을 사무실에 NFS나 SMB 파일 공유로 보여 주며, 최근 파일을 위한 로컬 캐시를 둡니다. 다른 게이트웨이 유형은 볼륨과 가상 테이프 백업을 제공합니다.

### 백업: AWS Backup

**AWS Backup**은 EBS, EFS, FSx, RDS, DynamoDB, S3 같은 서비스의 백업을 중앙에서 관리하고 자동화합니다. **백업 계획**은 일정, 보존 기간, 복사 규칙을 정하며, 리소스는 태그로 할당합니다. 백업 볼트는 복구 지점을 보관하며, 이를 다른 리전이나 계정으로 복사할 수 있습니다.

## bucket을 변경하지 않고 storage 설정 읽기

```oca-lab
{
  "id": "clf-l-3-6-s3-retention-readonly-terminal",
  "type": "terminal",
  "title": "versioning과 lifecycle 설정 확인",
  "prompt": "교육용 archive bucket의 versioning 상태를 확인한 뒤 lifecycle transition을 조회합니다. 쓰기, 삭제, bucket 설정 변경은 하지 않습니다.",
  "trademark": "Illustrative local AWS CLI fixture based on AWS CLI documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "AWS CloudShell 읽기 전용 storage 확인",
  "envBadge": "로컬 모의 데이터",
  "welcome": "교육용 archive 예시입니다. bucket은 oca-training-archive-example입니다. AWS 요청을 보내거나 bucket 상태를 변경하지 않습니다.",
  "helpText": "1단계는 versioning, 2단계는 lifecycle rule을 조회합니다. transition rule은 backup/restore 성공 증거가 아닙니다.",
  "tasks": [
    {
      "id": "read-versioning-state",
      "prompt": "1단계: 지정된 교육용 bucket의 versioning Status를 조회합니다.",
      "hint": "aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '{Status:Status}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '\\{Status:Status\\}' --region eu-west-1 --output json$"
      ],
      "output": "{\n  \"Status\": \"Enabled\"\n}",
      "success": "모의 응답에서 versioning이 활성화되어 있습니다. overwrite 후 이전 object version을 보존할 수 있지만 restore 시험이나 별도 backup 존재를 증명하지는 않습니다.",
      "diagnostics": [
        {
          "match": "^aws s3api put-bucket-versioning",
          "why": "이 작업은 읽기 전용 확인입니다. bucket versioning 설정을 변경하지 마세요."
        },
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "안내에 나온 교육용 bucket, status 조회 표현식, Region을 그대로 사용하세요."
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "첫 단계는 versioning 확인입니다. lifecycle rule보다 먼저 상태를 읽으세요."
        }
      ]
    },
    {
      "id": "read-lifecycle-rule",
      "prompt": "2단계: versioning 확인 후 같은 bucket의 lifecycle rule ID, state, prefix, transition을 조회합니다.",
      "hint": "aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules[].{Id:ID,State:Status,Prefix:Filter.Prefix,Transitions:Transitions}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules\\[\\]\\.\\{Id:ID,State:Status,Prefix:Filter\\.Prefix,Transitions:Transitions\\}' --region eu-west-1 --output json$"
      ],
      "output": "[\n  {\n    \"Id\": \"archive-compliance-logs\",\n    \"State\": \"Enabled\",\n    \"Prefix\": \"logs/\",\n    \"Transitions\": [\n      {\n        \"Days\": 90,\n        \"StorageClass\": \"GLACIER\"\n      }\n    ]\n  }\n]",
      "success": "모의 rule은 logs/ prefix의 object를 90일 후 transition합니다. 변경 전 prefix와 기간이 승인된 보존 정책과 맞는지 확인하세요.",
      "diagnostics": [
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "versioning 조회는 완료되었습니다. 같은 교육용 bucket의 lifecycle을 조회하세요."
        },
        {
          "match": "^aws s3api put-bucket-lifecycle-configuration",
          "why": "이 실습은 설정 변경이 아니라 확인입니다. get operation으로 현재 rule을 읽으세요."
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "rule을 작업 요청과 대조하도록 bucket, prefix projection, output format을 그대로 유지하세요."
        }
      ]
    }
  ]
}
```

이 교육용 rule은 logs/ prefix object를 생성 후 90일에 GLACIER로 이동합니다. 객체 나이는 생성 후 경과 시간이며, 법적 retention 종료 시점이나 보존 잠금 기간과 같지 않습니다. 90일 transition은 10년 계약 보존을 충족하지 않습니다. [S3 Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html)은 version에 적용되는 WORM 보존 기능이므로 법무 담당과 retention mode/기간을 확인합니다. Lifecycle transition은 backup/restore 완료 증거가 아니며 복구 검증은 격리 위치에서 별도 수행합니다.

## 실무 작동 방식

IT 책임자는 스토리지 계획을 작성합니다.

```text
요구                          서비스                          설정
스캔한 계약서                 Amazon S3 bucket contracts-prod 아래 수명 주기 규칙
앱의 데이터베이스 디스크      Amazon EBS gp3 볼륨            암호화, 일일 스냅샷
Windows 공유 드라이브         FSx for Windows File Server     사무소의 AD에 가입,
                                                              Multi-AZ 배포
지점 사무실                   Amazon S3 File Gateway          SMB 공유, 로컬 캐시
백업                          AWS Backup                      태그별 계획 backup=daily
```

### 계약서의 스토리지 클래스 전환

```json
{
  "Rules": [
    {
      "ID": "contracts-storage-tiers",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ]
    }
  ]
}
```

```bash
aws s3api get-bucket-versioning \
  --bucket oca-training-archive-example \
  --query '{Status:Status}' \
  --region eu-west-1 \
  --output json
```

위 명령은 예제 버킷의 버전 관리 상태를 읽습니다. 수명 주기 예제는 스캔본을 30일 후 Standard-IA로, 365일 후 S3 Glacier Deep Archive로 전환합니다. Deep Archive의 객체를 읽으려면 복원을 요청해야 합니다. 수명 주기의 객체 나이는 생성 시각을 기준으로 계산합니다. 계약 체결이나 종료를 기준으로 하는 보존 기간은 기록 관리 담당자가 확인해야 합니다. 삭제 방지가 필요하면 [S3 Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html)의 버전별 보존 기한이나 법적 보존 기능을 검토합니다.

### 백업 계획

AWS Backup 계획은 매일 01:00에 실행되며, 일일 백업을 35일 동안, 월간 백업을 7년 동안 보관합니다. 월간 복구 지점은 두 번째 리전으로 복사합니다. 모든 EBS 볼륨과 FSx 파일 시스템에는 `backup=daily` 태그가 붙어 있으므로, 새 리소스도 자동으로 포함됩니다.

## 흔한 실수

- **보관해야 할 데이터를 인스턴스 스토어에 두는 것.** 인스턴스를 중지하면 데이터가 사라집니다.
- **EBS 볼륨이 여러 인스턴스나 다른 AZ에 연결될 것이라고 기대하는 것.** 공유 파일에는 EFS나 FSx를 쓰고, 볼륨을 옮기려면 스냅샷을 쓰십시오.
- **Windows 파일 공유에 EFS를 고르는 것.** EFS는 Linux용 NFS입니다. Windows SMB 공유에는 FSx for Windows File Server를 사용합니다.
- **몇 분 안에 필요한 데이터를 Deep Archive로 보관하는 것.** 복원에는 몇 시간이 걸립니다. Glacier Instant Retrieval이나 Standard-IA를 사용하십시오.
- **중요한 데이터의 유일한 사본을 One Zone-IA에 두는 것.** 이 클래스는 한 AZ에만 저장됩니다. 다시 만들 수 있는 데이터에만 사용하십시오.

## 시험 핵심 포인트

- 객체, 블록, 파일 스토리지를 구분하고 각각을 S3, EBS, EFS 또는 FSx와 연결합니다.
- 접근 빈도와 검색 시간을 기준으로 S3 스토리지 클래스를 고릅니다.
- S3 수명 주기 규칙이 객체를 어떻게 옮기고 만료시키는지 설명합니다.
- 인스턴스 스토어는 임시이며, EBS는 인스턴스와 별개로 데이터를 유지한다는 점을 압니다.
- 하이브리드 접근을 위한 Storage Gateway와 중앙 백업 관리를 위한 AWS Backup을 알아봅니다.

## 요약

- S3는 버킷에 있는 객체 스토리지이고, EBS는 한 인스턴스를 위한 블록 스토리지이며, EFS와 FSx는 공유 파일 시스템입니다.
- S3 클래스는 자주 접근하는 데이터를 위한 Standard부터 가장 낮은 비용의 Glacier Deep Archive까지 있습니다.
- 수명 주기 규칙은 객체의 나이, 접두사, 태그에 따라 자동으로 전환하고 만료시킵니다.
- FSx for Windows File Server는 Windows 권한을 가진 SMB 공유를 제공하고, EFS는 NFS로 Linux를 지원합니다.
- Storage Gateway는 온프레미스 사이트를 클라우드 스토리지에 연결하고, AWS Backup은 백업 계획을 중앙에서 관리합니다.

:::predict 확인 전 예측: Windows EC2 15대가 SMB와 Active Directory permission을 사용해 동시에 mount할 공유 파일 시스템이 필요합니다. 접근 패턴을 예측할 수 없는 S3 데이터의 storage class도 골라야 합니다. 정확한 두 AWS service는 무엇인가요?
Amazon FSx for Windows File Server는 AD 연동 SMB file share를 제공합니다. Amazon S3 Intelligent-Tiering은 접근 패턴 변화에 따라 object를 access tier 사이에서 자동 이동합니다.
:::
:::warning AWS storage 시험 함정
- EC2 Instance Store는 instance가 중지 또는 종료되면 사라지는 ephemeral storage입니다. 영속 block disk에는 Amazon EBS를 사용합니다.
- EFS는 Linux용 NFS입니다. Windows SMB/AD 공유에는 Amazon FSx for Windows File Server를 사용합니다.
- S3 One Zone-IA는 한 AZ에 있습니다. 다시 만들 수 있는 데이터에만 검토하세요.
- Glacier Deep Archive 복구에는 시간이 걸립니다. archive object를 즉시 읽어야 하면 Glacier Instant Retrieval을 검토합니다.
:::
:::exam-lens CLF-C02 Domain 3 (clf-3.6) 확인 항목
S3는 object, EBS는 persistent block, EC2 Instance Store는 temporary storage입니다. Intelligent-Tiering은 불확실한 access, One Zone-IA는 재생성 가능한 데이터, Glacier Instant/Flexible/Deep Archive는 필요한 복구 시간과 비용에 맞춥니다. S3 Lifecycle은 transition/expiration, Storage Gateway는 hybrid cache, AWS Backup은 중앙화된 backup plan에 사용됩니다.
:::
