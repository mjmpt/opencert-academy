---
id: aip-l-3.2
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.2
lang: ko
title: 'Amazon Bedrock의 데이터 보안: 격리, 암호화, VPC, IAM'
summary: Amazon Bedrock이 Model Deployment Account, AWS KMS 암호화, Amazon VPC와 AWS PrivateLink 엔드포인트, 최소 권한 IAM 정책으로 고객 데이터를 보호하는 방식을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-protection.html
  title: Data protection
  checked: 2026-12-06
  expect:
  - Model Deployment Account
  - recommend TLS 1.3
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-encryption.html
  title: Data encryption
  checked: 2026-12-06
  expect:
  - customModelKmsKeyId field
  - customerEncryptionKeyArn field
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/usingVPC.html
  title: Protect your data using Amazon VPC and AWS PrivateLink
  checked: 2026-12-06
  expect:
  - VPC Flow Logs
  - default DNS settings
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/vpc-interface-endpoints.html
  title: Use interface VPC endpoints (AWS PrivateLink) to create a private connection between your VPC and Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Enable Private DNS Name
  - VPC endpoint policy
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/security_iam_id-based-policy-examples.html
  title: Identity-based policy examples for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - least-privilege permissions
  - IAM Access Analyzer
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 시나리오
한 헬스케어 기술 팀이 임상 노트 요약 서비스를 Amazon Bedrock에서 개념 증명 단계에서 운영 단계로 옮기고 있습니다. 아키텍처 보안 검토 중 세 가지 필수 통제가 나타났습니다. 첫째, 법무 팀은 서드파티 파운데이션 모델 제공자가 환자 프롬프트, 완성 결과, Bedrock 로그를 읽을 수 없다는 문서화된 보증과, 전송 구간에서 FIPS 140-3 검증 암호화가 사용된다는 근거를 요구합니다. 둘째, 보안 엔지니어링 팀은 사용자 지정 모델, 에이전트, 지식 베이스 수집, 평가 작업에 대해 고객 관리형 AWS KMS 키로 저장 데이터를 암호화하고, 프라이빗 애플리케이션 서브넷에서 인터넷 송신을 전혀 허용하지 않기를 요구합니다. 셋째, IAM 감사에서 애플리케이션의 Lambda 실행 역할에 승인된 프로비저닝 모델로만 범위를 제한한 정책 대신 `AmazonBedrockFullAccess` 관리형 정책이 붙어 있다는 사실이 발견되었습니다.
:::

## 알아야 할 핵심 내용

### 공동 책임과 Model Deployment Account

Amazon Bedrock의 데이터 보호는 AWS 공동 책임 모델을 따릅니다. AWS는 전역 인프라와 Bedrock 서비스를 보호하고, 고객은 자신의 콘텐츠를 관리하고 AWS 리소스 전반의 보안 설정을 구성합니다. Bedrock의 핵심 아키텍처 보장은 **Model Deployment Account**입니다. Bedrock이 운영되는 각 AWS 리전에서 Amazon Bedrock 서비스 팀은 모델 제공자마다 격리된 Model Deployment Account 하나를 소유하고 운영합니다. 제공자가 모델을 AWS에 전달하면, Bedrock은 제공자의 추론 및 학습 소프트웨어를 그 계정에 깊은 복사(deep copy)로 옮깁니다. 모델 제공자는 Model Deployment Account에 접근할 수 없으므로, Bedrock 로그, 고객 프롬프트, 완성 결과에도 접근할 수 없습니다.

전송과 운영 위생을 위해 AWS는 AWS 리소스와의 모든 통신에 TLS 1.2를 요구하고 TLS 1.3을 권장합니다. 규제가 CLI나 API 호출에 FIPS 140-3 검증 암호 모듈을 요구하면, FIPS 엔드포인트(`us-east-1`, `us-east-2`, `us-west-2`, `ca-central-1`, `us-gov-east-1`, `us-gov-west-1` 같은 지원 리전의 `bedrock-fips`와 `bedrock-runtime-fips`)로 연결하세요. AWS는 또한 계정에 MFA를 켜고, AWS CloudTrail로 활동을 감사하고, Amazon Macie로 민감한 S3 데이터를 찾고, 고객 이메일 같은 기밀 값을 리소스 태그나 자유 형식 `Name` 필드에 절대 넣지 않을 것을 권장합니다. 이 필드들은 청구나 진단 로그에 나타날 수 있기 때문입니다. 마찬가지로 외부 서버로 보내는 URL 안에 자격 증명을 절대 포함하지 마세요.

