---
id: dva3-l-1.1b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: ko
title: '코드에서 AWS 호출하기: SDK, CLI, 재시도와 복원력'
summary: SDK와 CLI가 요청에 서명하고 전송하는 방식, 지수 백오프와 지터를 사용한 재시도 방식, 그리고 AWS와 외부 서비스를 호출할 때 복원력 있게 만드는 방법을 설명합니다.
sources:
- url: https://docs.aws.amazon.com/sdkref/latest/guide/feature-retry-behavior.html
  title: Retry behavior (AWS SDKs and Tools reference guide)
  checked: 2026-12-13
  expect:
  - retry
  - backoff
- url: https://docs.aws.amazon.com/sdkref/latest/guide/standardized-credentials.html
  title: Credential providers (AWS SDKs and Tools reference guide)
  checked: 2026-12-13
  expect:
  - credential provider chain
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Programming.Errors.html
  title: Error handling with DynamoDB
  checked: 2026-12-13
  expect:
  - provisionedthroughputexceededexception
  - exponential backoff
- url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-files.html
  title: Configuration and credential file settings (AWS CLI)
  checked: 2026-12-13
  expect:
  - credentials
  - profile
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro documentation overview
  checked: 2026-12-13
  expect:
  - Spec-driven coding
  - generating code, tests
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
  title: Carry out a conversation with the Converse API
  checked: 2026-12-13
  expect:
  - Converse API
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/dva-03-in-scope-services.html
  title: DVA-C03 in-scope AWS services
  checked: 2026-12-13
  expect:
  - Amazon Bedrock AgentCore
  - Amazon Quick
  - Kiro
- url: https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_Converse.html
  title: Converse (Amazon Bedrock Runtime API Reference)
  checked: 2026-12-13
  expect:
  - modelId
  - stopReason
---

:::brief SDK 재시도가 일시적 스로틀링을 중복 결제로 키웠습니다
팀의 가져오기 작업은 매일 밤 40,000개의 레코드를 Amazon DynamoDB에 복사합니다. 일주일에 두 번은 `ProvisionedThroughputExceededException` 오류와 함께 절반쯤에서 중단되고, 한 번은 파트너 가격 API가 응답을 멈춰서 한 시간 동안 멈춰 있었습니다. 이 작업은 AWS는 SDK로, 파트너는 일반 HTTP로 호출합니다. 이미 힘겨워하는 서비스를 더 몰아붙이지 않으면서, 두 호출 모두 짧은 실패를 견디도록 만들어야 합니다.
:::

## SDK 클라이언트, 재시도, 타임아웃, 백오프를 안전하게 구성하기

### 모든 AWS 서비스는 HTTPS API입니다

모든 AWS 서비스는 HTTPS API를 제공합니다. 요청은 작업 이름(`PutItem`, `SendMessage`)을 지정하고, 매개 변수를 담으며, Signature Version 4를 사용해 자격 증명으로 **서명**합니다. 그래야 서비스가 어떤 주체가 요청했는지 알 수 있습니다. 이 과정을 직접 구현하는 경우는 드뭅니다.

- **AWS SDK**(Python boto3, JavaScript, Java, .NET, Go 등)는 API를 언어의 객체로 감싸고, 요청에 서명하며, 데이터를 직렬화하고, 재시도를 수행합니다.
- **AWS CLI v2**는 같은 API를 기반으로 한 명령줄 도구입니다. `aws <service> <operation> --parameter value` 형식으로 사용합니다.
- **인프라 도구**인 AWS SAM과 CloudFormation도 같은 API를 대신 호출합니다.

이 도구들은 모두 **자격 증명 공급자 체인**이라는 고정된 순서에 따라 자격 증명을 찾습니다. 일반적인 체인은 먼저 코드에 명시된 설정을 확인하고, 다음으로 환경 변수, 공유 구성 및 자격 증명 파일, 웹 ID 또는 SSO, 마지막으로 컨테이너나 인스턴스 역할의 자격 증명 순으로 확인합니다. 순서는 SDK마다 조금씩 다릅니다. 그래서 AWS의 표준 원칙은 코드에 키를 넣지 않는 것입니다. 컴퓨팅 서비스에서는 SDK가 Lambda 함수, ECS 작업, EC2 인스턴스의 역할 자격 증명을 자동으로 찾습니다.

