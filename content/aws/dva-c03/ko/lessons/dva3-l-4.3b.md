---
id: dva3-l-4.3b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.3
- dva3-1.2
lang: ko
title: 'Lambda 성능: 콜드 스타트, 동시성, VPC 접근'
summary: 실행 환경 수명 주기, 콜드 스타트와 이를 줄이는 방법, 예약된 동시성과 프로비저닝된 동시성, 메모리 조정, 비공개 VPC 리소스에 접근하는 방법을 다룹니다.
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-runtime-environment.html
  title: Understanding the Lambda execution environment lifecycle
  checked: 2026-12-13
  expect:
  - init
  - cold start
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
  title: Understanding Lambda function scaling
  checked: 2026-12-13
  expect:
  - reserved concurrency
  - provisioned concurrency
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-concurrency.html
  title: Configuring reserved concurrency and provisioned concurrency
  checked: 2026-12-13
  expect:
  - provisioned concurrency
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-vpc.html
  title: Giving Lambda functions access to resources in an Amazon VPC
  checked: 2026-12-13
  expect:
  - subnets
  - security groups
- url: https://docs.aws.amazon.com/lambda/latest/dg/best-practices.html
  title: Best practices for working with Lambda functions
  checked: 2026-12-13
  expect:
  - handler
---

:::brief VPC 연결 Lambda에서 콜드 스타트와 하위 연결 고갈이 발생했습니다
체크아웃 API가 Lambda에서 실행됩니다. 09:00에 처음 들어온 고객들은 응답에 4초가 걸리지만, 그 뒤로는 모든 요청이 빠르게 처리됩니다. 플래시 세일 중에는 함수가 동시성 상한에 도달하고, 같은 계정의 다른 함수들이 스로틀링되기 시작합니다. 또한 비공개 RDS 데이터베이스를 읽는 함수는 누군가 VPC에 연결한 뒤로 공개 결제 API에 접근하지 못합니다. 이들은 서로 다른 세 가지 Lambda 동작이며, 각각 문서화된 설정 항목이 있습니다.
:::

## 콜드 스타트, 프로비저닝된 동시성, VPC 네트워킹 다루기

### 실행 환경 수명 주기

Lambda는 코드를 **실행 환경**에서 실행합니다. 실행 환경은 런타임, 코드, 레이어를 담은 격리된 샌드박스입니다. 실행 환경의 수명에는 세 단계가 있습니다.

1. **Init**: Lambda가 환경을 시작하고, 익스텐션과 런타임을 로드하며, 핸들러 **바깥에서** 코드를 실행합니다(import, 클라이언트 생성, 전역 변수).
2. **Invoke**: 이벤트에 대해 핸들러가 실행됩니다.
3. **Shutdown**: 일정 시간 사용되지 않은 뒤 Lambda가 환경을 종료합니다.

**콜드 스타트**는 먼저 init 단계를 거쳐야 하는 호출을 말합니다. **웜** 호출은 기존 환경을 재사용하므로 init을 건너뜁니다. 재사용이 보장되지는 않으므로 정확성을 여기에 의존해서는 안 되지만, 속도를 위해서는 활용해야 합니다. SDK 클라이언트, 데이터베이스 연결, 로드된 설정은 핸들러 **바깥에서** 만들어서 환경마다 한 번만 생성되도록 하십시오.

콜드 스타트를 길게 만드는 요인은 다음과 같습니다. 큰 패키지나 이미지, 무거운 import, 느린 런타임 시작(조정하지 않으면 Java와 .NET은 Python이나 Node.js보다 느리게 시작합니다), 네트워크 설정, 그리고 시크릿 조회처럼 init에서 수행하는 작업입니다. 의존성을 줄이고, import를 지연시키고, 더 가벼운 런타임을 고르고, 메모리를 늘리고(메모리가 많을수록 init에 쓸 CPU도 많아집니다), 사전 워밍 기능(프로비저닝된 동시성, 지원되는 런타임의 SnapStart)을 사용하면 줄일 수 있습니다.

### 동시성

**동시성**은 같은 시점에 요청을 처리하는 실행 환경의 수입니다. 환경 하나는 한 번에 요청 하나만 처리합니다. 모든 환경이 바쁠 때 요청이 들어오면 Lambda는 다음 한도까지 환경을 더 만듭니다.

