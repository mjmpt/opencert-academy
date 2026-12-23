---
id: dva3-l-4.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.2
lang: ko
title: '관측성을 위한 코드 계측: 구조화된 로그, 사용자 지정 지표, 트레이스, 경보'
summary: 애플리케이션 코드에 관측성을 더합니다. JSON 로깅, PutMetricData와 Embedded Metric Format을 사용하는 CloudWatch 사용자 지정 지표, 지표 필터, X-Ray 주석과 서브세그먼트, 사용자에게 중요한 것에 대한 경보를 다룹니다.
sources:
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Embedded_Metric_Format.html
  title: Embedding metrics within logs (CloudWatch Embedded Metric Format)
  checked: 2026-12-13
  expect:
  - embedded metric format
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/publishingMetrics.html
  title: Publish custom metrics (CloudWatch)
  checked: 2026-12-13
  expect:
  - putmetricdata
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/cloudwatch_concepts.html
  title: Amazon CloudWatch concepts
  checked: 2026-12-13
  expect:
  - namespace
  - dimension
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/MonitoringLogData.html
  title: Creating metrics from log events using filters
  checked: 2026-12-13
  expect:
  - metric filter
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-api-segmentdocuments.html
  title: AWS X-Ray segment documents
  checked: 2026-12-13
  expect:
  - annotations
  - metadata
- url: https://docs.aws.amazon.com/lambda/latest/dg/python-logging.html
  title: Log and monitor Python Lambda functions
  checked: 2026-12-13
  expect:
  - json
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/AlarmThatSendsEmail.html
  title: Using Amazon CloudWatch alarms
  checked: 2026-12-13
  expect:
  - alarm
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
  title: 'Content Domain 4: Troubleshooting and Optimization (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Monitor workload health
  - liveness and readiness probes
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-migration.html
  title: Migrating from X-Ray instrumentation to OpenTelemetry instrumentation
  checked: 2026-12-13
  expect:
  - maintenance mode
  - OpenTelemetry
- url: https://docs.aws.amazon.com/wellarchitected/latest/container-build-lens/operate.html
  title: Operate container workloads (AWS Well-Architected)
  checked: 2026-12-13
  expect:
  - liveness probes
  - readiness probes
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
  title: X-Ray SDK and Daemon Support timeline
  checked: 2026-12-13
  expect:
  - Maintenance mode
  - February 25th, 2026
---

:::brief 비정형 텍스트 로그가 장애 중 원인 조회를 지연시켰습니다
지난달 checkout 장애 이후 검토에서, 팀은 Lambda 오류는 볼 수 있지만 비즈니스 영향은 파악하지 못한다는 점이 드러났습니다. 실패한 주문이 몇 건인지, 어느 결제 제공자가 느린지, 골드 고객이 영향을 받았는지 아무도 알지 못했습니다. 후속 조치 항목은 이렇게 적혀 있습니다. "checkout 서비스를 계측한다. 제공자별로 orders-placed와 orders-failed 지표를 내보내고, 요청 ID를 포함한 JSON 로그를 기록하며, 제공자와 고객 등급에 대한 트레이스 주석을 추가하고, 실패율에 경보를 설정한다." 이 레슨에서는 이 코드를 작성하는 방법과 사용할 AWS 기능을 보여 줍니다.
:::

## 구조화 로그, 사용자 지정 지표, 추적, 경보 계측하기

### 로그, 지표, 트레이스

- **로그**는 세부 내용이 담긴 이벤트를 기록합니다. 한 요청에 무슨 일이 있었는지 보여 줍니다.
- **지표**는 시간에 따른 숫자입니다. 얼마나 많은지, 얼마나 빠른지, 얼마나 가득 찼는지를 보여 줍니다. 저장 비용이 낮고 경보를 빠르게 설정할 수 있습니다.
- **트레이스**는 여러 서비스를 거치는 한 요청의 경로와 시간을 보여 줍니다.

