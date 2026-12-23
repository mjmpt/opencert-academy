---
id: saa-l-1.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: ko
title: "저장 데이터 암호화: AWS KMS, 키 정책 및 스토리지 암호화"
summary: "AWS 관리형 암호화 구성을 선택하고 애플리케이션 및 키 권한을 확인하며 데이터 복구를 리허설합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
    title: "Key policies in AWS KMS"
    checked: 2026-12-23
    expect: ["key policy", "iam policies", "grants"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["key material", "logical resource"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring S3 default encryption"
    checked: 2026-12-23
    expect: ["existing objects", "sse-kms"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingKMSEncryption.html
    title: "Using server-side encryption with AWS KMS keys in Amazon S3"
    checked: 2026-12-23
    expect: ["kms:generatedatakey", "kms:decrypt", "same region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html
    title: "AWS CLI reference: get-bucket-encryption"
    checked: 2026-12-23
    expect: ["bucketkeyenabled", "kmsmasterkeyid"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-encryption.html
    title: "Amazon EBS encryption"
    checked: 2026-12-23
    expect: ["snapshot", "aws kms"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Overview.Encryption.html
    title: "Encrypting Amazon RDS resources"
    checked: 2026-12-23
    expect: ["snapshot", "kms key"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 팀이 버킷은 보지만 학습 보고서를 열지 못합니다
한 재무 팀이 수신 보고서 객체의 기본 암호화를 승인된 고객 관리형 KMS 키로 변경했습니다. 읽기 전용 조정 작업은 여전히 객체 이름을 나열할 수 있지만 새 보고서를 열 때는 액세스 오류가 발생합니다. 지난주 객체는 여전히 열립니다. 티켓에는 새 객체와 기존 객체가 사용하는 암호화 증적, 작업 권한 및 복구 계정에서 사본을 복원할 수 있는지에 대한 확인이 필요합니다.
:::

## 팀이 제어해야 할 대상을 정의하십시오

서버 측 암호화에서는 AWS 스토리지 서비스가 일반 서비스 작업의 일부로 데이터를 암호화하고 복호화합니다. Amazon S3는 다른 지원 구성이 적용되지 않는 한 기본적으로 S3 관리형 키를 사용한 서버 측 암호화로 새 업로드를 암호화합니다. 특정 KMS 키를 사용할 수 있는 대상과 로깅되는 사용량을 제어해야 하는 요구 사항이라면 고객 관리형 키를 사용하는 SSE-KMS 구성을 고려하십시오. 업로드 전에 애플리케이션이 직접 암호화해야 한다면 이는 별도의 클라이언트 측 설계이며 애플리케이션이 키 관리와 복구 책임을 져야 합니다. 정책 요구 사항과 운영 워크플로에 맞는 지원 스토리지 구성을 선택하십시오.

KMS 키 정책은 KMS 키를 관리하고 사용할 수 있는 대상을 제어하는 기본 수단입니다. 키 정책이 IAM 정책 사용을 허용하면 IAM 정책도 액세스를 제공할 수 있습니다. AWS 서비스는 지원되는 작업에 KMS 그랜트(grants)를 사용할 수 있습니다. 키 관리자, 스토리지 관리자 및 애플리케이션 자격 증명의 책임을 서로 다르게 설계하십시오. 리더에게는 워크플로에 필요한 리소스와 작업만 필요합니다. 키 수명 주기에 대한 광범위한 제어 권한은 필요하지 않습니다. 승인된 키 ARN과 리전, 그리고 사용할 수 있어야 하는 복구 계정 또는 역할을 기록하십시오.

| 스토리지 작업 | 확인할 구성 | 증적 |
|---|---|---|
| SSE-KMS로 새 S3 보고서 수신 | 버킷 기본값 및 요청 암호화 설정 | 합성 신규 업로드의 실제 암호화 메타데이터 |
| SSE-KMS 객체 읽기 | S3 객체 액세스 및 사용된 키의 KMS 복호화 권한 | 승인된 클라이언트가 객체를 성공적으로 염 |
| 암호화된 EBS 스냅샷 생성 및 볼륨 복구 | 볼륨 및 스냅샷 키 설정, 의도한 복구 권한 | 승인된 환경에서 테스트 볼륨 복원 및 마운트 |
| 암호화된 RDS 백업 복구 | 스냅샷 암호화 및 지원 대상 계정·리전 워크플로 | 합성 레코드로 검증된 복원 데이터베이스 |

## 스토리지 권한과 키 권한을 별도로 조사하십시오

S3 객체 나열과 조회는 서로 다른 작업입니다. 자격 증명이 이름을 나열할 권한이 있어도 객체 읽기에는 실패할 수 있습니다. SSE-KMS 객체는 정확한 객체 ARN과 키 ARN을 확인하십시오. 다운로드에는 객체 조회 권한과 해당 키의 `kms:Decrypt` 권한이 필요합니다. SSE-KMS로 업로드하려면 `kms:GenerateDataKey`가 필요합니다. 멀티파트 SSE-KMS 업로드에는 문서화된 데이터 키와 복호화 요구 사항이 모두 적용됩니다. 어떤 보안 주체가 요청을 보내는지 확인하고 해당 정책과 KMS 키 정책을 점검하십시오. 실제 워크플로에 필요한 좁은 권한부터 시작하십시오.

Amazon S3는 버킷과 같은 리전의 KMS 키를 사용합니다. 기본 키를 지정하는 구성은 기존 객체를 이미 암호화한 키를 바꾸지 않습니다. 팀이 일부만 복사하거나 재암호화했다면 같은 버킷 안의 두 문서가 서로 다른 키나 암호화 메타데이터를 가질 수 있습니다. 변경 전 알려진 객체와 새 합성 업로드를 비교하십시오. 복구 팀이 오래된 객체도 필요로 한다면 해당 암호화 구성과 키도 액세스 검토에 포함하십시오.

## 벤더 예제로 암호화 설정을 점검하십시오

[AWS CLI get-bucket-encryption 예제](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html#examples)는 버킷의 서버 측 암호화 구성을 읽습니다. 이 조정 예제는 암호화 설정과 버킷 키 플래그만 출력합니다. 예시 버킷과 리전을 샌드박스 값으로 교체하십시오. 테스트 호출자는 암호화 구성을 읽을 권한이 있어야 합니다.

```bash
aws s3api get-bucket-encryption --region eu-west-1 \
  --bucket finance-reports-training \
  --query 'ServerSideEncryptionConfiguration.Rules[].{Algorithm:ApplyServerSideEncryptionByDefault.SSEAlgorithm,Key:ApplyServerSideEncryptionByDefault.KMSMasterKeyID,BucketKey:BucketKeyEnabled}' \
  --output json
```

아래 시뮬레이션 출력은 SSE-KMS 버킷 기본값을 보여 줍니다. ARN은 예시 KMS 키를 식별하며 비밀 키 자료는 없습니다. S3 객체 메타데이터는 별도의 점검입니다. 테스트 객체에는 승인된 S3 객체 메타데이터 작업이나 객체 속성 보기를 사용해 해당 저장 객체가 사용한 암호화와 키를 확인하십시오.

```json
[
  {
    "Algorithm": "aws:kms",
    "Key": "arn:aws:kms:eu-west-1:111122223333:key/11111111-2222-4333-8444-555555555555",
    "BucketKey": true
  }
]
```

전송 과정에서 기존 데이터를 재암호화해야 한다면 지원되는 복사 또는 재암호화 워크플로를 사용하고 변경 전에 객체 버전, 크기, 메타데이터 및 보존 기간을 평가하십시오. 새 버전을 확인하고 복구 또는 보존 정책이 요구하는 버전을 보존하십시오. 합성 객체와 의도한 리더 역할로 테스트를 반복하십시오. 저장된 테스트 데이터를 누가 읽을 수 있는지에 대한 검증과 암호화 구성 검증을 분리하십시오.

## 복구 및 교체 경로를 입증하십시오

키 교체는 논리 키를 유지하면서 지원되는 KMS 키의 키 자료를 변경합니다. AWS KMS는 이전 버전 키로 암호화된 데이터를 복호화하는 데 필요한 키 자료를 보관합니다. 별칭을 다른 키로 바꾸는 것은 별개의 작업입니다. 이전 키와 이미 연결된 오래된 객체는 계속 그 키가 필요합니다. 제거하거나 정책을 변경하기 전에 보존된 객체나 스냅샷이 여전히 어떤 키 ID를 필요로 하는지 기록하십시오. 오래된 키를 더 이상 사용할 수 없으면 백업이 존재하더라도 승인된 복구 역할로 읽을 수 없게 됩니다.

교차 계정 복원에서는 스토리지 서비스가 원본 스냅샷이나 객체를 공유, 복사 또는 대상 키로 재암호화해야 하는지와 수신 측에 두 키 모두 어떤 권한이 필요한지 확인하십시오. 특정 스토리지 서비스와 키 유형에 맞는 벤더 절차를 사용하십시오. 복구 팀은 의도한 단기 세션으로 격리된 합성 샘플을 복원해 액세스를 입증해야 합니다. 다른 역할은 허용 범위 밖에 남아 있는 상태에서 테스트 볼륨을 마운트하거나 예상 행을 조회할 수 있는지 확인하십시오. 애플리케이션 시간 초과와 복구 타임스탬프를 결과와 함께 보존하십시오.

:::exam-lens 스토리지 및 키 정책 전반에서 필요한 데이터를 추적하십시오
각 저장 객체에 어떤 키가 적용되는지, 누가 사용할 수 있는지, 어떤 지원 복구 절차가 적용되는지 확인하십시오. 버킷 기본값은 문서화된 규칙에 따라 새 작업에 적용됩니다. 교체와 선택 키 변경은 기존 암호문에 서로 다른 영향을 줍니다.
:::

## 대상 사본의 암호화를 확인하십시오

복구 리허설에서 기본 키로 암호화된 학습 객체 하나를 선택해 대상 버킷까지 추적하십시오. 승인된 복구 역할, 예상 키 ARN 및 객체 버전을 기록하십시오. 버킷 수준 설정은 새로 수락된 업로드가 기본적으로 어떻게 암호화될지를 보여 줍니다. 선택한 객체의 메타데이터를 별도로 점검해 해당 버전이 어떻게 암호화되었는지 확인한 뒤 복구용 역할로 읽으십시오.

데이터 액세스 권한이 없는 두 번째 역할도 테스트하십시오. 배포 관리자의 읽기 성공은 복구 역할이 모든 필수 권한을 갖고 있음을 증명하지 못합니다. 관련 없는 역할의 읽기 거부는 직무 분리를 뒷받침합니다. 이러한 결과를 테스트 환경 및 시간과 함께 저장하면 다음 키 또는 버킷 정책 변경을 같은 복구 증적과 비교할 수 있습니다.
