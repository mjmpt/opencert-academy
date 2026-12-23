---
id: dva3-l-1.1d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: ko
title: Amazon EventBridge와 AWS Step Functions를 이용한 이벤트 기반 패턴
summary: 이벤트 버스, 규칙과 이벤트 패턴, 스케줄, 데드레터 큐, 그리고 Step Functions 상태 머신이 더 나은 조정자가 되는 경우를 설명합니다.
sources:
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rules.html
  title: Amazon EventBridge rules
  checked: 2026-12-13
  expect:
  - rule
  - event bus
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-event-patterns.html
  title: Amazon EventBridge event patterns
  checked: 2026-12-13
  expect:
  - event pattern
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rule-dlq.html
  title: Using dead-letter queues in EventBridge
  checked: 2026-12-13
  expect:
  - dead-letter
- url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
  title: Handling errors in Step Functions workflows
  checked: 2026-12-13
  expect:
  - retry
  - catch
- url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-standard-vs-express.html
  title: Choosing workflow type in Step Functions
  checked: 2026-12-13
  expect:
  - express
  - standard
---

:::brief 다단계 주문 처리가 분기, 대기, 보상을 필요로 합니다
물류 회사는 세 가지 일에 반응하려고 합니다. 자체 애플리케이션에서 발생하는 택배 스캔 이벤트, S3 버킷에 올라오는 파일, 매일 밤 02:00에 실행되는 작업입니다. 각 이벤트는 서로 다른 코드를 시작해야 하며, 새로 들어온 팀이 생산자를 건드리지 않고 네 번째 소비자를 추가하고 싶어 합니다. 나중에 같은 회사는 여러 단계로 이루어진 "반품 택배" 프로세스도 필요로 합니다. 운송장을 만들고, 고객이 스캔할 때까지 기다리고, 결제를 환불하며, 환불이 실패하면 보상 작업을 수행해야 합니다. 첫 번째 요구에는 Amazon EventBridge를, 두 번째 요구에는 AWS Step Functions를 사용합니다.
:::

## Amazon EventBridge 라우팅과 AWS Step Functions 워크플로 비교하기

### Amazon EventBridge: 버스, 이벤트, 규칙, 대상

Amazon EventBridge는 서버리스 이벤트 라우터입니다. 구성 요소는 다음과 같습니다.

- **이벤트**: 무언가 일어났음을 나타내는 JSON 문서입니다. 항상 `source`, `detail-type`, `detail` 같은 필드를 가지며, `time`이나 `account` 같은 메타데이터도 포함합니다.
- **이벤트 버스**: 이벤트가 전달되는 통로입니다. 모든 계정에는 AWS 서비스의 이벤트를 받는 **기본** 버스가 있습니다. 애플리케이션을 위한 **사용자 지정** 버스를 만들 수 있으며, SaaS 파트너의 이벤트는 파트너 버스에서 받을 수 있습니다.
- **규칙**: 버스에 연결되며, **이벤트 패턴**으로 이벤트를 찾아내거나 **스케줄**에 따라 실행됩니다. 일치하는 이벤트는 규칙에 연결된 대상으로 보내집니다.
- **대상**: 이벤트가 가는 곳입니다. 예를 들면 Lambda 함수, SQS 큐, SNS 토픽, Step Functions 상태 머신, Kinesis 스트림, API 대상(HTTPS 엔드포인트), 또는 다른 버스가 될 수 있습니다.

규칙은 폴링하지 않습니다. 생산자가 `PutEvents`를 호출하거나(또는 AWS 서비스가 이벤트를 자동으로 발생시키면), 버스가 규칙을 평가하고 대상으로 밀어 보냅니다.

### 이벤트 패턴

이벤트 패턴은 이벤트의 구조를 그대로 본뜬 JSON입니다. 필드 값이 주어진 목록 안에 있으면 일치합니다. 목록은 "그중 하나"를 뜻합니다. 접두사, 숫자 범위, 필드 존재 여부 등으로도 일치시킬 수 있습니다.

```json
{
  "source": ["logistics.parcels"],
  "detail-type": ["ParcelScanned"],
  "detail": {
    "status": ["DELIVERED", "RETURNED"],
    "weightKg": [{"numeric": [">", 20]}]
  }
}
```

이 패턴은 20kg를 넘는 배송 완료 또는 반품 택배에만 일치합니다. 그 밖의 이벤트는 이 규칙이 무시하므로 소비자에게 비용이 발생하지 않습니다. 모든 이벤트를 받은 뒤 코드에서 버리는 것보다 버스에서 필터링하는 것이 더 저렴하고 단순합니다.

### 스케줄

규칙은 대신 스케줄에 따라 실행될 수 있습니다. **rate** 식(`rate(5 minutes)`)이나 **cron** 식(`cron(0 2 * * ? *)`, 여섯 개 필드, 규칙에서는 UTC 기준)을 사용합니다. EventBridge Scheduler는 일회성 및 반복 스케줄을 위한 새로운 서비스이며 자체 시간대 지원을 제공하지만, 시험 가이드의 개념은 같습니다. 시계가 이벤트를 만들고, 그 이벤트가 대상을 시작합니다.

