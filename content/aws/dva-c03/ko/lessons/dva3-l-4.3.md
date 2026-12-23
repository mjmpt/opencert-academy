---
id: dva3-l-4.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.3
lang: ko
title: '애플리케이션 최적화: 캐싱, Lambda 메모리와 동시성, 메시징 패턴'
summary: 애플리케이션을 더 빠르고 저렴하게 만듭니다. API Gateway와 CloudFront 캐싱, Lambda 메모리 튜닝과 프로비저닝된 동시성, DynamoDB와 ElastiCache 읽기 경로, SQS를 사용한 배치 처리와 비동기 처리를 다룹니다.
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-caching.html
  title: Cache settings for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cache
  - ttl
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-the-cache-key.html
  title: Understand the cache key (CloudFront)
  checked: 2026-12-13
  expect:
  - cache key
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
  title: Configure Lambda function memory
  checked: 2026-12-13
  expect:
  - memory
  - cpu
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-concurrency.html
  title: Configuring reserved concurrency for a function
  checked: 2026-12-13
  expect:
  - provisioned concurrency
- url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/view-lambda-recommendations.html
  title: Viewing Lambda function recommendations (Compute Optimizer)
  checked: 2026-12-13
  expect:
  - lambda
  - memory
- url: https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-errorhandling.html
  title: Handling errors for an SQS event source in Lambda
  checked: 2026-12-13
  expect:
  - partial batch
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
  title: 'Content Domain 4: Troubleshooting and Optimization (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Use AWS AI tools to identify optimization opportunities
  - Detect performance bottlenecks by using AWS services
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

:::brief 트래픽 증가로 컴퓨팅 비용과 꼬리 지연이 상승했습니다
제품 카탈로그 API는 피크 시간에 초당 2,000건의 요청을 처리합니다. 대부분의 요청은 같은 인기 제품 500개를 읽습니다. 월간 청구서를 보면 Lambda와 DynamoDB 읽기 비용이 트래픽보다 빠르게 늘고 있습니다. 배포할 때마다 p99 지연 시간이 900ms가 되며, 야간 가져오기 함수는 큰 파일에서 시간 초과됩니다. 엔지니어링 관리자의 티켓은 이렇습니다. "재작성 없이 카탈로그 비용을 3분의 1 줄이고, p99를 300ms 아래로 유지하십시오." 이 레슨에서는 개발자가 알아야 하는 최적화 도구와 그 효과를 측정하는 방법을 다룹니다.
:::

## 캐싱, Lambda 튜닝, 동시성, 메시징 패턴으로 최적화하기

### 먼저 측정하기

최적화는 데이터에서 시작합니다. CloudWatch 지표(Lambda `Duration`, `ConcurrentExecutions`, `Throttles`, API Gateway `Latency`, `CacheHitCount`, `CacheMissCount`, DynamoDB 소비 용량), 시간이 어디에 쓰이는지 보여 주는 X-Ray 트레이스, 사용 메모리와 초기화 시간을 보여 주는 Lambda `REPORT` 줄을 사용하십시오. AWS Compute Optimizer는 Lambda 함수를 분석하고 과거 기록을 바탕으로 메모리 크기를 추천합니다.

### 캐싱 계층

| 계층 | 캐시하는 대상 | 주요 설정 | 적합한 용도 |
|---|---|---|---|
| CloudFront | 엣지 위치의 HTTP 응답 | 캐시 정책(TTL, 캐시 키: 헤더, 쿠키, 쿼리 문자열) | 공개적으로 캐시 가능한 GET 응답, 정적 자산 |
| API Gateway 캐시(REST API 스테이지) | 스테이지별 엔드포인트 응답 | 기본 TTL 300초, 최대 3600초. 캐시 키 파라미터. 용량 | 반복되는 동일한 API 호출 |
| ElastiCache(Redis OSS, Valkey, Memcached) | 코드가 넣은 모든 데이터 | TTL, 제거 정책, 클러스터 크기 | 세션, 계산 결과, 데이터베이스 쿼리 결과 |
| DynamoDB Accelerator(DAX) | DynamoDB 항목과 쿼리 결과 | 항목 및 쿼리 캐시 TTL | 읽기가 많은 DynamoDB 테이블, 마이크로초 단위 읽기 |
| 함수 내부 캐시 | Lambda 실행 환경의 전역 변수에 있는 데이터 | 직접 정한 만료 | 설정, 토큰, 호출 사이에 재사용되는 작은 조회 값 |

