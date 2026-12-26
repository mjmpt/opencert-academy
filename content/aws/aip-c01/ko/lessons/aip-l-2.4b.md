---
id: aip-l-2.4b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.4
lang: ko
title: Bedrock 오류, 할당량, SDK 재시도 동작, API 키 처리
summary: Bedrock API 오류 코드를 진단하고, TPM 및 RPM 할당량을 계획하며, 표준 및 적응형 SDK 재시도 모드를 구성하고, Bedrock API 키를 관리하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/troubleshooting-api-error-codes.html
  title: Troubleshooting Amazon Bedrock API Error Codes
  checked: 2026-12-06
  expect:
  - 429 ThrottlingException
  - idle connection timeout
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/quotas.html
  title: Quotas for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - requests per minute
  - tokens per minute
- url: https://docs.aws.amazon.com/sdkref/latest/guide/feature-retry-behavior.html
  title: Retry behavior
  checked: 2026-12-06
  expect:
  - exponential backoff with full jitter
  - client-side rate limiter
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
NAT 게이트웨이 뒤의 Amazon ECS에서 실행되는 엔터프라이즈 문서 요약 워커가 오전 피크 트래픽 중에 실패하기 시작합니다. CloudWatch 로그에는 HTTP 429 `ThrottlingException`이 급증하는 모습, 간헐적인 HTTP 503 `ServiceUnavailable` 오류, 트래픽이 적은 시간 뒤에 70초 가까이 지연된 다음 연결이 재설정되는 원인 불명의 현상이 보입니다. 한편 별도의 샌드박스 계정에서 일하는 개발자가 장기 Bedrock API 키를 테스트 컨테이너에 하드코딩하여 보안 검토 경고가 올라왔습니다. 여러분은 각 실패 모드를 진단하고, 할당량 소진과 서비스 용량 한도를 구분하고, 멀티테넌트 워크로드와 단일 리소스 워크로드에 맞게 AWS SDK 재시도 동작을 조정하고, VPC 연결 끊김을 고치고, 장기 API 키를 운영 환경에 안전한 패턴으로 바꿔야 합니다.
:::

## 알아야 할 핵심 내용

### Bedrock API 오류 코드와 연결 재설정

HTTP 상태 코드와 Bedrock 오류 유형을 이해하면 낭비되는 재시도와 잘못된 에스컬레이션을 막을 수 있습니다:

- **클라이언트 및 권한 오류(400, 403, 404).** `ValidationError`(400, SDK에서는 `ValidationException`으로도 표시됨)는 페이로드가 API 제약이나 스키마 규칙을 위반했다는 뜻입니다. `NotAuthorized`(400)와 `AccessDeniedException`(403)은 IAM 권한 누락, 만료된 임시 자격 증명, 제한적인 SCP를 가리킵니다. `InvalidClientTokenId`(403)는 잘못된 액세스 키 ID를, `IncompleteSignature`(400)는 서명 불일치를, `RequestExpired`(400)는 시계 차이를 나타냅니다. `ResourceNotFound`(404)는 잘못된 모델 ID나 엔드포인트 이름을 알리고, `FTUFormNotFilled`(404)는 Anthropic 사용 사례 세부 정보 양식이 제출되지 않았다는 뜻입니다. 마켓플레이스 기반 모델은 계약이 진행 중일 때도 403 오류를 반환할 수 있습니다(`MPAgreementBeingCreated`, `AWS Marketplace Agreement Pending after 15 minutes`, 또는 `AWS Marketplace Agreement Failed within 15 minutes`). 이들 중 어떤 것도 빡빡한 루프에서 무턱대고 재시도하면 안 됩니다.
- **계정 할당량 스로틀링(429 `ThrottlingException`).** 워크로드가 계정의 Bedrock 할당량을 넘으면 반환됩니다. 해결책은 지수 백오프와 무작위 지터를 결합하고, Service Quotas를 확인하고, 할당량 증가를 요청하거나, 예측 가능한 지속 트래픽을 위해 Reserved 티어 또는 Provisioned Throughput을 도입하는 것입니다.
- **일시적 용량 및 서버 오류(500, 503, 529).** `InternalFailure`(500), `ServiceUnavailable`(503), `overloaded_error`(529)는 계정 할당량이 아니라 일시적인 서버 문제, 높은 서비스 수요, 부족한 서비스 용량을 나타냅니다. 지수 백오프와 무작위 지터로 재시도하면서 `Retry-After` 헤더가 있으면 존중하고, AWS 리전을 바꾸거나, 교차 리전 추론을 켜거나, Reserved 티어 또는 Provisioned Throughput으로 용량을 예약하면 이 오류들을 해결할 수 있습니다.
- **유휴 TCP 연결 끊김(350초 제한).** NAT 게이트웨이, 인터페이스 VPC 엔드포인트, Network Load Balancer는 유휴 TCP 연결을 350초 뒤 클라이언트에 알리지 않고 조용히 끊습니다. ECS 태스크, EKS 파드, EC2 인스턴스가 유휴 기간 뒤 풀링된 연결을 재사용하면, 연결이 재설정되기 전까지 OS TCP 타임아웃(보통 70초 이상)을 기다리며 멈춥니다. 이를 고치려면 두 가지를 함께 바꿔야 합니다. Boto3 `Config` 객체에 `tcp_keepalive=True`를 설정하고, Linux 커널의 `net.ipv4.tcp_keepalive_time`을 기본값 7200초(2시간)에서 `45`초처럼 350초보다 확실히 낮은 값으로 낮추세요.

