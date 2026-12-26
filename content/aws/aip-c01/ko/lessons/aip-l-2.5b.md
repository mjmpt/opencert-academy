---
id: aip-l-2.5b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.5
lang: ko
title: 'Bedrock 개발자 도구: Q Developer, API 키, CloudFormation, 플레이그라운드'
summary: Amazon Q Developer, Bedrock 플레이그라운드, AWS SDK, 단기 및 장기 API 키, 반복 가능한 Bedrock 배포를 위한 CloudFormation 템플릿을 사용하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/amazonq/latest/qdeveloper-ug/what-is.html
  title: What is Amazon Q Developer?
  checked: 2026-12-06
  expect:
  - inline code completions
  - AWS Builder ID
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/creating-resources-with-cloudformation.html
  title: Create Amazon Bedrock resources with AWS CloudFormation
  checked: 2026-12-06
  expect:
  - CloudFormation namespaces
  - control-plane resources
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/playgrounds.html
  title: Generate responses in the console using playgrounds
  checked: 2026-12-06
  expect:
  - console playgrounds
  - provisioned throughput
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/getting-started-api.html
  title: Get started with the API
  checked: 2026-12-06
  expect:
  - Cryptographically sign
  - IAM Identity Center
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/api-keys.html
  title: API keys
  checked: 2026-12-06
  expect:
  - Amazon Bedrock API keys
  - bearer token instead of AWS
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
새로 꾸려진 엔지니어링 팀이 Amazon Bedrock에서 첫 번째 생성형 AI 애플리케이션을 만들고 있습니다. 개발자들은 콘솔에서 프롬프트를 빠르게 반복하고 싶어 하고, Python 서비스를 작성하는 동안 IDE의 코드 지원을 받고 싶어 하며, 첫날부터 전체 IAM Identity Center 프로파일을 설정하지 않고도 로컬에서 API를 빠르게 테스트하고 싶어 합니다. 또한 에이전트, 지식 베이스, 플로우, 가드레일을 개발 환경에서 운영 환경으로 승격하기 위해 반복 가능한 IaC(인프라 as 코드) 파이프라인을 원합니다. 아키텍처 검토 중 한 개발자가 미세 조정된 모델이 콘솔 플레이그라운드에 보이지 않는 이유를 묻고, 보안 팀은 IAM 사용자 액세스 키가 하드코딩된 초안 스크립트를 문제로 제기합니다. 여러분은 각 단계에 맞는 개발자 도구를 고르고, 안전한 자격 증명과 인프라 관행을 세워야 합니다.
:::

## 알아야 할 핵심 내용

### IDE의 Amazon Q Developer

Amazon Q Developer는 Amazon Bedrock 위에 구축된 생성형 AI 대화형 어시스턴트입니다(Bedrock 자동 남용 탐지 포함). AWS 아키텍처, 문서, 리소스, 모범 사례 지식으로 보강되어 있습니다. 지원되는 IDE(Visual Studio Code, JetBrains IDE, AWS Toolkit을 통한 Visual Studio, 미리 보기 중인 Eclipse)에서 개발자는 코드에 대해 대화하고, 인라인 코드 완성을 받고, 새 코드를 생성하고, 보안 취약점을 검사하고, 코드 업그레이드, 디버깅, 최적화를 실행할 수 있습니다. 개인 개발자는 AWS 계정 없이 AWS Builder ID로 무료 로그인할 수 있고, 조직은 Amazon Q Developer Pro 구독을 사용할 수 있습니다. AWS가 문서화한 두 가지 제품 변경 사항도 알아 두세요. AWS Management Console에서 이전에 Q Developer라고 표시되던 콘솔 채팅 환경은 이제 AWS assistant입니다. 또한 AWS는 2027년 4월 30일에 Amazon Q Developer IDE 플러그인 지원을 종료할 계획이며, 에이전트 코딩, 채팅, MCP 지원에는 Kiro를 권장합니다.

### Bedrock 콘솔 플레이그라운드

