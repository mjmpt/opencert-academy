---
id: dva3-l-4.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.1
lang: ko
title: '근본 원인 분석: CloudWatch Logs Insights, 지표, AWS X-Ray 트레이스'
summary: 애플리케이션이 실패하는 이유를 찾습니다. Lambda와 API Gateway 오류를 읽고, CloudWatch Logs Insights로 로그를 조회하고, AWS X-Ray 서비스 맵과 트레이스로 요청을 따라가며, 일반적인 HTTP 및 서비스 오류 코드를 해석합니다.
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/apigateway-enabling-xray.html
  title: "Set up AWS X-Ray with API Gateway REST APIs"
  checked: 2026-12-23
  expect: ["REST APIs", "active tracing"]
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/AnalyzingLogData.html
  title: Analyzing log data with CloudWatch Logs Insights
  checked: 2026-12-13
  expect:
  - logs insights
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/CWL_QuerySyntax.html
  title: CloudWatch Logs Insights query syntax
  checked: 2026-12-13
  expect:
  - filter
  - stats
- url: https://docs.aws.amazon.com/xray/latest/devguide/aws-xray.html
  title: What is AWS X-Ray?
  checked: 2026-12-13
  expect:
  - trace
  - segment
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-concepts.html
  title: AWS X-Ray concepts
  checked: 2026-12-13
  expect:
  - annotations
  - subsegment
- url: https://docs.aws.amazon.com/lambda/latest/dg/monitoring-cloudwatchlogs.html
  title: Sending Lambda function logs to CloudWatch Logs
  checked: 2026-12-13
  expect:
  - log group
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-request-throttling.html
  title: Throttle requests to your REST APIs (API Gateway)
  checked: 2026-12-13
  expect:
  - throttl
  - '429'
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
  title: 'Content Domain 4: Troubleshooting and Optimization (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Use AWS AI tools to analyze errors and to generate troubleshooting suggestions
  - Interpret application metrics, logs, and traces
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/troubleshooting.html
  title: Troubleshooting CloudFormation
  checked: 2026-12-13
  expect:
  - stack events
  - failure event
- url: https://docs.aws.amazon.com/quick/latest/userguide/coding-agents.html
  title: Coding agents (AWS Quick)
  checked: 2026-12-13
  expect:
  - use Kiro to refactor a module
  - delegate tasks
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro Documentation (AWS)
  checked: 2026-12-13
  expect:
  - generating code, tests
  - Spec-driven coding

---

:::brief 간헐적 504 타임아웃이 API Gateway, Lambda, DynamoDB를 가로지릅니다
09시 40분, 지원 큐에 "checkout failed" 티켓이 쌓이기 시작합니다. API Gateway 대시보드에서 5xx 오류가 거의 0에서 8퍼센트까지 올라가고, p99 지연 시간이 300ms에서 6초로 뛰었습니다. 오늘은 아무것도 배포하지 않았습니다. 당직 개발자는 10시 30분 장애 회의 전에 원인을 찾아야 합니다. 코드 문제인지, 의존 서비스 문제인지, 할당량 문제인지, 잘못된 데이터 문제인지 가려내야 합니다. 이 레슨에서는 AWS가 제공하는 증거를 살펴보고, 이를 빠르게 읽는 방법을 설명합니다.
:::

## CloudWatch Logs Insights, 지표, AWS X-Ray 추적 상호 연관하기

### 증상에서 시작해 범위 좁히기

근본 원인 분석은 사용자에게 보이는 증상에서 시작해, 실패한 구성 요소를 찾고, 마지막으로 이유를 찾아갑니다. AWS에서 주요 증거 출처는 다음과 같습니다.

- **CloudWatch 지표**: 서비스별 횟수와 소요 시간(API Gateway `5XXError`, `4XXError`, `Latency`, `IntegrationLatency`, Lambda `Errors`, `Throttles`, `Duration`, `ConcurrentExecutions`, DynamoDB `ThrottledRequests`, `ConsumedReadCapacityUnits`, SQS `ApproximateAgeOfOldestMessage`).
- **CloudWatch Logs**: 코드와 서비스가 기록한 내용입니다. 각 Lambda 함수는 `/aws/lambda/<function-name>` 로그 그룹에 기록하며, 실행 환경마다 로그 스트림이 하나씩 생깁니다. Lambda는 `START`, `END`, `REPORT` 줄을 추가합니다. `REPORT` 줄은 콜드 스타트 시의 소요 시간, 과금 시간, 사용 메모리, 초기화 시간을 보여 줍니다.
- **AWS X-Ray 트레이스**: 하나의 요청이 여러 서비스를 거치는 경로이며, 구간별 시간을 보여 줍니다.
- **AWS CloudTrail**: 계정에서 누가 무엇을 바꿨는지 보여 줍니다(삭제된 권한, 변경된 설정 등).

