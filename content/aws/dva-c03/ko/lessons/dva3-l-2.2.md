---
id: dva3-l-2.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.2
lang: ko
title: 'AWS KMS: 키, 봉투 암호화, 키 정책'
summary: KMS 키 유형, 키 정책과 grant, Encrypt 및 GenerateDataKey 호출, 봉투 암호화, 암호화 컨텍스트, 교체를 설명합니다.
sources:
- url: https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html
  title: AWS Key Management Service concepts
  checked: 2026-12-13
  expect:
  - kms key
  - data key
- url: https://docs.aws.amazon.com/kms/latest/developerguide/kms-cryptography.html
  title: Cryptographic details of AWS KMS
  checked: 2026-12-13
  expect:
  - envelope encryption
- url: https://docs.aws.amazon.com/kms/latest/APIReference/API_Encrypt.html
  title: Encrypt (AWS KMS API reference)
  checked: 2026-12-13
  expect:
  - 4,096 bytes
- url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
  title: Key policies in AWS KMS
  checked: 2026-12-13
  expect:
  - key policy
- url: https://docs.aws.amazon.com/kms/latest/developerguide/encrypt_context.html
  title: Encryption context (AWS KMS)
  checked: 2026-12-13
  expect:
  - encryption context
- url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
  title: Rotating AWS KMS keys
  checked: 2026-12-13
  expect:
  - rotation period
- url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
  title: What is AWS Certificate Manager?
  checked: 2026-12-13
  expect:
  - creating, storing, and renewing
  - regional resources
- url: https://docs.aws.amazon.com/privateca/latest/userguide/PcaWelcome.html
  title: What is AWS Private CA?
  checked: 2026-12-13
  expect:
  - private certificate authority
  - private CAs
- url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-key-pairs.html
  title: Amazon EC2 key pairs and Amazon EC2 instances
  checked: 2026-12-13
  expect:
  - private key
  - no way to recover a private key
- url: https://docs.aws.amazon.com/kms/latest/developerguide/infrastructure-security.html
  title: Infrastructure security in AWS Key Management Service
  checked: 2026-12-13
  expect:
  - requires TLS 1.2
  - recommends TLS 1.3
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryptionInTransit.html
  title: Protecting data in transit with encryption (Amazon S3)
  checked: 2026-12-13
  expect:
  - HTTP transmits data in plain text
  - aws:SecureTransport
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingClientSideEncryption.html
  title: Protecting data by using client-side encryption (Amazon S3)
  checked: 2026-12-13
  expect:
  - encrypting your data locally
  - Amazon S3 receives your objects already encrypted
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryption.html
  title: Protecting data with encryption (Amazon S3)
  checked: 2026-12-13
  expect:
  - Server-side encryption
  - encrypts your objects before saving them
---

:::brief 키 정책에서 애플리케이션 역할이 빠져 복호화에 실패했습니다
의료 기술 애플리케이션이 환자 문서를 S3에 저장하고, 작은 토큰 몇 개를 DynamoDB에 저장합니다. 감사관은 세 가지를 묻습니다. 누가 이 데이터를 복호화할 수 있는가, 각 복호화가 승인된 서비스에 의해 이루어졌다는 것을 증명할 수 있는가, 키를 교체하면 무슨 일이 생기는가입니다. 한 개발자는 KMS `Encrypt` API를 직접 호출해 2MB 파일을 암호화하려다 오류를 받았습니다. 이 레슨에서는 KMS 키가 어떻게 동작하는지, 큰 데이터에 봉투 암호화가 필요한 이유, 키 정책이 접근을 어떻게 결정하는지 배웁니다.
:::

## AWS KMS 키, 봉투 암호화, 키 정책 활용하기

### KMS 키

AWS Key Management Service(KMS)는 암호화 키를 만들고 관리합니다. 기본 리소스는 **KMS key**입니다(이전 이름은 customer master key, CMK). 키 자료는 암호화되지 않은 상태로 KMS 밖으로 나가지 않습니다. 데이터를 암호화하거나 복호화하려면 KMS에 데이터를 보내고, KMS는 권한을 확인한 뒤 호출을 CloudTrail에 기록합니다.

