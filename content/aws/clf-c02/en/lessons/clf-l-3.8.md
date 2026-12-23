---
id: clf-l-3.8
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.8]
lang: en
title: "Other in-scope services: messaging, business apps, developer tools, end-user computing and IoT"
summary: "SQS, SNS and EventBridge for decoupling, Amazon Connect and Amazon SES for business needs, CodeBuild, CodePipeline and X-Ray for developers, WorkSpaces, Amplify and AWS IoT Core."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-11-24
    expect: ["amazon workspaces secure browser", "aws codebuild, aws codepipeline, and aws x-ray"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon Simple Queue Service? (AWS documentation)"
    checked: 2026-11-24
    expect: ["queue"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["publish"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge? (AWS documentation)"
    checked: 2026-11-24
    expect: ["event bus"]
  - url: https://docs.aws.amazon.com/connect/latest/adminguide/what-is-amazon-connect.html
    title: "What is Amazon Connect? (AWS documentation)"
    checked: 2026-11-24
    expect: ["contact center"]
  - url: https://docs.aws.amazon.com/ses/latest/dg/Welcome.html
    title: "What is Amazon SES? (AWS documentation)"
    checked: 2026-11-24
    expect: ["email"]
  - url: https://docs.aws.amazon.com/workspaces/latest/adminguide/amazon-workspaces.html
    title: "What is WorkSpaces? (AWS documentation)"
    checked: 2026-11-24
    expect: ["virtual"]
  - url: https://docs.aws.amazon.com/amplify/latest/userguide/welcome.html
    title: "What is AWS Amplify Hosting? (AWS documentation)"
    checked: 2026-11-24
    expect: ["builds, hosts, and scales your web app"]
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/what-is-aws-iot.html
    title: "What is AWS IoT? (AWS documentation)"
    checked: 2026-11-24
    expect: ["devices"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief E-Commerce Platform Sprint Bundle
An e-commerce company brings five practical requirements into one sprint: decouple its crashing checkout API from a slow warehouse backend, replace an aging office PBX with a cloud call center, send high-volume order confirmation emails, give overseas contractors secure virtual Windows desktops without shipping laptops, and automate CI/CD releases while tracing slow checkout calls. Every requirement maps to a specific managed AWS service.
:::

## Decoupling distributed apps with SQS, SNS, and EventBridge

Tightly coupled APIs fail together: when the warehouse backend slows down, the checkout front end times out and loses orders. Decoupling with managed messaging buffers breaks that failure chain:

```oca-walkthrough
{
  "id": "clf-l-3-8-decoupling-flow",
  "mode": "flow",
  "platform": "AWS Application Integration (SQS & SNS)",
  "title": "Decoupling checkout orders with Amazon SQS and fanning out shipping alerts via Amazon SNS",
  "caption": "Amazon SQS buffers order messages so a slow warehouse never crashes checkout, while Amazon SNS pushes one shipping event simultaneously to multiple subscribers.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "ord", "role": "Producer", "label": "Checkout Order API" },
    { "id": "sqs", "role": "Pull Queue", "label": "Amazon SQS" },
    { "id": "wh", "role": "Consumer", "label": "Warehouse Worker" },
    { "id": "sns", "role": "Pub/Sub Fan-Out", "label": "Amazon SNS Topic" },
    { "id": "sub", "role": "Subscribers", "label": "Customer SES + Analytics" }
  ],
  "edges": [
    { "from": "ord", "to": "sqs", "label": "send-message" },
    { "from": "sqs", "to": "wh", "label": "poll at own pace" },
    { "from": "wh", "to": "sns", "label": "publish shipped" },
    { "from": "sns", "to": "sub", "label": "push fan-out" }
  ],
  "steps": [
    {
      "label": "1. Buffer orders asynchronously (Amazon SQS)",
      "note": "Checkout drops each order into an Amazon SQS queue (Standard for high throughput or FIFO for exact order & exactly-once processing) and confirms the customer immediately.",
      "activeNodes": ["ord", "sqs"],
      "activeEdge": "ord->sqs",
      "states": { "sqs": "Orders buffered safely" },
      "badge": "If the warehouse stalls, orders wait safely in SQS instead of crashing checkout"
    },
    {
      "label": "2. Pull and process at sustainable speed (Warehouse Worker)",
      "note": "Warehouse workers poll SQS, process orders at their own pace, and delete each completed message. No order is dropped even during flash-sale spikes.",
      "activeNodes": ["sqs", "wh"],
      "activeEdge": "sqs->wh",
      "states": { "wh": "Polls & deletes msg" },
      "badge": "SQS = pull-based queue; SNS = push-based pub/sub"
    },
    {
      "label": "3. Fan out shipping events to multiple consumers (Amazon SNS)",
      "note": "When shipped, the warehouse publishes once to an Amazon SNS topic, which pushes simultaneously to an Amazon SES email flow and an analytics queue without changing warehouse code.",
      "activeNodes": ["wh", "sns", "sub"],
      "activeEdge": "sns->sub",
      "states": { "sns": "1 publish -> N targets" },
      "badge": "Use Amazon EventBridge when routing structured events by rules across AWS & SaaS"
    }
  ]
}
```

## Full service-matcher reference for CLF-C02 Task 3.8

| Category | AWS Service | Core job & exam keywords |
|---|---|---|
| **Messaging & Integration** | **Amazon SQS** | Managed **queue** (pull-based decoupling; **Standard** vs **FIFO** queues) |
| **Messaging & Integration** | **Amazon SNS** | **Publish/subscribe** push fan-out to topics (SMS, email, HTTP, Lambda, SQS) |
| **Messaging & Integration** | **Amazon EventBridge** | Serverless **event bus** matching AWS, custom, and **SaaS partner events** via rules |
| **Business Applications** | **Amazon Connect** | Pay-as-you-go cloud **contact center** (voice & chat; integrates with Amazon Lex) |
| **Business Applications** | **Amazon SES** | High-volume transactional and marketing **email** sending/receiving |
| **Developer CI/CD & Tracing** | **AWS CodeBuild** | Serverless build & test runner (compiles code and runs unit tests) |
| **Developer CI/CD & Tracing** | **AWS CodePipeline** | Orchestrates end-to-end release stages (source -> build -> test -> deploy) |
| **Developer CI/CD & Tracing** | **AWS CodeDeploy** | Automates app deployments to EC2, on-premises, Lambda, and ECS |
| **Developer CI/CD & Tracing** | **AWS X-Ray** | Distributed **request tracing** to pinpoint slow/failing microservice calls |
| **End-User Computing** | **Amazon WorkSpaces** | Managed **virtual Windows/Linux desktops** keeping data in AWS |
| **End-User Computing** | **Amazon WorkSpaces Secure Browser** | Managed secure browser for accessing internal web/SaaS apps from unmanaged devices |
| **Web, Mobile & IoT** | **AWS Amplify** | Builds, hosts, and scales full-stack web apps (with managed Postgres & auth) |
| **Web, Mobile & IoT** | **AWS AppSync** | Managed serverless **GraphQL** APIs |
| **Web, Mobile & IoT** | **AWS IoT Core** | Securely connects millions of **IoT devices** to AWS services |

```bash
# Enqueue an order asynchronously in Amazon SQS
aws sqs send-message \
  --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders \
  --message-body '{"order":"A-1042","items":3}'
```

:::predict Predict before checking: developers need to trace **which microservice step** is causing 80% of checkout latency, AND need to route payment-failure events from an external SaaS provider into an AWS Lambda handler using pattern-matching rules. Name both exact AWS services.
**1. AWS X-Ray** (distributed tracing and service maps to diagnose slow requests). **2. Amazon EventBridge** (serverless event bus routing AWS, custom, and SaaS partner events by rules).
:::

:::warning Common integration and developer-tool mix-ups
- **Using SNS when a slow consumer needs buffered pull-based storage**: SNS pushes immediately; **SQS** stores messages safely until the consumer pulls them.
- **Confusing CodeBuild, CodePipeline, and X-Ray**: **CodeBuild** compiles/tests; **CodePipeline** orchestrates release stages; **X-Ray** traces live distributed requests.
- **Picking full WorkSpaces when contractors only need internal web apps**: **Amazon WorkSpaces Secure Browser** provides a managed browser without full desktop VMs.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.8) checkpoints
- Separate **SQS** (pull queue, Standard/FIFO), **SNS** (pub/sub push fan-out), and **EventBridge** (rule-based event bus including SaaS events).
- Match fast: **Connect** (cloud contact center), **SES** (email), **CodeBuild** (compile/test), **CodePipeline** (CI/CD orchestrator), **CodeDeploy** (deploy), **X-Ray** (distributed tracing), **WorkSpaces / WorkSpaces Secure Browser** (virtual desktops / secure browser), **Amplify** (web hosting), **AppSync** (GraphQL), **IoT Core** (connected devices).
:::