- 리전별 **계정 동시성 할당량**입니다(할당량 페이지에 기본값 1,000이 나와 있으며, 상향 요청할 수 있습니다). 모든 함수가 이 할당량을 함께 씁니다.
- 함수별 **확장 속도**입니다(함수당 10초마다 실행 환경 1,000개).

수요가 한도를 넘으면 Lambda는 **스로틀링**합니다. 동기 호출자는 `429`(`TooManyRequestsException`)를 받고, 비동기 이벤트는 큐에 들어갔다가 재시도되며, 폴링 기반 소스는 속도가 느려집니다.

함수가 얼마나 쓸 수 있는지는 두 가지 설정으로 조절합니다.

| 설정 | 기능 | 비용 | 사용할 때 |
|---|---|---|---|
| **예약된 동시성** | 계정 풀의 일정 몫을 함수에 보장**하고**, 그 수로 상한도 둡니다. 0으로 설정하면 함수가 멈춥니다. | 무료 | 중요한 함수가 자원을 빼앗기지 않도록 하거나, 하위 데이터베이스에 연결이 너무 많이 몰리지 않도록 보호할 때 |
| **프로비저닝된 동시성** | 지정한 수만큼 환경을 초기화한 상태로 유지하여, 그 호출들이 콜드 스타트를 겪지 않게 합니다. | 프로비저닝한 양만큼 비용을 지불합니다 | 피크 시간을 예측할 수 있는 지연에 민감한 트래픽일 때 |

프로비저닝된 동시성은 `$LATEST`가 아니라 **버전 또는 별칭**에 적용됩니다. Application Auto Scaling으로 일정을 잡을 수 있습니다(09:00 전에 늘리고, 밤에 줄입니다). 프로비저닝한 양을 넘는 요청은 일반 온디맨드 환경을 사용합니다.

### 메모리 조정

메모리가 CPU를 결정합니다. 가격이 메모리에 실행 시간을 곱한 값이므로, 메모리를 늘리면 **같은 비용이거나 더 적은 비용으로 더 빠르게** 실행될 수 있습니다. 최적점을 찾으려면 여러 메모리 크기로 함수를 실행하고 실행 시간과 비용을 비교하면 됩니다. 오픈 소스 도구인 AWS Lambda Power Tuning이 Step Functions로 이 과정을 자동화합니다. CloudWatch의 REPORT 로그 줄에 `Max Memory Used`가 표시되므로, 메모리를 과도하게 할당했는지 확인할 수 있습니다.

### 비공개 리소스에 접근하기: VPC의 Lambda

기본적으로 함수는 AWS가 관리하는 네트워크에서 실행됩니다. 이 네트워크는 외부 인터넷으로 나가는 접근은 가능하지만 VPC의 비공개 서브넷에는 닿지 않습니다. RDS 인스턴스, ElastiCache 클러스터, 내부 서비스에 접근하려면 함수에 **서브넷**과 **보안 그룹**을 지정해 VPC에 연결해야 합니다. Lambda는 이 서브넷에 탄력적 네트워크 인터페이스를 만듭니다(Hyperplane을 통해 환경끼리 공유합니다).

VPC에 연결된 함수는 기본 인터넷 접근을 잃습니다. 이 함수는 **사용자의** 서브넷 라우팅 테이블을 사용합니다. 인터넷으로 나가는 호출이 필요하면, 함수를 **비공개 서브넷**에 두고 공용 서브넷의 **NAT 게이트웨이**로 가는 경로를 만드십시오. AWS 서비스 호출은 **VPC 엔드포인트**를 만들어 NAT를 거치지 않게 할 수 있습니다. S3와 DynamoDB에는 게이트웨이 엔드포인트를, 그 밖의 대부분의 서비스(Secrets Manager, SQS 등)에는 인터페이스 엔드포인트를 씁니다. 또한 보안 그룹이 아웃바운드 트래픽을 허용하는지, 대상의 보안 그룹이 함수의 보안 그룹에서 오는 인바운드를 허용하는지도 확인하십시오.

비공개 리소스가 필요하지 않다면 함수를 VPC에 연결하지 마십시오. 설정 작업이 늘어나고, NAT 게이트웨이에는 시간당 비용과 GB당 비용이 붙습니다.

### 데이터베이스 연결