| 유형 | 관리 주체 | 참고 |
|---|---|---|
| **AWS owned keys** | AWS, 여러 계정이 공유 | 사용자에게 보이지 않고, 무료이며, 감사 제어가 없습니다 |
| **AWS managed keys** (`aws/s3`, `aws/dynamodb`) | AWS, 내 계정 안 | 처음 암호화를 사용할 때 서비스가 만들고, AWS가 고정된 일정으로 교체하며, 키 정책은 편집할 수 없습니다 |
| **Customer managed keys** | 사용자 | 키 정책, 교체, 활성화와 비활성화, 별칭, 삭제를 직접 제어합니다. 월 소액 요금과 요청 요금이 부과됩니다 |

키 유형은 다음과 같습니다. **대칭 키**(AES-256-GCM, 기본값이며 대부분의 서비스가 사용하고, 암호화와 복호화에 같은 키를 씁니다)와 **비대칭 키**(RSA 또는 타원 곡선 키 쌍으로, 서명과 검증이나 AWS 밖에서의 암호화에 쓰며, 공개 키는 내려받을 수 있습니다)입니다. **HMAC** 키도 있습니다. 키는 ARN, 키 ID 또는 **별칭**(`alias/app-data`)으로 지정합니다. 별칭을 쓰면 코드를 바꾸지 않고도 실제 키를 교체할 수 있습니다.

### 직접 암호화와 4KB 제한

**대칭 KMS 키**의 `Encrypt` 작업은 최대 **4,096바이트**의 평문을 받습니다. 비대칭 키의 한도는 키 유형과 알고리즘에 따라 다릅니다. 더 큰 데이터에는 적절한 클라이언트 측 또는 서비스 측 암호화 방식을 선택합니다. `GenerateDataKey`를 사용하는 봉투 암호화는 일반적인 패턴이며, S3와 같은 AWS 서비스의 서버 측 암호화도 사용할 수 있습니다.

### 봉투 암호화

**봉투 암호화**는 **데이터 키**로 데이터를 암호화한 뒤, 그 데이터 키를 KMS 키로 다시 암호화합니다. 단계는 다음과 같습니다.

1. KMS 키 ID로 `GenerateDataKey`를 호출합니다. KMS는 데이터 키를 **두 번** 돌려줍니다. 하나는 **평문** 사본이고, 다른 하나는 **KMS 키로 암호화된** 사본입니다.
2. 평문 데이터 키로 데이터를 로컬에서 암호화합니다(예: AES-256).
3. 메모리에서 평문 키를 **버립니다**. **암호화된 데이터 키**는 암호문 옆에 저장합니다.
4. 복호화할 때는 암호화된 데이터 키를 `Decrypt`에 보내 평문 키를 받고, 데이터를 로컬에서 복호화합니다.

이 방식이 중요한 이유는 다음과 같습니다. 큰 데이터는 KMS로 전송되지 않으므로 성능이 좋고, 객체마다 자체 키를 가질 수 있으며, KMS가 보호하는 대상은 작은 키뿐입니다. AWS 서비스들(S3 SSE-KMS, EBS, RDS, DynamoDB)은 이 방식을 대신 수행합니다. **AWS Encryption SDK**와 AWS Database Encryption SDK는 애플리케이션 안에서 이를 구현합니다. `GenerateDataKeyWithoutPlaintext`는 나중에 필요한 키를 위해 암호화된 사본만 반환합니다.

### 키 정책과 접근 제어

모든 KMS 키에는 정확히 하나의 **키 정책**이 있으며, 이는 리소스 기반 정책입니다. KMS 키에 대한 접근은 **주로 키 정책으로** 제어됩니다. IAM 정책은 **키 정책이 허용할 때만** KMS 권한을 부여할 수 있습니다. 보통 계정 루트 주체에 접근을 주는 문장을 넣어 이를 허용하며, 이렇게 해야 IAM 정책이 효력을 가집니다. 특정 주체를 지정하는 문장은 더 엄격한 방식입니다. 따라서 IAM 정책에 `kms:Decrypt`가 있는 역할이라도, 키 정책이 그 계정이나 역할에 IAM 정책 사용을 허용하지 않거나 그 역할을 이름으로 지정하지 않으면 `AccessDeniedException`으로 실패합니다. 일반적인 직무 분리는 키 관리자(생성, 교체, 비활성화)와 키 사용자(`Encrypt`, `Decrypt`, `GenerateDataKey`)를 나누는 것입니다.

**Grant**는 키 사용 권한을 주체에게 위임하는 프로그래밍 방식의 임시적이고 범위가 좁은 방법입니다. AWS 서비스가 grant를 사용합니다. 예를 들어 EBS가 암호화된 볼륨을 연결할 때 씁니다. grant는 폐기하거나 취소할 수 있습니다.

