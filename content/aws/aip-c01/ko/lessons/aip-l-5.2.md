---
id: aip-l-5.2
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-5.2
lang: ko
title: API 오류, 할당량, 에이전트 트레이스, 미세 조정 작업 문제 해결
summary: Amazon Bedrock API 상태 코드, 할당량 스로틀링과 일시적 용량 제한의 차이, VPC 유휴 연결 끊김, 에이전트 오케스트레이션 트레이스, 미세 조정 실패를 진단하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/troubleshooting-api-error-codes.html
  title: Troubleshooting Amazon Bedrock API Error Codes
  checked: 2026-12-06
  expect:
  - transient capacity error
  - fixed idle connection timeout
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/quotas.html
  title: Quotas for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - throttled by requests per minute
  - per-model quota allocations
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-test.html
  title: Test and troubleshoot agent behavior
  checked: 2026-12-06
  expect:
  - PrepareAgent request
  - step-by-step reasoning process
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/fine-tuning-troubleshooting.html
  title: Troubleshooting model customization issues
  checked: 2026-12-06
  expect:
  - conform to JSONL format
  - s3:PutObject permissions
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
Amazon Bedrock에서 실행되는 프로덕션 지원 어시스턴트가 오전 피크 트래픽 동안 실패하기 시작합니다. NAT Gateway를 통해 외부로 나가는 Amazon EKS의 파드들이 HTTP 429, 503, 529 오류를 보고하며, 유휴 상태 후 첫 요청에서는 70초의 콜드 스타트 지연도 발생합니다. 같은 주에 한 개발자가 작업 초안에서 에이전트의 지시사항과 액션 그룹을 업데이트했지만, 테스트 호출은 여전히 이전 구성처럼 동작합니다. 한편 밤사이 실행된 모델 사용자 지정 작업은 학습이 시작되기 전에 검증에서 실패합니다. 계정 할당량 한도와 일시적 용량 오류를 구분하고, 유휴 연결 끊김을 고치고, 에이전트 오케스트레이션 단계를 추적하고, 미세 조정 오류를 분리해야 합니다.
:::

## 알아야 할 핵심 내용

### 할당량 스로틀링과 일시적 용량 오류 구분하기

모든 속도 또는 가용성 오류가 계정 할당량 한도를 가리키는 것은 아닙니다. Amazon Bedrock은 서로 다른 HTTP 상태 코드를 사용하므로, 오류 처리기가 계정 한도와 서비스 전체의 수요 급증을 구분할 수 있습니다.

- **ThrottlingException (HTTP 429).** 요청이 Amazon Bedrock의 계정 할당량을 초과했습니다. Amazon Bedrock 서비스 할당량 콘솔에서 할당된 한도를 확인하세요. 지수 백오프와 무작위 지터를 사용해 재시도하세요. 예측 가능하고 지속적인 처리량이 필요하다면, 모델이 지원하는 경우 Reserved Tier나 Provisioned Throughput을 검토하거나, 계정 관리자 또는 AWS Support를 통해 할당량 증가를 요청하세요.
- **ServiceUnavailable (HTTP 503).** 서비스에 일시적으로 높은 수요나 용량 제약이 있으며, 계정 할당량이나 속도 제한이 원인이 아닙니다. 지수 백오프와 무작위 지터로 재시도하고, AWS Service Health Dashboard를 확인하며, 문제가 지속되면 리전을 바꾸고, 교차 리전 추론을 활성화하거나, 안정적인 용량을 위해 Reserved Tier나 Provisioned Throughput을 사용하세요.
- **overloaded_error (HTTP 529).** 모델에 일시적으로 서빙 용량이 부족합니다. 503과 마찬가지로 계정 할당량 거부가 아니라 일시적인 용량 오류입니다. 지수 백오프와 무작위 지터로 재시도하고, `Retry-After` 헤더가 있으면 따르며, 여러 클라이언트에서 재시도가 동기화되지 않도록 하고, 지원되는 경우 교차 리전 추론으로 트래픽을 라우팅하세요.