### API Gateway 지연 시간 읽기

`Latency`는 API Gateway가 응답하는 데 걸리는 전체 시간입니다. `IntegrationLatency`는 백엔드(예: Lambda)에서 보낸 시간입니다. 둘 다 함께 올라가면 백엔드가 느린 것입니다. `Latency`만 올라가면 authorizer, 매핑 템플릿, 제한(throttling) 같은 API Gateway 자체를 살펴보십시오. API Gateway REST 통합은 최대 통합 시간 제한(기본값 29초)이 지나면 시간 초과되며, 클라이언트에는 504로 보입니다.

### 주요 오류 코드와 일반적인 의미

| 코드 또는 오류 | 발생 위치 | 일반적인 원인 |
|---|---|---|
| 400 Bad Request | API Gateway, SDK | 잘못된 입력, 요청 검증 실패 |
| 403 Forbidden / AccessDenied | API Gateway, 모든 서비스 | IAM 권한 누락, authorizer 거부, 잘못된 리소스 정책, WAF 차단 |
| 404 Not Found | API Gateway | 잘못된 경로 또는 스테이지, API를 다시 배포하지 않음 |
| 429 Too Many Requests | API Gateway | 계정, 스테이지, 메서드 또는 사용량 계획 한도에 따른 제한 |
| 500 Internal Server Error | Lambda와 함께 쓰는 API Gateway | Lambda가 처리되지 않은 오류를 반환했거나 잘못된 프록시 응답을 보냄 |
| 502 Bad Gateway | Lambda 프록시와 함께 쓰는 API Gateway | 함수 응답이 예상 형식이 아님 |
| 503 / 504 | API Gateway | 백엔드를 사용할 수 없거나 통합 시간 초과 |
| `ThrottlingException`, `ProvisionedThroughputExceededException` | SDK 호출 | 서비스 할당량 또는 DynamoDB 용량 초과. 백오프를 두고 재시도 |
| `TooManyRequestsException` | Lambda Invoke | 동시성 한도 도달 |
| `Task timed out after N seconds` | Lambda 로그 | 함수가 제한 시간에 도달. 대개 느린 의존 서비스를 기다리는 중 |

### CloudWatch Logs Insights

Logs Insights는 지정한 시간 범위에서 하나 이상의 로그 그룹을 대상으로 쿼리를 실행합니다. 명령은 파이프로 연결합니다: `fields`, `filter`, `stats`, `sort`, `limit`, `parse`. JSON 로그의 필드는 자동으로 찾아내며, Lambda의 경우 `REPORT` 줄에서 `@duration`, `@billedDuration`, `@maxMemoryUsed`, `@initDuration`, `@requestId`를 제공합니다. 구조화된 JSON 로그를 쓰면 자유 형식 텍스트보다 쿼리가 훨씬 쉽습니다.

### AWS X-Ray

X-Ray는 **트레이스**를 수집합니다. 트레이스는 하나의 요청을 따라가며(`X-Amzn-Trace-Id` 헤더로 전달되는 트레이스 ID로 식별), **세그먼트**(요청을 처리한 서비스마다 하나)와 **서브세그먼트**(DynamoDB `PutItem`이나 파트너 API에 대한 HTTP 호출 같은 하위 호출)로 구성됩니다. **주석(annotation)**은 필터링할 수 있도록 인덱싱된 키-값 쌍입니다(예: `customer_tier = "gold"`). **메타데이터**는 인덱싱되지 않는 추가 데이터입니다. **서비스 맵(trace map)**은 모든 서비스와 서비스 사이의 오류 및 지연 비율을 그리므로, 빨간 노드가 실패한 의존 서비스를 가리킵니다. **샘플링 규칙**은 얼마나 많은 요청을 추적할지 정합니다(기본값은 초당 첫 요청과 추가 요청의 일정 비율).

Lambda를 추적하려면 함수에서 **활성 추적(active tracing)**을 켜십시오. API Gateway REST API에서는 스테이지에서 X-Ray 추적을 활성화합니다. AWS SDK 호출은 SDK가 계측되어 있으면(X-Ray SDK 또는 AWS Distro for OpenTelemetry) 서브세그먼트로 나타납니다.

### 그 밖의 빠른 점검