### AWS KMS로 전송 중 및 저장 시 암호화

AWS 내부의 모든 네트워크 간 전송 데이터는 TLS 1.2 암호화를 지원하며, API와 콘솔 요청은 SSL/TLS로 전송됩니다. Bedrock이 학습이나 배포 중에 리소스에 접근할 때는, 고객이 서비스에 전달한 IAM 역할을 가정(assume)합니다.

저장 시 암호화는 AWS Key Management Service(AWS KMS)가 Bedrock 리소스와 그 지원 데이터 저장소를 보호합니다. 콘솔이 아니라 API로 리소스를 만들 때는, 작업마다 고객 관리형 KMS 키에 대해 서로 다른 매개변수 이름을 씁니다:

- **모델 사용자 지정 작업과 사용자 지정 모델**: `CreateModelCustomizationJob`에서 `customModelKmsKeyId`를 지정합니다(나중에 `GetModelCustomizationJob`으로 확인합니다).
- **에이전트**: `CreateAgent`에서 `customerEncryptionKeyArn`을 지정합니다(`GetAgent`로 확인합니다).
- **지식 베이스 데이터 소스 수집**: `CreateDataSource` 또는 `UpdateDataSource`에서 `kmsKeyArn`을 지정합니다(`GetIngestionJob`으로 확인합니다).
- **모델 평가 작업**: `CreateEvaluationJob`에서 `customerEncryptionKeyId`를 지정합니다.
- **지원 저장소**: 컬렉션을 만들 때 Amazon OpenSearch Service 벡터 컬렉션을 저장 시 암호화하고, 모델 사용자 지정 데이터 세트와 지식 베이스 데이터 소스에는 S3 SSE-KMS를 쓰고, 서드파티 벡터 저장소 자격 증명에는 AWS Secrets Manager를 씁니다.

### Amazon VPC와 AWS PrivateLink를 통한 사설 연결

트래픽을 퍼블릭 인터넷에서 떼어 놓고 VPC 흐름 로그로 네트워크 흐름을 모니터링하려면, Bedrock 워크로드를 Amazon VPC 안에 배포하고 **AWS PrivateLink** 인터페이스 VPC 엔드포인트로 연결하세요. VPC를 쓰면 모델 사용자 지정 작업, 배치 추론 작업, Amazon OpenSearch Serverless에 연결되는 지식 베이스를 보호할 수 있습니다. Bedrock용 VPC를 구성할 때는, 표준 Amazon S3 URL이 올바르게 확인되도록 엔드포인트 라우팅 테이블의 기본 DNS 설정을 유지하세요.

인터페이스 VPC 엔드포인트는 선택한 각 서브넷에 요청자 관리형 네트워크 인터페이스를 배치합니다. 그래서 퍼블릭 IP 주소, 인터넷 게이트웨이, NAT 장치, VPN, Direct Connect가 없는 프라이빗 서브넷의 인스턴스와 Lambda 함수도 Bedrock에 사설로 접근할 수 있습니다. Bedrock은 API 범주별로 별도의 인터페이스 엔드포인트 서비스 이름을 제공합니다:

- `com.amazonaws.<region>.bedrock`(컨트롤 플레인 API 작업)
- `com.amazonaws.<region>.bedrock-runtime`(런타임 추론 작업)
- `com.amazonaws.<region>.bedrock-mantle`(Bedrock Mantle API 작업)
- `com.amazonaws.<region>.bedrock-agent`(Agents 빌드 타임 작업)
- `com.amazonaws.<region>.bedrock-agent-runtime`(Agents 런타임 작업)
- `com.amazonaws.<region>.bedrock-fips`와 `com.amazonaws.<region>.bedrock-runtime-fips`(FIPS 엔드포인트)