### 구별해야 하는 오류

| 분류 | 예시 | 재시도 여부 |
|---|---|---|
| 클라이언트 오류(4xx), 요청이 잘못됨 | `ValidationException`, `AccessDeniedException`, `ResourceNotFoundException` | 하지 않습니다. 요청을 고쳐야 합니다. |
| 스로틀링 | `ThrottlingException`, `ProvisionedThroughputExceededException`, `TooManyRequestsException` | 백오프와 함께 재시도합니다. |
| 서버 오류(5xx), 일시적 장애 | `InternalServerError`, `ServiceUnavailable` | 백오프와 함께 재시도합니다. |
| 시간 초과와 연결 재설정 | 읽기 시간 초과, DNS 실패 | 호출을 반복해도 안전하면 재시도합니다. |

절대 성공할 수 없는 요청(권한이 없는 경우)을 재시도하면 시간과 할당량만 낭비합니다.

### 지수 백오프와 지터

많은 클라이언트가 같은 순간에 재시도하면 모두 함께 서비스에 다시 몰립니다. **지수 백오프**는 실패할 때마다 기다리는 시간을 늘립니다(예: 100 ms, 200 ms, 400 ms, 800 ms). **지터**는 각 대기 시간에 무작위성을 더해 클라이언트들이 동시에 재시도하지 않도록 합니다. DynamoDB 문서는 스로틀링된 요청에 지수 백오프를 권장하며, AWS SDK는 이미 이를 자동으로 수행합니다. SDK의 재시도 동작에는 **최대 시도 횟수**, **재시도 모드**(예: `standard` 또는 `adaptive`), 시간 초과 설정이 있습니다. 일부 SDK의 `adaptive` 모드는 스로틀링을 감지하면 클라이언트 쪽 속도도 낮춥니다.

코드를 바꾸지 않고도 이 값을 설정할 수 있습니다. 환경 변수나 공유 구성 파일을 사용하면 됩니다.

```ini
# ~/.aws/config
[default]
region = eu-west-1
retry_mode = standard
max_attempts = 5
```

단일 Python 클라이언트에 설정하는 예는 다음과 같습니다.

```python
import boto3
from botocore.config import Config

cfg = Config(
    retries={"max_attempts": 6, "mode": "standard"},
    connect_timeout=3,
    read_timeout=10,
)
dynamodb = boto3.client("dynamodb", config=cfg)
```

**시간 초과**는 항상 설정해야 합니다. 시간 제한이 없는 호출은 아주 오래 멈춰 있으면서 스레드, 연결, 그리고 비용을 지불하는 Lambda 호출을 붙잡아 둘 수 있습니다.

### 외부 서비스 호출의 복원력

SDK는 AWS 호출을 대신 재시도합니다. 그 밖의 HTTP 의존성에는 같은 개념을 직접 적용해야 합니다.

- **지수 백오프와 지터를 사용한 재시도**. 일시적 실패에만 적용하고, 최대 횟수는 작게 둡니다.
- **연결과 읽기에 대한 시간 초과**.
- **서킷 브레이커**. 연속으로 일정 횟수 실패하면 브레이커가 "열리고", 쿨다운 기간 동안 호출은 즉시 실패합니다. 이렇게 하면 내 스레드와 실패 중인 서비스를 모두 보호할 수 있습니다. 쿨다운이 끝나면 시험 호출 한 번을 보내고(반열림 상태), 성공하면 다시 닫힙니다.
- **멱등성**. 재시도 때문에 카드 결제나 주문이 두 번 생기면 안 됩니다. 수신 측이 반복 요청을 무시하는 데 사용하는 멱등성 키를 보내거나, 조건부 쓰기를 사용해야 합니다.
- **대체 수단**. 의존성이 다운되면 캐시된 데이터나 기본값을 제공하고, 지금 처리할 수 없는 작업은 큐에 넣습니다.
- **데드레터 처리**. 재시도 횟수를 모두 쓴 실패는 사람이나 작업이 확인할 수 있는 곳으로 보냅니다.

### 페이지네이션과 배치 처리