### 모델과 엔드포인트별 할당량

Bedrock은 대부분의 파운데이션 모델 추론을 분당 토큰 수(TPM)와 일일 토큰 할당량으로 제어하며, 일부 모델은 더 높은 비율로 토큰을 소비합니다. 임베딩 모델은 주요 예외입니다. TPM이 아니라 분당 요청 수(RPM)로 스로틀링되므로, 임베딩의 용량 계획과 할당량 증가 요청은 RPM을 기준으로 해야 합니다.

또한 `bedrock-runtime`과 `bedrock-mantle`은 모델별 할당량을 따로 적용합니다. 즉, 같은 기반 모델이라도 한 엔드포인트의 트래픽이 다른 엔드포인트의 할당량을 소모하지 않습니다. 더 나아가 실제 계정 할당량이 문서의 기본값과 일치한다는 보장은 없습니다. AWS는 리전 요인, 계정 기간, 사용 이력, 결제 이력, 부정 사용, 승인된 증가 요청을 바탕으로 계정별 할당량을 조정합니다. 트래픽 규모를 잡기 전에 대상 계정과 리전의 Service Quotas를 항상 확인하세요.

### AWS SDK 재시도 모드, 백오프, 재시도 할당량

최신 AWS SDK 재시도 동작은 `AWS_NEW_RETRIES_2026=true`로 활성화되며, 기본 동작이 될 때까지 이 설정을 씁니다. 세 가지 모드를 제공합니다: `standard`(기본값), `adaptive`, `legacy`. 설정은 가장 높은 우선순위부터 낮은 순서로 엄격하게 적용됩니다. 코드에 명시한 클라이언트 `Config`, 환경 변수(`AWS_RETRY_MODE`, `AWS_MAX_ATTEMPTS`), 공유 `~/.aws/config` 키(`retry_mode`, `max_attempts`), SDK 기본값입니다. 기본 `max_attempts`는 `3`(초기 요청 하나와 재시도 두 번)이며, `1`로 설정하면 재시도를 끕니다.

SDK는 오류를 먼저 오류 코드로, 다음으로 HTTP 상태 코드로 분류합니다:

- **재시도 불가 오류**(`AccessDeniedException`, `ValidationException`, `ResourceNotFoundException`)는 재시도 없이 즉시 반환됩니다.
- **일시적 오류**(`RequestTimeout`, `InternalError`, I/O 실패, 또는 인식되지 않은 HTTP 500/502/503/504)는 `50 ms` 기본 지연을 사용합니다.
- **스로틀링 오류**(`ThrottlingException`, `TooManyRequestsException`, `ProvisionedThroughputExceededException`, `SlowDown`, 스로틀링 코드를 담은 HTTP 5XX 응답 포함)는 `1,000 ms` 기본 지연을 사용합니다.

