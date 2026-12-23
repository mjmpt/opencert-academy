---
id: dva3-l-1.3e
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
- dva3-2.1
lang: ko
title: '그 밖의 데이터 저장소: S3 객체, 관계형 데이터베이스, 검색'
summary: 코드에서 Amazon S3 사용하기(사전 서명 URL, 멀티파트 업로드, 버전 관리, 수명 주기), RDS와 Aurora 연결, 검색용 OpenSearch, 접근 패턴에 따라 저장소 고르기를 다룹니다.
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/using-presigned-url.html
  title: Sharing objects with presigned URLs (Amazon S3)
  checked: 2026-12-13
  expect:
  - presigned
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html
  title: Amazon S3 multipart upload limits (Amazon S3)
  checked: 2026-12-23
  expect:
  - 48.8 TiB
  - maximum object size
- url: https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObject.html
  title: GetObject byte ranges (Amazon S3 API Reference)
  checked: 2026-12-23
  expect:
  - specified byte range
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/selecting-content-from-objects.html
  title: Querying data in place with Amazon S3 Select (Amazon S3)
  checked: 2026-12-23
  expect:
  - no longer available to new customers
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-13
  expect:
  - lifecycle
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/versioning-workflows.html
  title: Versioning workflows (Amazon S3)
  checked: 2026-12-13
  expect:
  - versioning
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
  title: Amazon RDS Proxy
  checked: 2026-12-13
  expect:
  - connection pool
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/what-is.html
  title: What is Amazon OpenSearch Service?
  checked: 2026-12-13
  expect:
  - opensearch
---

:::brief 바이너리 업로드가 관계형 DB 백업 창을 부풀렸습니다
문서 포털에서 사용자는 최대 2GB의 계약서를 업로드하고, 한 시간 동안 유효한 다운로드 링크를 공유하고, 이전 버전을 보관하고, 1년이 지난 파일은 더 저렴한 저장소로 옮기고, 문서 본문 안에서 검색할 수 있어야 합니다. 메타데이터는 관계형이어서 고객, 계약서, 청구서 사이의 조인이 필요합니다. 각 요구 사항은 서로 다른 데이터 저장소를 가리킵니다. 개발자 시험은 **접근 패턴**을 보고 저장소를 고르고, 그 저장소를 사용하는 코드를 작성할 수 있기를 기대합니다.
:::

## 데이터 형태에 맞춰 S3, 관계형 DB, 검색 저장소 선택하기

### 접근 패턴으로 저장소 고르기

| 접근 패턴 | 적합한 저장소 | 이유 |
|---|---|---|
| 어떤 규모에서든 키-값 또는 문서 조회, 한 자릿수 밀리초 | DynamoDB | 관리형이며 수평으로 확장됨 |
| 큰 파일, 이미지, 백업, 로그, 정적 사이트 | S3 | 객체 스토리지이며 내구성이 매우 높음 |
| 조인, 여러 테이블에 걸친 트랜잭션, SQL 보고서 | RDS 또는 Aurora | 관계형 엔진 |
| 전문 검색, 퍼지 매칭, 로그 분석 | OpenSearch Service | 역색인, 검색 쿼리 |
| 자주 읽는 데이터의 1밀리초 미만 읽기 | ElastiCache 또는 DAX | 인메모리 |
| 여러 인스턴스가 함께 쓰는 네트워크 파일 공유 | Amazon EFS | POSIX 파일 시스템 |

### 코드에서 Amazon S3 사용하기

S3는 **버킷**에 **객체**(데이터와 메타데이터)를 저장하며, 객체는 **키**로 주소를 지정합니다. 실제 폴더는 없고, `/`가 들어 있는 키만 있습니다. 모든 작업에 강한 읽기-쓰기 후 일관성이 적용됩니다.