### 안정성: 재시도와 데드레터 큐

EventBridge는 재시도 가능한 오류로 대상에 대한 전달이 실패하면 다시 시도합니다. 대상마다 **재시도 정책**(이벤트의 최대 수명과 최대 재시도 횟수)을 설정할 수 있고, **데드레터 큐**(전달되지 못한 이벤트를 받는 SQS 큐)를 연결할 수 있습니다. DLQ가 없으면 재시도 후에도 전달되지 못한 이벤트는 버려집니다. 이 차이를 기억해야 합니다. EventBridge의 DLQ는 대상으로의 **전달** 실패를 잡습니다. 대상의 코드 안에서 생기는 실패는 대상의 책임입니다(Lambda 함수는 자체 DLQ나 대상 설정을 가집니다).

EventBridge는 이벤트를 저장하는 **아카이브**와, 저장된 이벤트를 다시 버스로 보내는 **리플레이**도 제공합니다. 새 소비자에게 과거 이벤트가 필요하거나 버그를 고친 뒤에 유용합니다.

### 스키마와 테스트

스키마 레지스트리는 이벤트 구조를 저장하고 코드 바인딩을 생성할 수 있으므로, 팀이 이벤트의 형태에 합의할 수 있습니다. 개발 중에는 콘솔이나 `aws events test-event-pattern`으로 샘플 이벤트에 대해 패턴을 테스트할 수 있습니다.

### AWS Step Functions: 오케스트레이션

Step Functions **상태 머신**은 JSON 문서인 **Amazon States Language(ASL)**로 정의됩니다. 상태에는 `Task`(작업 수행, 예: Lambda 호출 또는 AWS API 직접 호출), `Choice`(분기), `Parallel`, `Map`(반복), `Wait`, `Pass`, `Succeed`, `Fail`이 있습니다. 내장 **통합** 기능을 사용하면 연결용 Lambda 함수를 작성하지 않고도 상태에서 여러 AWS 서비스의 API를 호출할 수 있습니다.

오류 처리는 코드로 작성하지 않고 선언합니다. `Retry` 블록은 오류 이름, 간격, 백오프 비율, 최대 시도 횟수를 설정합니다. `Catch` 블록은 재시도가 모두 소진되었을 때 복구 상태로 분기합니다. **보상**(앞선 단계를 되돌리는 작업)을 구현하는 방법이 이것입니다.

워크플로 유형은 두 가지입니다.

| | Standard | Express |
|---|---|---|
| 실행 시간 | 장시간 실행(최대 1년) | 짧음(최대 5분) |
| 실행 모델 | 정확히 한 번, 전체 기록 보관 | 최소 한 번, 결과는 CloudWatch Logs로 전달 |
| 요금 | 상태 전환마다 | 실행 횟수와 실행 시간에 따라 |
| 적합한 용도 | 주문 처리, 승인, 사람의 대기 | 대량 이벤트 처리, 스트리밍 ETL |

Standard 워크플로는 작업 토큰을 기다릴 수도 있습니다. 그러면 외부 시스템(또는 사람)이 `SendTaskSuccess` 또는 `SendTaskFailure`로 응답할 때까지 상태가 멈춰 있습니다.

### 언제 무엇을 쓸지

EventBridge는 이벤트를 독립된 소비자에게 **라우팅**할 때(코레오그래피) 사용합니다. 분기, 대기, 재시도, 롤백이 있는 순서 있는 프로세스가 하나의 눈에 보이는 정의로 필요하면 Step Functions를 사용합니다(오케스트레이션). 둘은 잘 결합됩니다. EventBridge 규칙이 상태 머신을 시작하면 됩니다.

**롤백이 필요한 프로세스를 코레오그래피로 구현하는 경우.** 서로 반응하는 규칙이 많으면 단계를 되돌리기 어렵습니다. `Catch` 경로가 있는 Step Functions를 사용해야 합니다.

## 이벤트 규칙, 재시도, Catch 경로를 명시적으로 모델링하기

AWS CLI v2로 사용자 지정 버스와 규칙 두 개를 만듭니다.

```bash
aws events create-event-bus --name logistics

aws events put-rule --event-bus-name logistics --name delivered-parcels \
  --event-pattern file://pattern.json

aws events put-targets --event-bus-name logistics --rule delivered-parcels \
  --targets 'Id=notify,Arn=arn:aws:lambda:eu-west-1:111122223333:function:notify-customer,DeadLetterConfig={Arn=arn:aws:sqs:eu-west-1:111122223333:eb-dlq},RetryPolicy={MaximumRetryAttempts=5,MaximumEventAgeInSeconds=3600}'

aws events put-rule --name nightly-cleanup --schedule-expression 'cron(0 2 * * ? *)'
```

