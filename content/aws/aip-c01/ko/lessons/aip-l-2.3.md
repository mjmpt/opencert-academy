---
id: aip-l-2.3
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.3
lang: ko
title: API Gateway, EventBridge, VPC 엔드포인트를 활용한 엔터프라이즈 통합
summary: Amazon API Gateway, Amazon EventBridge 작업 상태 이벤트, AWS PrivateLink 인터페이스 VPC 엔드포인트로 비공개 이벤트 기반 엔터프라이즈 생성형 AI 아키텍처를 설계합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/welcome.html
  title: What is Amazon API Gateway?
  checked: 2026-12-06
  expect:
  - stateless client-server communication
  - Amazon Cognito user pools
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-eventbridge.html
  title: Monitor Amazon Bedrock job state changes using Amazon EventBridge
  checked: 2026-12-06
  expect:
  - GetModelCustomizationJob
  - GetModelInvocationJob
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
  - bedrock-agent-runtime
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
한 기업 헬스케어 그룹이 내부 임상의 포털과 야간 문서 파이프라인에 생성형 AI 기능을 통합하고 있습니다. 보안 아키텍트는 추론과 지식 베이스 호출이 퍼블릭 인터넷을 완전히 벗어나야 하고, 웹 클라이언트는 AWS WAF 검사를 거치는 기존 Amazon Cognito 사용자 풀로 인증해야 하며, Bedrock 작업이 완료되면 백오피스 배치 워크플로가 하위 알림을 자동으로 보내야 한다고 요구합니다. 여러분은 Amazon API Gateway, Amazon EventBridge, AWS PrivateLink 인터페이스 VPC 엔드포인트를 사용해 통합 계층을 설계해야 합니다.
:::

## 알아야 할 핵심 내용

### 애플리케이션 프런트 도어로서의 Amazon API Gateway

Amazon API Gateway는 AWS Lambda, Amazon EC2, 웹 백엔드에서 실행되는 백엔드 서비스에 접근하는 애플리케이션을 위한 관리형 프런트 도어 역할을 합니다. 트래픽 관리, 권한 부여, 모니터링, 버전 관리에 걸쳐 수십만 건의 동시 호출을 처리합니다. API Gateway는 AWS Lambda 프록시 통합과 함께 AWS 서버리스 인프라의 애플리케이션 대면 계층을 이룹니다.

클라이언트 상호작용 패턴에 맞게 API 유형을 고르세요:

- **REST 및 HTTP API.** HTTP 위에서 동작하며 표준 HTTP 메서드(`GET`, `POST`, `PUT`, `PATCH`, `DELETE`)를 사용하는 **무상태 클라이언트-서버 통신**을 위한 것입니다.
- **WebSocket API.** 상태를 유지하는 전이중 통신을 구현하며, 들어오는 메시지를 메시지 내용에 따라 라우팅합니다. 대화형 스트리밍이나 지속형 채팅 연결에 알맞습니다.

엔터프라이즈 거버넌스와 보안을 위해 API Gateway는 IAM 정책, Lambda 권한 부여자 함수, **Amazon Cognito 사용자 풀**, **AWS WAF**(웹 익스플로잇 방어), **AWS X-Ray**(지연 시간 추적), **AWS CloudTrail**(API 사용 및 변경 감사), **Amazon CloudWatch**(액세스/실행 로깅 및 경보), 사용자 지정 도메인 이름, 카나리 릴리스 배포, AWS CloudFormation 템플릿과 기본적으로 통합됩니다.

### Amazon EventBridge 기반 이벤트 중심 워크플로

오래 걸리는 Bedrock 작업은 촘촘한 폴링 루프에 의존해서는 안 됩니다. `GetModelCustomizationJob`이나 `GetModelInvocationJob`을 반복 호출하면 컴퓨팅을 낭비하고 API 속도 제한 오류의 위험이 있습니다. 대신 Amazon Bedrock은 작업 상태 변경 이벤트를 최선 노력(best-effort) 방식으로 거의 실시간에 **Amazon EventBridge**에 보냅니다. AWS 서비스 이벤트를 EventBridge에서 받는 데는 요금이 들지 않습니다.

현재 문서화된 Bedrock의 EventBridge 이벤트는 두 가지 작업 범주를 다룹니다:

- **모델 사용자 지정 작업**(콘솔이나 `GetModelCustomizationJob`에서 보이는 상태와 일치).
- **배치 추론 작업**(콘솔이나 `GetModelInvocationJob`에서 보이는 상태와 일치).

상태 변경 패턴과 일치하는 EventBridge 규칙을 정의하면, 하위 워크플로가 API를 폴링하지 않고도 완료 알림을 보내거나, 후처리 Lambda 함수를 실행하거나, 실패 알림을 라우팅할 수 있습니다.