좋은 계측은 세 가지를 모두 공통 식별자(요청 ID, 트레이스 ID, 주문 ID)와 함께 내보내므로, 경보에서 그 뒤에 있는 로그와 트레이스로 바로 이동할 수 있습니다.

### 구조화된 로깅

각 로그 항목을 일관된 키를 가진 JSON 객체 하나로 기록하십시오: `level`, `message`, `request_id`, `order_id`, `provider`, `duration_ms`. Lambda는 런타임 자체의 로그 줄을 JSON으로 만들고 코드 변경 없이 애플리케이션과 시스템의 **로그 수준**을 설정할 수 있는 **JSON 로그 형식** 설정을 지원합니다. Powertools for AWS Lambda(Python, TypeScript, Java, .NET) 같은 라이브러리는 각 줄에 요청 ID와 콜드 스타트 표시를 추가합니다. 비밀 정보나 개인 데이터 전체를 로그에 남기지 마십시오.

### CloudWatch 지표 개념

지표는 **네임스페이스**(예: `Checkout`)에 속하고, 이름(`OrdersFailed`)을 가지며, 최대 30개의 **차원**(예: `Provider=partner-a` 같은 이름-값 쌍)을 가질 수 있습니다. 차원 값의 각 고유한 조합은 별도의 지표가 되므로, 차원에 카디널리티가 높은 값(주문 ID, 사용자 ID)을 넣지 마십시오. 지표에는 **해상도**가 있습니다. 표준(1분) 또는 고해상도(최소 1초)입니다. **통계**(합계, 평균, 최소, 최대, 샘플 수, p99 같은 백분위수)는 기간 동안의 데이터 포인트를 요약합니다.

### 사용자 지정 지표를 게시하는 세 가지 방법

| 방법 | 방식 | 적합한 경우 | 주의할 점 |
|---|---|---|---|
| `PutMetricData` API | 코드의 SDK 호출 | 장시간 실행되는 앱의 단순 카운터 | 게시할 때마다 지연과 API 호출이 추가됨. 값을 묶어서 보내기 |
| Embedded Metric Format(EMF) | `_aws` 메타데이터 블록이 있는 JSON 로그 줄 | Lambda와 컨테이너. 로그에서 지표를 비동기로 추출 | EMF 스키마를 정확히 따라야 함 |
| 지표 필터 | 로그 그룹에 적용하는 패턴으로 일치하는 줄을 셈 | 기존 로그, 코드 변경 없음 | 로그에서 개수나 값만 셀 수 있음. 새 이벤트에만 적용됨 |

Lambda에서는 보통 EMF를 사용합니다. 함수가 로그 줄 하나를 쓰면 CloudWatch가 지표를 만들고, 요청 경로에 동기 API 호출이 없습니다.

### X-Ray 계측

활성 추적을 켜면 Lambda가 함수 세그먼트를 만듭니다. 코드에서는 다음을 추가합니다.

- 중요한 호출 주위의 **서브세그먼트**(X-Ray SDK가 AWS SDK와 HTTP 클라이언트를 자동으로 패치하거나, 직접 서브세그먼트를 열 수 있습니다).
- **주석(annotation)**: 트레이스를 필터링하기 위한 인덱싱된 키-값 쌍(문자열, 숫자, 불리언). 예를 들어 `provider`와 `customer_tier`가 있습니다. X-Ray는 트레이스당 최대 50개의 주석을 인덱싱합니다.
- **메타데이터**: 디버깅용 추가 객체. 인덱싱되지 않습니다.

AWS Distro for OpenTelemetry(ADOT)는 트레이스를 X-Ray로, 지표를 CloudWatch로 보낼 수 있는 대체 계측 경로입니다.

### 경보

CloudWatch **경보**는 지표 하나 또는 **지표 수학** 식(예: 실패 수를 전체 수로 나눈 값)을 감시하며, 상태를 `OK`, `ALARM`, `INSUFFICIENT_DATA` 사이에서 바꿉니다. 설정 항목은 기간, 평가 기간, 경보를 울리는 데이터 포인트 수(N개 중 M개), 임계값, 누락된 데이터 처리 방식입니다. 작업으로는 SNS 알림 보내기, Auto Scaling이나 EC2 작업 실행, OpsItem이나 인시던트 생성이 있습니다. **복합 경보**는 경보를 AND와 OR로 결합해 잡음을 줄입니다. CPU뿐 아니라 사용자가 체감하는 증상(실패율, 지연 백분위수)에 경보를 설정하십시오.