- **사전 서명 URL**: 서명한 사람의 자격 증명으로 만든 서명이 들어 있는 URL입니다. AWS 자격 증명이 없는 사람도 제한된 시간 동안 객체 하나를 `GET`하거나 `PUT`할 수 있습니다. URL의 유효 기간은 설정한 만료 시간과 서명에 쓴 자격 증명의 수명 중 짧은 쪽입니다. 역할의 임시 자격 증명으로 서명했다면, 그 자격 증명이 만료되는 순간 URL도 작동을 멈춥니다. 사전 서명 URL은 브라우저가 **S3에 직접 업로드**하도록 하는 표준 방법입니다. 그러면 큰 파일이 API나 Lambda 함수(페이로드 한도가 있습니다)를 거치지 않습니다.
- **멀티파트 업로드**: 큰 객체를 여러 파트로 나누어 병렬로 업로드하고, 각 파트는 독립적으로 재시도한 뒤 완료합니다. 큰 파일에 사용하십시오(약 100MB부터 권장되며, 단일 `PUT`으로는 5GB를 넘을 때 반드시 써야 합니다). SDK의 전송 관리자가 자동으로 처리합니다(boto3의 `upload_file`, CLI의 `aws s3 cp`). 완료되지 않은 업로드는 중단하기 전까지 저장 비용이 계속 발생하므로, **미완료 멀티파트 업로드를 중단하는** 수명 주기 규칙을 추가하십시오. 멀티파트 업로드를 사용하는 객체의 최대 크기는 48.8 TiB입니다.
- **버전 관리**: 버킷에서 켜 두면, 덮어쓰거나 삭제할 때마다 이전 버전이 남습니다. 삭제하면 **삭제 마커**가 추가되며, 이전 버전은 복원할 수 있습니다. 버전 관리는 실수로 인한 삭제와 덮어쓰기를 막아 주며, 복제에도 필요합니다.
- **수명 주기 규칙**: N일 뒤 객체를 더 저렴한 스토리지 클래스(예: S3 Standard-IA, Glacier 클래스)로 자동으로 **전환**하고, **만료**시키며, 이전 버전이 된 오래된 버전을 만료시키고, 미완료 업로드를 중단합니다.
- **이벤트 알림**: S3는 이벤트(객체 생성, 삭제)를 Lambda, SQS, SNS, EventBridge로 보낼 수 있습니다. 파일이 도착하면 처리가 시작됩니다.
- **암호화**는 기본으로 켜져 있습니다(SSE-S3). SSE-KMS는 키 관리와 감사 추적을 제공합니다(보안 레슨 참고).
- **필요한 부분만 읽기**: `Range` 헤더로 객체의 일부만 읽을 수 있습니다. GetObject는 요청 한 번에 바이트 범위 하나를 읽습니다. S3 Select는 지원되는 객체 안의 레코드를 필터링하며, 기존 이용 고객이 계속 사용할 수 있습니다.

### 관계형 데이터베이스: RDS와 Aurora

Amazon RDS는 관리형 관계형 엔진(PostgreSQL, MySQL, MariaDB, Oracle, SQL Server, Db2)을 실행합니다. **Amazon Aurora**는 AWS가 만든 MySQL 및 PostgreSQL 호환 엔진입니다. 세 가용 영역에 걸친 공유 스토리지, 최대 15개의 읽기 복제본, 빠른 장애 조치를 제공합니다. 두 서비스 모두 백업, 패치, **다중 AZ** 고가용성을 제공합니다. **읽기 복제본**은 읽기를 확장합니다(복제가 비동기이므로 읽은 데이터가 약간 오래되었을 수 있습니다). 개발자가 다뤄야 할 것은 다음과 같습니다.

