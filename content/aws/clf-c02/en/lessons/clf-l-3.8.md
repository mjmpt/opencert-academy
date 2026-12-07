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

## Scenario

An e-commerce company's order service crashes whenever the warehouse system is slow, because each order waits for the warehouse to reply before confirming to the customer. Customer service wants a cloud call center instead of its old phone system. Marketing needs to send order confirmation emails at scale. Contractors in another country need a Windows desktop with the company's tools, without being sent laptops. The developers want automated builds and a way to see which part of the checkout is slow. The platform team receives all five requests in one sprint planning meeting.

## What you need to know

### Application integration

Decoupling means components talk through a buffer or a broker instead of calling each other directly. If one part slows down or fails, the others keep working.

| Service | Pattern | How it works | Example |
|---|---|---|---|
| **Amazon SQS** | **Queue** | A producer sends messages to a queue; a consumer pulls them when ready and deletes them after processing | Orders wait in a queue until the warehouse takes them |
| **Amazon SNS** | **Publish and subscribe** | A publisher sends one message to a topic; SNS pushes copies to every subscriber (email, SMS, HTTP, SQS, Lambda) | "Order shipped" goes to the customer and to analytics at once |
| **Amazon EventBridge** | **Event bus** | Events from AWS services, your apps and SaaS partners are matched by rules and routed to targets | When a payment fails, start a Lambda function |

SQS offers **standard queues** with very high throughput and **FIFO queues** that keep order and process each message once. A queue holds messages for a retention period you set, so a slow consumer catches up later instead of losing work.

### Business applications

- **Amazon Connect** is a cloud contact center for voice and chat. You pay for what you use, with no phone hardware. It can use Amazon Lex bots for self-service.
- **Amazon Simple Email Service (Amazon SES)** sends transactional and marketing email at scale, and can receive email.

### Developer tools

| Service | Role |
|---|---|
| **AWS CodeBuild** | Compiles source code, runs tests and produces build artifacts, with no build servers to manage |
| **AWS CodePipeline** | Automates the release flow from source to build to test to deploy |
| **AWS CodeDeploy** | Automates deployments to EC2, on-premises servers, Lambda and ECS |
| **AWS X-Ray** | Traces requests through a distributed application to find slow or failing components |

### End-user computing

- **Amazon WorkSpaces** provides virtual desktops, Windows or Linux, that users reach from almost any device. The data stays in AWS, not on the device.
- The WorkSpaces family also includes application streaming, which streams single desktop applications to a browser, and **Amazon WorkSpaces Secure Browser**, a managed browser for reaching internal websites and SaaS apps from unmanaged devices.

### Front end, mobile and IoT

- **AWS Amplify** builds, hosts and scales web apps, with a managed Postgres database and user sign-in wired to AWS services.
- **AWS AppSync** provides managed GraphQL APIs for apps.
- **AWS IoT Core** connects devices to the cloud, lets them send and receive messages securely, and routes their data to other AWS services.

### Customer enablement

The task statement also lists customer enablement, meaning AWS Support. It is covered in the support lesson.

### Why decoupling matters for reliability

In a tightly coupled design, every call waits for the next component to answer. A slow warehouse makes a slow order service, and a crashed warehouse makes a crashed order service. A queue breaks that chain. The order service only needs the queue to accept the message, and SQS is a managed, highly available service, so the order service keeps working through the warehouse outage. This is the decouple components design principle from the Well-Architected Framework, applied with a managed service instead of custom code.

### How the developer tools fit together

A typical release flow starts when a developer merges code. CodePipeline detects the change in the source repository and starts the pipeline. CodeBuild compiles the code and runs the unit tests. If the tests pass, CodeDeploy or another deploy action rolls the new version out, often to a test stage first and then to production after an approval. X-Ray then shows how the new version behaves under real traffic. Each tool does one job, and together they replace a manual release checklist.

## How it works in practice

The platform team answers the five requests.

```text
Request                        Service                   Notes
Order service crashes          Amazon SQS queue          Order service sends, warehouse polls
Order notifications            Amazon SNS topic          Customer email plus analytics queue
Cloud call center              Amazon Connect            Lex bot for "where is my order"
Order confirmation emails      Amazon SES                Verified sending domain
Contractor desktops            Amazon WorkSpaces         Windows bundle, company tools image
Builds and slow checkout       CodePipeline, CodeBuild,  Pipeline on every merge;
                               AWS X-Ray                 traces of checkout requests
```

### Decoupling the order service

Before, the order service called the warehouse API and waited. Now it writes a message to a queue and confirms the order to the customer at once.

```text
aws sqs send-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --message-body '{"order":"A-1042","items":3}'
```

The warehouse worker polls the queue, processes each order and deletes the message:

```text
aws sqs receive-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --wait-time-seconds 20
```

If the warehouse is slow, messages wait in the queue. The order service no longer crashes, and no order is lost.

### Fan-out with SNS

When an order ships, the warehouse publishes one message to an SNS topic. The topic has two subscribers: an email endpoint for the customer and an SQS queue for analytics. One publish, two deliveries, and adding a third subscriber later needs no code change in the warehouse.

### Finding the slow checkout step

The developers turn on X-Ray tracing for the checkout API and its Lambda functions. The X-Ray service map shows that 80 percent of checkout time is spent waiting on a tax calculation call, which the team caches.

## Common pitfalls

- **Using SNS when a consumer must process every message at its own pace.** SNS pushes; SQS stores until the consumer pulls.
- **Using SQS to send one message to many receivers.** Use SNS fan-out to several queues or endpoints.
- **Confusing EventBridge with SQS.** EventBridge routes events by rules to targets; SQS buffers messages for a consumer.
- **Picking WorkSpaces when users need only one application or a browser.** Application streaming or WorkSpaces Secure Browser may fit better.
- **Thinking X-Ray builds code.** X-Ray traces requests; CodeBuild builds and CodePipeline orchestrates releases.

## Exam focus

- Choose SQS, SNS or EventBridge for decoupling, fan-out or event routing.
- Recognize Amazon Connect for contact centers and Amazon SES for email.
- Match CodeBuild, CodePipeline, CodeDeploy and X-Ray to their roles.
- Identify WorkSpaces and WorkSpaces Secure Browser for end-user computing.
- Know AWS Amplify for hosting and scaling web apps with a managed database and sign-in, and AWS IoT Core for connecting devices.

## Summary

- SQS queues messages so components work at their own pace; SNS pushes one message to many subscribers.
- EventBridge routes events from AWS, your apps and SaaS partners by rules.
- Amazon Connect is a cloud contact center; Amazon SES sends email at scale.
- CodeBuild builds, CodePipeline automates releases, X-Ray traces requests.
- WorkSpaces gives virtual desktops; Amplify builds and hosts web apps; IoT Core connects devices.