환경마다 자기 연결을 하나씩 가지고 있습니다. 동시에 실행 중인 환경이 수백 개가 되면 관계형 데이터베이스의 연결이 바닥날 수 있습니다. **Amazon RDS Proxy**는 연결을 풀링하고 공유하여, 함수들이 데이터베이스의 연결을 모두 소진하지 않게 합니다. 함수의 예약된 동시성으로 병렬 처리량을 제한할 수도 있습니다.

**웜 재사용을 당연하게 여기기.** 캐시는 속도를 위한 것이지 정확성을 위한 것이 아닙니다.

```oca-lab
{
  "id": "dva3-l-4-3b-lambda-perf-triage",
  "type": "branch",
  "title": "Lambda 콜드 스타트 및 VPC 타임아웃 진단",
  "prompt": "VPC 내 Lambda가 Secrets Manager 호출 중 타임아웃되고 아침 피크에 Init Duration이 급증합니다. 올바른 수정안을 선택하십시오.",
  "trademark": "AWS 공식 문서를 기반으로 한 브라우저 시뮬레이션입니다. Amazon Web Services 및 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 없습니다.",
  "start": "vpc",
  "nodes": {
    "vpc": {
      "prompt": "함수가 NAT 게이트웨이나 VPC 엔드포인트가 없는 프라이빗 서브넷에 있습니다. 타임아웃 원인은 무엇입니까?",
      "choices": [
        {
          "label": "Secrets Manager 경로가 없으므로 인터페이스 VPC 엔드포인트 또는 NAT를 추가",
          "next": "cold",
          "verdict": "best",
          "outcome": "VPC 내부에서 Secrets Manager 연결이 복구됩니다",
          "explain": "프라이빗 서브넷은 NAT 또는 VPC 엔드포인트 없이 공개 AWS 엔드포인트에 접근할 수 없습니다."
        },
        {
          "label": "Lambda 예약된 동시성을 500으로 증가",
          "verdict": "avoid",
          "outcome": "500건 모두 경로 부재로 계속 타임아웃됩니다",
          "explain": "동시성 제한은 VPC 라우팅 누락을 해결하지 못합니다."
        }
      ]
    },
    "cold": {
      "prompt": "연결은 정상이나 아침 급증 시 수 초의 Init Duration이 발생합니다. 콜드 스타트의 직접 해결책은 무엇입니까?",
      "choices": [
        {
          "label": "피크 시간에 프로비저닝된 동시성을 켜고 SDK 초기화를 핸들러 외부로 이동",
          "verdict": "best",
          "outcome": "사전 초기화된 환경이 급증 트래픽을 지연 없이 처리합니다",
          "explain": "프로비저닝된 동시성이 환경을 미리 초기화해 콜드 지연을 건너뜁니다."
        },
        {
          "label": "시작 비용 절감을 위해 메모리를 128 MB로 축소",
          "verdict": "avoid",
          "outcome": "CPU 감소로 초기화가 더 느려집니다",
          "explain": "메모리 축소는 초기화 중 CPU 할당량도 줄입니다."
        }
      ]
    }
  }
}
```

## 연결을 재사용하고 NAT 또는 VPC 엔드포인트 경로 확인하기

09:00의 느린 응답을 진단해 보겠습니다. CloudWatch Logs에서 콜드 스타트는 REPORT 줄의 `Init Duration`으로 나타납니다.

```
REPORT RequestId: 7a1f... Duration: 112.40 ms Billed Duration: 113 ms
Memory Size: 512 MB Max Memory Used: 98 MB Init Duration: 3412.55 ms
```

Init 시간이 약 3.4초라면 무거운 import나 큰 패키지를 의심할 수 있습니다. 클라이언트 생성을 핸들러 밖으로 옮기고, 자주 쓰지 않는 라이브러리는 지연 로드하십시오.

```python
import os, json
import boto3                               # runs once per environment

ssm = boto3.client("ssm")
_config = None                             # cached after the first call

def get_config():
    global _config
    if _config is None:                    # lazy, once per environment
        _config = json.loads(ssm.get_parameter(Name=os.environ["CFG"])["Parameter"]["Value"])
    return _config

def handler(event, context):
    cfg = get_config()
    import pandas as pd                    # only on the code path that needs it
    ...
```

아침 트래픽이 예측 가능하다면 별칭에 프로비저닝된 동시성을 추가하고, 부하를 많이 유발하는 함수의 상한을 정하십시오.

