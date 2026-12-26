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

:::brief Scenario
A payment service writes its errors to a CloudWatch Logs log group. Last month the security team asked for proof of how long logs are kept, and the on-call team asked for an alarm when the service logs more than ten payment errors in five minutes. Nobody wrote an alarm, because the errors exist only as text lines in the log group. Your task is to set the retention for the log group, create a metric filter that counts the errors, and attach an alarm to the new metric.
:::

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

:::warning Common pitfalls
1. **Leaving retention at Never Expire.** Old debug logs accumulate and cost money. Set retention on every group when you create it.
2. **Expecting a filter to count history.** Metric filters act on new events only. Query past events with Logs Insights.
3. **No default value on the metric filter.** Without a default, quiet periods have no data and the alarm shows INSUFFICIENT_DATA.
4. **Using Average on a count.** Counts need Sum.
5. **Broad filter patterns.** A pattern that matches `error` in any field can count harmless lines. Test the pattern on sample events first.
:::

:::exam-lens Exam focus
- Set and change log group retention to meet a stated requirement.
- Create a metric filter with the right pattern, namespace, name and default value.
- Choose between a metric filter and a subscription filter for a given need.
- Connect a metric filter to a CloudWatch alarm and pick the correct statistic.
- Explain why a metric filter does not report events that were written before it existed.
:::

### Separate latency symptoms from metric delivery

A morning ticket says the payment API p99 is above 1.2 seconds, but the page did not arrive. The 60-second dashboard has data for the `checkout` load balancer dimension, and the latest four p99 values are 1.31, 1.28, 1.35, and 0.72 seconds. The alarm history contains no state transition. Two explanations compete: the alarm has a different metric identity or threshold, or its M-out-of-N rule has not been met. A third possibility is that the page route failed even though the alarm transitioned. Inspect alarm configuration and history before changing the threshold. If the configuration is p99 above 1 second, three of five, then three breaches satisfy the rule, and a missing transition points toward a mismatched dimension or stale alarm configuration. If only two of five points breach, the quiet third point may explain why it remains OK. Confirm the exact timestamps and period boundaries because dashboard points may not align with evaluation windows.

A useful operational record includes the namespace, metric name, dimension values, statistic, unit, period, threshold, comparison operator, and datapoints-to-alarm. These fields let another administrator compare the alarm to the graph without guessing. Inspect the alarm's state reason and history for the same interval. A dashboard can plot one resource while an alarm watches a similarly named resource. A load balancer replacement can also change the resource dimension. Do not copy a friendly display name as if it were the full dimension value.

If the alarm did transition but nobody received the page, follow the action path independently. Confirm the ALARM action is configured, then inspect the SNS topic subscription and delivery status using the approved operational console. A successful state transition proves the metric evaluation worked; it does not prove a person received the message. Conversely, an inactive subscription does not explain an alarm that never left OK. Keeping detection and notification as separate checks reduces the chance of changing working alarm logic to repair a delivery issue.

The recovery test should be controlled and observable. Use a staging metric or an approved test alarm rather than injecting artificial load into production. Confirm an expected transition, notification, and subsequent OK state. If using a production alarm test is required by local procedure, coordinate with the on-call team and document the expected message. Do not assume that receiving a test notification proves the production metric dimensions are correct. Verify the actual alarm definition and live metric series after the test.

When resolving the ticket, state which explanation the evidence supports and which alternatives were ruled out. For example, “the metric identity matches, three evaluation points breached, the alarm changed state at 10:04, but the topic subscription was inactive” is more useful than “CloudWatch failed.” If the alarm stayed OK because the configured rule was two of five and only one point breached, explain that the policy behaved as configured and propose a change only if the service's response requirement justifies it.

:::predict Four p99 points are 1.31, 1.28, 1.35, and 0.72 seconds; the alarm is p99 above 1 second, three of five, and no page arrived. What evidence should be checked first?
Check the alarm metric identity, evaluation history, and configured three-of-five rule against aligned period timestamps. Three breaches should satisfy that rule, so if they are in the same evaluation window, inspect state transition and SNS delivery separately.
:::

```oca-lab
{
  "id": "soa-c03-1-1b-alarm-delivery-triage",
  "title": "Trace the missing checkout latency page",
  "prompt": "Use the supplied alarm and metric evidence to identify the next safe check.",
  "start": "compare-series",
  "nodes": {
    "compare-series": {
      "prompt": "The checkout ALB p99 points are 1.31, 1.28, 1.35, and 0.72 seconds. The alarm is p99 above 1 second, three of five. What should you verify first?",
      "choices": [
        {
          "label": "Lower the threshold immediately to 0.5 seconds and wait for another page.",
          "verdict": "avoid",
          "outcome": "The alarm is made more sensitive without resolving the mismatch",
          "explain": "A lower threshold can create noisy notifications and does not establish whether the alarm watches the plotted resource or why delivery failed."
        },
        {
          "label": "Compare the exact alarm dimensions and evaluation timestamps with the plotted checkout series.",
          "next": "trace-action",
          "verdict": "best",
          "outcome": "The metric evaluation is checked against the same resource and periods",
          "explain": "Three displayed breaches are meaningful only if they belong to the alarm’s exact dimension and aligned evaluation window. This check can distinguish a metric mismatch from an action delivery issue."
        }
      ]
    },
    "trace-action": {
      "prompt": "The alarm history confirms an ALARM transition at 10:04 for the matching metric, but the on-call channel has no message. What should be checked next?",
      "choices": [
        {
          "label": "Inspect the configured SNS action and subscription delivery status, then run an approved controlled notification check.",
          "verdict": "best",
          "outcome": "The notification path is investigated independently",
          "explain": "The metric evaluation already transitioned. Confirming the action target and subscription tests the remaining delivery path without disturbing the working alarm rule."
        },
        {
          "label": "Change the alarm to a one-of-one rule so it transitions earlier.",
          "verdict": "avoid",
          "outcome": "Evaluation logic is altered despite a recorded transition",
          "explain": "The history proves evaluation reached ALARM. A faster rule cannot repair an action that did not deliver after that transition."
        }
      ]
    }
  },
  "type": "branch"
}
```

## Summary

- Log groups hold log streams and the settings that apply to them.
- The default retention is Never Expire. Set a value that matches the policy.
- A metric filter turns matching log lines into a CloudWatch metric.
- Add a default value of 0 so quiet periods report zero, not missing data.
- Use Sum for event counts, and remember that filters work on new events only.
- Use a subscription filter when another service must receive the events.