할당량이 어떻게 적용되는지 이해하면 잘못 향하는 할당량 증가 요청을 막을 수 있습니다. 모델 추론은 토큰 사용량에 대한 할당량을 따르며, 일부 모델은 더 높은 속도로 토큰을 소비합니다. 임베딩 모델은 예외인데, 분당 토큰 수(TPM)가 아니라 분당 요청 수(RPM)로 스로틀되므로, 임베딩에 대한 용량 계획과 증가 요청은 RPM을 대상으로 해야 합니다. 또한 `bedrock-runtime`과 `bedrock-mantle` 엔드포인트는 모델별 할당량을 따로 관리하므로, 같은 기반 모델이라도 한 엔드포인트로 가는 트래픽이 다른 엔드포인트의 할당량을 소비하지 않습니다. 마지막으로, 계정에 할당된 기본 할당량은 지역적 요인, 계정 기간, 사용 이력, 결제 이력, 부정 사용, 승인된 증가에 따라 AWS 일반 참조에 나열된 값보다 낮을 수 있습니다. 할당량 증가는 자동으로 승인되지 않으므로, 먼저 Service Quotas에서 실제 계정 한도를 확인하세요.

### 인증, 검증, 모델 접근 오류 코드

클라이언트 및 구성 오류는 보통 HTTP 400, 403, 404를 반환하며, 재시도만으로는 해결되지 않습니다.

- **IAM 및 서명 실패.** `AccessDeniedException`(HTTP 403)은 IAM 권한이 없거나 임시 보안 자격 증명이 만료되었음을 뜻합니다. `NotAuthorized`(HTTP 400)는 권한 부족, 깨진 역할 신뢰 관계, 또는 제한적인 조직 정책이나 서비스 제어 정책을 뜻합니다. `InvalidClientTokenId`(HTTP 403)는 X.509 인증서나 액세스 키 ID가 AWS 기록에 없다는 뜻이며, 흔히 키를 교체한 뒤에 발생합니다. `IncompleteSignature`(HTTP 400)는 오래된 AWS SDK, 잘못 구성된 자격 증명, 수동 서명 오류를 가리킵니다. `RequestExpired`(HTTP 400)는 타임스탬프가 어긋날 때 발생하므로, 시간대 전반에 걸쳐 시계를 동기화해야 합니다.
- **모델 접근 및 Marketplace 오류.** `FTUFormNotFilled`(HTTP 404)는 계정에 Anthropic 사용 사례 세부 정보 양식이 제출되지 않았을 때 발생합니다. `MPAgreementBeingCreated`(HTTP 403)는 AWS Marketplace 구독이 아직 처리 중이라는 뜻이므로 15분 뒤에 재시도하세요. 15분이 지나도 `AWS Marketplace Agreement Pending after 15 minutes`(HTTP 403)이 남아 있으면 15분마다 재시도하거나 AWS Support Center에 문의해야 합니다. 15분 안에 `AWS Marketplace Agreement Failed within 15 minutes`(HTTP 403)가 발생하면, 흔히 잘못된 결제 수단이나 지리적 위치 제한처럼 근본 원인을 고쳐야 합니다.
- **요청 및 리소스 오류.** `InvalidAction`(HTTP 400)은 작업 이름의 철자가 틀렸거나 SDK나 CLI가 오래되었다는 뜻입니다. `ValidationError`(HTTP 400)는 필수 매개변수가 없거나 값이 허용된 규칙을 벗어났다는 뜻입니다. `ResourceNotFound`(HTTP 404)는 잘못된 모델 ID나 엔드포인트 이름을 나타내므로, `ListFoundationModels`로 로컬 카탈로그를 유지하고 대체 모델로 가는 대비 경로를 만드세요. `InternalFailure`(HTTP 500)는 서버 오류를 뜻하며, 지수 백오프와 무작위 지터로 처리합니다.

### 유휴 또는 장시간 실행 호출의 연결 시간 초과 해결하기

NAT Gateway, 인터페이스 VPC 엔드포인트, 또는 Network Load Balancer 뒤의 Amazon EKS, Amazon ECS, Amazon EC2에서 실행되는 애플리케이션은 유휴 기간 후 연결 재설정이나 70초 이상의 콜드 스타트 지연으로 자주 어려움을 겪습니다. 이런 네트워크 경유 지점은 350초의 고정 유휴 연결 시간 제한을 강제하며, 유휴 TCP 연결을 클라이언트에 알리지 않고 조용히 끊어 버립니다. 풀에 있던 연결이 재사용되면 클라이언트는 소켓을 다시 만들기 전에 OS 수준 TCP 재시도를 기다리며 멈춥니다.