`standard`와 `adaptive` 모드는 모두 지수 백오프와 전체 지터(full jitter)로 지연을 계산합니다: `delay = random(0, 1) * min(20,000 ms, base_delay * 2^retry)`. 전체 지터는 수백 개의 워커가 동시에 실패할 때 재시도가 한꺼번에 몰리는 현상(thundering herd 문제)을 막습니다. 한 번의 재시도 백오프 상한은 20초입니다. 서비스가 `x-amz-retry-after` 밀리초 헤더를 반환하면 상한은 25초가 되며, 이 헤더는 서버가 지터를 적용하므로 클라이언트 지터보다 우선합니다.

지속적인 장애 중에 재시도가 연쇄적으로 폭주하지 않도록, `standard`와 `adaptive` 모드는 클라이언트 인스턴스마다 `500` 토큰에서 시작하는 **재시도 할당량**(토큰 버킷)을 적용합니다. 일시적 오류 재시도 한 번은 `14` 토큰을 차감하고, 스로틀링 재시도 한 번은 `5` 토큰을 차감합니다. 재시도가 성공하면 그 마지막 재시도의 비용(`14` 또는 `5`)을 돌려주고, 첫 시도에 성공하면 `1` 토큰을 돌려줍니다. 버킷이 0에 도달하면 SDK는 재시도를 멈추고, 성공이 예산을 다시 채울 때까지 빠르게 실패합니다.

**적응형 모드**는 `standard` 모드 위에 클라이언트 측 속도 제한기를 더합니다. 이 제한기는 스로틀링 응답을 추적하고, 요청을 보내기 전에 초기 요청까지도 지연하거나 막습니다. 클라이언트가 단일 리소스나 단일 API를 대량으로 호출하며 가변적인 초기 요청 지연을 감당할 수 있을 때만 `adaptive` 모드를 쓰세요. 멀티테넌트나 다중 리소스 서비스에서는 `adaptive` 모드를 피하세요. 한 테넌트나 모델의 스로틀링이 같은 SDK 클라이언트 인스턴스를 공유하는 모든 요청을 느리게 만들기 때문입니다. 표준화된 재시도 할당량이 없고 SDK 언어마다 동작이 일관되지 않은 `legacy` 모드도 새 코드에서는 피하세요.

### 단기 대 장기 Bedrock API 키

Amazon Bedrock API 키를 쓰면 호출자가 SigV4 자격 증명 대신 베어러 토큰(`Authorization: Bearer <token>` 또는 `AWS_BEARER_TOKEN_BEDROCK`)으로 인증할 수 있습니다. 두 가지 유형이 있습니다:

- **단기 API 키**는 최대 12시간 뒤에 만료되며(또는 키를 생성한 콘솔이나 IAM 세션이 끝나면 만료되며), 키를 생성한 IAM 주체의 권한을 상속하고, 생성된 리전으로 범위가 제한됩니다. 장시간 실행되는 애플리케이션에서는 공식 `aws-bedrock-token-generator` 패키지를 쓰세요. Python에서는 `provide_token()`, JavaScript에서는 `getTokenProvider()`, Java에서는 `BedrockTokenGenerator`를 사용하면 토큰을 자동으로 캐시하고 갱신합니다. 운영 환경에는 단기 키가 권장됩니다.
- **장기 API 키**는 `bedrock.amazonaws.com`에 대해 `iam:CreateServiceSpecificCredential`로 만들며, 연결된 정책이 있는 IAM 사용자에 묶이고, 설정된 만료일까지 유지됩니다. 장기 키는 탐색 용도로만 권장됩니다.