Amazon Bedrock 콘솔에는 애플리케이션 코드를 작성하기 전에 지원되는 파운데이션 모델에 대해 프롬프트를 빠르게 실험하고 응답을 테스트할 수 있는 플레이그라운드가 내장되어 있습니다. 다만 플레이그라운드에는 분명한 제한이 있습니다. **사용자 지정 모델**(예: 미세 조정된 이미지 생성 모델)은 콘솔 플레이그라운드에서 지원되지 않습니다. 모델을 사용자 지정하고 Provisioned Throughput을 구매한 뒤에는, 콘솔 플레이그라운드가 아니라 Bedrock API를 통해 프로그래밍 방식으로 테스트하고 호출해야 합니다.

### AWS SDK, CLI, 프로그래밍 방식 자격 증명 관리

콘솔 테스트에서 애플리케이션 코드로 넘어가려면 AWS는 AWS Command Line Interface(AWS CLI), 언어별 AWS SDK, Amazon SageMaker AI 노트북을 제공합니다. AWS SDK는 모든 요청마다 다음 세 가지 핵심 작업을 자동으로 처리하여 반복 코드를 없애 줍니다:

1. **서비스 요청에 암호학적으로 서명하기**(SigV4).
2. **설정된 재시도 모드와 백오프 규칙에 따라 실패한 요청을 재시도하기.**
3. **오류 응답을 해당 언어의 예외 타입으로 처리하기.**

프로그래밍 방식 액세스에는 엄격한 자격 증명 관리 원칙을 따라야 합니다. 개발이나 애플리케이션 호출에 AWS 계정 루트 사용자 자격 증명을 절대 쓰지 마세요. 루트에는 MFA를 켜고, 루트가 필요한 작업에만 남겨 두세요. 애플리케이션 리포지토리 안에 실제 액세스 키나 자격 증명 파일을 절대 넣지 마세요. 컴퓨팅 환경에는 IAM 역할을 통한 임시 자격 증명을, CLI나 SDK를 쓰는 개발자에게는 AWS IAM Identity Center를 통한 워크포스 ID를 우선 사용하세요. IAM 사용자 액세스 키를 어쩔 수 없이 써야 한다면, `aws:CurrentTime`에 조건을 건 인라인 거부 정책으로 수명을 제한하세요(IAM은 키를 12시간으로 제한할 것을 권장합니다). 임시 자격 증명을 갖춘 뒤에는 IAM 사용자를 제거하세요. 개발자 역할이나 사용자가 Bedrock 호출과 함께 마켓플레이스 기반 모델을 구독할 수 있게 하려면, `AmazonBedrockFullAccess`나 최소 권한으로 범위가 정해진 정책 같은 Bedrock 권한과 함께 `aws-marketplace:ViewSubscriptions`, `aws-marketplace:Subscribe`, `aws-marketplace:Unsubscribe` 권한을 붙이세요.

### 빠른 테스트용 Bedrock API 키와 운영용 키

Amazon Bedrock API 키를 쓰면 클라이언트에 SigV4 IAM 자격 증명을 설정하지 않고도 베어러 토큰(`AWS_BEARER_TOKEN_BEDROCK` 환경 변수 또는 `Authorization: Bearer` 헤더)으로 HTTP나 SDK 요청을 인증할 수 있습니다. API 키 문서에서 다루듯이, **장기 API 키**는 `iam:CreateServiceSpecificCredential`(`ServiceName="bedrock.amazonaws.com"`)로 IAM 사용자에 묶이며, 빠른 탐색 용도로만 쓰고 운영에는 절대 쓰지 않도록 되어 있습니다. **단기 API 키**는 호출하는 IAM 주체의 권한을 상속하고, 최대 12시간(또는 세션이 끝날 때까지) 만료되며, 하나의 AWS 리전으로 범위가 제한됩니다. `aws-bedrock-token-generator`(`provide_token()`)로 자동 갱신되므로, 운영에서 베어러 토큰 인증이 필요할 때 적합합니다.

### AWS CloudFormation으로 하는 인프라 as 코드

수동 콘솔 구성은 프로토타입 하나에는 충분하지만, 생성형 AI 스택을 계정과 리전 전체에 안정적으로 승격하려면 AWS CloudFormation이 필요합니다. 리소스를 CloudFormation 템플릿에 한 번 기술해 두면, 팀은 개발, 스테이징, 운영 계정에 동일한 구성을 반복해서 프로비저닝할 수 있습니다. Amazon Bedrock은 두 가지 CloudFormation 리소스 네임스페이스를 제공합니다:

- **`AWS::Bedrock`**: 에이전트, 지식 베이스, 플로우, 가드레일, 프롬프트를 포함한 컨트롤 플레인 리소스입니다.
- **`AWS::BedrockMantle`**: `bedrock-mantle` 엔드포인트에서 프로젝트를 관리합니다.

CloudFormation 템플릿을 버전 관리되는 Prompt management, Bedrock Flows, Guardrails와 함께 쓰면, 콘솔 드리프트 없이 반복 가능하고 감사 가능한 배포를 보장할 수 있습니다.

## 실무 작동 방식

팀의 로컬 빠른 시작 단계에서는, IAM 사용자 액세스 키를 내장하는 대신 개발자에게 임시 IAM Identity Center 접근을 주거나, 활성 IAM 세션에서 만든 단기 토큰으로 베어러 인증을 안전하게 테스트하게 하세요. 한편 레거시 IAM 테스트 사용자에는 시간 제한 안전장치를 두고, 마켓플레이스 구독 권한은 IAM JSON으로 깔끔하게 부여하세요:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "MarketplaceBedrock",
      "Effect": "Allow",
      "Action": [
        "aws-marketplace:ViewSubscriptions",
        "aws-marketplace:Unsubscribe",
        "aws-marketplace:Subscribe"
      ],
      "Resource": "*"
    }
  ]
}
```

자격 증명을 Git에 커밋하지 않고 Python에서 빠른 베어러 토큰 호출을 테스트해야 할 때는, 활성 세션에서 단기 키를 생성한 뒤 `AWS_BEARER_TOKEN_BEDROCK` 또는 토큰 생성기 헬퍼로 전달하세요:

```python
import os
import boto3
from aws_bedrock_token_generator import provide_token

MODEL_ID = "MODEL_ID"

os.environ["AWS_BEARER_TOKEN_BEDROCK"] = provide_token()

