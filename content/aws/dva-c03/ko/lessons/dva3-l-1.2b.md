---
id: dva3-l-1.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.2
lang: ko
title: Lambda 호출 유형, 재시도, 대상과 데드레터 큐
summary: 동기, 비동기, 폴링 호출의 차이, 각 방식의 오류 처리, 그리고 대상과 데드레터 큐가 실패한 이벤트를 보관하는 방법을 설명합니다.
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-invocation.html
  title: Invoking Lambda functions
  checked: 2026-12-13
  expect:
  - synchronous
  - asynchronous
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-error-handling.html
  title: Handling errors for an asynchronous Lambda invocation
  checked: 2026-12-13
  expect:
  - 6 hours
  - retries
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-retain-records.html
  title: Capturing records of Lambda asynchronous invocations
  checked: 2026-12-13
  expect:
  - dead-letter queue
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-configuring.html
  title: Configuring asynchronous invocation
  checked: 2026-12-13
  expect:
  - destination
- url: https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-errorhandling.html
  title: Handling errors for an SQS event source in Lambda
  checked: 2026-12-13
  expect:
  - reportbatchitemfailures
---

:::brief 비동기 Lambda 작업이 재시도 후 실패 이벤트를 조용히 버렸습니다
고객 지원 포털은 첨부 파일을 S3에 업로드합니다. S3 이벤트가 Lambda 함수를 호출하고, 함수는 각 파일을 검사한 뒤 판정 결과를 DynamoDB에 씁니다. 지난 화요일에 검사 서비스가 두 시간 동안 다운되었습니다. 일부 파일은 한 번도 검사되지 않았고, 고객이 불만을 제기하기 전까지 아무도 눈치채지 못했습니다. 여러분은 함수가 어떻게 호출되는지, Lambda가 어떻게 재시도하는지, 실패한 이벤트가 어디로 가는지 정해서 아무것도 조용히 사라지지 않도록 해야 합니다.
:::

## 동기, 비동기, 이벤트 소스 매핑 호출 비교하기

### Lambda가 코드를 실행하는 세 가지 방식

| 모델 | 누가 호출하는가 | 기다리는가? | 예 | 오류 시 재시도 주체 |
|---|---|---|---|---|
| **동기** | 호출자가 호출하고 응답을 기다림 | 예 | API Gateway, Application Load Balancer, `RequestResponse`를 사용하는 SDK `Invoke`, Cognito 트리거 | 호출자 |
| **비동기** | 호출자가 이벤트를 Lambda 내부 큐에 넘기고 `202`를 받음 | 아니요 | S3, SNS, EventBridge, `Event`를 사용하는 SDK `Invoke` | Lambda |
| **폴링 기반**(이벤트 소스 매핑) | Lambda가 소스를 폴링하고 배치와 함께 함수를 호출함 | 해당 없음 | SQS, Kinesis, DynamoDB Streams, Amazon MQ, Kafka | 소스에 따라 다름 |

시나리오의 S3 트리거는 비동기이므로, 재시도는 Lambda가 담당합니다.

### 동기 호출의 오류

동기 호출에서는 오류가 응답으로 돌아옵니다. 무엇을 할지는 호출자(API Gateway나 여러분의 코드)가 결정합니다. Lambda는 대신 재시도하지 않습니다. 그래서 클라이언트와 SDK는 백오프를 포함한 자체 재시도 로직을 갖고 있습니다.

### 비동기 호출의 오류

비동기 호출이 실패하면 Lambda가 **재시도**합니다. 기본적으로 두 번 재시도하며(총 세 번 시도), 시도 사이에는 지연을 둡니다. 재시도하는 동안 이벤트를 최대 6시간까지 보관합니다(스로틀링과 시스템 오류는 전체 기간 동안 재시도될 수 있습니다). 함수의 비동기 구성에서 **최대 재시도 횟수**(0에서 2)와 **최대 이벤트 수명**을 낮출 수 있습니다. 이벤트가 여전히 처리되지 않으면, 실패를 담을 곳을 설정하지 **않은 한** 폐기됩니다.

실패한 이벤트를 보관하는 방법은 두 가지입니다.

- **데드레터 큐(DLQ)**: 시도가 모두 실패한 뒤 이벤트 페이로드를 받는 SQS 큐 또는 SNS 토픽입니다. 오래된 기능이며, 이벤트와 몇 가지 속성만 전달합니다.
- **대상**: 더 새롭고 풍부한 옵션입니다. **실패 시** 대상과 **성공 시** 대상을 설정할 수 있으며, 대상은 다른 Lambda 함수, SQS 큐, SNS 토픽 또는 EventBridge 버스가 될 수 있습니다. 대상은 **호출 기록**을 받습니다. 원래 이벤트, 응답 또는 오류, 그리고 요청 ID와 대략적인 호출 횟수 같은 컨텍스트가 들어 있습니다. 새로 만드는 작업에서는 기록에 실패 이유가 나타나기 때문에 AWS가 DLQ보다 대상을 권장합니다. DLQ와 실패 대상은 함께 쓸 수 있습니다.