이 문제를 고치려면 두 설정이 함께 작동해야 합니다. 하나만으로는 실패하기 때문입니다.

1. `bedrock-runtime` 클라이언트를 만들 때 `botocore.config`의 `Config(tcp_keepalive=True)`를 전달하여 SDK 클라이언트에서 TCP keep-alive를 활성화합니다.
2. Linux 커널 keep-alive 타이머(`net.ipv4.tcp_keepalive_time`)를 기본값 7200초(2시간)에서 350초보다 충분히 낮은 값(예: 45초)으로 줄입니다. `sysctl -w net.ipv4.tcp_keepalive_time=45`를 사용하세요.

`sysctl` 설정은 EKS와 ECS에서는 파드나 태스크의 `securityContext`, 초기화 컨테이너, 또는 사용자 지정 노드 AMI에 적용하고, EC2에서는 `/etc/sysctl.d/` 아래에 영구 저장하세요.

### 에이전트 테스트와 오케스트레이션 트레이스 검사하기

Amazon Bedrock Agents(이제 Amazon Bedrock Agents Classic)는 신규 가입을 더 이상 받지 않지만, 기존 사용자는 계속 사용할 수 있습니다. 코드로 정의된 에이전트는 Amazon Bedrock AgentCore와 함께 Strands Agents SDK를 사용합니다. Agents Classic에서 편집 내용은 작업 초안(`DRAFT` 버전)에 적용됩니다. 작업 초안을 수정할 때마다, 테스트하기 전에 콘솔에서 **Prepare**를 선택하거나 빌드 시점 엔드포인트에서 `PrepareAgent`를 호출하여 변경 사항을 패키징해야 합니다. 테스트가 오래된 패키지가 아니라 최신 초안을 대상으로 하는지 확인하려면, 콘솔의 `Last prepared time`이나 `GetAgent`가 반환하는 `preparedAt` 타임스탬프를 항상 확인하세요.

AWS CLI는 `InvokeAgent`를 지원하지 않는다는 점에 유의하세요. 콘솔의 Test 창이나, `agentId`, `agentAliasId`(`DRAFT`에는 `TSTALIASID`, 또는 정적 버전 별칭), `sessionId`(영숫자 2~100자), `inputText`를 사용하는 SDK 호출을 사용하세요. 2025년 3월 31일 이후 콘솔에서 만든 에이전트는 스트리밍이 기본으로 활성화되므로, 에이전트 실행 역할에 `bedrock:InvokeModelWithResponseStream`이 필요합니다.

잘못된 동작을 디버그하려면 `InvokeAgent`에서 `enableTrace=True`를 전달하거나, 콘솔에서 **Show trace**를 선택하세요. 트레이스는 에이전트의 단계별 추론 과정, 프롬프트, 추론 설정, 지식 기반 인용, 액션 그룹 호출을 스트리밍합니다. 개별 액션 그룹이나 지식 기반을 `Enabled`와 `Disabled` 사이에서 전환하고, 에이전트를 다시 준비한 뒤 테스트를 다시 실행하여 결함을 격리할 수 있습니다. 액션 그룹이 Lambda 함수 대신 제어 반환을 사용하면, `InvokeAgent`는 `invocationId`와 `invocationInputs`(`ApiInvocationInput` 또는 `FunctionInvocationInput`)를 담은 `ReturnControlPayload`를 반환하므로, 테스트 중에 모의 출력을 제공할 수 있습니다.

### 모델 사용자 지정과 미세 조정 실패 진단하기

미세 조정 작업은 학습이 실행되기 전 S3 접근 검사나 데이터 세트 파싱 중에 자주 실패합니다. 먼저 권한과 리전 정렬을 확인하세요. S3 버킷은 사용자 지정 작업과 같은 리전에 있어야 하며, 서비스 역할의 신뢰 정책은 `bedrock.amazonaws.com`을 허용해야 합니다. `Could not validate GetObject permissions` 같은 오류는 학습 또는 검증 URI에 `s3:GetObject`나 `s3:ListBucket` 권한이 없다는 뜻이며, `Amazon S3 perms missing (PutObject)`는 출력 URI에 `s3:PutObject`가 없다는 뜻입니다. 버킷이 고객 관리형 KMS 키를 사용한다면 역할에 `kms:Decrypt`를 부여하세요.