API Gateway 캐싱은 스테이지에서 켜면 기본적으로 `GET` 메서드에 적용되며, 캐시 크기에 따라 시간당 과금되고, 최선 노력(best-effort) 방식입니다. 클라이언트가 `Cache-Control: max-age=0`을 보내 캐시를 우회하려면, 이를 허용하고 권한도 부여해야 합니다. **캐시 키**는 두 요청이 "같은 요청"인지를 결정합니다. 응답을 바꾸는 파라미터만 포함하십시오. 그렇지 않으면 적중률이 급격히 떨어집니다.

### Lambda 메모리와 CPU

Lambda는 메모리 설정(128MB에서 10,240MB 사이)에 비례해 함수에 CPU를 제공합니다. 512MB에서 1,000ms 걸리는 CPU 집약적 함수는 1,536MB에서 300ms 걸릴 수 있습니다. 메모리 x 실행 시간으로 비용을 내므로 비용은 같거나 더 적을 수 있습니다. 실제 테스트나 Compute Optimizer로 튜닝하십시오. `arm64` 아키텍처(AWS Graviton)는 같은 코드에서 대체로 더 좋은 가격 대비 성능을 제공합니다.

### 콜드 스타트와 동시성

**콜드 스타트**는 Lambda가 새 실행 환경을 만들 때 발생합니다. 코드를 내려받고, 런타임을 시작하고, 초기화 코드를 실행합니다. 영향을 줄이는 방법은 다음과 같습니다.

- 패키지를 작게 유지하고, 비용이 큰 설정(SDK 클라이언트, 연결)은 핸들러 바깥에서 한 번만 합니다.
- **프로비저닝된 동시성**은 버전이나 별칭에서 정해진 수의 환경을 초기화된 상태로 유지합니다. 그 용량에 대해서는 콜드 스타트를 없애며, 설정된 동안 과금됩니다. Application Auto Scaling으로 피크 시간에 맞춰 일정을 잡을 수 있습니다.
- **SnapStart**(Java, Python, .NET 같은 지원 런타임용)는 버전을 게시할 때 초기화된 환경의 스냅샷을 만들고, 그 스냅샷에서 복원합니다.

**예약된 동시성**은 다릅니다. 한 함수를 위해 용량을 따로 확보하고 상한도 둡니다. 그래서 하위 데이터베이스가 너무 많은 병렬 호출을 받지 않도록 보호합니다. 예약된 동시성을 0으로 설정하면 그 함수의 모든 호출이 멈춥니다.

### 비동기 처리와 배치

모든 요청이 사용자의 요청 경로 안에서 끝나야 하는 것은 아닙니다. 느린 작업(이미지 처리, 이메일, 가져오기)은 **SQS 큐**나 EventBridge에 넣고 빠르게 응답하십시오. SQS를 Lambda 이벤트 소스로 사용할 때는 다음을 고려하십시오.

- **배치 크기**와 **배치 창**을 설정하면 호출 한 번에 여러 메시지를 처리해 호출 횟수와 비용을 줄일 수 있습니다.
- **부분 배치 응답**(`ReportBatchItemFailures`)은 실패한 메시지 ID만 반환하므로, 성공한 메시지는 다시 시도되지 않습니다.
- 큐의 **가시성 제한 시간**은 SQS 소스에 대한 Lambda 안내에 따라 함수 제한 시간의 여섯 배에 최대 배치 창을 더한 값 이상이어야 합니다.
- 이벤트 소스 매핑의 최대 동시성은 큐를 비우는 속도를 제한합니다.

