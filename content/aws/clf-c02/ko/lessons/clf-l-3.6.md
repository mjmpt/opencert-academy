---
id: clf-l-3.6
exam: clf-c02
lang: ko
title: "AWS 스토리지: S3 스토리지 클래스, EBS, EFS, FSx와 백업"
summary: "객체, 블록, 파일 스토리지의 차이, S3 스토리지 클래스와 수명 주기 규칙이 비용과 접근 속도를 어떻게 맞바꾸는지, 하이브리드 스토리지와 백업 옵션을 설명합니다."
---

## 시나리오

한 법률 사무소가 서버실을 없애는 중입니다. 변호사들은 스캔한 계약서를 첫 달에는 자주 열어 보고, 그 뒤에는 드물게, 1년이 지나면 거의 열어 보지 않습니다. 하지만 사무소는 계약서를 10년 동안 보관해야 합니다. 문서 관리 앱은 EC2에서 실행되며, 데이터베이스를 위한 빠른 디스크가 필요합니다. Windows 사용자들은 지금과 같은 폴더 권한을 가진 공유 드라이브를 원합니다. 회선 속도가 느린 두 지점은 최근 파일에 로컬로 접근하기를 원합니다. IT 책임자는 이런 티켓을 받습니다. "요구마다 스토리지 서비스 하나씩, 계약서를 위한 비용 계획, 이 모든 것을 포함하는 백업 계획을 마련하십시오."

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

### 계약서 수명 주기 규칙

```text
{
  "Rules": [
    {
      "ID": "contracts-10-years",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ],
      "Expiration": { "Days": 3650 }
    }
  ]
}
```

```text
aws s3api put-bucket-lifecycle-configuration --bucket contracts-prod --lifecycle-configuration file://lifecycle.json
```

새 스캔본은 변호사들이 사용하는 동안 S3 Standard에 저장됩니다. 30일이 지나면 Standard-IA로 옮겨지며, 여전히 밀리초 단위로 읽을 수 있습니다. 1년이 지나면 가장 저렴한 클래스인 Glacier Deep Archive로 옮겨지며, 복원에는 몇 시간이 걸립니다. 10년이 지나면 만료됩니다. 사무소는 1년 이상 된 계약서를 보려면 복원 요청이 필요하다고 변호사들에게 알려 줍니다.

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
