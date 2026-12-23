---
id: dva3-l-4.2
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-4.2]
lang: en
title: "Instrumenting code for observability: structured logs, custom metrics, traces and alarms"
summary: "Add observability to application code: JSON logging, CloudWatch custom metrics with PutMetricData and the Embedded Metric Format, metric filters, X-Ray annotations and subsegments, and alarms on what matters to users."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Embedded_Metric_Format.html
    title: "Embedding metrics within logs (CloudWatch Embedded Metric Format)"
    checked: 2026-12-13
    expect: ["embedded metric format"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/publishingMetrics.html
    title: "Publish custom metrics (CloudWatch)"
    checked: 2026-12-13
    expect: ["putmetricdata"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/cloudwatch_concepts.html
    title: "Amazon CloudWatch concepts"
    checked: 2026-12-13
    expect: ["namespace", "dimension"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/MonitoringLogData.html
    title: "Creating metrics from log events using filters"
    checked: 2026-12-13
    expect: ["metric filter"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-api-segmentdocuments.html
    title: "AWS X-Ray segment documents"
    checked: 2026-12-13
    expect: ["annotations", "metadata"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/python-logging.html
    title: "Log and monitor Python Lambda functions"
    checked: 2026-12-13
    expect: ["json"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/AlarmThatSendsEmail.html
    title: "Using Amazon CloudWatch alarms"
    checked: 2026-12-13
    expect: ["alarm"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
    title: "Content Domain 4: Troubleshooting and Optimization (DVA-C03)"
    checked: 2026-12-13
    expect: ["Monitor workload health", "liveness and readiness probes"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-migration.html
    title: "Migrating from X-Ray instrumentation to OpenTelemetry instrumentation"
    checked: 2026-12-13
    expect: ["maintenance mode", "OpenTelemetry"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/container-build-lens/operate.html
    title: "Operate container workloads (AWS Well-Architected)"
    checked: 2026-12-13
    expect: ["liveness probes", "readiness probes"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline"
    checked: 2026-12-13
    expect: ["Maintenance mode", "February 25th, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Unstructured text logs slow down incident queries during an outage
After last month's checkout incident, the review found that the team could see Lambda errors but not business impact: nobody knew how many orders failed, which payment provider was slow, or whether gold customers were affected. The action item reads: "Instrument the checkout service. Emit an orders-placed and orders-failed metric per provider, log JSON with a request ID, add trace annotations for provider and customer tier, and alarm on the failure rate." This lesson shows how to write that code and which AWS features to use.
:::

## Instrument structured logs, custom metrics, traces, and alarms

### Logs, metrics and traces

- **Logs** record events with detail: what happened to one request.
- **Metrics** are numbers over time: how many, how fast, how full. They are cheap to store and fast to alarm on.
- **Traces** show the path and timing of one request across services.

Good instrumentation emits all three with shared identifiers (request ID, trace ID, order ID), so you can jump from an alarm to the logs and traces behind it.

### Structured logging

Write each log entry as one JSON object with consistent keys: `level`, `message`, `request_id`, `order_id`, `provider`, `duration_ms`. Lambda supports a **JSON log format** setting that makes the runtime's own log lines JSON and lets you set application and system **log levels** without code changes. Libraries such as Powertools for AWS Lambda (Python, TypeScript, Java, .NET) add the request ID and cold start flag to each line. Never log secrets or full personal data.

### CloudWatch metric concepts

A metric lives in a **namespace** (for example `Checkout`), has a name (`OrdersFailed`) and up to 30 **dimensions** (name-value pairs such as `Provider=partner-a`). Each unique combination of dimensions is a separate metric, so do not put high-cardinality values (order IDs, user IDs) in dimensions. Metrics have a **resolution**: standard (1 minute) or high resolution (down to 1 second). **Statistics** (Sum, Average, Minimum, Maximum, SampleCount, percentiles like p99) summarize data points over a period.

### Three ways to publish custom metrics

| Method | How | Good for | Watch out |
|---|---|---|---|
| `PutMetricData` API | SDK call from code | Simple counters from long-running apps | Adds latency and an API call per publish; batch values |
| Embedded Metric Format (EMF) | A JSON log line with a `_aws` metadata block | Lambda and containers: metrics extracted from logs asynchronously | Must follow the EMF schema exactly |
| Metric filter | A pattern on a log group that counts matching lines | Existing logs, no code change | Only counts or values from logs; applies to new events only |

EMF is the usual answer for Lambda: the function writes one log line, CloudWatch creates the metric, and there is no synchronous API call in the request path.

### X-Ray instrumentation

With active tracing on, Lambda creates the function segment. In code you add:

- **Subsegments** around important calls (the X-Ray SDK patches AWS SDK and HTTP clients automatically, or you open a subsegment yourself).
- **Annotations**: indexed key-value pairs (string, number, boolean) for filtering traces, such as `provider` and `customer_tier`. X-Ray indexes up to 50 annotations per trace.
- **Metadata**: any extra objects, not indexed, for debugging detail.

AWS Distro for OpenTelemetry (ADOT) is an alternative instrumentation path that can send traces to X-Ray and metrics to CloudWatch.

### Alarms

A CloudWatch **alarm** watches one metric or a **metric math** expression (for example failed divided by total) and changes state between `OK`, `ALARM` and `INSUFFICIENT_DATA`. Settings: period, evaluation periods, datapoints to alarm (M out of N), threshold, and how to treat missing data. Actions send an SNS notification, trigger Auto Scaling or EC2 actions, or create an OpsItem or incident. **Composite alarms** combine alarms with AND and OR to reduce noise. Alarm on symptoms users feel (failure rate, latency percentiles), not only on CPU.

### Health checks and the current tracing direction

A healthy process and a ready application are different signals. In Amazon EKS, a liveness probe can identify a process that is stuck and needs restart. A readiness probe controls whether a pod should receive traffic while it is still starting or waiting for a dependency. A startup probe gives a slow-starting container time to initialize before liveness checks apply. In ECS, container health checks and load balancer health checks help determine whether a task can serve requests. Set checks to test the application behavior that matters, and avoid a dependency check that makes every instance appear unhealthy during a brief downstream outage.

AWS announced that X-Ray SDKs and the daemon entered maintenance mode on February 25, 2026, with releases limited to security fixes. AWS recommends OpenTelemetry instrumentation for new and existing applications. AWS Distro for OpenTelemetry can export traces to X-Ray. When maintaining older code, understand how its SDK and daemon collect trace context. For new instrumentation or planned upgrades, use the current OpenTelemetry guidance and check which collector and endpoint the workload uses.

## Emit JSON logs with request IDs and CloudWatch EMF metrics

The team instruments the checkout handler in Python:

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

`choose_provider` and `charge` are the app's own functions. Note that `Provider` is a dimension (few values), while `order_id` is only in the log line.

An alarm on the failure rate with metric math:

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

For the legacy app that cannot change, a metric filter counts `"level":"ERROR"` lines in its log group and an alarm watches that count. The same alarm is then attached to the CodeDeploy deployment group, so a release that raises the failure rate rolls back.

:::predict Why emit CloudWatch Embedded Metric Format (EMF) JSON in logs instead of calling PutMetricData synchronously on every request?
EMF extracts custom metrics asynchronously from structured logs without adding extra API latency or throttling risk to the request path.
:::

:::warning Avoid logging secrets, tokens, or raw PII in application output
- **High-cardinality dimensions.** Each user ID becomes its own metric and the bill grows. Put IDs in logs and trace annotations, not dimensions.
- **`PutMetricData` on every request in Lambda.** It adds latency and API calls. Use EMF.
- **Annotations versus metadata.** Only annotations are indexed for filter expressions. Put searchable keys in annotations.
- **Alarms only on infrastructure metrics.** Users feel errors and latency. Alarm on rates and percentiles.
- **Noisy single-datapoint alarms.** Use M out of N datapoints and composite alarms.
- **Logging secrets or full card numbers.** Mask before writing, and use log data protection.
:::

:::exam-lens Pick structured logging and EMF over manual PutMetricData loops
- Choose between `PutMetricData`, Embedded Metric Format and metric filters.
- Know namespaces, dimensions, resolution and statistics, and avoid high-cardinality dimensions.
- Add X-Ray annotations, metadata and subsegments, and know which ones are searchable.
- Write structured JSON logs with request IDs and set log levels.
- Configure alarms with metric math, datapoints to alarm, missing-data handling and actions.

Key takeaways:

- Instrument with logs, metrics and traces linked by shared IDs.
- JSON logs with a request ID make queries and correlation easy.
- EMF turns a log line into a custom metric without an API call; metric filters work on existing logs.
- X-Ray annotations are indexed for search; metadata holds extra detail.
- Alarms on user-facing rates, with sensible evaluation settings, catch problems and can roll back deployments.
:::