큰 작업은 오래 걸리는 Lambda 호출 하나 대신 Step Functions(많은 항목에는 Distributed Map)로 나눌 수 있습니다.

### 데이터 접근 최적화

- DynamoDB: `Scan`이 아니라 키가 있는 `Query`를 사용합니다. 필요한 속성만 가져옵니다(`ProjectionExpression`). `BatchGetItem`을 사용합니다. 부하가 고르게 분산되도록 키를 설계합니다. 허용되는 경우 최종 일관성 읽기를 사용합니다(강력 일관성 읽기 비용의 절반).
- S3: 큰 객체에는 바이트 범위 읽기와 멀티파트 업로드를 사용합니다. 정적 콘텐츠 앞에는 CloudFront를 둡니다.
- SDK 클라이언트에서 HTTP 연결을 재사용합니다(keep-alive).

### 최적화 결정에 대한 AI 지원

DVA-C03에는 최적화 기회를 찾는 AWS AI 도구가 포함됩니다. 코딩 도우미는 느린 코드 경로를 검토해 리팩터링을 제안할 수 있고, AWS 서비스 권장 사항은 측정할 리소스 설정을 알려줄 수 있습니다. 모든 출력은 가설로 취급합니다. 영향을 받는 요청 경로를 확인하고 지연 시간, 오류, 처리량, 비용의 기준선을 설정한 다음 한 번에 한 요소만 변경합니다. 대표 입력으로 부하를 반복하고 결과를 비교합니다. 재시도, 메모리 또는 종속 서비스 호출이 늘어난다면 함수가 짧아져도 비용이 자동으로 줄지는 않습니다.

Lambda에서는 메모리와 아키텍처 설정에 따른 실행 시간과 청구 시간을 비교합니다. 컨테이너 서비스에서는 CPU와 메모리 사용량, 태스크 재시작 수, 로드 밸런서 응답 시간을 확인합니다. 대기열에서는 배치 크기나 동시성을 바꾸기 전에 가장 오래된 메시지의 경과 시간과 수신 횟수를 살펴봅니다. 정확성과 필요한 서비스 수준을 지키면서 측정 가능한 개선으로 이어질 때 권장 사항이 유용합니다.

AWS Quick은 Kiro에 모듈 리팩터링을 요청할 수 있습니다. 제안된 변경을 검토하고 동일한 부하를 실행한 뒤 수락하기 전에 기준선과 측정값을 비교합니다.

## 각 변경 전후의 p95/p99 지연과 비용 측정하기

팀은 먼저 측정하고, 한 번에 한 가지만 바꿉니다.

**1. 자주 읽히는 데이터 캐싱.** 제품 상세 엔드포인트 `GET /products/{id}`는 거의 바뀌지 않습니다. 팀은 TTL 300초로 API Gateway 스테이지 캐시를 켜고, 캐시 키는 경로 파라미터 `id`에만 둡니다:

```bash
aws apigateway update-stage --rest-api-id a1b2c3d4e5 --stage-name prod \
  --patch-operations \
    op=replace,path=/cacheClusterEnabled,value=true \
    op=replace,path=/cacheClusterSize,value=0.5 \
    op=replace,path=/*/*/caching/ttlInSeconds,value=300
```

한 시간 뒤 `CacheHitCount`는 85퍼센트 적중을 보여 주고, 그 경로의 Lambda 호출도 같은 비율만큼 줄었습니다.

**2. 메모리 튜닝.** 같은 이벤트를 여러 크기로 테스트한 결과:

| 메모리 | 평균 소요 시간 | 호출당 상대 비용 |
|---|---|---|
| 512 MB | 820 ms | 1.00 |
| 1,024 MB | 390 ms | 0.95 |
| 1,769 MB | 240 ms | 1.01 |

팀은 `arm64`에서 1,024 MB를 선택했습니다. 더 빠르고 조금 더 저렴합니다.