인터페이스 엔드포인트를 만들 때는 **Enable Private DNS Name**을 선택할지 결정하세요. 프라이빗 DNS를 켜면 표준 리전 DNS 이름(예: `bedrock-runtime.<region>.amazonaws.com` 또는 `bedrock-mantle.<region>.api.aws`)이 프라이빗 엔드포인트 ENI로 직접 확인되므로, 기존 SDK와 CLI 코드를 바꾸지 않아도 됩니다. 프라이빗 DNS를 켜지 않으면, 호출자는 AWS CLI에서 `--endpoint-url`을, `boto3`에서 `endpoint_url`을 써서 대상을 명시적으로 바꿔야 합니다.

인터페이스 엔드포인트에 리소스 기반 **VPC 엔드포인트 정책**을 붙여서, 이 엔드포인트를 통과할 수 있는 주체, 작업, 리소스를 제어할 수도 있습니다. 기본 엔드포인트 정책은 Amazon Bedrock에 대한 전체 접근을 허용합니다. 이를 범위가 정해진 정책으로 바꾸면(예: `bedrock:InvokeModel`과 `bedrock:InvokeModelWithResponseStream`만 허용), VPC 안의 ID가 더 넓은 IAM 권한을 가지고 있더라도 네트워크 수준의 경계를 만들 수 있습니다.

### 계층별 보안 통제

| 보안 계층 | 주요 AWS 메커니즘 | 제한 대상 | 핵심 운영 세부 사항 |
|---|---|---|---|
| 제공자 격리 | Model Deployment Account | 모델 제공자의 프롬프트, 완성 결과, 로그 접근 | 제공자와 리전마다 Amazon Bedrock 팀이 소유하고 운영 |
| 네트워크 전송 | PrivateLink 인터페이스 VPC 엔드포인트 | VPC와 Bedrock API 사이의 트래픽 경로 | `bedrock`, `bedrock-runtime`, `bedrock-mantle`, `bedrock-agent`, `bedrock-agent-runtime`을 지원 |
| 네트워크 경계 | VPC 엔드포인트 정책 | 엔드포인트를 통과할 수 있는 주체, 작업, 리소스 | 인터페이스 엔드포인트에 붙는 리소스 기반 정책이며, 기본값은 전체 접근 |
| ID 권한 | IAM ID 기반 정책 | 사용자나 역할이 특정 모델 ARN에 대해 수행할 수 있는 작업 | `InvokeModel`을 거부하면 `Converse`와 `StartAsyncInvoke`도 차단됨 |
| 저장 데이터 | 고객 관리형 AWS KMS 키 | 모델, 에이전트, 수집, 평가, S3 암호화 | 매개변수 이름이 API마다 다름(`customModelKmsKeyId`, `customerEncryptionKeyArn`, `kmsKeyArn`) |

### 최소 권한 IAM ID 기반 정책

기본적으로 IAM 사용자와 역할은 Bedrock 리소스를 호출하거나 관리할 권한이 없습니다. `AmazonBedrockFullAccess`와 `AmazonBedrockReadOnly` 같은 AWS 관리형 정책은 초기 설정을 빠르게 해주지만, 운영 워크로드는 최소 권한 원칙에 따라 고객 관리형 정책으로 전환해야 합니다.

사람이 쓰는 콘솔 사용자와 프로그래밍 방식 워크로드를 분리하세요. 콘솔 사용자는 플레이그라운드 채팅을 위해 읽기 및 목록 작업(예: `bedrock:ListFoundationModels`, `bedrock:ListInferenceProfiles`, `bedrock:ListGuardrails`, `sagemaker:ListHubContents`)과, `aws:CalledViaLast`가 `bedrock.amazonaws.com`과 같다는 조건이 붙은 `aws-marketplace:ViewSubscriptions` 및 `aws-marketplace:Subscribe`가 필요합니다. 이 권한이 없으면 콘솔 화면이 렌더링되지 않습니다. CLI와 SDK 애플리케이션 역할은 콘솔 탐색 작업을 빼고, 특정 모델이나 프로비저닝 모델 ARN에 대해 정확히 필요한 추론 작업만 부여해야 합니다(예: `arn:aws:bedrock:us-east-1:111122223333:provisioned-model/my-provisioned-model`).