- **연결**: 클라이언트는 DNS 엔드포인트, 사용자, 암호(또는 IAM 데이터베이스 인증, 또는 Secrets Manager의 시크릿)를 사용합니다. 암호는 코드 밖에 두십시오.
- **연결 풀링**: Lambda 실행 환경마다 자기 연결을 열며, 동시에 실행 중인 환경이 수백 개가 되면 데이터베이스의 연결 한도가 바닥날 수 있습니다. **Amazon RDS Proxy**는 연결 풀을 유지하고, 클라이언트들을 그 풀에 다중화합니다. IAM 인증을 강제하고 장애 조치 시간을 줄이는 기능도 있습니다.
- **스키마 변경과 마이그레이션**은 애플리케이션의 시작 코드가 아니라 배포 파이프라인에 속합니다.
- **Aurora Serverless**와 **RDS Data API**를 쓰면 연결을 관리하지 않고도 HTTPS로 SQL을 실행할 수 있습니다. Lambda에서 쓰기 좋습니다.

### Amazon OpenSearch Service

Amazon OpenSearch Service는 관리형 검색 및 분석 엔진입니다(오픈 소스 OpenSearch 프로젝트). JSON 문서를 **인덱스**에 넣고, 전문 검색, 퍼지 검색, 필터, 집계 쿼리로 조회합니다. 검색창, 로그와 지표 분석, 관측성에 쓰입니다. 기본 데이터베이스로는 **적합하지 않습니다**. 원본 시스템에서 동기화되는 파생 저장소로 쓰십시오. 예를 들어 DynamoDB 스트림을 읽는 Lambda 함수가 각 변경을 인덱싱하게 합니다. 접근은 IAM 서명 요청, 세분화된 접근 제어, VPC 배치로 제한합니다.

### 데이터 수명 주기

모든 저장소에서 데이터 수명 주기를 계획하십시오. DynamoDB의 **TTL**로 항목을 만료시키고, S3의 **수명 주기** 규칙으로 객체를 전환하고 만료시키며, RDS의 **자동 백업**과 보존 기간, 스냅샷을 쓰고, OpenSearch는 인덱스 교체나 **인덱스 상태 관리**로 오래된 인덱스를 삭제합니다.

**쓰기 직후 복제본에서 읽기.** 복제 지연 때문에 오래된 데이터가 보일 수 있습니다. 자신이 쓴 값을 읽어야 한다면 쓰기 측 인스턴스에서 읽으십시오.

## 대용량 객체는 S3에, 메타데이터는 DB에 저장하기

포털의 흐름은 다음과 같습니다.

1. 브라우저가 API에 업로드 URL을 요청합니다. API는 사전 서명된 `PUT`을 반환합니다.
2. 브라우저가 2GB 파일을 S3에 직접 업로드합니다.
3. S3가 `ObjectCreated` 이벤트를 내보내고, 이 이벤트가 Lambda 함수를 시작해 텍스트를 추출하고 OpenSearch에 인덱싱하며, 메타데이터를 Aurora에 씁니다.
4. 공유 링크는 또 다른 사전 서명 URL입니다. 이번에는 한 시간 동안 유효한 `GET`입니다.

boto3로 사전 서명 URL을 만듭니다.

```python
import boto3
from botocore.config import Config

s3 = boto3.client("s3", config=Config(signature_version="s3v4"))

upload_url = s3.generate_presigned_url(
    "put_object",
    Params={"Bucket": "contracts-prod", "Key": "u42/contract-7.pdf",
            "ContentType": "application/pdf"},
    ExpiresIn=900,                      # 15 minutes
)

share_url = s3.generate_presigned_url(
    "get_object",
    Params={"Bucket": "contracts-prod", "Key": "u42/contract-7.pdf"},
    ExpiresIn=3600,                     # one hour
)
```

CLI v2로 빠르게 사전 서명된 다운로드 링크를 만들 수도 있습니다.

```bash
aws s3 presign s3://contracts-prod/u42/contract-7.pdf --expires-in 3600
```

버전 관리를 켜고, 오래된 파일을 옮기고 정리하는 수명 주기 정책을 설정합니다.

```bash
aws s3api put-bucket-versioning --bucket contracts-prod \
  --versioning-configuration Status=Enabled

aws s3api put-bucket-lifecycle-configuration --bucket contracts-prod \
  --lifecycle-configuration '{
    "Rules": [{
      "ID": "age-out",
      "Status": "Enabled",
      "Filter": {"Prefix": ""},
      "Transitions": [{"Days": 365, "StorageClass": "GLACIER"}],
      "NoncurrentVersionExpiration": {"NoncurrentDays": 90},
      "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}
    }]
  }'
```