**3. 피크 시간의 배포 후 콜드 스타트 제거.** `live` 별칭에 프로비저닝된 동시성 50을 설정하고, Application Auto Scaling으로 08:00부터 20:00까지 일정을 잡습니다:

```bash
aws lambda put-provisioned-concurrency-config --function-name catalog \
  --qualifier live --provisioned-concurrent-executions 50
```

**4. 야간 가져오기 수정.** 이제 가져오기는 파일의 각 행을 배치로 SQS에 씁니다. 소비자 함수는 10초 배치 창으로 100개씩 배치를 읽고, 부분 실패를 보고합니다:

```python
def handler(event, context):
    failures = []
    for record in event["Records"]:
        try:
            upsert_product(json.loads(record["body"]))
        except Exception:
            failures.append({"itemIdentifier": record["messageId"]})
    return {"batchItemFailures": failures}
```

2주 후 결과는 p99 210ms였고, Lambda와 DynamoDB 읽기 비용은 38퍼센트 줄었습니다.

:::predict Lambda 메모리를 높이면 호출당 총 청구 비용이 오히려 줄어들 수 있는 이유는 무엇입니까?
메모리 증가로 CPU가 비례 증가해 실행 시간이 충분히 짧아지면 청구 GB-초가 감소할 수 있습니다.
:::

:::warning 기준선 없이 여러 변수를 동시에 변경하지 않기
- **측정 없이 최적화.** 각 변경 전후로 지표, 트레이스, Compute Optimizer를 사용하십시오.
- **메모리를 낮추면 비용이 줄어든다고 가정.** 메모리를 늘리면 더 빨리 끝나고 비용이 줄 수도 있습니다. 테스트하십시오.
- **모든 헤더와 쿼리 문자열을 포함한 캐시 키.** 적중률이 거의 0으로 떨어집니다. 응답을 바꾸는 값만 포함하십시오.
- **예약된 동시성과 프로비저닝된 동시성 혼동.** 예약된 동시성은 상한을 두고 용량을 보장합니다. 프로비저닝된 동시성은 환경을 미리 초기화해 콜드 스타트를 없앱니다.
- **배치 전체 재시도.** 부분 배치 응답이 없으면 잘못된 메시지 하나 때문에 배치 전체가 다시 처리됩니다.
- **최신 상태여야 하거나 사용자별인 데이터를 키에 사용자 정보 없이 캐시.** 한 사용자가 다른 사용자의 데이터를 볼 수 있습니다. 맞는 키 없이 개인화된 응답을 캐시하지 마십시오. 아예 캐시하지 않는 것이 나을 수도 있습니다.
:::

:::exam-lens 병목을 캐싱, 배치화, 적정 크기 조정과 연결하기
- 시나리오에 맞는 캐싱 계층(CloudFront, API Gateway 캐시, ElastiCache, DAX, 함수 내부)을 선택하고 TTL과 캐시 키를 설정합니다.
- Lambda 메모리, 아키텍처, 초기화 코드를 튜닝해 실행 시간과 비용을 줄입니다.
- 예약된 동시성, 프로비저닝된 동시성, SnapStart를 구별합니다.
- SQS로 느린 작업을 비동기 처리로 옮기고, 배치와 부분 배치 응답을 사용합니다.
- DynamoDB와 S3의 데이터 접근을 최적화합니다.

핵심 요약:

- 무엇인가를 바꾸기 전에 지표, 트레이스, Compute Optimizer로 측정하십시오.
- 엣지, API, 메모리 저장소, 함수 내부 중 어디에서든 신중하게 설계한 캐시 키로 캐싱하십시오.
- Lambda 메모리는 CPU를 정합니다. 가장 저렴한 설정이 가장 작은 설정인 경우는 드뭅니다.
- 프로비저닝된 동시성과 SnapStart는 콜드 스타트를 줄이고, 예약된 동시성은 상한을 두고 보호합니다.
- 비동기 큐, 배치, 부분 배치 응답은 백그라운드 작업을 더 빠르고 저렴하게 만듭니다.
:::