목록 조회와 스캔 작업은 결과를 페이지 단위로 반환합니다. 응답에는 다음 페이지를 위한 연속 토큰(`NextToken`, `LastEvaluatedKey`, `NextContinuationToken`)이 포함될 수 있습니다. 이를 무시하는 반복문은 첫 페이지만 조용히 처리합니다. SDK는 페이지네이터를 제공합니다. `BatchWriteItem`(최대 25개 항목)이나 SQS `SendMessageBatch`(최대 10개 메시지) 같은 배치 작업은 왕복 횟수를 줄여 주지만, **일부만 실패할 수** 있습니다. 응답에 처리되지 않은 항목이 나열되므로, 그 항목만 다시 재시도해야 합니다.

### AI 지원 코드 개발

코드 어시스턴트는 사양을 바탕으로 함수 초안을 만들고, 코드 완성을 제안하며, 코드를 설명하거나 리팩터링을 제안할 수 있습니다. 출력은 변경 제안으로 취급합니다. 개발자는 병합 전에 동작, 종속성, 권한 및 보안 결과를 확인해야 합니다. 사양에 경계 사례가 없으면 생성된 테스트가 이를 놓칠 수 있습니다. 사양과 승인 테스트를 버전 관리에 저장하여 검토자가 생성된 변경 사항을 의도한 동작과 비교할 수 있게 합니다.

Kiro는 사양 기반 개발을 지원합니다. 요구 사항, 설계 및 구현 작업을 검토할 수 있도록 유지하고 생성된 코드를 테스트와 보안 도구로 확인합니다. Amazon Bedrock Runtime은 모델 추론을 제공하고 Amazon Bedrock AgentCore는 에이전트 애플리케이션을 지원합니다. Amazon Quick은 시험 범위에 포함된 관리형 AI 애플리케이션입니다. 작업과 데이터 제어에 맞는 서비스를 선택합니다.

### AWS 관리형 AI 서비스 통합

애플리케이션은 Amazon Bedrock Runtime API를 통해 관리형 모델을 호출할 수 있습니다. 승인된 모델로 요청을 보내고 응답을 처리합니다. 애플리케이션 IAM 역할로 모델 액세스를 제한하고, 모델을 신중하게 선택하며 요청과 응답 데이터를 검증합니다. 모델 응답은 신뢰할 수 없는 입력입니다. 인증이나 비즈니스 규칙을 우회하도록 허용해서는 안 됩니다.

예를 들어 지원 서비스는 개인정보를 제거한 티켓 요약을 모델에 보내 분류 초안을 받고, 사람이 검토하도록 저장할 수 있습니다. 애플리케이션은 제한 및 서비스 오류에 대응하고 전송 데이터를 최소화하며 생성된 텍스트를 실행 명령으로 취급하지 않아야 합니다. Bedrock Converse API는 지원되는 모델에 일관된 메시지 인터페이스를 제공합니다.

| 개발 작업 | 적합한 용도 | 개발자가 확인할 사항 |
| --- | --- | --- |
| 코드 완성 | 반복적인 로컬 코드 초안 | 로직, 종속성, 권한 검토 |
| 코드 검토 지원 | 잠재적 결함 표시 | 코드와 테스트로 각 결과 확인 |
| 관리형 모델 추론 | 승인된 입력 분류 또는 요약 | 데이터 처리를 확인하고 출력을 신뢰하지 않음 |

흔한 실수는 테스트 없이 생성된 코드를 병합하고, 정책 승인 없이 민감한 데이터를 전송하고, 애플리케이션에 지나치게 넓은 IAM 권한을 부여하고, 생성된 출력을 바로 실행하는 것입니다.

