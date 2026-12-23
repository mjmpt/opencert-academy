---
id: dva3-l-4.3
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-4.3]
lang: en
title: "Optimizing applications: caching, Lambda memory and concurrency, and messaging patterns"
summary: "Make applications faster and cheaper: API Gateway and CloudFront caching, Lambda memory tuning and provisioned concurrency, DynamoDB and ElastiCache read paths, batching and asynchronous processing with SQS."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-caching.html
    title: "Cache settings for REST APIs in API Gateway"
    checked: 2026-12-13
    expect: ["cache", "ttl"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-the-cache-key.html
    title: "Understand the cache key (CloudFront)"
    checked: 2026-12-13
    expect: ["cache key"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
    title: "Configure Lambda function memory"
    checked: 2026-12-13
    expect: ["memory", "cpu"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-concurrency.html
    title: "Configuring reserved concurrency for a function"
    checked: 2026-12-13
    expect: ["provisioned concurrency"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/view-lambda-recommendations.html
    title: "Viewing Lambda function recommendations (Compute Optimizer)"
    checked: 2026-12-13
    expect: ["lambda", "memory"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-errorhandling.html
    title: "Handling errors for an SQS event source in Lambda"
    checked: 2026-12-13
    expect: ["partial batch"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
    title: "Content Domain 4: Troubleshooting and Optimization (DVA-C03)"
    checked: 2026-12-13
    expect: ["Use AWS AI tools to identify optimization opportunities", "Detect performance bottlenecks by using AWS services"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/coding-agents.html
    title: "Coding agents (AWS Quick)"
    checked: 2026-12-13
    expect: ["use Kiro to refactor a module", "delegate tasks"]
  - url: https://aws.amazon.com/documentation-overview/kiro/
    title: "Kiro Documentation (AWS)"
    checked: 2026-12-13
    expect: ["generating code, tests", "Spec-driven coding"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Rising traffic drives up compute cost and tail latency
The product catalog API serves 2,000 requests per second at peak. Most of them read the same 500 popular products. The monthly bill shows Lambda and DynamoDB read costs growing faster than traffic, p99 latency is 900 ms after each deploy, and a nightly import function times out on large files. The engineering manager's ticket: "Cut catalog cost by a third and keep p99 under 300 ms, without a rewrite." This lesson covers the optimization tools a developer is expected to know and how to measure their effect.
:::

## Optimize using caching, Lambda tuning, concurrency, and messaging

### Measure first

Optimization starts from data: CloudWatch metrics (Lambda `Duration`, `ConcurrentExecutions`, `Throttles`; API Gateway `Latency`, `CacheHitCount`, `CacheMissCount`; DynamoDB consumed capacity), X-Ray traces to see where time goes, and Lambda `REPORT` lines for memory used and init duration. AWS Compute Optimizer analyzes Lambda functions and recommends memory sizes from their history.

### Caching layers

| Layer | What it caches | Key settings | Best for |
|---|---|---|---|
| CloudFront | HTTP responses at edge locations | Cache policy (TTL, cache key: headers, cookies, query strings) | Public, cacheable GET responses, static assets |
| API Gateway cache (REST API stage) | Endpoint responses per stage | TTL default 300 s, maximum 3600 s; cache key parameters; capacity | Repeated identical API calls |
| ElastiCache (Redis OSS, Valkey, Memcached) | Any data your code puts there | TTL, eviction, cluster size | Sessions, computed results, database query results |
| DynamoDB Accelerator (DAX) | DynamoDB item and query results | Item and query cache TTL | Read-heavy DynamoDB tables, microsecond reads |
| In-function cache | Data in global variables of a Lambda execution environment | Your own expiry | Config, tokens, small lookups reused across invocations |

API Gateway caching applies to `GET` methods by default when you enable it on a stage, is billed per hour by cache size, and is best-effort. Clients can send `Cache-Control: max-age=0` to bypass it only if you allow and authorize that. The **cache key** decides what makes two requests "the same": include only the parameters that change the response, or the hit rate collapses.

### Lambda memory and CPU

Lambda gives a function CPU in proportion to its memory setting (128 MB to 10,240 MB). A CPU-bound function that runs for 1,000 ms at 512 MB may run for 300 ms at 1,536 MB. The memory-times-duration product is then lower, but measure actual billed duration and price before concluding that total cost fell. Tune with real tests or Compute Optimizer. The `arm64` architecture (AWS Graviton) often gives better price-performance for the same code.

### Cold starts and concurrency

A **cold start** happens when Lambda creates a new execution environment: it downloads the code, starts the runtime and runs your initialization code. Ways to reduce its effect:

- Keep the package small and do expensive setup (SDK clients, connections) once, outside the handler.
- **Provisioned concurrency** keeps a set number of environments initialized on a version or alias. It removes cold starts for that capacity and is billed while configured. Application Auto Scaling can schedule it for peak hours.
- **SnapStart** (for supported runtimes such as Java, Python and .NET) snapshots an initialized environment when you publish a version and restores from it.

**Reserved concurrency** is different: it sets aside capacity for one function and also caps it, which protects a downstream database from too many parallel calls. Setting reserved concurrency to 0 stops all invocations of a function.

### Asynchronous processing and batching

Not every request must finish in the user's request path. Put slow work (image processing, emails, imports) on an **SQS queue** or EventBridge and return quickly. With SQS as a Lambda event source:

- **Batch size** and **batching window** let one invocation process many messages, cutting invocations and cost.
- **Partial batch responses** (`ReportBatchItemFailures`) return only the failed message IDs, so successful messages are not retried.
- The queue's **visibility timeout** should be at least six times the function timeout plus the maximum batching window, per the Lambda guidance for SQS sources.
- Maximum concurrency on the event source mapping limits how fast the queue drains.

Large jobs can be split with Step Functions (Distributed Map for many items) instead of one long Lambda invocation.

### Data access optimization

- DynamoDB: use `Query` with keys, not `Scan`; fetch only needed attributes (`ProjectionExpression`); use `BatchGetItem`; design keys to spread load; use eventually consistent reads where acceptable (half the cost of strongly consistent ones).
- S3: use byte-range reads and multipart upload for large objects; CloudFront in front of static content.
- Reuse HTTP connections (keep-alive) in SDK clients.

### AI assistance for optimization decisions

DVA-C03 includes AWS AI tools for finding optimization opportunities. A coding assistant can review a slow code path and suggest a refactor, while an AWS service recommendation can highlight a resource setting to measure. Treat each output as a hypothesis. Confirm the affected request path, establish a baseline for latency, errors, throughput, and cost, then change one factor at a time. Repeat the workload with representative input and compare the result. A shorter function is not automatically cheaper if it increases retries, memory, or downstream calls.

For Lambda, compare duration and billed duration with memory and architecture settings. For container services, inspect CPU and memory use, task restart counts, and load balancer response time. For queues, inspect age of oldest message and receive counts before changing batch size or concurrency. A recommendation becomes useful when it leads to a measured improvement that preserves correctness and the required service level.

AWS Quick can ask Kiro to refactor a module. Review the proposed change, run the same workload, and compare the measurements with the baseline before accepting it.

## Measure p95/p99 latency and cost before and after each change

The team measures, then changes one thing at a time.

**1. Cache the hot reads.** The product detail endpoint `GET /products/{id}` changes rarely. They enable the API Gateway stage cache with a 300-second TTL and the cache key on the `id` path parameter only:

```bash
aws apigateway update-stage --rest-api-id a1b2c3d4e5 --stage-name prod \
  --patch-operations \
    op=replace,path=/cacheClusterEnabled,value=true \
    op=replace,path=/cacheClusterSize,value=0.5 \
    op=replace,path=/*/*/caching/ttlInSeconds,value=300
```

`CacheHitCount` shows 85 percent hits after an hour, and Lambda invocations for that path drop by the same share.

**2. Tune memory.** A test with the same event at different sizes:

| Memory | Avg duration | Relative cost per invocation |
|---|---|---|
| 512 MB | 820 ms | 1.00 |
| 1,024 MB | 390 ms | 0.95 |
| 1,769 MB | 240 ms | 1.01 |

They choose 1,024 MB on `arm64`: faster and slightly cheaper.

**3. Remove post-deploy cold starts at peak.** Provisioned concurrency of 50 on the `live` alias, with Application Auto Scaling configured to adjust capacity on the chosen schedule:

```bash
aws lambda put-provisioned-concurrency-config --function-name catalog \
  --qualifier live --provisioned-concurrent-executions 50
```

**4. Fix the nightly import.** The import now writes each file's rows to SQS in batches; a consumer function reads batches of 100 with a 10-second batching window and reports partial failures:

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

Result after two weeks: p99 210 ms, Lambda and DynamoDB read cost down 38 percent.

:::predict Why can raising Lambda memory sometimes lower total billed cost per invocation?
More memory adds proportional CPU power, which can cut execution duration enough that GB-seconds billed actually decrease.
:::

:::warning Avoid tuning multiple variables at once without a baseline
- **Optimizing without measurements.** Use metrics, traces and Compute Optimizer before and after each change.
- **Assuming lower memory is cheaper.** More memory can finish faster and cost less. Test.
- **A cache key with every header and query string.** Hit rate drops to near zero. Include only what changes the response.
- **Confusing reserved and provisioned concurrency.** Reserved caps and guarantees capacity; provisioned pre-initializes environments to remove cold starts.
- **Whole-batch retries.** Without partial batch responses, one bad message makes the whole batch reprocess.
- **Caching data that must be fresh or per user without the user in the key.** One user can see another's data. Do not cache personalized responses without the right key, or at all.
:::

:::exam-lens Match bottlenecks to caching, batching, or right-sizing fixes
- Choose the caching layer (CloudFront, API Gateway cache, ElastiCache, DAX, in-function) for a scenario, and set TTLs and cache keys.
- Tune Lambda memory, architecture and initialization code to cut duration and cost.
- Distinguish reserved concurrency, provisioned concurrency and SnapStart.
- Move slow work to asynchronous processing with SQS and use batching and partial batch responses.
- Optimize data access in DynamoDB and S3.

Key takeaways:

- Measure with metrics, traces and Compute Optimizer before changing anything.
- Cache at the edge, at the API, in memory stores or in the function, with careful cache keys.
- Lambda memory sets CPU; the cheapest setting is often not the smallest.
- Provisioned concurrency and SnapStart reduce cold starts; reserved concurrency caps and protects.
- Asynchronous queues, batching and partial batch responses make background work faster and cheaper.
:::