- **최근 변경 사항**: `UpdateFunctionConfiguration`, `PutRolePolicy`, `UpdateTable` 등에 대한 CloudTrail 이벤트 기록.
- **할당량**: Service Quotas 콘솔과 Lambda `Throttles` 지표.
- **데드 레터 큐와 실패 대상**: 여기 쌓인 메시지는 어떤 입력이 실패했는지 보여 줍니다.

### 배포 증거와 AI 문제 해결 지원

릴리스가 실패하면 코드를 변경하기 전에 서비스 출력을 수집합니다. CodeBuild에서는 실패한 단계를 찾아 빌드 로그와 테스트 보고서를 엽니다. CodeDeploy에서는 배포 상태, 수명 주기 이벤트, 해당 이벤트와 관련된 에이전트 또는 함수 로그를 확인합니다. CloudFormation 배포에서는 스택 이벤트를 읽어 처음 실패한 리소스와 그 이유를 확인합니다. ECS에서는 서비스 이벤트, 중지된 태스크의 사유, 컨테이너 로그 스트림을 비교합니다. 배포 식별자와 시간을 보존해 애플리케이션 트레이스와 대조할 수 있게 합니다.

DVA-C03에는 오류를 분석하고 문제 해결 단계를 제안하는 AWS AI 도구가 포함됩니다. 도우미가 오류 일부를 요약하거나 가능한 원인을 설명할 수 있습니다. 승인된 최소한의 맥락만 제공하고 로그, 지표, 트레이스, 서비스 문서로 제안을 검증합니다. 프로덕션이 아닌 환경에서 문제를 재현하거나 제안된 수정을 테스트합니다. 생성된 설명은 조사 단서입니다. 증거와 통제된 변경으로 근본 원인을 확인합니다.

AWS Quick은 코드 분석이나 디버깅 작업을 Kiro에 위임할 수 있습니다. 민감 정보를 제거한 오류 일부와 관련 함수를 제공한 뒤 모든 제안을 AWS 로그, 지표, 트레이스, 서비스 문서로 검증합니다.

```oca-walkthrough
{
  "id": "dva3-l-4-1-observability-flow",
  "mode": "flow",
  "platform": "CloudWatch and AWS X-Ray",
  "title": "AWS 서비스를 가로지르는 느린 요청 추적",
  "caption": "추적 ID가 분산 홉 전반에서 로그, 지표, 세그먼트를 연결합니다.",
  "trademark": "AWS 공식 문서를 기반으로 한 설명 다이어그램입니다. Amazon Web Services 및 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 없습니다.",
  "nodes": [
    {
      "id": "apigw",
      "label": "API Gateway",
      "sub": "추적 헤더 추가"
    },
    {
      "id": "lambda",
      "label": "Lambda",
      "sub": "핸들러 세그먼트"
    },
    {
      "id": "ddb",
      "label": "DynamoDB",
      "sub": "하위 세그먼트 지연"
    },
    {
      "id": "xray",
      "label": "X-Ray & Logs",
      "sub": "근본 원인 보기"
    }
  ],
  "steps": [
    {
      "label": "1. 엣지에서 추적 시작",
      "note": "API Gateway가 들어오는 요청에 추적 ID 헤더를 부착합니다.",
      "activeNodes": [
        "apigw"
      ]
    },
    {
      "label": "2. Lambda 세그먼트 기록",
      "note": "활성 추적이 초기화 시간과 핸들러 실행 시간을 수집합니다.",
      "activeNodes": [
        "lambda"
      ]
    },
    {
      "label": "3. 하위 세그먼트 수집",
      "note": "계측된 SDK가 DynamoDB 호출 지연과 재시도를 기록합니다.",
      "activeNodes": [
        "ddb"
      ]
    },
    {
      "label": "4. X-Ray 및 로그 상관 분석",
      "note": "느린 추적을 필터링하고 동일 request ID로 구조화 로그를 확인합니다.",
      "activeNodes": [
        "xray"
      ]
    }
  ]
}
```

## 함수 실행 시간과 느린 하위 세그먼트 분리하기

당직 개발자가 증거를 하나씩 확인합니다.

**1. 지표.** API Gateway `IntegrationLatency`가 `Latency`와 함께 올라갑니다. 따라서 백엔드가 느린 것입니다. Lambda `Errors`는 늘었고, `Throttles`는 0이며, checkout 함수의 `Duration`은 6초 제한 시간에 가까운 상태입니다.

**2. Logs Insights**, 최근 1시간 동안 `/aws/lambda/checkout` 대상:

```
fields @timestamp, @requestId, @message
| filter @message like /Task timed out/ or level = "ERROR"
| sort @timestamp desc
| limit 50
```