`kms:ViaService`(키를 특정 서비스를 통해서만 사용하도록 제한합니다. 예: 한 리전의 S3) 같은 **조건 키**와 `kms:EncryptionContext:*`는 사용을 제한합니다.

### 암호화 컨텍스트

**암호화 컨텍스트**는 `Encrypt`와 `Decrypt`에 전달하는 비밀이 아닌 키-값 쌍의 집합입니다. 이는 암호문과 암호학적으로 묶입니다(추가 인증 데이터로 사용). 따라서 **같은** 컨텍스트를 제공하지 않으면 복호화가 실패합니다. 이 컨텍스트는 CloudTrail 로그에 나타나며 정책 조건에도 사용할 수 있습니다. 암호문을 그 목적과 연결하려면 이를 사용하십시오. 예를 들어 `{"tenant":"acme","table":"patients"}`처럼 쓰면, 한 레코드나 테넌트에서 복사한 암호문을 다른 테넌트용으로 복호화할 수 없습니다.

### 교체, 비활성화, 삭제

- 고객 관리형 대칭 키의 **자동 교체**는 일정(교체 기간, 기본값은 1년이며 설정 가능)에 따라 새 키 자료를 만들고, 같은 키 ID와 ARN은 유지합니다. 이전 자료는 이전 데이터를 복호화하기 위해 보관되므로 데이터를 **다시 암호화할 필요가 없습니다**. **온디맨드 교체**도 사용할 수 있습니다. AWS 관리형 키는 AWS 일정에 따라 자동으로 교체됩니다.
- 비대칭 키, HMAC 키, 가져온 자료가 있는 키는 자동 교체를 지원하지 않습니다.
- 키를 **비활성화**하면 즉시 사용이 차단되며, 이 작업은 되돌릴 수 있습니다. **삭제**는 7일에서 30일 사이의 대기 기간을 두고 예약되며, 그 이후에는 되돌릴 수 없어서 그 키로 암호화된 모든 데이터를 읽을 수 없게 됩니다. 먼저 비활성화를 사용하십시오.

### 다중 리전 키

다중 리전 키는 여러 리전에서 같은 키 ID와 키 자료를 가지므로, 한 리전에서 암호화한 데이터를 다른 리전에서 복호화할 수 있습니다(글로벌 테이블, 재해 복구). 이 키들은 기본 키와 복제 키로 관리됩니다.

### 애플리케이션 엔드포인트용 인증서

AWS Certificate Manager(ACM)는 통합 AWS 서비스에 사용할 공개 또는 비공개 인증서를 요청, 저장 및 갱신합니다. ACM 공개 인증서는 리전 리소스입니다. CloudFront용 인증서는 미국 동부(버지니아 북부) 리전에서 요청하거나 가져옵니다. 내부 서비스나 장치 ID처럼 비공개 X.509 인증서가 필요하면 AWS Private CA를 사용합니다. 요청 전에 엔드포인트 서비스와 리전을 확인하고 인증서의 이름이 엔드포인트 이름과 일치하는지 확인합니다.

- 공개 엔드포인트 -> ACM 공개 인증서 -> 통합 AWS 서비스
- 내부 서비스 또는 장치 -> AWS Private CA -> 비공개 X.509 인증서

- **대량의 직접 KMS 호출에서 스로틀링이 발생하는 경우.** 데이터 키를 캐시하거나 SSE-KMS에 S3 Bucket Keys를 사용해 요청 수를 줄이십시오.

### 개발용 SSH 키 생성 및 보호

개발 연결을 위해 키 페어를 로컬에서 생성하고 공개 키만 공유합니다. 개인 키는 자격 증명으로 취급합니다. 저장소, 티켓 또는 애플리케이션 코드에 넣지 않습니다. EC2는 시작할 때 Linux 인스턴스에 공개 키를 저장합니다. AWS는 개인 키를 보관하지 않으므로 분실해도 복구할 수 없습니다. 관리형 접근 방식으로 SSH 키 페어와 Systems Manager Session Manager를 비교합니다.

```bash
ssh-keygen -t ed25519 -f ./dev-test-key
```

### 클라이언트 측 암호화와 서버 측 암호화 선택

