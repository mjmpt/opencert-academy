---
id: clf-l-3.8
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.8]
lang: ko
title: "AWS integration: SQS, SNS, EventBridge와 X-Ray"
summary: "queue, pub/sub, event routing, tracing 및 queue health 읽기를 구분합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon workspaces secure browser", "aws codebuild, aws codepipeline, and aws x-ray", "Amazon Simple Queue Service", "Amazon Simple Notification Service", "Amazon EventBridge"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline (AWS documentation)"
    checked: 2026-12-24
    expect: ["Maintenance mode", "security issues only", "OpenTelemetry"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon Simple Queue Service? (AWS documentation)"
    checked: 2026-12-24
    expect: ["queue"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS? (AWS documentation)"
    checked: 2026-12-24
    expect: ["publish"]
  - url: https://docs.aws.amazon.com/connect/latest/adminguide/what-is-amazon-connect.html
    title: "What is Amazon Connect? (AWS documentation)"
    checked: 2026-12-24
    expect: ["contact center"]
  - url: https://docs.aws.amazon.com/ses/latest/dg/Welcome.html
    title: "What is Amazon SES? (AWS documentation)"
    checked: 2026-12-24
    expect: ["email"]
  - url: https://docs.aws.amazon.com/workspaces/latest/adminguide/amazon-workspaces.html
    title: "What is WorkSpaces? (AWS documentation)"
    checked: 2026-12-24
    expect: ["virtual"]
  - url: https://docs.aws.amazon.com/amplify/latest/userguide/welcome.html
    title: "What is AWS Amplify Hosting? (AWS documentation)"
    checked: 2026-12-24
    expect: ["builds, hosts, and scales your web app"]
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/what-is-aws-iot.html
    title: "What is AWS IoT? (AWS documentation)"
    checked: 2026-12-24
    expect: ["devices"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-resources-required-process-messages.html
    title: "Resources required to process Amazon SQS messages (AWS documentation)"
    checked: 2026-12-24
    expect: ["ApproximateNumberOfMessagesVisible", "approximate"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge? (AWS documentation)"
    checked: 2026-12-24
    expect: ["event bus", "events"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Amazon SQS FIFO send deduplication (AWS documentation)"
    checked: 2026-12-24
    expect: ["5-minute deduplication interval"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout (AWS documentation)"
    checked: 2026-12-24
    expect: ["message becomes visible again"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_GetQueueAttributes.html
    title: "Amazon SQS GetQueueAttributes (AWS documentation)"
    checked: 2026-12-24
    expect: ["at least 1 minute after the producers stop sending messages"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 주문 이벤트와 개발 도구 선택
온라인 상점은 주문을 처리하는 worker가 잠시 중단돼도 일을 보존하고, 완료 이벤트를 여러 구독자에게 보내며, AWS service event를 규칙으로 route해야 합니다. 동시에 개발팀은 느린 checkout 단계의 원인을 추적해야 합니다. 주문 본문이나 실제 queue message를 꺼내지 않고도 각 서비스의 역할을 설명할 수 있어야 합니다.
:::

## 알아야 할 핵심 내용

### 애플리케이션 통합

디커플링은 구성 요소가 서로를 직접 호출하는 대신 버퍼나 브로커를 거쳐 통신하는 방식입니다. 한 부분이 느려지거나 실패해도 나머지 부분은 계속 동작합니다.

| 서비스 | 패턴 | 동작 방식 | 예시 |
|---|---|---|---|
| **Amazon SQS** | **큐** | 생산자가 큐에 메시지를 보내고, 소비자는 준비되면 메시지를 가져와 처리한 뒤 삭제합니다 | 주문은 창고가 가져갈 때까지 큐에서 기다립니다 |
| **Amazon SNS** | **게시 및 구독** | 게시자가 주제에 메시지 하나를 보내면, SNS가 모든 구독자(이메일, SMS, HTTP, SQS, Lambda)에게 복사본을 전달합니다 | "주문 발송됨" 메시지가 고객과 분석 시스템에 동시에 전달됩니다 |
| **Amazon EventBridge** | **이벤트 버스** | AWS 서비스, 자체 앱, SaaS 파트너의 이벤트를 규칙으로 걸러 대상에 전달합니다 | 결제가 실패하면 Lambda 함수를 시작합니다 |

SQS는 매우 높은 처리량을 내는 **표준 큐**와, 메시지 순서를 지키고 각 메시지를 한 번만 처리하는 **FIFO 큐**를 제공합니다. 큐는 설정한 보존 기간 동안 메시지를 보관합니다. 그래서 처리가 느린 소비자도 나중에 따라잡을 수 있고, 작업이 사라지지 않습니다.

### 업무 애플리케이션

- **Amazon Connect**는 음성과 채팅을 위한 클라우드 콜센터입니다. 사용한 만큼만 비용을 내며, 전화 하드웨어가 필요하지 않습니다. 셀프 서비스에는 Amazon Lex 봇을 사용할 수 있습니다.
- **Amazon Simple Email Service(Amazon SES)**는 트랜잭션 이메일과 마케팅 이메일을 대규모로 보내며, 이메일을 받을 수도 있습니다.

### 개발자 도구

| 서비스 | 역할 |
|---|---|
| **AWS CodeBuild** | 소스 코드를 컴파일하고 테스트를 실행하며 빌드 아티팩트를 만듭니다. 관리해야 할 빌드 서버가 없습니다 |
| **AWS CodePipeline** | 소스에서 빌드, 테스트, 배포까지 릴리스 흐름을 자동화합니다 |
| **AWS CodeDeploy** | EC2, 온프레미스 서버, Lambda, ECS에 대한 배포를 자동화합니다 |
| **AWS X-Ray** | 분산 애플리케이션을 통과하는 요청을 추적해 느리거나 실패하는 구성 요소를 찾습니다 |

### 엔드 유저 컴퓨팅

- **Amazon WorkSpaces**는 거의 모든 기기에서 접속할 수 있는 Windows 또는 Linux 가상 데스크톱을 제공합니다. 데이터는 기기가 아니라 AWS에 남습니다.
- WorkSpaces 제품군에는 단일 데스크톱 애플리케이션을 브라우저로 스트리밍하는 애플리케이션 스트리밍도 있습니다. 관리되지 않는 기기에서 내부 웹사이트와 SaaS 앱에 접근하기 위한 관리형 브라우저인 **Amazon WorkSpaces Secure Browser**도 포함됩니다.

### 프런트엔드, 모바일, IoT

- **AWS Amplify**는 관리형 Postgres 데이터베이스와 사용자 로그인을 AWS 서비스에 연결한 웹 앱을 빌드하고 호스팅하며 확장합니다.
- **AWS AppSync**는 앱을 위한 관리형 GraphQL API를 제공합니다.
- **AWS IoT Core**는 기기를 클라우드에 연결하고, 기기가 메시지를 안전하게 주고받게 하며, 기기 데이터를 다른 AWS 서비스로 라우팅합니다.

### 고객 역량 강화

시험 과제 설명에는 고객 역량 강화(customer enablement)도 포함되어 있으며, 이는 AWS Support를 뜻합니다. 이 내용은 지원 레슨에서 다룹니다.

### 안정성에서 디커플링이 중요한 이유

강하게 결합된 설계에서는 모든 호출이 다음 구성 요소의 응답을 기다립니다. 창고가 느리면 주문 서비스도 느려지고, 창고가 중단되면 주문 서비스도 중단됩니다. 큐는 이 연쇄를 끊습니다. 주문 서비스는 큐가 메시지를 받아 주기만 하면 됩니다. SQS는 관리형의 고가용성 서비스이므로, 창고에 장애가 나도 주문 서비스는 계속 동작합니다. 이것은 Well-Architected Framework의 구성 요소 분리(decouple components) 설계 원칙을 직접 작성한 코드 대신 관리형 서비스로 적용한 사례입니다.

### 개발자 도구가 함께 동작하는 방식

일반적인 릴리스 흐름은 개발자가 코드를 병합할 때 시작됩니다. CodePipeline이 소스 저장소의 변경을 감지하고 파이프라인을 시작합니다. CodeBuild가 코드를 컴파일하고 단위 테스트를 실행합니다. 테스트가 통과하면 CodeDeploy 또는 다른 배포 작업이 새 버전을 롤아웃합니다. 보통은 먼저 테스트 단계에 배포하고, 승인을 받은 뒤 운영 환경에 배포합니다. 그다음 X-Ray가 실제 트래픽에서 새 버전이 어떻게 동작하는지 보여 줍니다. 각 도구는 하나의 일만 맡고, 함께 수동 릴리스 체크리스트를 대신합니다.

## SQS/SNS/EventBridge로 app을 분리하기

```oca-walkthrough
{
  "id": "clf-l-3-8-decoupling-flow",
  "mode": "flow",
  "platform": "AWS Application Integration (SQS & SNS)",
  "title": "Amazon SQS로 checkout 주문을 분리하고 Amazon SNS로 배송 알림 fan-out",
  "caption": "Amazon SQS가 주문 message를 보관해 warehouse가 느려도 checkout이 중단되지 않게 합니다. Amazon SNS는 배송 event를 여러 subscriber에 동시에 전달합니다.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "ord",
      "role": "생산자",
      "label": "Checkout Order API"
    },
    {
      "id": "sqs",
      "role": "pull queue",
      "label": "Amazon SQS"
    },
    {
      "id": "wh",
      "role": "소비자",
      "label": "Warehouse Worker"
    },
    {
      "id": "sns",
      "role": "pub/sub fan-out",
      "label": "Amazon SNS Topic"
    },
    {
      "id": "sub",
      "role": "구독자",
      "label": "Customer SES + Analytics"
    }
  ],
  "edges": [
    {
      "from": "ord",
      "to": "sqs",
      "label": "send-message"
    },
    {
      "from": "sqs",
      "to": "wh",
      "label": "poll at own pace"
    },
    {
      "from": "wh",
      "to": "sns",
      "label": "publish shipped"
    },
    {
      "from": "sns",
      "to": "sub",
      "label": "push fan-out"
    }
  ],
  "steps": [
    {
      "label": "1. 주문을 비동기로 buffer (Amazon SQS)",
      "note": "결제 서비스는 주문을 Amazon SQS에 넣고 접수 사실을 알립니다. FIFO는 그룹 안에서 순서를 유지하고 전송 중복을 줄입니다. 소비자가 같은 주문을 다시 받더라도 결과가 중복되지 않도록 설계합니다.",
      "activeNodes": [
        "ord",
        "sqs"
      ],
      "activeEdge": "ord->sqs",
      "states": {
        "sqs": "Orders buffered safely"
      },
      "badge": "warehouse가 멈추면 checkout 장애 대신 SQS에서 주문 대기"
    },
    {
      "label": "2. 처리 가능한 속도로 pull 및 처리 (warehouse worker)",
      "note": "warehouse worker가 SQS를 poll하고 처리 가능한 속도로 주문을 처리한 뒤 완료 message를 삭제합니다. flash-sale peak는 queue가 흡수합니다.",
      "activeNodes": [
        "sqs",
        "wh"
      ],
      "activeEdge": "sqs->wh",
      "states": {
        "wh": "Polls & deletes msg"
      },
      "badge": "SQS는 pull queue, SNS는 push pub/sub"
    },
    {
      "label": "3. 배송 event를 여러 consumer에 전달 (Amazon SNS)",
      "note": "배송 시 warehouse가 Amazon SNS topic에 한 번 publish하면 warehouse code 변경 없이 Amazon SES email flow와 analytics queue에 전달됩니다.",
      "activeNodes": [
        "wh",
        "sns",
        "sub"
      ],
      "activeEdge": "sns->sub",
      "states": {
        "sns": "한 번 publish -> 여러 target"
      },
      "badge": "AWS와 SaaS의 구조화 event를 rule로 route할 때 Amazon EventBridge 사용"
    }
  ]
}
```

## message를 받지 않고 queue health 조회

`get-queue-attributes`는 approximate queue attribute를 읽을 뿐 message를 receive/delete하지 않습니다. 반환값은 approximate이며 정확한 delivery 상태나 message별 처리 완료를 증명하지 않습니다.

```bash
# Inspect approximate counts only. This does not receive or delete messages.
aws sqs get-queue-attributes \
  --region us-east-1 \
  --queue-url https://sqs.us-east-1.amazonaws.com/111122223333/orders-training \
  --attribute-names ApproximateNumberOfMessages ApproximateNumberOfMessagesNotVisible ApproximateNumberOfMessagesDelayed
```

```json
{
  "Attributes": {
    "ApproximateNumberOfMessages": "42",
    "ApproximateNumberOfMessagesNotVisible": "8",
    "ApproximateNumberOfMessagesDelayed": "3"
  }
}
```

FIFO는 5분 중복 제거 구간에 속하는 재전송을 중복으로 처리합니다. 작업자가 가시성 제한 시간이 지나기 전에 메시지를 삭제하지 않으면 해당 주문을 다시 받을 수 있습니다. 주문 ID를 기준으로 재고 차감 같은 작업이 한 번만 반영되도록 설계합니다. 이 근삿값은 생산자가 전송을 중단한 뒤에도 일관성을 확보하는 데 최소 1분이 걸릴 수 있습니다.

## 실무 작동 방식

플랫폼팀이 다섯 가지 요청에 답합니다.

```text
요청                           서비스                    비고
주문 서비스 장애               Amazon SQS queue          주문 서비스는 보내고, 창고는 폴링함
주문 알림                      Amazon SNS topic          고객 이메일과 분석 큐
클라우드 콜센터                Amazon Connect            "내 주문 어디 있나요"를 처리하는 Lex 봇
주문 확인 이메일               Amazon SES                인증된 발송 도메인
계약직 데스크톱                Amazon WorkSpaces         Windows 번들, 회사 도구 이미지
빌드 및 느린 결제              CodePipeline, CodeBuild,  모든 병합마다 파이프라인 실행;
                               AWS X-Ray                 결제 요청의 추적 기록
```

### 주문 서비스 디커플링

이전에는 주문 서비스가 창고 API를 호출하고 기다렸습니다. 이제는 큐에 메시지를 쓰고, 바로 고객에게 주문을 확인합니다.

```text
aws sqs send-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --message-body '{"order":"A-1042","items":3}'
```

창고 작업자는 큐를 폴링하고, 각 주문을 처리한 뒤 메시지를 삭제합니다.

```text
aws sqs receive-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --wait-time-seconds 20
```

창고가 느리면 메시지는 큐에서 기다립니다. 주문 서비스는 더 이상 중단되지 않으며, 어떤 주문도 사라지지 않습니다.

### SNS로 팬아웃하기

주문이 발송되면 창고는 SNS 주제에 메시지 하나를 게시합니다. 이 주제에는 구독자가 두 곳 있습니다. 고객용 이메일 엔드포인트와 분석용 SQS 큐입니다. 한 번 게시하면 두 곳에 전달되며, 나중에 세 번째 구독자를 추가해도 창고의 코드는 바꿀 필요가 없습니다.

### 느린 결제 단계 찾기

개발자들은 결제 API와 그 Lambda 함수에 X-Ray 추적을 켭니다. X-Ray 서비스 맵을 보면 결제 시간의 80퍼센트가 세금 계산 호출을 기다리는 데 쓰인다는 것을 알 수 있습니다. 팀은 이 호출을 캐시합니다.

## 흔한 실수

- **소비자가 자기 속도에 맞춰 모든 메시지를 처리해야 할 때 SNS를 쓰는 것.** SNS는 밀어 보내고, SQS는 소비자가 가져갈 때까지 저장합니다.
- **메시지 하나를 여러 수신자에게 보내려고 SQS를 쓰는 것.** 여러 큐나 엔드포인트에 보내려면 SNS 팬아웃을 사용하십시오.
- **EventBridge와 SQS를 혼동하는 것.** EventBridge는 규칙에 따라 이벤트를 대상으로 라우팅하고, SQS는 소비자를 위해 메시지를 임시로 보관합니다.
- **사용자에게 애플리케이션 하나나 브라우저만 필요한데 WorkSpaces를 고르는 것.** 애플리케이션 스트리밍이나 WorkSpaces Secure Browser가 더 적합할 수 있습니다.
- **X-Ray가 코드를 빌드한다고 생각하는 것.** X-Ray는 요청을 추적합니다. CodeBuild가 빌드하고, CodePipeline이 릴리스를 조율합니다.

## 시험 핵심 포인트

- 디커플링, 팬아웃, 이벤트 라우팅이 필요한 상황에 맞춰 SQS, SNS, EventBridge 중 하나를 고릅니다.
- 콜센터에는 Amazon Connect, 이메일에는 Amazon SES를 알아봅니다.
- CodeBuild, CodePipeline, CodeDeploy, X-Ray를 각자의 역할에 맞춥니다.
- 엔드 유저 컴퓨팅에서 WorkSpaces와 WorkSpaces Secure Browser를 식별합니다.
- 웹 앱의 호스팅과 확장, 관리형 데이터베이스와 로그인에는 AWS Amplify를, 기기 연결에는 AWS IoT Core를 떠올립니다.

## 요약

- SQS는 메시지를 큐에 넣어 구성 요소가 각자의 속도로 일하게 하고, SNS는 메시지 하나를 여러 구독자에게 보냅니다.
- EventBridge는 규칙에 따라 AWS, 자체 앱, SaaS 파트너의 이벤트를 라우팅합니다.
- Amazon Connect는 클라우드 콜센터이고, Amazon SES는 대규모로 이메일을 보냅니다.
- CodeBuild는 빌드하고, CodePipeline은 릴리스를 자동화하며, X-Ray는 요청을 추적합니다.
- WorkSpaces는 가상 데스크톱을 제공하고, Amplify는 웹 앱을 빌드하고 호스팅하며, IoT Core는 기기를 연결합니다.

:::predict 확인 전 예측: checkout 요청에서 지연의 80%를 만드는 microservice 단계를 추적하고, 외부 SaaS provider의 결제 실패 event를 pattern rule로 Lambda에 전달하려 합니다. 두 AWS service는 무엇인가요?
AWS X-Ray는 분산 trace와 service map으로 느린 요청을 진단합니다. Amazon EventBridge는 AWS, custom, SaaS partner event를 rule로 route하는 event bus입니다.
:::
:::warning Integration 및 developer-tool 혼동
- 느린 consumer가 buffer된 메시지를 필요로 하면 SNS push보다 Amazon SQS pull queue가 적합합니다.
- CodeBuild는 compile/test, CodePipeline은 release stage orchestration, X-Ray는 분산 요청 trace에 사용됩니다.
- Contractor가 내부 web app만 필요하다면 full desktop VM 대신 Amazon WorkSpaces Secure Browser를 검토합니다.
:::
:::exam-lens CLF-C02 Domain 3 (clf-3.8) 확인 항목
SQS는 pull queue, SNS는 pub/sub push fan-out, EventBridge는 SaaS event를 포함한 rule-based event bus입니다. Connect는 contact center, SES는 email, CodeBuild/CodePipeline/CodeDeploy는 build·pipeline·deployment, X-Ray는 trace, WorkSpaces는 virtual desktop/browser, Amplify는 web hosting, AppSync는 GraphQL, IoT Core는 connected device에 맞습니다.
:::
:::predict Service family 선택
Worker가 잠시 offline되어도 주문을 보존하고, 완료 알림을 세 subscriber에 보내며, AWS service event를 pattern으로 route해야 합니다. 세 요구에 맞는 service는 무엇인가요?
Amazon SQS는 durable queue와 consumer polling, Amazon SNS는 topic fan-out, Amazon EventBridge는 event pattern matching과 routing에 사용합니다. Queue는 fan-out topic을 대신하지 않고 EventBridge는 transaction queue가 아닙니다.
:::
:::warning Queue 속성은 정확한 처리 완료 수가 아니다
SQS queue count는 approximate metric이므로 추세 파악에 사용합니다. backlog 확인을 위해 message를 consume하지 말고, queue가 비었다고 업무 처리가 끝났다고 단정하지 마세요. Consumer idempotency는 queue semantics와 별도로 필요합니다.
:::
:::exam-lens CLF-C02 objective clf-3.8: service family 식별
SQS는 work buffer, SNS는 여러 subscriber에 publish, EventBridge는 event match/route에 사용됩니다. Connect는 contact center, SES는 email, CodeBuild와 CodePipeline은 build/delivery, X-Ray는 request trace를 지원합니다. Production message/data를 노출하지 않고 positive/negative 결과를 검증하세요.
:::