함수의 실행 역할에는 대상으로 보낼 권한이 필요합니다(`sqs:SendMessage`, `sns:Publish`, `events:PutEvents`, `lambda:InvokeFunction`).

### 폴링 기반 소스: 배치와 부분 실패

SQS 이벤트 소스 매핑에서 Lambda는 메시지 배치를 읽고, 배치 하나에 대해 함수를 한 번 호출합니다. 함수가 **예외를 던지면** **배치 전체**가 (가시성 제한 시간이 지난 뒤) 큐로 돌아가고, 성공한 메시지를 포함해 모든 메시지가 재시도됩니다. 다시 처리하지 않으려면 **부분 배치 응답**(`ReportBatchItemFailures`)을 켜고, 실패한 메시지의 ID를 반환하십시오.

```python
def handler(event, context):
    failures = []
    for record in event["Records"]:
        try:
            process(record["body"])
        except Exception:
            failures.append({"itemIdentifier": record["messageId"]})
    return {"batchItemFailures": failures}
```

나열된 메시지만 큐로 돌아갑니다. 계속 실패하는 메시지는 `maxReceiveCount`번 수신된 뒤 **큐의 데드레터 큐**로 옮겨집니다. SQS의 경우 DLQ는 함수가 아니라 큐에 속합니다. 스트림 소스(Kinesis, DynamoDB Streams)는 다르게 동작합니다. 레코드는 샤드 단위로 순서대로 처리되어야 하므로, 실패한 배치는 성공하거나 만료될 때까지 샤드를 막습니다. 스트림 강의에서 제어 방법을 다룹니다.

### 멱등성

재시도와 최소 한 번 전달은 어디에나 있으므로, 함수는 같은 이벤트를 두 번 이상 볼 수 있습니다. 이를 전제로 설계해야 합니다. 고유한 요청 ID를 키로 사용하거나, `attribute_not_exists` 같은 **조건식**으로 쓰십시오. 그러면 두 번째 쓰기가 실패해도 해가 없습니다. 또는 키를 DynamoDB에 저장하는 Powertools for AWS Lambda의 멱등성 유틸리티 같은 라이브러리를 사용할 수 있습니다.

### 코드에서 호출하기

SDK의 `Invoke` 호출은 `InvocationType`을 받습니다. `RequestResponse`(기본값, 동기), `Event`(비동기), `DryRun`(권한만 검증) 중 하나입니다. `LogType=Tail`을 지정하면 응답에 로그의 마지막 4 KB가 담기며, 테스트할 때 편리합니다.

**대상에 대한 권한이 없는 것.** 실패는 사라지고, 오류 지표만 보게 됩니다.

```oca-walkthrough
{
  "id": "dva3-l-1-2b-lambda-async-flow",
  "mode": "flow",
  "platform": "AWS Lambda",
  "title": "비동기 Lambda 호출, 재시도 및 Destinations",
  "caption": "AWS Lambda는 비동기 이벤트를 내부 큐에 넣고 실패 전달 전 최대 2회 재시도합니다.",
  "trademark": "AWS 공식 문서를 기반으로 한 설명 다이어그램입니다. Amazon Web Services 및 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 없습니다.",
  "nodes": [
    {
      "id": "caller",
      "label": "Invoker",
      "sub": "비동기 Event 호출"
    },
    {
      "id": "queue",
      "label": "Internal Queue",
      "sub": "Lambda 관리"
    },
    {
      "id": "fn",
      "label": "Lambda Function",
      "sub": "최대 2회 재시도"
    },
    {
      "id": "dest",
      "label": "Destination / DLQ",
      "sub": "OnFailure 또는 OnSuccess"
    }
  ],
  "steps": [
    {
      "label": "1. 호출자가 이벤트 전송",
      "note": "내부 큐 적재 후 Lambda가 202 Accepted를 반환합니다.",
      "activeNodes": [
        "caller",
        "queue"
      ]
    },
    {
      "label": "2. 함수 실행 및 재시도",
      "note": "오류 시 지연 후 최대 2회 추가 재시도합니다.",
      "activeNodes": [
        "fn"
      ]
    },
    {
      "label": "3. 최종 결과 라우팅",
      "note": "재시도 소진 실패는 분석 및 재처리를 위해 OnFailure Destination 또는 DLQ로 전송됩니다.",
      "activeNodes": [
        "dest"
      ]
    }
  ]
}
```

## 비동기 실패를 Destinations 또는 DLQ로 라우팅하기

실패가 보관되도록 검사 함수를 구성합니다. AWS CLI v2로는 다음과 같습니다.

```bash
aws lambda put-function-event-invoke-config \
  --function-name file-scanner \
  --maximum-retry-attempts 2 \
  --maximum-event-age-in-seconds 3600 \
  --destination-config '{"OnFailure":{"Destination":"arn:aws:sqs:eu-west-1:111122223333:scan-failures"}}'
```

역할이 큐에 쓸 수 있도록 허용합니다.

```json
{"Effect":"Allow","Action":"sqs:SendMessage",
 "Resource":"arn:aws:sqs:eu-west-1:111122223333:scan-failures"}
```