### Amazon VPC와 AWS PrivateLink로 데이터 보호하기

Amazon VPC 안에 워크로드를 격리하면 퍼블릭 인터넷을 통한 데이터 노출을 막고, 보안 팀이 **VPC 흐름 로그**를 사용해 작업 컨테이너로 드나드는 네트워크 트래픽을 감사할 수 있습니다. Amazon Bedrock은 모델 사용자 지정 작업, 배치 추론 작업, Amazon Bedrock 지식 베이스(인터페이스 엔드포인트를 통해 Amazon OpenSearch Serverless에 연결)에 대한 VPC 보호를 지원합니다. Bedrock 작업용 VPC를 구성할 때는 엔드포인트 라우팅 테이블의 **기본 DNS 설정**을 유지하여 표준 Amazon S3 URL이 올바르게 확인되도록 하세요.

VPC에서 호스팅되는 애플리케이션(예: 퍼블릭 IP 주소가 없는 프라이빗 Lambda 함수나 EC2 서비스)을 인터넷 게이트웨이, NAT 장치, VPN, AWS Direct Connect 없이 Bedrock에 연결하려면 **AWS PrivateLink**로 구동되는 **인터페이스 VPC 엔드포인트**를 만드세요. PrivateLink는 선택한 서브넷 안의 여러 가용 영역에 요청자 관리형 엔드포인트 네트워크 인터페이스를 프로비저닝합니다. 격리 외에도, VPC 인터페이스 엔드포인트를 통해 트래픽을 AWS 네트워크 안에 두면 NAT 게이트웨이와 인터넷 게이트웨이의 데이터 송신 요금을 피할 수 있습니다.

### Bedrock 인터페이스 엔드포인트 서비스 이름, DNS, 정책

Amazon Bedrock은 API 영역별로 별도의 PrivateLink 서비스 이름을 제공합니다(여러 가용 영역에서 사용 가능). 또한 `us-east-1`, `us-east-2`, `us-west-2`, `ca-central-1`, `us-gov-east-1`, `us-gov-west-1`에서는 FIPS 변형도 제공합니다:

- `com.amazonaws.{region}.bedrock`(컨트롤 플레인)
- `com.amazonaws.{region}.bedrock-runtime`(런타임 추론)
- `com.amazonaws.{region}.bedrock-mantle`(Mantle 엔드포인트 API)
- `com.amazonaws.{region}.bedrock-agent`(Agents 빌드 타임 API)
- `com.amazonaws.{region}.bedrock-agent-runtime`(**`bedrock-agent-runtime`**을 통한 Agents 및 지식 베이스 런타임)
- `com.amazonaws.{region}.bedrock-fips` 및 `com.amazonaws.{region}.bedrock-runtime-fips`(FIPS 준수)

DNS 구성에 따라 기존 애플리케이션 코드를 바꿀지가 결정됩니다:

- **프라이빗 DNS 사용.** VPC 엔드포인트에서 **Enable Private DNS Name**을 선택하면, 표준 리전 DNS 이름(예: `bedrock-runtime.{region}.amazonaws.com`, `bedrock-mantle.{region}.api.aws`)이 코드 변경 없이 자동으로 프라이빗 인터페이스 엔드포인트를 통해 라우팅됩니다.
- **프라이빗 DNS 사용 안 함.** CLI 또는 SDK 호출에서 AWS CLI는 `--endpoint-url`을, `boto3`는 `endpoint_url`을 명시적으로 지정하여 대상을 `https://{vpce-id}.bedrock-runtime.{region}.vpce.amazonaws.com`으로 바꿔야 합니다.

마지막으로 기본 정책이 지나치게 허용적이라면, 사용자 지정 **VPC 엔드포인트 정책**(인터페이스 엔드포인트에 붙는 리소스 기반 IAM 정책)을 연결하세요. 엔드포인트 정책은 이 엔드포인트를 통과할 수 있는 주체(AWS 계정, IAM 사용자, IAM 역할), 작업(예: `bedrock:InvokeModel`, `bedrock:InvokeModelWithResponseStream`, `bedrock-mantle:CreateInference`), 리소스를 제한합니다.

## 실무 작동 방식

프라이빗 `bedrock-runtime` 인터페이스 엔드포인트에서 최소 권한을 적용하려면, 기본 전체 접근 정책 대신 추론 작업만 허용하는 사용자 지정 VPC 엔드포인트 정책을 연결하세요:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Principal": "*",
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": "*"
    }
  ]
}
```

프라이빗 DNS를 끈 세그먼트된 VPC에서는 프라이빗 서브넷 안의 AWS Lambda 함수가 `endpoint_url`을 사용해 인터페이스 엔드포인트를 명시적으로 지정합니다:

```python
import boto3