둘째, 데이터 세트 파일을 검증하세요. `Unable to parse Amazon S3 file`은 파일이 JSONL 형식을 따르지 않는다는 뜻입니다. 모든 줄은 문자열 `"input"`과 `"output"` 키를 포함하는 유효한 JSON이어야 하며, 빈 줄이나 추가 개행이 없어야 합니다. 크기 제한을 넘는 레코드는 `Input size exceeded`(문자 할당량) 또는 토큰 한도 메시지(`Maximum input token count`, `Maximum output token count`, `Max sum of input and output token length`)를 트리거합니다. 마지막으로, `Fine-tuning materials inconsistent with third-party's license terms`는 Anthropic 사용 정책과 충돌하는 학습 레코드를 뜻하고, `Encountered an unexpected error`는 재시도하거나 Support에 에스컬레이션해야 하는 내부 오류를 나타냅니다.

## 실무 작동 방식

유휴 VPC 연결 끊김을 없애고 에이전트 작업 초안을 검사하려면, keep-alive 런타임 클라이언트를 `prepare_agent`, `get_agent`, `invoke_agent` 트레이스와 결합합니다. Linux 호스트나 EKS 파드에서는 먼저 커널 타이머를 낮추세요.

```bash
sysctl -w net.ipv4.tcp_keepalive_time=45
```

그런 다음 Python에서 SDK 클라이언트를 구성하여 풀링된 소켓을 유지하고, `TSTALIASID` 별칭에서 에이전트 트레이스를 스트리밍하세요.

```python
import boto3
from botocore.config import Config

runtime_config = Config(tcp_keepalive=True)
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1", config=runtime_config)

agent_build = boto3.client("bedrock-agent", region_name="us-east-1")
agent_runtime = boto3.client("bedrock-agent-runtime", region_name="us-east-1")

agent_id = "MYAGENTID1"
agent_build.prepare_agent(agentId=agent_id)
agent_info = agent_build.get_agent(agentId=agent_id)
print("Prepared at:", agent_info["agent"].get("preparedAt"))

response = agent_runtime.invoke_agent(
    agentId=agent_id,
    agentAliasId="TSTALIASID",
    sessionId="debugSession01",
    inputText="Check order status for account 1042.",
    enableTrace=True,
)

for event in response["completion"]:
    if "trace" in event:
        print("TRACE:", event["trace"])
    if "chunk" in event:
        print("CHUNK:", event["chunk"]["bytes"].decode("utf-8"))
```

`invoke_agent`를 호출하기 전에 `preparedAt`을 확인하면 `TSTALIASID`가 최신 초안을 실행한다고 보장할 수 있으며, `enableTrace=True`는 모든 오케스트레이션 단계를 실시간으로 드러냅니다.

### 용량, 스로틀링, 시간 초과 실패 비교

| 실패 증상 | 근본 원인 | 진단 점검 | 주요 해결 방법 |
|---|---|---|---|
| HTTP 429 `ThrottlingException` | 계정 RPM 또는 TPM 할당량 초과 | `bedrock-runtime` 또는 `bedrock-mantle`의 Service Quotas 확인 | 지터를 넣은 백오프, Reserved Tier 또는 Provisioned Throughput, 또는 할당량 요청 |
| HTTP 503 `ServiceUnavailable` | 일시적인 서비스 고수요 또는 용량 한도 | AWS Service Health Dashboard 확인 | 지터를 넣은 백오프, 교차 리전 추론, 또는 리전 전환 |
| HTTP 529 `overloaded_error` | 일시적인 모델 서빙 용량 부족 | `Retry-After` 응답 헤더 확인 | 지터를 넣은 백오프, 클라이언트 재시도 분산, 교차 리전 추론 |
| 70초 이상 멈춤 또는 재설정 | NAT, VPC 엔드포인트, NLB의 350초 유휴 TCP 끊김 | VPC에서 유휴 연결 풀 동작 확인 | `tcp_keepalive=True`와 `net.ipv4.tcp_keepalive_time=45`를 함께 설정 |