Lambda에서 Aurora에 연결할 때는 RDS Proxy를 거치고, 코드에 암호를 하드코딩하지 말고 시크릿을 쓰십시오(시크릿 레슨 참고). 연결은 핸들러 바깥에서 만들어 재사용하고, 연결 수는 프록시가 흡수하게 하십시오.

마지막으로 검색 인덱스를 동기화된 상태로 유지하십시오. 테이블의 스트림이나 S3 이벤트에 연결된 함수가 SigV4로 서명한 요청으로 OpenSearch의 `_bulk` 또는 인덱스 API를 호출합니다. 인덱스가 사라지면 원본 시스템에서 다시 만드십시오.

:::predict API Gateway와 Lambda로 대용량 파일을 보내는 대신 S3 미리 서명된 URL을 사용하는 이유는 무엇입니까?
임시 제한 권한으로 S3에 직접 업로드하여 페이로드 크기 한도와 불필요한 컴퓨팅 비용을 피할 수 있습니다.
:::

:::warning 대용량 미디어 BLOB을 트랜잭션 테이블에 직접 저장하지 않기
- **큰 업로드를 API Gateway나 Lambda로 흘려보내기.** 페이로드 한도와 비용 때문에 실패합니다. 클라이언트에서 사전 서명 URL이나 멀티파트 업로드를 쓰십시오.
- **단기 자격 증명으로 서명한 사전 서명 URL.** 역할 세션이 끝나면 링크가 `ExpiresIn`보다 일찍 작동을 멈춥니다.
- **공유를 위해 공개 버킷 쓰기.** 사전 서명 URL이나 CloudFront 서명 URL을 쓰고, S3 퍼블릭 액세스 차단을 켜 두십시오.
- **멀티파트 업로드를 절대 중단하지 않기.** 고아 파트가 비용을 발생시킵니다. 수명 주기 규칙을 추가하십시오.
- **Lambda 함수 집합이 RDS에 직접 연결하기.** 규모가 커지면 연결이 바닥납니다. RDS Proxy를 쓰십시오.
- **OpenSearch를 기본 저장소로 쓰기.** 파생 데이터입니다. 원본은 다른 곳에 두십시오.
:::

:::exam-lens 액세스 패턴별 올바른 AWS 데이터 저장소 선택하기
- 접근 패턴을 저장소에 맞출 수 있어야 합니다. 검색에는 OpenSearch, 관계형 요구에는 Aurora나 RDS를 포함합니다.
- S3 시나리오에서 사전 서명 URL, 멀티파트 업로드, 버전 관리, 수명 주기 규칙을 올바르게 쓸 수 있어야 합니다.
- Lambda의 연결 고갈 문제의 해답으로 RDS Proxy를 알아볼 수 있어야 합니다.
- 읽기 복제본은 읽기 확장용이고, 다중 AZ는 가용성용이라는 것을 알아야 합니다.
- TTL, 수명 주기 규칙, 백업 보존 기간으로 데이터 수명 주기를 계획할 수 있어야 합니다.

핵심 요약:

- 접근 패턴으로 저장소를 고르십시오. DynamoDB, S3, RDS 또는 Aurora, OpenSearch, 인메모리 캐시가 있습니다.
- 개발자를 위한 S3 기능에는 사전 서명 URL, 멀티파트 업로드, 버전 관리, 수명 주기, 이벤트가 있습니다.
- RDS Proxy는 서버리스 클라이언트를 위해 연결을 풀링합니다. 복제본은 읽기를 확장하고, 다중 AZ는 장애 조치를 제공합니다.
- OpenSearch는 원본 시스템에서 데이터를 받아 검색하는 엔진입니다.
- 모든 저장소에는 보존과 수명 주기 계획이 필요합니다.
:::