MODEL_ID = "MODEL_ID"

client = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    endpoint_url="https://vpce-029dea71225152fde.bedrock-runtime.us-east-1.vpce.amazonaws.com",
)

response = client.converse(
    modelId=MODEL_ID,
    messages=[{"role": "user", "content": [{"text": "Summarize discharge instructions."}]}],
)
print(response["output"]["message"]["content"][0]["text"])
```

임상의 및 배치 아키텍처에서 구성 요소는 다음과 같이 깔끔하게 연결됩니다:

1. **진입 및 인증:** 임상의 포털은 AWS WAF, Amazon Cognito 사용자 풀, CloudWatch 로깅, X-Ray 추적으로 보호되는 Amazon API Gateway REST 또는 WebSocket API를 호출합니다.
2. **컴퓨팅에서 Bedrock으로 가는 프라이빗 경로:** 프라이빗 VPC 서브넷 안의 Lambda 프록시 통합이 AWS PrivateLink 인터페이스 엔드포인트를 통해 `bedrock-runtime`과 `bedrock-agent-runtime`을 호출합니다. 퍼블릭 인터넷 경유와 NAT 송신 요금을 피합니다.
3. **비동기 작업 오케스트레이션:** 야간 배치 추론과 모델 사용자 지정 작업은 상태 변경을 Amazon EventBridge로 내보내며, `GetModelInvocationJob`이나 `GetModelCustomizationJob`을 폴링하지 않고도 하위 알림을 트리거합니다.

### 엔터프라이즈 통합 구성 요소 비교

| 구성 요소 | 주요 역할 | 보안 및 관측 가능성 | 운영 이점 |
|---|---|---|---|
| API Gateway(REST/HTTP) | 웹과 Lambda 프록시를 위한 무상태 프런트 도어 | Cognito, IAM, Lambda 권한 부여자, WAF, CloudTrail, X-Ray | 트래픽 관리, 스로틀링, 카나리 롤아웃 |
| API Gateway(WebSocket) | 상태를 유지하는 전이중 클라이언트 메시징 | IAM, Lambda 권한 부여자, CloudWatch 실행 로그 | 실시간 상호작용을 위한 콘텐츠 기반 라우팅 |
| Amazon EventBridge | 거의 실시간 작업 상태 이벤트 라우팅 | IAM 리소스 규칙; AWS 이벤트는 무료 | 폴링 루프와 속도 제한 급증을 없앰 |
| PrivateLink VPC 엔드포인트 | VPC에서 Bedrock으로 가는 프라이빗 네트워크 경로 | 엔드포인트 IAM 정책, VPC 흐름 로그, 선택적 FIPS | 인터넷/NAT 게이트웨이가 필요 없음; 데이터 송신 비용 절감 |

:::predict 서비스팀은 티켓 어시스턴트용 공개 HTTPS 진입점이 필요하고 모델 호출은 비공개 AWS 연결을 사용해야 합니다. 두 경계를 각각 어떤 구성 요소로 처리해야 합니까?
애플리케이션의 진입점에는 API Gateway를 두고, 비공개 모델 API traffic에는 PrivateLink를 사용하는 Bedrock interface VPC 엔드포인트를 사용합니다. 의도한 접근 방식에 맞춰 엔드포인트 DNS와 정책을 구성한 다음, 요청 경로 밖에서도 계속 실행해야 하는 작업에만 event-driven 워크플로를 사용합니다. 이렇게 하면 client 진입과 비공개 서비스 접근을 명확히 구분할 수 있습니다.
:::
```oca-lab
{
  "id": "aip23-private-integration-v1",
  "type": "branch",
  "title": "비공개 모델 요청 경로 설정",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "브라우저 기반 티켓 어시스턴트는 백엔드 서비스에 도달하기 전에 HTTPS 애플리케이션 진입점이 필요합니다. 어떤 구성 요소가 그 진입점을 맡아야 합니까?",
      "choices": [
        {
          "label": "애플리케이션 진입점에 API Gateway를 둡니다.",
          "verdict": "best",
          "outcome": "client 요청에 관리형 HTTPS 진입점이 제공됩니다.",
          "explain": "API Gateway가 애플리케이션 API 경계를 담당합니다.",
          "next": "second"
        },
        {
          "label": "모델 엔드포인트를 브라우저 애플리케이션 API로 직접 노출합니다.",
          "verdict": "avoid",
          "outcome": "설계가 의도된 애플리케이션 진입점을 건너뜁니다.",
          "explain": "이 lesson은 애플리케이션 ingress 역할을 API Gateway에 할당합니다."
        }
      ]
    },
    "second": {
      "prompt": "Backend 모델 호출은 VPC에서 비공개 연결을 사용해야 합니다. 팀은 어떤 network 경로를 구성해야 합니까?",
      "choices": [
        {
          "label": "공개 인터넷으로 백엔드 호출을 보내고 애플리케이션 인증에만 의존합니다.",
          "verdict": "avoid",
          "outcome": "모델 traffic이 요청된 비공개 경로를 사용하지 않습니다.",
          "explain": "애플리케이션 인증만으로 비공개 network 연결이 만들어지지는 않습니다."
        },
        {
          "label": "AWS PrivateLink를 통한 Bedrock interface VPC 엔드포인트를 사용하고 DNS와 정책을 구성합니다.",
          "verdict": "best",
          "outcome": "Backend 모델 traffic이 비공개 엔드포인트 경로를 따릅니다.",
          "explain": "interface 엔드포인트는 비공개 서비스 접근을 제공하고 DNS와 엔드포인트 정책이 사용을 제어합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **워크로드가 Agents나 지식 베이스도 호출하는데 `bedrock-runtime`만 만드는 것.** Agents와 지식 베이스 런타임 호출에는 `com.amazonaws.{region}.bedrock-agent-runtime`이 필요하고(빌드 타임 호출에는 `bedrock-agent`가 필요), `bedrock-mantle`에는 자체 `bedrock-mantle` 인터페이스 엔드포인트가 필요합니다.
- **`endpoint_url`을 바꾸지 않은 채 프라이빗 DNS를 끈 상태로 두는 것.** **Enable Private DNS Name**이 없으면 표준 SDK 호출은 여전히 퍼블릭 리전 엔드포인트를 확인하려고 하며, 격리된 서브넷에서 실패합니다.
- **`bedrock-mantle` VPC 엔드포인트 정책에 잘못된 IAM 작업을 쓰는 것.** Mantle 엔드포인트는 `bedrock:InvokeModel`이 아니라 `bedrock-mantle:CreateInference`를 요구합니다.
- **기본 VPC 라우팅 테이블 DNS 설정을 덮어쓰는 것.** 기본 DNS 설정을 바꾸면 Bedrock VPC 작업 중 표준 Amazon S3 URL 확인이 깨집니다.
- **`GetModelInvocationJob`이나 `GetModelCustomizationJob`을 촘촘한 루프로 폴링하는 것.** EventBridge가 상태 변경을 자동으로 전달하는데도 폴링하면 스로틀링 위험이 있고 Lambda 실행 시간을 낭비합니다.
:::

:::exam-lens 시험 핵심 포인트
- API Gateway 프런트 도어 기능(무상태 REST/HTTP 대 상태 유지 WebSocket, Cognito/IAM/Lambda 권한 부여자, WAF, X-Ray, CloudTrail, 카나리 배포, Lambda 프록시 통합)을 알아 두세요.
- EventBridge가 Bedrock 모델 사용자 지정 작업과 배치 추론 작업에 대한 거의 실시간 최선 노력 상태 변경을 받으며, AWS 이벤트는 요금이 없다는 점을 알아 두세요.
- 다섯 가지 Bedrock PrivateLink 엔드포인트 서비스 접미사(`bedrock`, `bedrock-runtime`, `bedrock-mantle`, `bedrock-agent`, `bedrock-agent-runtime`), FIPS 변형, `Enable Private DNS Name` 대 `endpoint_url`, VPC 흐름 로그, 사용자 지정 엔드포인트 정책을 알아 두세요.
- Bedrock 트래픽을 PrivateLink 인터페이스 엔드포인트로 보내면 NAT 게이트웨이와 인터넷 게이트웨이의 송신 비용이 사라진다는 점을 알아 두세요.
:::

## 요약

- Amazon API Gateway는 Cognito/IAM/Lambda 권한 부여, WAF 보호, 카나리 배포, X-Ray 추적을 갖춘 확장 가능한 프런트 도어를 생성형 AI 앱에 제공합니다.
- Amazon EventBridge는 거의 실시간 Bedrock 작업 상태 변경으로 워크플로를 트리거하여 `GetModelCustomizationJob`과 `GetModelInvocationJob` 폴링을 없앱니다.
- AWS PrivateLink 인터페이스 엔드포인트는 여러 가용 영역에 걸쳐 컨트롤 플레인, 런타임, Mantle, Agent 트래픽을 퍼블릭 인터넷 밖에 둡니다.
- 프라이빗 DNS를 켜면 표준 Bedrock 호스트 이름이 투명하게 라우팅되고, 사용자 지정 VPC 엔드포인트 정책은 어떤 주체와 작업이 프라이빗 엔드포인트를 통과할 수 있는지 강제합니다.