승인되지 않은 모델을 막으려면, `bedrock:InvokeModel`, `bedrock:InvokeModelWithResponseStream`, `bedrock:CreateModelInvocationJob`을 대상으로 하는 명시적 `Deny` 문을 추가하세요. `InvokeModel`을 거부하면 `Converse`와 `StartAsyncInvoke`도 자동으로 차단됩니다. 또는 `bedrock:InvokeModel*`을 쓰고 `bedrock:Converse`, `bedrock:ConverseStream`을 명시적으로 포함할 수도 있습니다. IAM 변경을 배포하기 전에는 **IAM Access Analyzer**의 100개가 넘는 검사로 JSON 구문과 모범 사례를 검증하고, 필요한 곳에는 IAM 조건으로 SSL/TLS나 MFA를 강제하세요.

## 실무 작동 방식

임상 요약 Lambda 역할을 잠그려면, 승인된 Provisioned Throughput 모델 ARN에 대해서만 추론을 허용하고 승인되지 않은 온디맨드 파운데이션 모델에 대한 직접 호출은 명시적으로 거부하는 최소 권한 IAM ID 기반 정책을 연결하세요:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ProvisionedThroughputModelInvocation",
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": "arn:aws:bedrock:us-east-1:111122223333:provisioned-model/my-provisioned-model"
    },
    {
      "Sid": "DenyUnapprovedFoundationModels",
      "Effect": "Deny",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream",
        "bedrock:CreateModelInvocationJob"
      ],
      "Resource": "arn:aws:bedrock:*::foundation-model/*"
    }
  ]
}
```

VPC의 `com.amazonaws.us-east-1.bedrock-runtime` 인터페이스 엔드포인트에서 프라이빗 DNS가 꺼져 있다면, Lambda 함수의 `boto3` 클라이언트를 명시적인 `endpoint_url`로 구성하세요. 그러면 NAT나 인터넷 게이트웨이 없이도 트래픽이 VPC 안에 머뭅니다:

```python
import boto3

MODEL_ID = "arn:aws:bedrock:us-east-1:111122223333:provisioned-model/my-provisioned-model"

client = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    endpoint_url="https://vpce-029dea71225152fde.bedrock-runtime.us-east-1.vpce.amazonaws.com",
)