Lambda 대상의 경우, 함수에는 EventBridge가 함수를 호출하도록 허용하는 리소스 정책이 필요합니다(`aws lambda add-permission`에서 주체를 `events.amazonaws.com`으로, 소스를 규칙 ARN으로 지정합니다). 규칙은 일치하는데 아무것도 실행되지 않는 것은 보통 이 권한이 없어서입니다. SQS, SNS 및 기타 대상도 권한이 필요합니다. 대상의 리소스 정책을 쓰거나, EventBridge가 대상을 위해 맡는 IAM 역할을 사용합니다.

생산자 코드는 사용자 지정 버스 이름으로 발행합니다.

```python
import json, boto3
eb = boto3.client("events")
resp = eb.put_events(Entries=[{
    "EventBusName": "logistics",
    "Source": "logistics.parcels",
    "DetailType": "ParcelScanned",
    "Detail": json.dumps({"parcelId": "P-1042", "status": "DELIVERED", "weightKg": 22}),
}])
assert resp["FailedEntryCount"] == 0   # PutEvents can partially fail
```

`FailedEntryCount`를 확인하십시오. 일부 항목이 실패해도 `PutEvents` 호출 자체는 성공으로 반환하기 때문입니다.

"반품 택배" 프로세스의 경우, 아래 ASL은 환불을 백오프와 함께 두 번 재시도하고, 그래도 실패하면 보상 단계를 실행합니다.

```json
{
  "StartAt": "CreateLabel",
  "States": {
    "CreateLabel": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "create-label", "Payload.$": "$"}, "Next": "Refund"},
    "Refund": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "refund-payment", "Payload.$": "$"},
      "Retry": [{"ErrorEquals": ["States.TaskFailed"], "IntervalSeconds": 2,
                 "MaxAttempts": 2, "BackoffRate": 2.0}],
      "Catch": [{"ErrorEquals": ["States.ALL"], "Next": "CancelLabel"}],
      "End": true},
    "CancelLabel": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "cancel-label", "Payload.$": "$"}, "End": true}
  }
}
```

:::predict 단독 EventBridge 규칙 대신 AWS Step Functions를 선택해야 하는 경우는 언제입니까?
명시적 상태 전이, 병렬 분기, 대기, 재시도, 롤백을 하나의 실행으로 추적해야 할 때입니다.
:::

:::warning 복잡한 워크플로 상태를 연쇄 Lambda 호출 속에 숨기지 않기
- **규칙은 일치하는데 대상이 실행되지 않는 경우.** 대상의 권한(Lambda 리소스 정책, SQS 큐 정책, IAM 역할)을 확인하십시오. EventBridge는 실패를 `FailedInvocations` 지표로 보고합니다.
- **`PutEvents`가 전부 성공하거나 전부 실패한다고 믿는 경우.** `FailedEntryCount`를 확인하고 실패한 항목을 재시도해야 합니다.
- **규칙 대상에 DLQ가 없는 경우.** 전달할 수 없는 이벤트는 재시도 기간이 지나면 사라집니다.
- **패턴이 너무 넓거나 오타가 있는 경우.** 전혀 일치하지 않는 패턴은 아무 반응도 만들지 않습니다. `test-event-pattern`과 실제 샘플 이벤트로 테스트하십시오.
- **매우 많은 짧은 작업에 Standard 워크플로를 쓰는 경우.** 전환마다 요금이 붙어 금액이 빠르게 쌓입니다. 그런 경우에는 Express 워크플로가 맞습니다.
- **워크플로의 모든 Lambda 안에 재시도를 작성하는 경우.** 상태 머신에 `Retry`와 `Catch`를 선언하면 동작이 한 곳에 보입니다.
:::

:::exam-lens EventBridge 코레오그래피와 Step Functions 오케스트레이션 구분하기
- 여러 대상으로 이벤트를 라우팅하고 필터링할 때는 EventBridge를, 조정된 다단계 워크플로에는 Step Functions를 선택합니다.
- 이벤트 패턴을 작성하거나 읽고, 이벤트가 일치하는지 판단할 수 있어야 합니다.
- 스케줄 규칙(rate와 cron), 아카이브와 리플레이, 대상 전달 실패를 위한 DLQ를 알고 있어야 합니다.
- 실행 시간, 규모, 정확히 한 번 실행의 필요성에 따라 Standard와 Express 워크플로를 고릅니다.
- 오류 처리와 보상을 위해 상태 머신에 `Retry`와 `Catch`를 적용합니다.

핵심 요약:

- EventBridge는 규칙으로 버스의 이벤트를 대상에 라우팅합니다. 이벤트 패턴이나 스케줄을 사용합니다.
- 대상에는 재시도 정책과 DLQ를 추가합니다. `PutEvents` 뒤에는 `FailedEntryCount`를 확인합니다.
- 아카이브와 리플레이는 새 소비자와 복구에 도움이 됩니다.
- Step Functions 상태 머신(ASL)은 선언된 Retry, Catch, Choice, Parallel, Map으로 단계를 조정합니다.
- Standard 워크플로는 장시간 실행되며 정확히 한 번 실행되고, Express 워크플로는 짧고 대량으로 실행됩니다.
:::
