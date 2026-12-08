---
id: soa-l-1.1b
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-1.1]
lang: en
title: "CloudWatch Logs, metric filters and log retention"
summary: "Log groups, retention settings, filter patterns and metric filters that turn log lines into alarmable metrics."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/MonitoringLogData.html
    title: "Creating metrics from log events using filters"
    checked: 2026-12-08
    expect: ["metric filter", "filter pattern"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/Working-with-log-groups-and-streams.html
    title: "Working with log groups and log streams"
    checked: 2026-12-08
    expect: ["retention", "log group"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/logs/put-metric-filter.html
    title: "AWS CLI reference: put-metric-filter"
    checked: 2026-12-08
    expect: ["metric-transformations", "filter-pattern"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/logs/put-retention-policy.html
    title: "AWS CLI reference: put-retention-policy"
    checked: 2026-12-08
    expect: ["retention-in-days"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A payment service writes its errors to a CloudWatch Logs log group. Last month the security team asked for proof of how long logs are kept, and the on-call team asked for an alarm when the service logs more than ten payment errors in five minutes. Nobody wrote an alarm, because the errors exist only as text lines in the log group. Your task is to set the retention for the log group, create a metric filter that counts the errors, and attach an alarm to the new metric.

## What you need to know

### Log groups and log streams

CloudWatch Logs stores log events in **log groups**. A log group usually represents one application or one function, for example `/payments/api`. Inside a log group, each source of logs has its own **log stream**, such as one stream per instance or per container. Streams keep the order of events for one source. Groups hold the settings that apply to all their streams, such as retention, encryption and the metric filters.

When you design log groups, separate the data by application and by environment. A single group for every service makes access control and retention hard to manage.

### Retention settings

Every log group has a retention setting. When you create a group, its default retention is **Never Expire**, which means the events stay until someone deletes them. Long-term storage has a cost, and so does an unbounded log group that nobody reads. The retention setting tells CloudWatch to delete events older than a chosen number of days, for example 30, 90 or 365.

Retention is a compliance question as well as a cost question. A security policy might require 365 days for audit logs, while debug logs for a development service might need only 14 days. Set retention on each group, and document the value in the change record. An auditor who asks "how long do you keep payment logs?" should get the answer from the setting, not from memory.

Changing retention affects only events that are older than the new value. It does not restore events that have already expired.

### Filter patterns and metric filters

A **metric filter** reads new log events, looks for a pattern, and publishes a value to a CloudWatch metric each time the pattern matches. This is how a text line becomes something you can graph and alarm on. The metric filter contains:

- **Filter pattern**: the text or structure to match, such as `ERROR` or a JSON field condition.
- **Metric transformation**: the metric name and namespace to publish to, the value to publish (usually `1` for each match), and an optional default value. A default of `0` makes the metric report zero when no event matches, which keeps an alarm out of INSUFFICIENT_DATA during quiet periods.

Metric filters apply to log events as they arrive. They do not count events that were written before the filter existed. If the team needs history, query the logs with Logs Insights.

### Subscription filters

A **subscription filter** sends matching log events to another destination, such as an AWS Lambda function, Amazon Kinesis Data Streams or Amazon Data Firehose. Use a subscription filter when another system must act on the events, for example a security tool that reads authentication failures. Use a metric filter when you only need a count or a graph.

## How it works in practice

Here is the change, step by step:

1. Set a 90-day retention on the log group, as the security policy asks.
2. Create a metric filter that matches the error lines. The application writes lines that contain the word `PaymentError`.
3. Publish the count to the `Payments/Errors` namespace as the metric `PaymentErrors`, with a default of 0.
4. Create an alarm on that metric: 5 minutes, more than 10 errors, one period.

With the AWS CLI v2:

```bash
aws logs put-retention-policy \
  --log-group-name /payments/api \
  --retention-in-days 90

aws logs put-metric-filter \
  --log-group-name /payments/api \
  --filter-name PaymentErrors \
  --filter-pattern "PaymentError" \
  --metric-transformations \
    metricName=PaymentErrors,metricNamespace=Payments/Errors,metricValue=1,defaultValue=0

aws cloudwatch put-metric-alarm \
  --alarm-name payments-error-burst \
  --namespace Payments/Errors \
  --metric-name PaymentErrors \
  --statistic Sum \
  --period 300 \
  --evaluation-periods 1 \
  --threshold 10 \
  --comparison-operator GreaterThanThreshold \
  --treat-missing-data notBreaching \
  --alarm-actions arn:aws:sns:eu-west-1:111122223333:payments-oncall
```

Check that the filter works. Send a test error line through the application in a non-production environment, wait a minute, and confirm the new metric has a value in the CloudWatch console. Then check the group's retention in the console or with `aws logs describe-log-groups --log-group-name-prefix /payments/api`.

Notice the statistic. The metric is a count of events, so the right statistic is **Sum** over the period, not Average. Using Average on a count gives a per-data-point mean, which is not the question the team asked.

### Comparing log features

| Feature | Output | Use when |
|---|---|---|
| Retention setting | Deletes old events | Compliance and cost control |
| Metric filter | A CloudWatch metric | You need a graph or an alarm from log text |
| Subscription filter | Events sent to another service | Another system must react to each event |
| Logs Insights query | Ad hoc results | Investigating past events |

## Common pitfalls

1. **Leaving retention at Never Expire.** Old debug logs accumulate and cost money. Set retention on every group when you create it.
2. **Expecting a filter to count history.** Metric filters act on new events only. Query past events with Logs Insights.
3. **No default value on the metric filter.** Without a default, quiet periods have no data and the alarm shows INSUFFICIENT_DATA.
4. **Using Average on a count.** Counts need Sum.
5. **Broad filter patterns.** A pattern that matches `error` in any field can count harmless lines. Test the pattern on sample events first.

## Exam focus

- Set and change log group retention to meet a stated requirement.
- Create a metric filter with the right pattern, namespace, name and default value.
- Choose between a metric filter and a subscription filter for a given need.
- Connect a metric filter to a CloudWatch alarm and pick the correct statistic.
- Explain why a metric filter does not report events that were written before it existed.

## Summary

- Log groups hold log streams and the settings that apply to them.
- The default retention is Never Expire. Set a value that matches the policy.
- A metric filter turns matching log lines into a CloudWatch metric.
- Add a default value of 0 so quiet periods report zero, not missing data.
- Use Sum for event counts, and remember that filters work on new events only.
- Use a subscription filter when another service must receive the events.