### 상태 확인과 현재 추적 방향

프로세스가 실행 중인 것과 애플리케이션이 요청을 받을 준비가 된 것은 서로 다른 신호입니다. Amazon EKS의 liveness 프로브는 재시작이 필요한 멈춘 프로세스를 찾을 수 있습니다. readiness 프로브는 시작 중이거나 종속 서비스를 기다리는 Pod에 트래픽을 보낼지 제어합니다. startup 프로브는 시작이 느린 컨테이너에 초기화 시간을 준 뒤 liveness 검사를 적용합니다. ECS에서는 컨테이너 상태 검사와 로드 밸런서 상태 검사를 통해 태스크가 요청을 처리할 수 있는지 판단할 수 있습니다. 중요한 애플리케이션 동작을 시험하도록 검사를 설정하고, 짧은 하위 서비스 장애 중 모든 인스턴스를 비정상으로 표시할 수 있는 종속성 검사는 피합니다.

AWS는 X-Ray SDK와 데몬이 2026년 2월 25일 유지 관리 모드에 들어가 보안 수정만 제공한다고 발표했습니다. AWS는 신규 및 기존 애플리케이션에 OpenTelemetry 계측을 권장합니다. AWS Distro for OpenTelemetry는 트레이스를 X-Ray로 내보낼 수 있습니다. 기존 코드를 유지할 때는 SDK와 데몬이 트레이스 컨텍스트를 어떻게 수집하는지 파악합니다. 새 계측이나 계획된 업그레이드에는 최신 OpenTelemetry 지침을 사용하고 워크로드가 사용하는 수집기와 엔드포인트를 확인합니다.

## request ID가 담긴 JSON 로그와 CloudWatch EMF 지표 발행하기

팀은 Python으로 checkout 핸들러를 계측합니다:

```python
import json, time
from aws_xray_sdk.core import xray_recorder, patch_all

patch_all()  # traces boto3 and requests calls as subsegments

def emit_order_metric(provider, ok, duration_ms):
    print(json.dumps({
        "_aws": {
            "Timestamp": int(time.time() * 1000),
            "CloudWatchMetrics": [{
                "Namespace": "Checkout",
                "Dimensions": [["Provider"]],
                "Metrics": [
                    {"Name": "OrdersPlaced", "Unit": "Count"},
                    {"Name": "OrdersFailed", "Unit": "Count"},
                    {"Name": "PaymentLatency", "Unit": "Milliseconds"}
                ]
            }]
        },
        "Provider": provider,
        "OrdersPlaced": 1 if ok else 0,
        "OrdersFailed": 0 if ok else 1,
        "PaymentLatency": duration_ms
    }))

def handler(event, context):
    order = json.loads(event["body"])
    provider = choose_provider(order)
    xray_recorder.put_annotation("provider", provider)
    xray_recorder.put_annotation("customer_tier", order.get("tier", "standard"))
    start = time.time()
    ok = charge(order, provider)
    duration = int((time.time() - start) * 1000)
    emit_order_metric(provider, ok, duration)
    print(json.dumps({"level": "INFO", "message": "order processed",
                      "request_id": context.aws_request_id,
                      "order_id": order["id"], "provider": provider, "ok": ok}))
    return {"statusCode": 200 if ok else 502, "body": json.dumps({"ok": ok})}
```

`choose_provider`와 `charge`는 앱이 직접 정의한 함수입니다. `Provider`는 차원(값이 적음)이고, `order_id`는 로그 줄에만 있다는 점에 주의하십시오.

지표 수학을 사용한 실패율 경보:

