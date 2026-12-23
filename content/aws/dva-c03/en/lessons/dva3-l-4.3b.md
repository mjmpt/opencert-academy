---
id: dva3-l-4.3b
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-4.3, dva3-1.2]
lang: en
title: "Lambda performance: cold starts, concurrency and VPC access"
summary: The execution environment lifecycle, cold starts and how to reduce them, reserved and provisioned concurrency, memory tuning, and reaching private VPC resources.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-runtime-environment.html
    title: "Understanding the Lambda execution environment lifecycle"
    checked: 2026-12-13
    expect: ["init", "cold start"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
    title: "Understanding Lambda function scaling"
    checked: 2026-12-13
    expect: ["reserved concurrency", "provisioned concurrency"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-concurrency.html
    title: "Configuring reserved concurrency and provisioned concurrency"
    checked: 2026-12-13
    expect: ["provisioned concurrency"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-vpc.html
    title: "Giving Lambda functions access to resources in an Amazon VPC"
    checked: 2026-12-13
    expect: ["subnets", "security groups"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/best-practices.html
    title: "Best practices for working with Lambda functions"
    checked: 2026-12-13
    expect: ["handler"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief VPC-attached Lambda hits cold starts and exhausts downstream connections
A checkout API runs on Lambda. At 09:00 the first customers see a four-second response, then everything is fast. During a flash sale the function reaches its concurrency ceiling, other functions in the account start getting throttled, and the function that reads a private RDS database cannot reach the public payment API anymore after somebody attached it to a VPC. These are three different Lambda behaviors, and each has a documented knob.
:::

## Address cold starts, provisioned concurrency, and VPC networking

### The execution environment lifecycle

Lambda runs your code in an **execution environment**, an isolated sandbox with your runtime, code and layers. Its life has three phases:

1. **Init**: Lambda starts the environment, loads extensions and the runtime, and runs your code **outside the handler** (imports, client creation, global variables).
2. **Invoke**: the handler runs for an event.
3. **Shutdown**: Lambda ends the environment after a period without use.

A **cold start** is an invocation that has to run the init phase first. A **warm** invocation reuses an existing environment and skips init. Reuse is not guaranteed, so you must never depend on it for correctness, but you should use it for speed: create SDK clients, database connections and loaded configuration **outside the handler** so they are built once per environment.

What lengthens a cold start: a large package or image, heavy imports, a slow runtime start (Java and .NET start slower than Python or Node.js unless tuned), network setup, and work done in init such as fetching secrets. Reduce it by trimming dependencies, importing lazily, choosing a lighter runtime, giving more memory (more CPU speeds init), and using features for pre-warming (provisioned concurrency, SnapStart for supported runtimes).

### Concurrency

**Concurrency** is the number of execution environments serving requests at the same time. One environment handles one request at a time. If requests arrive while all environments are busy, Lambda creates more, up to limits:

- The **account concurrency quota** per Region (the quotas page lists a default of 1,000, which can be raised). All functions share it.
- A per-function **scaling rate** (1,000 execution environments every 10 seconds per function).

When demand exceeds the limit, Lambda **throttles**: synchronous callers get a `429` (`TooManyRequestsException`), asynchronous events are queued and retried, and poll-based sources slow down.

Two settings control a function's share:

| Setting | What it does | Cost | Use when |
|---|---|---|---|
| **Reserved concurrency** | Guarantees a function a slice of the account pool **and** caps it at that number. Setting 0 stops the function. | Free | Protect a critical function from being starved, or protect a downstream database from too many connections |
| **Provisioned concurrency** | Keeps a number of environments initialized and ready, so those invocations have no cold start | Pay for the provisioned amount | Latency-sensitive traffic with predictable peaks |

Provisioned concurrency applies to a **version or alias**, not to `$LATEST`. It can be scheduled with Application Auto Scaling (scale up before 09:00, down at night). Requests above the provisioned amount use normal on-demand environments.

### Memory tuning

Memory sets CPU. A function can run **faster and cost the same or less** with more memory, because the price is memory multiplied by duration. The way to find the sweet spot is to run the function at several memory sizes and compare duration and cost. The open-source AWS Lambda Power Tuning tool automates this with Step Functions. CloudWatch shows `Max Memory Used` in the REPORT log line, so you can see if you are over-provisioned.

### Reaching private resources: Lambda in a VPC

By default a function runs in an AWS-managed network that has outbound internet access but cannot reach private subnets in your VPC. To reach an RDS instance, an ElastiCache cluster or an internal service you attach the function to your VPC by giving it **subnets** and **security groups**. Lambda creates elastic network interfaces in those subnets (shared across environments, through Hyperplane).

A function attached to a VPC loses its default internet access. It uses the route tables of **your** subnets. For outbound calls to the internet put the function in **private subnets** with a route to a **NAT gateway** in a public subnet. For AWS services you can avoid the NAT by creating **VPC endpoints**: a gateway endpoint for S3 and DynamoDB, interface endpoints for most others (Secrets Manager, SQS, and so on). Also check that the security group allows outbound traffic and that the target's security group allows inbound from the function's security group.

Do not attach a function to a VPC unless it needs private resources. It adds setup, and the NAT gateway has an hourly and per-GB cost.

### Database connections

Each environment holds its own connection. With hundreds of concurrent environments a relational database can run out of connections. **Amazon RDS Proxy** pools and shares connections so functions do not exhaust the database. Reserved concurrency on the function can also cap parallelism.

**Assuming warm reuse.** Cache for speed, never for correctness.

```oca-lab
{
  "id": "dva3-l-4-3b-lambda-perf-triage",
  "type": "branch",
  "title": "Diagnose Lambda cold starts and VPC timeouts",
  "prompt": "A VPC-attached Lambda times out calling Secrets Manager on cold starts and spikes in init duration during morning peaks. Pick the right fixes.",
  "trademark": "Browser simulation based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "start": "vpc",
  "nodes": {
    "vpc": {
      "prompt": "The function is in a private subnet with no NAT gateway or VPC endpoint for Secrets Manager. Why does it time out?",
      "choices": [
        {
          "label": "There is no network route to the Secrets Manager service endpoint; add an interface VPC endpoint or NAT",
          "next": "cold",
          "verdict": "best",
          "outcome": "Network connectivity to Secrets Manager is restored inside the VPC",
          "explain": "Private subnets cannot reach public AWS endpoints without NAT or a VPC endpoint."
        },
        {
          "label": "Increase Lambda reserved concurrency to 500",
          "verdict": "avoid",
          "outcome": "All 500 concurrent invocations still time out waiting for a route",
          "explain": "Concurrency limits do not fix missing VPC routing."
        }
      ]
    },
    "cold": {
      "prompt": "Connectivity works, but morning bursts still show multi-second Init Duration. What addresses cold starts directly?",
      "choices": [
        {
          "label": "Enable provisioned concurrency for the peak window and move SDK init outside the handler",
          "verdict": "best",
          "outcome": "Pre-warmed environments serve burst traffic without cold-start spikes",
          "explain": "Provisioned concurrency pre-initializes environments so requests skip cold init."
        },
        {
          "label": "Lower Lambda memory to 128 MB to save startup cost",
          "verdict": "avoid",
          "outcome": "Less CPU slows initialization further and worsens latency",
          "explain": "Lowering memory reduces CPU allocation during init."
        }
      ]
    }
  }
}
```

## Reuse connections and verify NAT/endpoint reachability

Diagnose the 09:00 slowness. In CloudWatch Logs, cold starts show an `Init Duration` in the REPORT line:

```
REPORT RequestId: 7a1f... Duration: 112.40 ms Billed Duration: 113 ms
Memory Size: 512 MB Max Memory Used: 98 MB Init Duration: 3412.55 ms
```

An init time of about 3.4 seconds points to heavy imports or a big package. Move client creation out of the handler and load rarely used libraries lazily:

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

For predictable morning traffic add provisioned concurrency to the alias, and cap the noisy function:

```bash
aws lambda put-provisioned-concurrency-config \
  --function-name checkout --qualifier prod \
  --provisioned-concurrent-executions 20

aws lambda put-function-concurrency \
  --function-name report-export --reserved-concurrent-executions 50
```

For the VPC problem, the function needs a private-subnet route to a NAT gateway (or an interface VPC endpoint for the AWS service it calls). Attach it:

```bash
aws lambda update-function-configuration --function-name orders-db \
  --vpc-config SubnetIds=subnet-0a1,subnet-0b2,SecurityGroupIds=sg-0f3
```

Then confirm the route table of those subnets sends `0.0.0.0/0` to a NAT gateway. The execution role also needs the managed `AWSLambdaVPCAccessExecutionRole` permissions (to create and delete the network interfaces).

The flash sale: raise the account quota with a Service Quotas request, put provisioned concurrency on the checkout alias, and reserve concurrency for the batch functions so they cannot starve checkout.

:::predict Does reserved concurrency eliminate AWS Lambda cold starts?
No. Reserved concurrency caps and guarantees max concurrent executions; provisioned concurrency keeps execution environments pre-initialized.
:::

:::warning Avoid attaching Lambda to a VPC unless it needs private resources
- **Creating clients inside the handler.** Every invocation pays the setup and may exhaust connections.
- **Provisioned concurrency on `$LATEST`.** It is not supported. Use a version or alias.
- **Reserved concurrency as a guarantee only.** It is also a hard cap. Setting it too low throttles your own function.
- **Attaching a function to a VPC and losing the internet.** Add a NAT gateway or VPC endpoints. A public subnet does not help, because the function interfaces have no public IPs.
- **Tuning only the timeout.** Memory controls CPU. Measure at several memory sizes.
- **Opening a new database connection per invocation without a proxy.** Concurrency multiplies connections. Use RDS Proxy.
:::

:::exam-lens Distinguish reserved concurrency from provisioned concurrency
- Explain init, invoke and the cold start, and decide where to put initialization code.
- Choose reserved versus provisioned concurrency from the symptom: starvation or protection versus cold-start latency.
- Resolve throttling (`429`) by quota, reserved concurrency or a queue in front.
- Give a Lambda function private network access and restore outbound access with NAT or VPC endpoints.
- Tune memory by measuring, and use RDS Proxy for connection pressure.

Key takeaways:

- Init code runs once per environment. Create clients and load config outside the handler.
- Concurrency is environments in parallel. The account pool is shared, with a default quota of 1,000.
- Reserved concurrency guarantees and caps. Provisioned concurrency removes cold starts and costs money.
- Attach to a VPC only for private resources, and plan for NAT or endpoints for outbound calls.
- More memory means more CPU. Tune by measurement.
:::