사람이 알 수 있도록 큐의 `ApproximateNumberOfMessagesVisible`에 CloudWatch 경보를 설정합니다. 검사 서비스가 복구되면 작은 함수나 스크립트가 실패 큐를 읽고 이벤트를 다시 보냅니다. 전달된 기록은 다음과 같은 모양입니다(줄임).

```json
{
  "version": "1.0",
  "timestamp": "2026-11-17T09:12:44.012Z",
  "requestContext": {
    "requestId": "9c3d...", "functionArn": "arn:aws:lambda:eu-west-1:111122223333:function:file-scanner:$LATEST",
    "condition": "RetriesExhausted", "approximateInvokeCount": 3
  },
  "requestPayload": { "Records": [ { "s3": { "object": { "key": "uploads/invoice.pdf" } } } ] },
  "responseContext": { "statusCode": 200, "functionError": "Unhandled" },
  "responsePayload": { "errorMessage": "scanner unreachable" }
}
```

`condition`에는 `RetriesExhausted`가 나타나고, 페이로드에는 원래 이벤트가 담겨 있습니다. 이제 장애는 파일 유실이 아니라 눈에 보이는 적체를 만듭니다.

동기 호출자는 호출자 쪽에서 오류를 처리해야 합니다. 서비스에서 SDK로 함수를 호출하는 예는 다음과 같습니다.

```python
import json, boto3
lam = boto3.client("lambda")
resp = lam.invoke(FunctionName="price-quote", Payload=json.dumps({"sku": "A1"}).encode())
if resp.get("FunctionError"):             # function ran but raised an error
    raise RuntimeError(resp["Payload"].read().decode())
result = json.loads(resp["Payload"].read())
```

함수 안에서 처리되지 않은 예외가 발생해도, `Invoke` API 자체는 HTTP 상태 `200`을 반환하고 `FunctionError`가 설정됩니다. 상태 코드만 확인하는 호출자는 이를 놓칩니다.

:::predict 비동기 호출에서 단순 DLQ 대비 Lambda Destinations의 장점은 무엇입니까?
성공과 실패 결과를 모두 더 풍부한 메타데이터와 함께 SQS, SNS, Lambda, EventBridge 등으로 라우팅할 수 있습니다.
:::

:::warning 비동기 호출의 소진된 실패를 방치하지 않기
- **Lambda가 동기 오류를 재시도한다고 가정하는 것.** 그렇지 않습니다. API Gateway는 그냥 `502`나 `500`을 반환합니다.
- **비동기 함수에 실패 대상이 없는 것.** 재시도가 끝나면 이벤트는 사라집니다. 대상이나 DLQ를 추가하고 그것에 경보를 설정하십시오.
- **SQS 소스의 Lambda 함수에 DLQ를 설정하는 것.** 그 설정은 비동기 호출에 적용됩니다. SQS에서는 **큐의** 재구동 정책을 설정해야 합니다.
- **SQS 배치에서 잘못된 메시지 하나 때문에 예외를 던지는 것.** 모든 메시지가 재시도되고, 부작용이 반복됩니다. 부분 배치 응답을 사용해야 합니다.
- **멱등하지 않게 만드는 것.** 재시도, 중복, 재생이 있으면 이중 결제나 이중 이메일이 생깁니다.
- **가시성 제한 시간이 함수 시간 제한보다 짧은 것.** 첫 번째 호출이 아직 실행 중일 때 두 번째 호출로 메시지가 전달될 수 있습니다.
:::

:::exam-lens 재시도 횟수, 백오프, Destination 대 DLQ 동작 확인하기
- 이벤트 소스를 동기, 비동기, 폴링 기반 중 하나로 분류하고, 누가 몇 번 재시도하는지 말할 수 있어야 합니다.
- 실패한 비동기 이벤트를 잡기 위해 호출 기록을 담는 대상이나 DLQ를 고르고, 필요한 IAM 권한을 알고 있어야 합니다.
- "배치 전체가 다시 처리됨" 증상은 부분 배치 응답으로, "독이 되는 메시지가 샤드를 막음" 증상은 스트림 제어로 고칩니다.
- 중복을 견디기 위해 멱등한 설계를 선택합니다.
- `Invoke` 유형인 `RequestResponse`, `Event`, `DryRun`을 알고 있어야 합니다.

핵심 요약:

- 동기 호출자가 오류와 재시도를 처리합니다. Lambda는 비동기 이벤트를 재시도하며(기본 두 번, 최대 6시간), 대상이나 DLQ를 설정한 경우에만 실패를 보관합니다.
- 대상은 전체 호출 기록을 담고, 성공과 실패를 모두 다룹니다.
- SQS, Kinesis, DynamoDB Streams는 Lambda가 폴링합니다. 부분 배치 응답을 사용하면 잘못된 레코드 하나 때문에 배치 전체가 반복되지 않습니다.
- 각 큐는 자기 DLQ를 가집니다. 그것에 경보를 설정하십시오.
- 멱등한 핸들러를 작성하십시오.
:::