```oca-lab
{
  "id": "dva3-l-1-1b-sdk-retry-triage",
  "type": "branch",
  "title": "SDK 재시도 및 중복 결제 장애 진단",
  "prompt": "일시적 지연 후 결제 워커에서 ThrottlingException 급증과 중복 결제가 발생했습니다. 다음 단계를 선택하십시오.",
  "trademark": "AWS 공식 문서를 기반으로 한 브라우저 시뮬레이션입니다. Amazon Web Services 및 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 없습니다.",
  "start": "retry",
  "nodes": {
    "retry": {
      "prompt": "워커가 대기 없이 즉시 재시도 루프를 돌고 있습니다. 재시도 폭주를 안전하게 해결하는 방법은 무엇입니까?",
      "choices": [
        {
          "label": "지터가 포함된 제한적 지수 백오프와 멱등 토큰 사용",
          "next": "verify",
          "verdict": "best",
          "outcome": "재시도 트래픽이 완화되고 중복 결제가 중단됩니다",
          "explain": "지터 백오프는 경합을 줄이고 멱등 키는 중복 부작용을 방지합니다."
        },
        {
          "label": "대기 시간 없이 최대 재시도 횟수를 두 배로 늘리기",
          "verdict": "avoid",
          "outcome": "스로틀링이 악화되고 중복 쓰기가 증가합니다",
          "explain": "즉시 재시도는 이미 과부하 상태인 엔드포인트를 더 압박합니다."
        }
      ]
    },
    "verify": {
      "prompt": "서버가 쓰기를 커밋한 뒤 클라이언트 타임아웃이 발생했습니다. 상태를 안전하게 확인하는 방법은 무엇입니까?",
      "choices": [
        {
          "label": "동일한 멱등 키로 재시도하여 서버가 중복 제거하도록 하기",
          "verdict": "best",
          "outcome": "중복 결제 없이 기존 결과가 반환됩니다",
          "explain": "네트워크 결과가 불확실할 때도 멱등성이 안전한 재시도를 보장합니다."
        },
        {
          "label": "재시도마다 새 주문 ID 생성",
          "verdict": "avoid",
          "outcome": "재시도마다 별도 결제가 생성됩니다",
          "explain": "키를 바꾸면 서버 측 중복 제거가 무력화됩니다."
        }
      ]
    }
  }
}
```

## 재시도에 지터와 멱등 키 결합하기

지원 핸들러는 승인된 모델 ID와 비식별화 단계에서 이미 정리된 티켓 요약을 받습니다. 이 호출은 같은 요청에서 초안을 반환합니다. `stopReason`을 확인하고 사용 전에 사람이 검토하도록 전달합니다. 모델 출력은 신뢰할 수 없는 데이터로 취급합니다.

```python
import boto3


def summarize_ticket(approved_model_id: str, sanitized_ticket: str) -> str:
    runtime = boto3.client("bedrock-runtime")
    response = runtime.converse(
        modelId=approved_model_id,
        messages=[{
            "role": "user",
            "content": [{"text": f"Summarize this support ticket in one sentence: {sanitized_ticket}"}],
        }],
        inferenceConfig={"maxTokens": 128},
    )

    stop_reason = response["stopReason"]
    if stop_reason != "end_turn":
        raise ValueError(f"Review incomplete model response: {stop_reason}")

    message = response["output"]["message"]
    draft = "".join(
        block["text"] for block in message["content"] if "text" in block
    ).strip()
    return draft
```


매일 밤 실행되는 가져오기 작업을 세 단계로 고칩니다.

1. **스로틀링은 SDK가 재시도하게 합니다.** `max_attempts`를 늘리고 `standard` 모드를 사용합니다. 그 뒤에도 DynamoDB가 계속 스로틀링한다면, 진짜 해결책은 재시도를 늘리는 것이 아니라 용량입니다(DynamoDB 관련 강의를 참고하십시오).
2. **배치의 부분 실패를 처리합니다.** `BatchWriteItem`은 `UnprocessedItems`를 반환할 수 있습니다. 목록이 빌 때까지 백오프를 두고 반복합니다.

```python
import random
import time

def write_all(client, table, items):
    request = {table: [{"PutRequest": {"Item": i}} for i in items]}
    delay = 0.1
    while request:
        resp = client.batch_write_item(RequestItems=request)
        request = resp.get("UnprocessedItems") or {}
        if request:
            time.sleep(delay + random.uniform(0, delay))  # jitter
            delay = min(delay * 2, 5)                      # exponential, capped
```

3. **파트너 호출을 보호합니다.** HTTP 요청을 시간 초과, 제한된 재시도, 서킷 브레이커로 감쌉니다. 최소한의 브레이커는 실패 카운터와 타임스탬프만 있으면 됩니다.