response = client.converse(
    modelId=MODEL_ID,
    messages=[{"role": "user", "content": [{"text": "Summarize the discharge note."}]}],
)
```

두 통제가 서로를 어떻게 보완하는지 보세요. VPC 엔드포인트는 네트워크 패킷이 퍼블릭 인터넷을 절대 지나가지 않도록 보장하고, IAM 정책은 애플리케이션 코드가 다른 `modelId`를 넘기더라도 Bedrock이 승인되지 않은 파운데이션 모델에 대한 접근을 거부하도록 보장합니다.

:::predict 증거: 비공개 애플리케이션이 VPC 엔드포인트를 통해 Bedrock에 연결해야 하며, 애플리케이션 변경으로 승인되지 않은 모델 ID가 전달될 수도 있습니다. 서로 다른 두 위험에 대응하는 제어는 무엇입니까?
VPC 엔드포인트를 사용해 서비스 경로를 비공개로 유지하고, IAM 조건을 적용해 허용되는 모델 리소스를 제한합니다. 두 제어를 모두 검증합니다. 요청이 엔드포인트를 사용하는지 확인하고 승인되지 않은 모델 요청이 거부되는지 확인합니다. 네트워크 라우팅과 권한 부여는 요청의 서로 다른 부분을 제어합니다.
:::

:::warning 흔한 실수
- **리소스 태그나 `Name` 필드에 PII나 자격 증명을 넣는 것**: 태그와 자유 형식 `Name` 필드의 값은 청구 및 진단 로그로 전파될 수 있어, 민감한 고객 데이터가 새어 나갈 수 있습니다.
- **Agents나 컨트롤 플레인 API를 쓰면서 `bedrock-runtime` VPC 엔드포인트만 만드는 것**: 각 API 영역은 서로 다른 인터페이스 엔드포인트(`bedrock`, `bedrock-runtime`, `bedrock-mantle`, `bedrock-agent`, `bedrock-agent-runtime`)를 사용하므로, 빠진 엔드포인트는 프라이빗 서브넷에서 타임아웃을 일으킵니다.
- **프라이빗 DNS가 꺼져 있을 때 `endpoint_url`을 빼먹는 것**: VPC 엔드포인트에서 프라이빗 DNS를 켜지 않으면, `endpoint_url`을 명시적으로 설정하지 않는 한 표준 리전 호스트 이름은 퍼블릭 DNS 확인을 시도하여 격리된 서브넷에서 실패합니다.
- **`InvokeModel`만 거부하면서 `Converse` 동작을 깨닫지 못하거나 배치 작업을 놓치는 것**: `InvokeModel`을 거부하면 `Converse`와 `StartAsyncInvoke`는 차단되지만, 배치 추론 경로를 막으려면 `bedrock:CreateModelInvocationJob`을 포함하세요(명확성을 위해 `bedrock:Converse`/`ConverseStream`도 포함하세요).
- **콘솔 사용자에게 API 전용 최소 정책만 붙이는 것**: Bedrock 콘솔이나 플레이그라운드를 쓰는 개발자는 읽기와 목록 권한, 그리고 마켓플레이스 구독 권한(`aws:CalledViaLast`)이 필요합니다. 그렇지 않으면 콘솔 페이지가 로드되지 않습니다.
:::

:::exam-lens 시험 핵심 포인트
- **Model Deployment Account**를 이해하세요. 리전과 모델 제공자마다 Amazon Bedrock 팀이 소유하는 격리된 계정으로, 모델 제공자가 프롬프트, 완성 결과, 로그에 접근하지 못하게 합니다.
- 각 API에 어떤 **AWS KMS 매개변수**가 속하는지 알아 두세요(`CreateModelCustomizationJob`의 `customModelKmsKeyId`, `CreateAgent`의 `customerEncryptionKeyArn`, `CreateDataSource`/`UpdateDataSource`의 `kmsKeyArn`, `CreateEvaluationJob`의 `customerEncryptionKeyId`). 그리고 S3 SSE-KMS와 Secrets Manager도 함께 기억하세요.
- **PrivateLink 인터페이스 VPC 엔드포인트**(인터넷 게이트웨이와 NAT 없는 사설 연결, FIPS 변형 `bedrock-fips`와 `bedrock-runtime-fips`, 프라이빗 DNS 대 `endpoint_url`)와 **VPC 엔드포인트 정책**(엔드포인트 경계에서의 리소스 기반 접근 제어)을 구분하세요.
- **최소 권한 IAM** 패턴을 알아 두세요. `Resource`를 특정 모델이나 `provisioned-model` ARN으로 제한하고, 승인되지 않은 모델에는 명시적 `Deny` 문을 쓰며, **IAM Access Analyzer**로 정책을 검증합니다.
- 전송 표준을 기억하세요. **TLS 1.2 필수, TLS 1.3 권장**이며, 규제 대상 CLI/API 트래픽에는 FIPS 140-3 엔드포인트를 씁니다.
:::

## 요약

- 모델 제공자는 Model Deployment Account에 접근할 수 없으므로, 고객 프롬프트, 완성 결과, 로그는 제공자에게 보이지 않습니다.
- Bedrock은 전송 중에 TLS 1.2 이상을 강제하고(TLS 1.3 권장), 지원 리전에서 FIPS 엔드포인트를 제공하며, 사용자 지정, 에이전트, 지식 베이스 수집, 평가, S3 전반에서 고객 관리형 AWS KMS 키와 통합됩니다.
- AWS PrivateLink로 구동되는 인터페이스 VPC 엔드포인트는 Bedrock API 호출을 퍼블릭 인터넷에서 격리하며 사용자 지정 VPC 엔드포인트 정책을 지원합니다.
- 프라이빗 DNS를 켜면 표준 리전 SDK 엔드포인트가 코드 변경 없이 VPC 엔드포인트를 통해 라우팅되며, 프라이빗 DNS를 끄면 `endpoint_url`을 전달해야 합니다.
- 최소 권한 IAM 정책은 추론 작업을 승인된 모델이나 프로비저닝 모델 ARN으로 범위 제한하고, 명시적 `Deny` 문으로 승인되지 않은 모델을 막으며, IAM Access Analyzer로 검증합니다.