:::predict client가 임베딩 모델에서 HTTP 429 응답을 받지만 토큰 사용량은 적습니다. 운영자는 어떤 quota를 확인해야 합니까?
임베딩 모델의 분당 요청 quota를 확인하십시오. 이 문제 해결 사례에서는 임베딩 모델에 RPM이 적용되므로 토큰 사용량이 적어도 요청률 제한을 받지 않는다는 뜻은 아닙니다.
:::

:::warning 흔한 실수
- **임베딩 모델에 대해 TPM 증가를 요청하는 것.** 임베딩 모델은 분당 토큰 수(TPM)가 아니라 분당 요청 수(RPM)로 스로틀되므로, 용량은 RPM 할당량에 요청해야 합니다.
- **Linux 커널을 조정하지 않고 SDK keep-alive만 활성화하는 것.** Linux 기본값이 `net.ipv4.tcp_keepalive_time=7200`이므로, `tcp_keepalive=True`만으로는 NAT나 VPC 엔드포인트의 350초 시간 제한 전에 keep-alive가 동작하지 않습니다.
- **`PrepareAgent`를 호출하지 않고 에이전트 초안을 테스트하는 것.** 작업 초안의 편집은 에이전트를 준비하고 `preparedAt`을 확인하기 전까지 적용되지 않습니다.
- **AWS CLI에서 `InvokeAgent`를 테스트하려고 하는 것.** AWS CLI는 `InvokeAgent`를 지원하지 않습니다. 콘솔 Test 창이나 AWS SDK를 사용하세요.
- **미세 조정 데이터 세트에 빈 줄이나 KMS 권한 누락을 남기는 것.** 빈 줄은 JSONL 파싱을 깨뜨리고, 고객 관리형 KMS 버킷은 `s3:GetObject`, `s3:ListBucket`, `s3:PutObject`와 함께 `kms:Decrypt`가 필요합니다.
:::

:::exam-lens 시험 핵심 포인트
- HTTP 429 `ThrottlingException`(계정 할당량)과 HTTP 503 `ServiceUnavailable` 또는 HTTP 529 `overloaded_error`(일시적인 서비스 또는 모델 용량)의 정확한 차이, 그리고 `bedrock-runtime`과 `bedrock-mantle`이 할당량을 따로 추적한다는 점을 알아야 합니다.
- 임베딩 모델은 TPM 할당량이 아니라 RPM 할당량을 사용하며, 할당량 증가는 자동이 아니라는 점을 기억하세요.
- VPC 유휴 연결 시간 제한 해결의 두 부분(`tcp_keepalive=True`와 350초보다 낮은 OS `net.ipv4.tcp_keepalive_time`)을 모두 알아야 합니다.
- 에이전트 테스트 수명 주기(`DRAFT`, `PrepareAgent`, `GetAgent`의 `preparedAt`, `TSTALIASID`, `enableTrace=True`, 액션 그룹이나 지식 기반 전환)와, 미세 조정 실패를 위한 S3, KMS, JSONL, 토큰 한도 검사를 알아야 합니다.
:::

## 요약

- 계정 스로틀링(429)과 일시적 용량 오류(503, 529)를 구분하고, 할당량 증가를 요청하기 전에 Service Quotas에서 실제 RPM 또는 TPM 한도를 확인하세요.
- 400, 403, 404 클라이언트 오류는 IAM 정책, 신뢰 관계, 시스템 시계, Anthropic FTU 또는 Marketplace 계약, 모델 ID를 고쳐서 해결합니다.
- `Config(tcp_keepalive=True)`와 `net.ipv4.tcp_keepalive_time=45`를 짝지어, NAT Gateway, VPC 엔드포인트, NLB의 350초 유휴 재설정을 막으세요.
- 에이전트 동작을 디버그할 때는 항상 `PrepareAgent`를 호출하고 `preparedAt`을 확인한 뒤, `enableTrace=True`로 `TSTALIASID`를 호출하세요.
- 실패한 사용자 지정 작업을 다시 실행하기 전에, 같은 리전의 S3 및 KMS 권한, 엄격한 JSONL `"input"`과 `"output"` 형식, 토큰 한도를 검증하세요.