```python
import time
import requests

class Breaker:
    def __init__(self, limit=5, cooldown=30):
        self.limit, self.cooldown = limit, cooldown
        self.failures, self.opened_at = 0, 0.0

    def call(self, url):
        if self.failures >= self.limit and time.time() - self.opened_at < self.cooldown:
            raise RuntimeError("circuit open: skipping call")
        try:
            r = requests.get(url, timeout=(3, 10))
            r.raise_for_status()
            self.failures = 0
            return r.json()
        except requests.RequestException:
            self.failures += 1
            self.opened_at = time.time()
            raise
```

서킷이 열려 있으면 작업은 기다리지 않고 레코드를 "나중에 재시도" 큐에 넣습니다. 가져오기는 끝나고, 실패한 가격 정보는 다음 날 아침 처리됩니다.

스크립트에서 "access denied" 문제를 디버깅할 때 CLI가 어떤 자격 증명을 사용하는지 확인하려면 `aws sts get-caller-identity`를 실행합니다. 계정과, SDK 체인이 찾은 주체의 ARN을 출력하므로, 작업이 의도한 역할로 실행되는지 가장 빠르게 확인할 수 있습니다.

:::predict 일시적 스로틀링 동안 지수 백오프에 지터를 추가하면 도움이 되는 이유는 무엇입니까?
지터가 재시도 시점을 분산시켜 모든 클라이언트가 동시에 몰려 스로틀링이 악화되는 것을 막아 줍니다.
:::

:::warning 비멱등 쓰기 작업에 무제한 재시도 피하기
- **모든 오류를 재시도하는 것.** `AccessDeniedException`과 `ValidationException`은 다시 시도해도 계속 실패합니다. 스로틀링, 5xx, 네트워크 오류에만 재시도해야 합니다.
- **백오프 없이 재시도하는 것.** 촘촘한 재시도 반복문은 모든 클라이언트가 한꺼번에 서비스를 두드리게 만들어, 짧은 지연을 장애로 바꿉니다.
- **시간 초과를 설정하지 않는 것.** 멈춘 의존성은 Lambda를 전체 제한 시간 동안 붙잡아 두고, 그 대기 시간에 대한 비용이 청구됩니다.
- **`UnprocessedItems`나 페이지네이션 토큰을 무시하는 것.** 데이터가 빠진 채로 작업은 성공이라고 보고합니다.
- **코드나 컨테이너 이미지에 액세스 키를 하드코딩하는 것.** 역할과 자격 증명 체인을 사용하고, 로컬 키는 `~/.aws/credentials` 프로필에 보관해야 합니다.
- **멱등하지 않은 호출을 무턱대고 재시도하는 것.** 재시도된 "카드 결제"는 두 번 결제될 수 있습니다. 멱등성 키를 사용해야 합니다.
:::

:::exam-lens 스로틀링, 타임아웃, 재시도 폭주 진단하기
- 스로틀링에는 지터를 포함한 지수 백오프를 선택하고, SDK가 기본적으로 이미 재시도한다는 점을 알고 있어야 합니다.
- 재시도해야 하는 오류(스로틀링, 5xx)와 고쳐야 하는 오류(4xx 권한 및 검증 오류)를 구별합니다.
- 실패하는 외부 의존성의 패턴으로 서킷 브레이커를, 계속 실패하는 작업의 패턴으로 데드레터 큐를 알아봅니다.
- 자격 증명 공급자 체인을 설명하고, 역할이 내장된 키보다 나은 이유를 설명합니다.
- 코드에서 페이지네이션과 배치의 부분 실패를 올바르게 처리합니다.

핵심 요약:

- SDK와 CLI는 API 호출에 서명하고, 공급자 체인을 통해 자격 증명을 찾습니다.
- 스로틀링과 일시적 오류는 지수 백오프와 지터로 재시도합니다. 권한 및 검증 오류는 재시도하지 않습니다.
- 모든 클라이언트에 시간 초과와 최대 시도 횟수를 설정합니다.
- 외부 호출에는 서킷 브레이커, 대체 수단, 멱등성 키를 사용합니다.
- 페이지네이션 토큰과 배치 호출의 `UnprocessedItems`를 반복해서 처리합니다.
:::