대부분의 오류는 `Task timed out after 6.00 seconds`입니다. 두 번째 쿼리는 5분 단위로 소요 시간을 비교합니다:

```
filter @type = "REPORT"
| stats avg(@duration), max(@duration), count(*) by bin(5m)
```

09시 38분에 소요 시간이 급격히 늘었습니다.

**3. X-Ray.** 서비스 맵에서 checkout 함수는 노란색으로 보이고, 외부 `payments.partner.example` HTTP 엔드포인트로 가는 연결선이 빨간색입니다. 실패한 요청의 트레이스에서는 파트너 호출에 5.8초짜리 서브세그먼트가 보입니다. 주석 `payment_provider = "partner-a"`로 트레이스를 필터링하면 느린 요청이 모두 그 제공자를 사용한다는 점이 확인됩니다.

**4. 결론과 조치.** 파트너 API가 느리고, 함수는 자체 제한 시간까지 기다리다가, API Gateway가 5xx를 반환합니다. 팀은 HTTP 클라이언트 시간 제한을 2초로 낮추고 재시도를 한 번 추가했습니다. 응답이 무한정 멈추지 않도록 "다시 시도하십시오" 응답을 반환하고, 기능 플래그로 백업 제공자를 켰습니다. 지연 시간은 몇 분 안에 떨어졌습니다. 후속 조치는 파트너 호출 지연 시간 경보와 서킷 브레이커입니다.

다른 장애인 429 급증이라면 분석은 API Gateway의 제한 설정과 사용량 계획부터 시작합니다. 로그에 `ProvisionedThroughputExceededException`이 보이면 DynamoDB 용량이나 집중된 파티션 키(hot partition key)를 의심해야 합니다.

:::predict p50은 정상인데 p99 지연만 높은 API에서 어느 하위 호출이 지연됐는지 보여 주는 도구는 무엇입니까?
AWS X-Ray 분산 추적이 API Gateway, Lambda, 하위 AWS 서비스별 세그먼트 지연을 보여 줍니다.
:::

:::warning 단일 평균 지표만으로 근본 원인을 추측하지 않기
- **코드의 오류 메시지만 읽기.** "Timed out"은 증상일 뿐입니다. 트레이스를 보면 어느 호출이 기다리고 있었는지 드러납니다.
- **해결책으로 Lambda 제한 시간 늘리기.** 느린 의존 서비스를 가리고 사용자를 더 오래 기다리게 합니다. 클라이언트 시간 제한은 함수 제한 시간보다 짧게 설정하십시오.
- **자유 형식 로그.** 쿼리하기 어렵습니다. 요청 ID와 핵심 필드를 포함해 JSON으로 기록하십시오.
- **운영 환경에서 추적을 끈 상태.** 샘플링을 설정해 X-Ray를 켜 두면 장애가 시작될 때 트레이스가 남아 있습니다.
- **403과 429 혼동.** 403은 권한 또는 authorizer 문제이고, 429는 제한(throttling)입니다.
- **최근 구성 변경 무시.** "아무것도 배포하지 않았다"고 해도 CloudTrail을 확인하십시오.
:::

:::exam-lens 증상에 따라 Logs Insights, 지표, X-Ray 선택하기
- CloudWatch 지표와 로그를 읽어 실패한 구성 요소를 찾습니다. Lambda `REPORT` 줄도 포함합니다.
- `filter`, `stats`, `bin`으로 간단한 Logs Insights 쿼리를 작성할 수 있어야 합니다.
- X-Ray 서비스 맵, 트레이스, 세그먼트, 서브세그먼트, 주석을 사용해 느리거나 실패하는 호출을 찾습니다.
- API Gateway의 HTTP 상태 코드와 일반적인 SDK 예외를 해석합니다.
- 제한(throttling), 권한, 시간 초과, 잘못된 응답 형식 문제를 구별합니다.

핵심 요약:

- 증상에서 구성 요소, 원인으로 좁혀 가며 지표, 로그, 트레이스, CloudTrail을 사용하십시오.
- API Gateway `Latency`와 `IntegrationLatency`를 비교하면 백엔드가 느린지 알 수 있습니다.
- Logs Insights는 구조화된 로그를 빠르게 쿼리합니다. Lambda `REPORT` 필드는 소요 시간과 메모리를 보여 줍니다.
- X-Ray 트레이스와 서비스 맵은 어느 하위 호출이 실패하거나 기다리는지 보여 줍니다.
- 시간 제한, 재시도, 용량, 권한 등 증상이 아니라 원인을 고치십시오.
:::