서버 측 암호화에서는 Amazon S3가 객체를 받아 저장소에 쓰기 전에 대상에서 암호화합니다. 권한이 있는 읽기 요청에서는 서비스가 복호화합니다. SSE-S3는 새 객체의 기본값이며 SSE-KMS는 KMS 키 정책과 IAM 제어를 추가합니다. S3의 객체 처리 방식과 접근 제어가 데이터 정책에 맞을 때 선택합니다. 클라이언트 측 암호화에서는 애플리케이션이 S3로 보내기 전에 데이터를 암호화합니다. S3는 암호문을 받으며 해당 암호화나 복호화를 수행하지 않습니다. 업로드 전 암호화를 애플리케이션이 관리하고 클라이언트 키 흐름을 보호할 수 있을 때 선택합니다. S3 Encryption Client는 PutObject와 GetObject 처리 중 객체를 암호화하고 복호화할 수 있습니다. 두 방식을 함께 사용할 수도 있습니다.

### 전송 중 데이터 암호화

저장 데이터 암호화만으로는 암호화되지 않은 연결로 전송되는 요청을 보호할 수 없습니다. AWS KMS는 TLS 1.2를 요구하며 TLS 1.3을 권장합니다. S3에는 TLS로 연결을 보호하는 HTTPS를 통해 데이터를 전송합니다. 버킷 정책은 `aws:SecureTransport` 조건이 false인 요청을 거부할 수 있습니다. 업로드와 다운로드 모두 HTTPS/TLS를 사용하고 이를 SSE-KMS 또는 클라이언트 측 암호화와 별개의 제어로 다룹니다.

```oca-lab
{
  "id": "dva3-l-2-2-kms-policy",
  "type": "policy",
  "title": "AWS KMS 키 액세스 및 봉투 암호화 점검",
  "prompt": "app_role이 데이터 키 생성과 복호화만 수행하고 키 삭제 예약은 거부되도록 규칙을 설정하십시오.",
  "trademark": "AWS 공식 문서를 기반으로 한 브라우저 시뮬레이션입니다. Amazon Web Services 및 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 없습니다.",
  "rules": [
    {
      "id": "allow-app-gen-datakey",
      "effect": "ALLOW",
      "subject": "app_role",
      "action": "kms:GenerateDataKey",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "enabled": true
    },
    {
      "id": "allow-app-decrypt",
      "effect": "ALLOW",
      "subject": "app_role",
      "action": "kms:Decrypt",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "enabled": false
    },
    {
      "id": "deny-app-schedule-delete",
      "effect": "DENY",
      "subject": "app_role",
      "action": "kms:ScheduleKeyDeletion",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "app_role이 kms:GenerateDataKey 호출",
      "subject": "app_role",
      "action": "kms:GenerateDataKey",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "ALLOW",
      "explain": "데이터 키 생성으로 로컬 봉투 암호화를 수행합니다."
    },
    {
      "label": "app_role이 kms:Decrypt 호출",
      "subject": "app_role",
      "action": "kms:Decrypt",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "ALLOW",
      "explain": "암호화된 데이터 키 해제를 위해 allow-app-decrypt를 켜십시오."
    },
    {
      "label": "app_role이 kms:ScheduleKeyDeletion 시도",
      "subject": "app_role",
      "action": "kms:ScheduleKeyDeletion",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "DENY",
      "explain": "애플리케이션 역할은 암호화 키 삭제를 예약해서는 안 됩니다."
    }
  ]
}
```

## 데이터 키 생성 권한과 마스터 키 관리 권한 분리하기

고객 관리형 키와 별칭을 만든 뒤, CLI v2로 사용해 보겠습니다.

```bash
KEY=$(aws kms create-key --description "patient docs" \
  --query KeyMetadata.KeyId --output text)
aws kms create-alias --alias-name alias/patient-docs --target-key-id "$KEY"
aws kms enable-key-rotation --key-id "$KEY"

# small secret, direct encrypt (max 4,096 bytes)
aws kms encrypt --key-id alias/patient-docs \
  --plaintext fileb://token.txt \
  --encryption-context tenant=acme \
  --query CiphertextBlob --output text | base64 --decode > token.enc
```

큰 파일에 대한 봉투 암호화를 Python으로 구현하면 로컬 AES 단계에 `cryptography`를 사용합니다.

```python
import os, boto3
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

kms = boto3.client("kms")
ctx = {"tenant": "acme", "doc": "contract-7"}

# encrypt
dk = kms.generate_data_key(KeyId="alias/patient-docs", KeySpec="AES_256",
                           EncryptionContext=ctx)
nonce = os.urandom(12)
ciphertext = AESGCM(dk["Plaintext"]).encrypt(nonce, open("big.pdf", "rb").read(), None)
blob = {"edk": dk["CiphertextBlob"], "nonce": nonce, "data": ciphertext}
del dk["Plaintext"]                                   # drop the plaintext key

# decrypt
key = kms.decrypt(CiphertextBlob=blob["edk"], EncryptionContext=ctx)["Plaintext"]
plain = AESGCM(key).decrypt(blob["nonce"], blob["data"], None)
```