베어러 토큰을 쓰는 모든 API 호출은 AWS CloudTrail에 기록되지만, 키 자체는 기록되지 않습니다. 거버넌스 정책은 `bedrock:bearerTokenType` 조건 키(`SHORT_TERM` 또는 `LONG_TERM`)와 함께 `bedrock:CallWithBearerToken`과 `bedrock-mantle:CallWithBearerToken`을 사용해 API 키 사용을 제한할 수 있고, `iam:ServiceSpecificCredentialAgeDays`로 장기 키의 수명을 제한할 수 있습니다. 키가 유출되면 장기 키는 서비스별 자격 증명을 비활성화, 재설정, 삭제하고, 단기 키는 세션을 무효화하고 `CallWithBearerToken`을 거부하세요.

## 실무 작동 방식

NAT 게이트웨이 뒤의 멀티테넌트 ECS 워커는 `standard` 재시도 모드를 유지하세요(테넌트 간 `adaptive` 지연을 피하려는 것입니다). 지연 시간이 허용하는 범위에서 `max_attempts`를 조금 늘리고, OS의 `net.ipv4.tcp_keepalive_time=45`와 함께 `tcp_keepalive=True`를 켜고, 베어러 인증이 필요할 때는 단기 베어러 토큰을 동적으로 가져오세요:

```python
import os
import boto3
from botocore.config import Config
from botocore.exceptions import ClientError

os.environ["AWS_NEW_RETRIES_2026"] = "true"

MODEL_ID = "MODEL_ID"

retry_config = Config(
    retries={"mode": "standard", "max_attempts": 5},
    tcp_keepalive=True,
    connect_timeout=5,
    read_timeout=60,
)

client = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    config=retry_config,
)

try:
    response = client.converse(
        modelId=MODEL_ID,
        messages=[{"role": "user", "content": [{"text": "Summarize ticket 902."}]}],
    )
    print(response["output"]["message"]["content"][0]["text"])
except ClientError as err:
    code = err.response["Error"]["Code"]
    if code in ("ThrottlingException", "ServiceUnavailable"):
        print(f"Transient or quota limit after retries: {code}")
    else:
        raise
```