client = boto3.client("bedrock-runtime", region_name="us-east-1")
response = client.converse(
    modelId=MODEL_ID,
    messages=[{"role": "user", "content": [{"text": "List three Bedrock developer tools."}]}],
)
print(response["output"]["message"]["content"][0]["text"])
```

프롬프트와 가드레일이 테스트를 통과하면, 컨트롤 플레인 구성 요소를 `AWS::Bedrock` 아래(그리고 Mantle 프로젝트 리소스는 `AWS::BedrockMantle` 아래)에서 CloudFormation 템플릿으로 코드화하세요. 그러면 스테이징과 운영 스택이 리전과 계정 전반에 동일하게 배포됩니다.

### 알맞은 Bedrock 개발자 도구 고르기

| 도구 | 단계 | 주요 기능 | 핵심 제한 또는 규칙 |
|---|---|---|---|
| Bedrock 플레이그라운드 | 초기 프로토타이핑 | 콘솔에서 대화형 프롬프트 테스트 | 사용자 지정 모델을 지원하지 않음 |
| Amazon Q Developer(IDE) | 구현과 리팩터링 | 코드 완성, 채팅, 보안 검사, 업그레이드 | IDE 플러그인 지원 종료일 2027년 4월 30일 |
| 단기 API 키 | 빠른 API 테스트 또는 베어러 인증 | 최대 12시간의 자동 갱신 베어러 토큰 | 생성된 리전으로 범위가 제한됨 |
| 장기 API 키 | 개인 탐색 전용 | IAM 사용자 서비스별 자격 증명 | 운영 워크로드에는 권장하지 않음 |
| AWS SDK와 CLI | 애플리케이션 통합 | 요청 서명, 재시도, 오류 처리 자동화 | IAM 역할이나 Identity Center 자격 증명을 우선 |
| AWS CloudFormation | 스테이징과 운영 배포 | 반복 가능한 템플릿(`AWS::Bedrock`, `AWS::BedrockMantle`) | 컨트롤 플레인과 Mantle 프로젝트 리소스를 포함 |

:::predict 증거: 관리형 런타임에서 서비스가 Bedrock에 접근해야 하며, 배포 검토에서 컨테이너 환경 변수에 장기 API key를 저장하는 방식이 거부됩니다. 어떤 자격 증명 방식이 적절합니까?
런타임에 할당된 IAM 역할을 사용하고 서비스에 필요한 Bedrock 작업과 리소스만 허용합니다. AWS SDK가 임시 역할 자격 증명을 가져오게 합니다. 이렇게 하면 지속적으로 유효한 bearer key를 배포하지 않고, 일반적인 IAM 정책 검토 절차에서 접근을 관리할 수 있습니다.
:::

:::warning 흔한 실수
- **콘솔 플레이그라운드에서 사용자 지정 모델을 테스트하려는 것.** Provisioned Throughput이 있는 미세 조정 모델이나 사용자 지정 모델은 플레이그라운드에서 지원되지 않으며, API로 프로그래밍 방식으로 호출해야 합니다.
- **IAM 사용자 액세스 키나 장기 Bedrock API 키를 코드에 하드코딩하는 것.** 소스 파일이나 공유된 평문 자격 증명 파일의 자격 증명은 노출 위험이 있습니다. IAM 역할, IAM Identity Center, 또는 자동 갱신되는 단기 토큰을 쓰세요.
- **서드파티 모델에 필요한 AWS Marketplace 권한을 잊는 것.** `AmazonBedrockFullAccess`가 있어도 모델을 구독하려면 `aws-marketplace:ViewSubscriptions`, `aws-marketplace:Subscribe`, `aws-marketplace:Unsubscribe`가 필요합니다.
- **운영 환경에서 Bedrock 리소스를 수동으로 만드는 것.** 콘솔에서 클릭하며 만들면 환경 간 드리프트가 생깁니다. 에이전트, 지식 베이스, 플로우, 가드레일, 프롬프트는 `AWS::Bedrock` CloudFormation 템플릿에 정의하세요.
- **단기 API 키를 여러 AWS 리전에서 재사용하는 것.** 단기 키는 생성된 리전에서만 작동합니다. 리전을 바꿀 때는 새 토큰을 생성하세요.
:::

:::exam-lens 시험 핵심 포인트
- AWS SDK가 자동으로 처리하는 것(암호화 서명, 재시도, 오류 처리)과 권장 자격 증명 계층(IAM 사용자 키보다 IAM 역할과 IAM Identity Center를 우선하며, 루트는 절대 사용하지 않음)을 알아 두세요.
- 콘솔 플레이그라운드는 사용자 지정 모델을 제외하며, 이들은 Provisioned Throughput과 함께 프로그래밍 방식의 API 호출이 필요하다는 점을 알아 두세요.
- IDE에서 Amazon Q Developer의 역할(Bedrock 기반, Builder ID 로그인, 보안 검사, 코드 업그레이드, 2027년 4월 30일 IDE 플러그인 지원 종료 후 Kiro로의 전환)을 알아 두세요.
- Bedrock용 두 가지 CloudFormation 네임스페이스(에이전트, 지식 베이스, 플로우, 가드레일, 프롬프트용 `AWS::Bedrock`, Mantle 프로젝트용 `AWS::BedrockMantle`)를 알아 두세요.
- 단기 대 장기 Bedrock API 키와 Marketplace 구독 권한이 IAM과 어떻게 작동하는지 알아 두세요.
:::

## 요약

- 빠른 기반 모델 프로토타이핑에는 콘솔 플레이그라운드를 쓰고, 사용자 지정 모델을 평가할 때는 프로그래밍 방식의 API 호출로 바꾸세요.
- 코드 생성, 보안 검사, 디버깅, 업그레이드에는 IDE의 Amazon Q Developer를 쓰되, 콘솔 환경은 이제 AWS assistant라는 점에 유의하세요.
- AWS SDK에 의존해 자동 요청 서명, 재시도, 오류 처리를 얻고, 정적 키 대신 IAM 역할, IAM Identity Center, 또는 단기 베어러 토큰으로 인증하세요.
- 장기 Bedrock API 키는 탐색 도구로만 취급하고, 공유 환경에서는 단기 키나 IAM 역할 인증을 강제하세요.
- 일관된 다중 계정 및 다중 리전 배포를 위해, 컨트롤 플레인 Bedrock 리소스(`AWS::Bedrock`)와 Mantle 프로젝트(`AWS::BedrockMantle`)를 AWS CloudFormation으로 프로비저닝하세요.
