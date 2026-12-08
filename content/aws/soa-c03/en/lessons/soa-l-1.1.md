---
id: soa-l-1.1
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-1.1]
lang: en
title: "Metrics and alarms in Amazon CloudWatch"
summary: "Namespaces, dimensions, statistics, evaluation periods and alarm states, and how to create an alarm that pages the right people."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/cloudwatch_concepts.html
    title: "Amazon CloudWatch concepts"
    checked: 2026-12-08
    expect: ["namespace", "dimension", "period"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Statistics-definitions.html
    title: "CloudWatch statistics definitions"
    checked: 2026-12-08
    expect: ["average", "percentile"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-evaluation.html
    title: "Amazon CloudWatch alarm evaluation"
    checked: 2026-12-08
    expect: ["datapoints to alarm", "in alarm", "evaluation period"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudwatch/put-metric-alarm.html
    title: "AWS CLI reference: put-metric-alarm"
    checked: 2026-12-08
    expect: ["extended-statistic", "datapoints-to-alarm"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

On Tuesday, the support team reports that the checkout API feels slow every weekday around 11:00. Nobody was paged. The team has CloudWatch CPU graphs for the web servers, but no alarm on response time. Your change ticket asks you to create an alarm that fires when the slow requests start, and to make sure it does not fire on a single short spike. You also need to explain to the team why the CPU graph looked normal while customers waited.

## What you need to know

### Metrics, namespaces and dimensions

A **metric** is a set of time-ordered data points. CloudWatch stores metrics that AWS services publish, and it also stores custom metrics that your own code sends. Each metric is identified by three things:

- **Namespace**: a container for metrics, such as `AWS/EC2` for Amazon EC2 or a name you choose for your application. Metrics in different namespaces never mix, even if the metric name is the same.
- **Metric name**: for example `CPUUtilization`.
- **Dimensions**: name and value pairs that narrow the metric to one resource, such as one instance ID or one load balancer. Without the right dimension, a graph can show an average across the whole fleet and hide one bad server.

CloudWatch documents these three parts in its concepts guide. When you build an alarm, you must match the namespace, the name and every dimension exactly. A typo in a dimension value creates an alarm that never receives data.

### Periods and statistics

A **period** is the length of time over which CloudWatch aggregates the data points of one metric into one value. A 60-second period gives one value per minute. Each value is a **statistic**. The common statistics are Average, Sum, Minimum, Maximum and SampleCount. CloudWatch also supports **percentiles**, such as p99, which shows the value that 99 percent of requests stayed under.

The choice of statistic changes the story. An average response time of 200 ms can hide the fact that one request in a hundred took 8 seconds. For latency, a percentile is usually the better signal, because it shows the slow tail that customers feel. For a count of errors, Sum is the right statistic. For CPU, Average is common, but Maximum shows short bursts that an average smooths away.

### Alarms and their states

An **alarm** watches one metric, or one metric math expression, and compares it with a threshold. An alarm is always in one of three states:

- **OK**: the metric is inside the threshold.
- **ALARM**: the metric is outside the threshold for the required number of periods.
- **INSUFFICIENT_DATA**: the alarm has just started, the metric is not available, or there is not enough data to decide.

The alarm page in the CloudWatch documentation describes these states. The important point for operations work is that **INSUFFICIENT_DATA is not OK**. A broken agent that stops sending data can leave an alarm in INSUFFICIENT_DATA for hours. Treat it as a signal that needs its own follow-up.

### Evaluation periods and datapoints to alarm

Two settings decide how stable an alarm is:

- **Evaluation periods** is the number of the most recent periods that CloudWatch looks at.
- **Datapoints to alarm** is how many of those periods must breach the threshold before the alarm goes to ALARM.

Together they form an "M out of N" rule. Setting 3 out of 3 means three periods in a row must breach. Setting 3 out of 5 tolerates two quiet periods inside the window. A single-period alarm on a noisy metric will page people for normal traffic bursts, so most teams use at least 3 evaluation periods for latency.

### Alarm actions

When an alarm changes state, it can run **alarm actions**, for example publish to an Amazon SNS topic that pages the on-call engineer, or trigger an Auto Scaling action. You can also configure actions for the OK state, which tells the team that the problem has ended. Keep the notification target separate from the alarm, so you can change the people who get paged without editing the alarm logic.

## How it works in practice

The ticket needs an alarm on the p99 response time of the load balancer. The response time metric for an Application Load Balancer is `TargetResponseTime` in the `AWS/ApplicationELB` namespace, with the `LoadBalancer` dimension. The plan:

1. Choose the statistic: p99, because the team cares about the slow tail.
2. Set the threshold: 1 second.
3. Set the period to 60 seconds and use 3 out of 3 datapoints, so the alarm needs three slow minutes in a row.
4. Send ALARM and OK notifications to an SNS topic named `checkout-oncall`.

With the AWS CLI v2:

```bash
aws cloudwatch put-metric-alarm \
  --alarm-name checkout-p99-latency \
  --alarm-description "Checkout p99 response time above 1 s for 3 minutes" \
  --namespace AWS/ApplicationELB \
  --metric-name TargetResponseTime \
  --dimensions Name=LoadBalancer,Value=app/checkout-alb/50dc6c495c0c9188 \
  --extended-statistic p99 \
  --period 60 \
  --evaluation-periods 3 \
  --datapoints-to-alarm 3 \
  --threshold 1 \
  --comparison-operator GreaterThanThreshold \
  --treat-missing-data notBreaching \
  --alarm-actions arn:aws:sns:eu-west-1:111122223333:checkout-oncall \
  --ok-actions arn:aws:sns:eu-west-1:111122223333:checkout-oncall
```

Check the result. Run `aws cloudwatch describe-alarms --alarm-names checkout-p99-latency` and confirm the state is `INSUFFICIENT_DATA` until traffic arrives, then `OK`. For the CPU question in the ticket, a second alarm on the `AWS/EC2` namespace with the `CPUUtilization` metric and an Average statistic shows why CPU looked fine: the average across the group stayed low while one instance was saturated.

The `--treat-missing-data` option tells CloudWatch what to do when there are no data points. Choose it on purpose. `notBreaching` suits a service that is quiet at night. `breaching` suits a metric that must always report, such as a heartbeat.

### Comparing statistics for one metric

| Statistic | Good for | Misleading when |
|---|---|---|
| Average | Overall load, cost trends | Hides a few very slow requests |
| p99 (percentile) | Latency and the slow tail | Traffic is too low to give a stable value |
| Maximum | Short bursts, peak CPU | One outlier triggers a page |
| Sum | Error counts, request totals | Used on a rate-type metric |

## Common pitfalls

1. **Wrong dimension value.** A load balancer alarm with the wrong ARN suffix stays in INSUFFICIENT_DATA. Copy the value from the console or from `describe-load-balancers`, then check the alarm state after one period.
2. **One period for a noisy metric.** A single breach pages people for normal bursts. Use M out of N with at least 3 periods for latency.
3. **Average for latency.** An average looks healthy while customers wait. Use a percentile.
4. **Treating INSUFFICIENT_DATA as OK.** A stopped agent looks like silence. Alarm on missing data for critical metrics.
5. **Hard-coded notification targets.** Putting email addresses in the alarm means every change of on-call person needs an alarm edit. Use an SNS topic.

## Exam focus

- Identify the namespace, metric name and dimensions needed to monitor a given resource.
- Choose the right statistic (Average, Maximum, Sum or a percentile) for the symptom in the scenario.
- Explain evaluation periods and datapoints to alarm, and pick a setting that avoids false alarms.
- Recognise the three alarm states and decide what INSUFFICIENT_DATA means for an operator.
- Configure alarm actions for both ALARM and OK.

## Summary

- A metric is identified by namespace, name and dimensions. All three must match the resource.
- A period turns raw data points into a statistic. Choose the statistic for the question you need answered.
- Percentiles show the slow tail that averages hide.
- An alarm has three states. INSUFFICIENT_DATA needs its own response.
- Evaluation periods with datapoints to alarm (M out of N) control how easily an alarm fires.
- Alarm actions, such as an SNS topic, keep notification targets separate from alarm logic.
