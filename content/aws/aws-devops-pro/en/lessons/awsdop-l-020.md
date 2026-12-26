---
id: awsdop-l-020
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-3-2
lang: en
title: Scale decoupled, serverless, and container workloads
summary: Scale decoupled, serverless, and container workloads. Apply the business requirement to metric, capacity,
  and operational controls.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
  title: Understanding Lambda function scaling
  checked: '2026-12-13'
  expect: &id001
  - concurrency scaling rate
  - 1,000 execution environment instances every 10 seconds
- url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/service-auto-scaling.html
  title: Service auto scaling
  checked: '2026-12-13'
  expect:
  - Amazon ECS service auto scaling
  - target tracking scaling policies
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain3.html
  title: 'Content Domain 3: Resilient Cloud Solutions (AWS Certification)'
  checked: '2026-12-13'
  expect:
  - Implement solutions that are scalable to meet business requirements.
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A media company sees short bursts of image-processing work after each customer upload. Its current web servers process images inline, causing upload requests to time out and tying worker capacity to web traffic. The redesign must absorb bursts and protect shared dependencies.
:::

## What you need to know

### Separate arrival rate from processing rate
A loosely coupled design separates a producer from a consumer through a durable intermediary. The upload API can acknowledge a validated request and place a work item on Amazon SQS. A worker fleet processes messages independently. This lets the API scale with request traffic while worker capacity follows outstanding work. The queue absorbs temporary bursts, but it does not eliminate capacity planning: messages consume storage, old work can become stale, and consumers can overload a database or third-party service.

For queue-driven scaling, select a signal tied to service ability. ApproximateNumberOfMessagesVisible expresses visible backlog. A backlog-per-worker metric helps represent how much work each worker must process. Estimate acceptable queue age from the business objective, then determine the worker concurrency needed to drain the queue within that interval. Include average processing duration, message retries, and poison messages. A dead-letter queue gives repeatedly failing work a controlled destination for investigation instead of endless retry pressure.

### Choose a compute model deliberately
EC2 Auto Scaling provides control over instance configuration and supports applications that need persistent processes or specialized operating-system setup. Amazon ECS service auto scaling changes the desired task count for a service. Tasks can run on EC2 capacity or AWS Fargate, depending on operational and workload needs. Container scaling must consider both task placement capacity and the application’s own safe concurrency.

AWS Lambda scales execution environments in response to event demand. Concurrency is the number of simultaneous executions. Reserved concurrency can protect a function’s share of account concurrency and can also cap its maximum simultaneous executions. Provisioned concurrency keeps environments initialized for latency-sensitive traffic, but it is a separate capacity and cost decision. Lambda has regional account concurrency quotas and a function scaling rate, so a sudden step-function increase may be throttled even when the code is correct. Plan quotas and retry behavior for known launch events.

Serverless does not mean limitless. API Gateway, Lambda, queues, databases, and downstream services have quotas and throughput constraints. Define backpressure behavior. A queue can slow delivery to a consumer; a synchronous API may reject or shed excess work. Idempotency matters when clients or event sources retry. A worker should safely handle a message more than once when the event source may redeliver it.

### Scale globally without hiding state limits
Multiple Regions can place capacity nearer to users and provide regional fault isolation. Global traffic distribution is only useful when the application, data, identity, and dependencies are ready in each Region. A stateless front end may scale independently, while a single-writer database can limit write capacity and recovery choices. Decide whether regional copies are active, warm, or provisioned on demand, then test the data path and failover behavior.

Caching can reduce repeated origin work and improve response time, but stale data and invalidation behavior are part of the design. CloudFront can cache eligible content near viewers; application caches can reduce repeated database reads. Set cache keys and time-to-live based on the content’s correctness requirements. Do not cache personalized or security-sensitive responses under a key that omits identity or authorization context.

## How it works in practice

### Worked queue capacity calculation
Suppose a worker completes an average of 12 messages per minute and the service receives 420 messages per minute during a burst. Processing capacity must exceed arrival rate to drain existing backlog. If six workers provide 72 messages per minute, the queue grows by 348 messages per minute. At 40 workers, nominal processing capacity is 480 per minute, leaving 60 per minute for backlog drain. That arithmetic is only a starting estimate: message duration varies, retries consume capacity, and downstream limits may cap throughput.