```bash
aws cloudwatch put-metric-alarm --alarm-name checkout-failure-rate \
  --evaluation-periods 3 --datapoints-to-alarm 2 --threshold 5 \
  --comparison-operator GreaterThanThreshold --treat-missing-data notBreaching \
  --alarm-actions arn:aws:sns:eu-west-1:111122223333:oncall \
  --metrics '[
    {"Id":"f","MetricStat":{"Metric":{"Namespace":"Checkout","MetricName":"OrdersFailed"},"Period":60,"Stat":"Sum"},"ReturnData":false},
    {"Id":"p","MetricStat":{"Metric":{"Namespace":"Checkout","MetricName":"OrdersPlaced"},"Period":60,"Stat":"Sum"},"ReturnData":false},
    {"Id":"rate","Expression":"100*f/(f+p)","Label":"Failure %","ReturnData":true}
  ]'
```

코드를 바꿀 수 없는 레거시 앱의 경우, 지표 필터가 로그 그룹에서 `"level":"ERROR"` 줄을 세고, 경보는 그 개수를 감시합니다. 같은 경보를 CodeDeploy 배포 그룹에도 연결하면, 실패율을 높이는 릴리스는 자동으로 롤백됩니다.

:::predict 요청마다 동기적으로 PutMetricData를 호출하는 대신 CloudWatch EMF JSON을 로그로 남기는 이유는 무엇입니까?
요청 경로에 추가 지연이나 스로틀링 없이 구조화 로그에서 비동기로 사용자 지정 지표를 추출할 수 있기 때문입니다.
:::

:::warning 애플리케이션 로그에 시크릿, 토큰, 원본 PII 기록하지 않기
- **카디널리티가 높은 차원.** 사용자 ID마다 별도의 지표가 생기고 비용이 늘어납니다. ID는 차원이 아니라 로그와 트레이스 주석에 넣으십시오.
- **Lambda에서 요청마다 `PutMetricData` 호출.** 지연과 API 호출이 추가됩니다. EMF를 사용하십시오.
- **주석과 메타데이터 혼동.** 필터 식에 사용할 수 있도록 인덱싱되는 것은 주석뿐입니다. 검색할 키는 주석에 넣으십시오.
- **인프라 지표에만 경보 설정.** 사용자는 오류와 지연을 체감합니다. 비율과 백분위수에 경보를 설정하십시오.
- **데이터 포인트 하나에 반응하는 시끄러운 경보.** N개 중 M개 데이터 포인트 방식과 복합 경보를 사용하십시오.
- **비밀 정보나 카드 번호 전체를 로그에 기록.** 기록하기 전에 마스킹하고, 로그 데이터 보호 기능을 사용하십시오.
:::

:::exam-lens 수동 PutMetricData 루프보다 구조화 로그와 EMF 우선 선택하기
- `PutMetricData`, Embedded Metric Format, 지표 필터 중에서 선택합니다.
- 네임스페이스, 차원, 해상도, 통계를 알고, 카디널리티가 높은 차원은 피합니다.
- X-Ray 주석, 메타데이터, 서브세그먼트를 추가하고, 어느 것이 검색 가능한지 알아야 합니다.
- 요청 ID를 포함한 구조화된 JSON 로그를 작성하고 로그 수준을 설정합니다.
- 지표 수학, 경보를 울리는 데이터 포인트 수, 누락 데이터 처리, 작업을 사용해 경보를 구성합니다.

핵심 요약:

- 로그, 지표, 트레이스를 공통 ID로 연결해 계측하십시오.
- 요청 ID가 있는 JSON 로그는 쿼리와 상관 분석을 쉽게 만듭니다.
- EMF는 API 호출 없이 로그 줄을 사용자 지정 지표로 바꾸고, 지표 필터는 기존 로그에서 동작합니다.
- X-Ray 주석은 검색을 위해 인덱싱되고, 메타데이터는 추가 세부 정보를 담습니다.
- 사용자에게 보이는 비율에 적절한 평가 설정으로 경보를 걸면 문제를 잡아내고 배포를 롤백할 수 있습니다.
:::