프로덕션에서 어떤 IAM 역할도 장기 API 키를 받지 못하게 하면서도 필요할 때 단기 베어러 토큰은 허용하려면, 다음 IAM 정책을 연결하세요:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Deny",
      "Action": [
        "bedrock:CallWithBearerToken",
        "bedrock-mantle:CallWithBearerToken"
      ],
      "Resource": "*",
      "Condition": {
        "StringEquals": {
          "bedrock:bearerTokenType": "LONG_TERM"
        }
      }
    }
  ]
}
```

### AWS SDK 재시도 모드 비교

| 기능 | Standard 모드 | Adaptive 모드 | Legacy 모드 |
|---|---|---|---|
| 기본 상태 | 모든 워크로드의 기본값 | 명시적으로 켜야 함 | 하위 호환성 전용 |
| 표준화된 재시도 할당량 | 예(500 토큰 버킷) | 예(500 토큰 버킷) | SDK마다 다름 |
| 초기 요청 지연 가능 | 아니요 | 예(클라이언트 측 속도 제한기) | 아니요 |
| 오류 유형별 백오프 | 예(일시적 50 ms, 스로틀 1000 ms) | 예(일시적 50 ms, 스로틀 1000 ms) | SDK마다 다름 |
| 가장 적합한 워크로드 | 일반 및 멀티테넌트 서비스 | 단일 리소스이면서 스로틀링이 잦은 작업 | 기존 레거시 코드만 |

:::predict 증거: 작업자가 오전 집중 시간에 HTTP 429 응답을 기록하고, 오랫동안 유휴 상태였던 뒤에는 연결 풀의 연결이 멈춥니다. 먼저 조사해야 할 원인 두 가지는 무엇입니까?
429 응답은 할당량 제한으로 보고 해당 엔드포인트의 계정 및 모델 할당량을 확인합니다. 유휴 연결 문제는 별도로 조사하며 네트워크 유휴 제한 시간보다 짧게 설정된 TCP keepalive 설정을 확인합니다. Backoff는 제한으로 인한 압력을 줄이고, keepalive는 오래된 연결 풀 연결이 재사용되지 않도록 합니다.
:::

:::warning 흔한 실수
- **503 `ServiceUnavailable`을 계정 할당량 한도로 취급하는 것.** 429 `ThrottlingException`은 계정 할당량 초과를 뜻하는 반면, 503과 529 `overloaded_error`는 교차 리전 추론이나 예약 용량이 도움이 되는 일시적 서비스 용량 제약을 뜻합니다.
- **Linux sysctl을 바꾸지 않고 `tcp_keepalive=True`만 켜는 것.** Linux는 `net.ipv4.tcp_keepalive_time`을 기본 7200초로 두므로, 커널 간격을 350초보다 낮추지 않으면 NAT 게이트웨이와 VPC 엔드포인트가 350초에 유휴 연결을 여전히 조용히 끊습니다.
- **공유 멀티테넌트 클라이언트에 `adaptive` 재시도 모드를 쓰는 것.** 적응형 속도 제한기는 SDK 클라이언트 인스턴스마다 동작하므로, 한 테넌트나 모델이 일으킨 스로틀링이 그 클라이언트를 쓰는 다른 모든 테넌트의 초기 요청을 느리게 만듭니다.
- **임베딩 파이프라인의 크기를 TPM이 아니라 RPM으로 잡아야 하는데 TPM으로 잡는 것.** 임베딩 모델은 분당 토큰 수(TPM)가 아니라 분당 요청 수(RPM)로 스로틀링됩니다.
- **장기 Bedrock API 키를 운영 환경에 배포하는 것.** 장기 키는 탐색용으로만 쓰도록 만들어진 영구 IAM 사용자 자격 증명입니다. 운영 워크로드는 IAM 역할이나 자동 갱신되는 단기 토큰을 써야 합니다.
:::

:::exam-lens 시험 핵심 포인트
- `ThrottlingException`(429 계정 할당량)과 `ServiceUnavailable`(503 용량), `overloaded_error`(529 용량), `ValidationError`(400 재시도 불가 입력 오류)를 구분하세요.
- NAT/VPC 엔드포인트의 350초 유휴 끊김에 대한 두 부분 해결책을 알아 두세요. SDK의 `tcp_keepalive=True`와 350초보다 낮은 OS `net.ipv4.tcp_keepalive_time`입니다.
- 표준 대 적응형 재시도 모드, 설정 우선순위(클라이언트 코드 > 환경 변수 > `~/.aws/config` > SDK 기본값), 전체 지터 공식, 500 토큰 재시도 할당량을 알아 두세요.
- `bedrock-runtime`과 `bedrock-mantle`은 할당량을 따로 추적하며, 임베딩 모델은 TPM 대신 RPM을 쓴다는 점을 알아 두세요.
- 단기(최대 12시간, 세션 상속, 리전 범위 제한)와 장기 API 키, 그리고 IAM 제어(`bedrock:CallWithBearerToken`, `bedrock:bearerTokenType`, `iam:CreateServiceSpecificCredential`)를 알아 두세요.
:::

## 요약

- 오류 처리를 근본 원인에 맞추세요. 400/403/404 클라이언트 오류는 즉시 실패로 처리하고, 429/500/503/529 오류에는 지터가 섞인 백오프를 적용하며, 지속 용량에는 교차 리전 추론이나 Provisioned Throughput을 쓰세요.
- 텍스트 생성 용량은 TPM 할당량을 기준으로, 임베딩 용량은 RPM 할당량을 기준으로 계획하고, `bedrock-runtime`과 `bedrock-mantle`은 독립된 할당량을 유지한다는 점을 기억하세요.
- 기본값으로 `standard` 재시도 모드를 유지하여 전체 지터와 500 토큰 재시도 할당량이 서비스를 보호하면서도 관련 없는 리소스의 초기 요청을 지연시키지 않게 하세요.
- `adaptive` 재시도 모드는 자주 스로틀링이 일어나는 단일 리소스, 지연 허용 배치 호출자에게만 쓰세요.
- 장기 API 키보다 IAM 역할이나 자동 갱신되는 단기 토큰을 우선하고, `bedrock:CallWithBearerToken` 조건으로 토큰 규칙을 강제하세요.