Run a controlled test using representative payload sizes and failure rates. Set alarms on oldest-message age, visible backlog, worker errors, and downstream throttles. Keep a maximum worker count that the database and partner API can tolerate. If work is not safe to parallelize, partition by customer or key and preserve ordering where required. A scaling policy that ignores those semantics can make completion faster while producing incorrect business outcomes.

## Comparison

| Pattern | Scaling unit | Main design concern |
|---|---|---|
| EC2 Auto Scaling | Instances | Launch delay and downstream capacity |
| ECS service scaling | Tasks | Placement capacity and safe concurrency |
| Lambda concurrency | Execution environments | Quotas, throttling, and idempotent retries |
| Queue buffering | Work items | Age, retries, ordering, and poison messages |

### Failure handling for asynchronous work
Define the message visibility timeout in relation to expected processing duration and heartbeat behavior. If a worker takes longer than the visibility window without extending it, another worker can receive the same message. Acknowledging before durable work completes risks losing work after a crash. A robust consumer commits the business operation and then acknowledges, while using an idempotency key or conditional write to handle duplicate delivery.

Monitor more than queue size. A small queue with very slow processing can violate the objective, and a large queue may be harmless if work is low priority. Oldest-message age, successful completion rate, retry count, and dead-letter volume reveal whether the backlog is healthy. Define a response when the queue exceeds the safe age: add bounded workers, defer low-priority jobs, or inform the caller. Do not silently discard messages to make a dashboard appear healthy.


### Set a safe drain target

A useful scaling plan starts with the age of work the business can tolerate. Suppose image processing should normally finish within eight minutes. The team measures typical processing time, observes the longest normal arrival burst, and estimates how many workers are needed to reduce that burst before the oldest item reaches the limit. The calculation is an operational estimate, not a guarantee: retries, downstream throttling, and uneven job sizes change the result. Test with representative payloads and compare the estimated drain time with the observed age of the oldest message. If the estimate is wrong, adjust worker limits or the workload contract rather than allowing unlimited concurrency to pressure the database.

Keep a separate signal for work that fails repeatedly. A growing dead-letter queue can indicate invalid input, a code regression, or a downstream outage. Assign an owner to inspect representative messages, preserve enough context to reproduce the failure, and define whether messages are corrected, replayed, or discarded under an approved retention policy. Alerting on the count alone can miss an old single message, so combine count with age and successful processing rate. These signals help distinguish an ordinary burst from a queue that is no longer making progress.

:::predict Upload traffic doubles for five minutes, while the image queue grows and oldest-message age remains below the eight-minute service limit. Worker errors also rise because the database is nearing its connection ceiling. Should the team raise worker concurrency to drain the queue faster?
No. First protect the database and determine whether errors come from connection pressure, message content, or another dependency. Keep concurrency within the tested downstream limit, monitor queue age and successful completion rate, and use the approved backpressure or caller response if work approaches its age limit. After capacity or connection handling is corrected, run a controlled burst test and verify that the queue drains without repeated failures or lost work. A lower visible queue is not a successful outcome if processing damages the dependency or produces failed jobs.
:::

:::warning Common pitfalls
- Assuming queues remove the need for capacity planning.
- Increasing concurrency beyond database or partner limits.
- Treating Lambda or containers as free of quotas.
- Ignoring retries, duplicate delivery, or poison messages.
- Deploying multiple Regions without a data and write strategy.
:::

:::exam-lens Exam focus
- Match EC2, ECS, Lambda, queue, and cache patterns to workload behavior.
- Identify concurrency, quota, and downstream protection concerns.
- Recognize when regional distribution requires a data design as well.
:::

## Summary

- Decoupling buffers bursts and lets producers and consumers scale separately.
- Select compute based on control, startup, concurrency, and operational requirements.
- Protect queues, databases, and external services with bounded concurrency.
- Multi-Region capacity depends on data and dependency readiness.