```bash
aws lambda put-provisioned-concurrency-config \
  --function-name checkout --qualifier prod \
  --provisioned-concurrent-executions 20

aws lambda put-function-concurrency \
  --function-name report-export --reserved-concurrent-executions 50
```

VPC 문제의 경우, 함수에는 NAT 게이트웨이로 가는 비공개 서브넷 경로(또는 함수가 호출하는 AWS 서비스용 인터페이스 VPC 엔드포인트)가 필요합니다. 함수를 연결합니다.

```bash
aws lambda update-function-configuration --function-name orders-db \
  --vpc-config SubnetIds=subnet-0a1,subnet-0b2,SecurityGroupIds=sg-0f3
```

그다음 해당 서브넷의 라우팅 테이블이 `0.0.0.0/0`을 NAT 게이트웨이로 보내는지 확인하십시오. 실행 역할에는 관리형 `AWSLambdaVPCAccessExecutionRole` 권한도 필요합니다(네트워크 인터페이스를 만들고 삭제하기 위해서입니다).

플래시 세일의 경우, Service Quotas 요청으로 계정 할당량을 올리고, 체크아웃 별칭에 프로비저닝된 동시성을 설정하고, 배치 함수에 예약된 동시성을 설정해 체크아웃의 자원을 빼앗지 못하게 하십시오.

:::predict 예약된 동시성(reserved concurrency)이 AWS Lambda 콜드 스타트를 없애 줍니까?
아니요. 예약된 동시성은 최대 동시 실행 수를 제한·보장하며, 사전 초기화는 프로비저닝된 동시성이 담당합니다.
:::

:::warning 프라이빗 리소스가 필요 없으면 Lambda를 VPC에 연결하지 않기
- **핸들러 안에서 클라이언트 만들기.** 호출마다 설정 비용을 치르고 연결을 모두 소진할 수 있습니다.
- **`$LATEST`에 프로비저닝된 동시성 설정하기.** 지원되지 않습니다. 버전이나 별칭을 사용하십시오.
- **예약된 동시성을 보장으로만 생각하기.** 이는 엄격한 상한이기도 합니다. 너무 낮게 설정하면 함수 자신이 스로틀링됩니다.
- **함수를 VPC에 연결하면서 인터넷 접근을 잃기.** NAT 게이트웨이나 VPC 엔드포인트를 추가하십시오. 함수의 네트워크 인터페이스에는 공인 IP가 없으므로 공용 서브넷만으로는 도움이 되지 않습니다.
- **타임아웃만 조정하기.** 메모리가 CPU를 결정합니다. 여러 메모리 크기에서 측정하십시오.
- **프록시 없이 호출마다 새 데이터베이스 연결 열기.** 동시성이 연결 수를 곱합니다. RDS Proxy를 사용하십시오.
:::

:::exam-lens 예약된 동시성과 프로비저닝된 동시성 구분하기
- init, invoke, 콜드 스타트를 설명하고, 초기화 코드를 어디에 둘지 결정할 수 있어야 합니다.
- 증상에 따라 예약된 동시성과 프로비저닝된 동시성 중 무엇을 쓸지 고를 수 있어야 합니다. 자원 부족이나 보호가 필요하면 예약된 동시성을, 콜드 스타트 지연이 문제라면 프로비저닝된 동시성을 고릅니다.
- 스로틀링(`429`)은 할당량, 예약된 동시성, 앞단의 큐로 해결할 수 있어야 합니다.
- Lambda 함수에 비공개 네트워크 접근을 주고, NAT나 VPC 엔드포인트로 아웃바운드 접근을 복구할 수 있어야 합니다.
- 측정으로 메모리를 조정하고, 연결 부하가 문제라면 RDS Proxy를 사용할 수 있어야 합니다.

핵심 요약:

- 초기화 코드는 환경마다 한 번 실행됩니다. 클라이언트를 만들고 설정을 로드하는 작업은 핸들러 밖에서 하십시오.
- 동시성은 병렬로 실행되는 환경의 수입니다. 계정 풀은 공유되며, 기본 할당량은 1,000입니다.
- 예약된 동시성은 보장하고 상한을 둡니다. 프로비저닝된 동시성은 콜드 스타트를 없애지만 비용이 듭니다.
- VPC 연결은 비공개 리소스가 필요할 때만 하고, 아웃바운드 호출에는 NAT나 엔드포인트를 준비하십시오.
- 메모리가 늘어나면 CPU도 늘어납니다. 측정으로 조정하십시오.
:::