두 번째 `decrypt` 호출이 다른 `EncryptionContext`를 사용하면, KMS는 `InvalidCiphertextException`으로 이를 거부합니다. S3 사용으로 제한된 애플리케이션 역할의 키 정책 문장은 다음과 같습니다.

```json
{
  "Sid": "AllowAppUse",
  "Effect": "Allow",
  "Principal": {"AWS": "arn:aws:iam::111122223333:role/patient-api"},
  "Action": ["kms:Decrypt", "kms:GenerateDataKey"],
  "Resource": "*",
  "Condition": {"StringEquals": {"kms:ViaService": "s3.eu-west-1.amazonaws.com"}}
}
```

감사관에 대한 답은 다음과 같습니다. 누가 복호화할 수 있는지는 키 정책과 IAM에서 볼 수 있고, 각 호출은 주체와 암호화 컨텍스트와 함께 CloudTrail에 기록되며, 교체는 키 자료만 바꾸므로 아무것도 다시 암호화되지 않습니다.

:::predict AWS KMS의 봉투 암호화는 50 MB 파일을 어떻게 암호화합니까?
KMS가 데이터 키를 생성하고 앱이 평문 데이터 키로 로컬 암호화한 뒤 암호화된 데이터 키를 저장하고 평문 키를 폐기합니다.
:::

:::warning 4 KB 초과 페이로드를 KMS Encrypt에 직접 전달하지 않기
- **4,096바이트 한도를 모든 키에 적용하는 경우.** 이 한도는 대칭 KMS 키에 적용됩니다. 비대칭 키와 알고리즘의 문서화된 한도를 확인하십시오. 큰 객체에는 서비스 측 암호화 또는 애플리케이션 암호화 라이브러리를 선택할 수 있습니다. `GenerateDataKey`를 사용하는 봉투 암호화도 한 가지 방법입니다.
- **평문 데이터 키를 보관하는 경우.** 사용한 뒤 버리십시오. 암호화된 키만 저장합니다.
- **IAM은 허용하지만 키 정책은 허용하지 않는 경우.** KMS는 키 정책을 먼저 평가합니다. 주체나 루트 문장을 추가하십시오.
- **아직 데이터를 보호하고 있는 키를 삭제하는 경우.** 데이터를 복구할 수 없게 됩니다. 먼저 비활성화하고, 기다린 뒤 삭제하십시오.
- **복호화 시 다른 암호화 컨텍스트를 사용하는 경우.** 설계상 실패합니다. 같은 컨텍스트를 저장하거나 다시 만드십시오.
- **교체가 데이터를 다시 암호화한다고 기대하는 경우.** 그렇지 않습니다. 이전 자료는 복호화에 계속 사용할 수 있습니다.
:::

:::exam-lens KMS 키 정책과 IAM 정책을 함께 평가하기
- 제어와 감사 요구에 따라 AWS owned, AWS managed, customer managed 키 중에서 고르십시오.
- 봉투 암호화를 설명하고 애플리케이션이 관리하는 데이터 키에 `GenerateDataKey`가 적합한 경우를 찾아내십시오.
- IAM 정책과 키 정책 사이의 `AccessDeniedException`을 진단하십시오.
- 암호화 컨텍스트로 암호문을 목적에 묶고, 교체, 비활성화, 예약 삭제를 올바르게 사용하십시오.
- `kms:ViaService`와 grant를 사용해 키 사용을 제한하십시오.

핵심 요약:

- KMS는 키 자료를 서비스 내부에 보관합니다. 고객 관리형 키가 가장 많은 제어를 제공합니다.
- 대칭 KMS 키의 `Encrypt`는 최대 4,096바이트를 받습니다. 큰 객체에는 서비스 측 암호화나 애플리케이션 관리 봉투 암호화 등 적절한 설계를 선택합니다.
- 키 정책이 기본 접근 제어이며, IAM 기반 접근을 쓰는 경우 이를 허용해야 합니다.
- 암호화 컨텍스트는 인증되고 기록되는 메타데이터를 추가하며, 복호화할 때 반드시 일치해야 합니다.
- 교체는 키 ID와 이전 자료를 유지합니다. 삭제에는 7일에서 30일 사이의 대기 기간이 있습니다.
:::
