---
id: soa-l-1.3b
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-1.3]
lang: en
title: "Finding database load with Amazon RDS Performance Insights"
summary: "Database load, waits, SQL statements and the use of Performance Insights to find the cause of a slow Amazon RDS database."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_PerfInsights.html
    title: "Monitoring DB load with Performance Insights on Amazon RDS"
    checked: 2026-12-08
    expect: ["performance insights", "database load"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-evaluation.html
    title: "Amazon CloudWatch alarm evaluation"
    checked: 2026-12-08
    expect: ["in alarm", "evaluation period"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Statistics-definitions.html
    title: "CloudWatch statistics definitions"
    checked: 2026-12-08
    expect: ["average", "percentile"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
The order service on a managed PostgreSQL database became slow after a release on Monday. Response times rose from 180 ms to 2.4 seconds at peak. The application team blames the database instance size. The database team asks you to find out what the database is doing during the slow periods, which queries cost the most, and whether the problem is a lock, a missing index or simply too much load. The ticket asks for a short written finding with the evidence, before anyone changes the instance class.
:::

## What you need to know

### Database load

Amazon RDS **Performance Insights** shows the **database load** of a DB instance. Database load is the average number of active sessions over time. A session is active when it is running on the CPU or waiting for something, such as a lock, an I/O operation or a network message. Performance Insights breaks the load into **waits** and the SQL statements that cause it, so you can see what the sessions were waiting for and which queries they were running.

Database load shows how many sessions are active on average. A high load for a long time means many sessions are active at once. A load that stays low can still be slow if the sessions wait on locks or I/O. The chart is a better tool than the CPU graph, because a database can be slow with low CPU when its sessions are blocked.

### Waits, SQL statements and filters

Performance Insights groups the load in several ways, which the documentation calls dimensions. The most useful views are:

- **Waits**: what the sessions were doing, such as waiting for a lock, reading from storage or waiting on the CPU.
- **SQL statements**: the statements that account for the most load in the selected time window.
- **Hosts and users**: where the load comes from, which helps when several applications share one database.

Use the waits first. A large wait on locks points to a transaction design problem. A large wait on I/O points to storage or to a query that reads too many rows. A large CPU share with a few statements in the top SQL points to those statements.

### Retention and time windows

Performance Insights keeps the data for a retention period that you choose. Use a time window that covers the incident, and compare it with a normal period. The comparison matters more than the absolute numbers. A top query that is normal in volume can still be the cause if it started running in a new way after the release.

### How it fits with CloudWatch

CloudWatch metrics show the trend across the whole instance, such as CPU and connections, and they support alarms. Performance Insights shows the detail behind the trend. Use an alarm to know that something is wrong, and Performance Insights to learn what it is. The CloudWatch alarm documentation describes alarm states and evaluation periods, which you should set for database metrics in the same way as for any other alarm. Use the Average statistic for typical load, and a percentile for latency, because a short stall at the peak matters to customers.

### Comparing the first checks

| Symptom in the data | Likely cause | Next step |
|---|---|---|
| Load high for a long time, CPU wait | Too many active sessions | Find the SQL statements behind the load and reduce or cache them |
| Wait on locks | Long transactions or blocking | Find the blocking session and the transaction pattern |
| Wait on I/O | Full reads or storage limit | Check the query plan and storage settings |
| Low load, slow responses | Network or application | Check the application and the connection pool |

## How it works in practice

The database team follows the same steps each time.

1. Open Performance Insights for the database and select the incident window, Monday 09:00 to 11:00, and a normal window of the previous Tuesday for comparison.
2. Read the database load chart for the window.
3. Filter the load by waits. In this case, the largest share is a lock wait, not CPU.
4. Filter the load by SQL statements for the window. One statement, an `UPDATE` on the order status table, appears with most of the lock time. The release added a new update inside a long transaction.
5. Confirm with the application team which change added the statement, and write the finding with the query ID, the window and the wait.

The same data can be read from the command line with the Performance Insights API. Get the resource identifier of the instance first, then request the database load metric.

```bash
aws rds describe-db-instances \
  --db-instance-identifier orders-prod \
  --query 'DBInstances[0].DbiResourceId' \
  --output text

aws pi get-resource-metrics \
  --service-type RDS \
  --identifier db-ABCDEFGHIJKLMNOPQRSTUVWXYZ \
  --start-time 2026-12-07T09:00:00Z \
  --end-time 2026-12-07T11:00:00Z \
  --period-in-seconds 300 \
  --metric-queries '[{"Metric": "db.load.avg", "GroupBy": {"Group": "db.wait_event", "Limit": 5}}]'
```

Replace the resource identifier with the value that the first command returns. The output gives the average active sessions for each five-minute period, grouped by wait event. A large group for a lock wait event in the output supports the finding in the chart.

The finding should answer three questions: what was slow, what the database was waiting for, and which statement caused the wait. The instance class is a separate question. Do not resize until the waits show CPU or memory is the limit, because a bigger instance does not shorten a lock wait.

:::warning Common pitfalls
1. **Judging the database by CPU alone.** Blocked sessions use little CPU and still make requests slow. Read the load and the waits.
2. **Resizing before the finding.** A bigger instance does not remove a lock wait or a bad query plan. Show the evidence first.
3. **Comparing with no baseline.** A high load is only a finding when a normal window looks different. Always compare two windows.
4. **Averages for latency.** The average can hide the peak that customers felt. Use a percentile or a maximum for the latency metric.
5. **Alarm with no follow-up.** An alarm on database load tells you that something changed. Keep the Performance Insights window in the alarm notification so the on-call engineer starts in the right place.
:::

:::exam-lens Exam focus
- Read database load over time and filter it by waits to find what the sessions are doing.
- Use waits and SQL statements to find the cause of a slow database.
- Choose a comparison window and explain why a baseline matters.
- Explain how CloudWatch alarms and Performance Insights work together.
- Decide when a larger instance class is justified, based on the waits.
:::

### Build a finding another operator can reproduce

At 09:12, order updates begin timing out. Performance Insights shows average database load rising from 2.5 to 11.8 sessions. CPU is 32 percent, and the largest wait group is a row lock. One SQL digest accounts for most of that lock-related load. The instance-size proposal has an intuitive appeal because the load chart rose, but the CPU evidence does not show saturation. A second possible explanation is storage latency. A third is a broad connection surge that made the database slow. Compare wait categories and top SQL during the same 30-minute interval with the prior Tuesday at similar request volume. If lock waits dominate while I/O waits remain near baseline, storage is a weak explanation. If connection counts rise but the lock digest remains the main contributor, session growth may amplify the problem without being its initiating cause.

Start with the exact resource and time range. Confirm the DB instance selected, its resource identifier if using the API, timezone, and time resolution. Then review database load over time and group it by waits. Select the interval where customer impact begins rather than averaging an entire day. Filter by SQL statements and note the leading digest or query identifier. Compare with a baseline that has similar business activity. These steps form a repeatable trail from symptom to evidence. A screenshot without the chosen filters or time range is difficult for a second operator to interpret.

The evidence supports a finding of lock contention associated with a statement, but it does not by itself prove why the lock was held. A long transaction, a new transaction order, or a retry pattern could all contribute. Ask the application team to map the digest to the deployment and review transaction duration with approved tooling. Avoid changing isolation behavior or terminating sessions as a first response without an authorized incident procedure. Those actions can affect data consistency or interrupt valid work. The safe administrative task is to identify and communicate the evidence, then coordinate a controlled remediation.

CloudWatch helps detect the change and provide an alarm timeline. Performance Insights helps explain what active sessions are doing. Neither replaces the other. A CPU alarm can remain quiet during lock contention, so database load or latency may be a more useful signal for this incident. Alarms should still be tuned to the service objective and evaluated across appropriate periods. The notification should identify the DB resource and relevant dashboard so the responder can open the same context quickly.

Close the initial investigation with a compact record: customer symptom, start and end times, baseline, database load change, dominant wait category, top SQL identifier, CPU and connection context, and unresolved alternatives. State what would change your conclusion. For example, if the lock category falls after a release rollback while traffic stays similar, that supports the release connection. If I/O waits rise instead, revise the hypothesis. A finding that includes falsifying evidence is more useful than a confident label with no comparison. Revisit it after remediation and confirm that both the wait profile and customer latency return toward baseline.

:::predict At 09:12, load rises from 2.5 to 11.8 sessions, CPU stays at 32 percent, and one SQL digest dominates row-lock waits. What should the incident finding state?
State that the incident window shows increased database load dominated by row-lock waits associated with the identified SQL digest, while CPU remains low. Compare a similar baseline and investigate the transaction mapped to that digest before recommending a resize.
:::

```oca-lab
{
  "id": "soa-c03-1-3b-order-db-wait-finding",
  "title": "Turn order database waits into a finding",
  "prompt": "Use the incident window and wait profile to choose a defensible next step.",
  "start": "wait-profile",
  "nodes": {
    "wait-profile": {
      "prompt": "At 09:12, load rises from 2.5 to 11.8 sessions, CPU is 32 percent, row-lock waits dominate, and one SQL digest leads the load view. What should the finding say?",
      "choices": [
        {
          "label": "The incident is dominated by row-lock waits associated with the leading SQL digest; compare a similar baseline and map the digest to the release.",
          "next": "test-alternative",
          "verdict": "best",
          "outcome": "The report connects measured waits to a specific investigation path",
          "explain": "This states what the data shows without claiming the digest alone proves the transaction defect. The baseline and release mapping test whether the change is related."
        },
        {
          "label": "The instance class is too small because active session count increased.",
          "verdict": "avoid",
          "outcome": "A capacity conclusion is asserted without matching saturation evidence",
          "explain": "Load counts active sessions, including waiters. Low CPU and dominant row-lock waits do not establish CPU capacity as the limiting resource."
        }
      ]
    },
    "test-alternative": {
      "prompt": "The similar baseline has low lock waits, and the digest appeared after Monday’s release; I/O waits stayed near baseline. What is the best next administrative action?",
      "choices": [
        {
          "label": "Resize the database immediately because load is higher, then close the incident if the graph drops.",
          "verdict": "avoid",
          "outcome": "A mitigation could mask the lock pattern without resolving it",
          "explain": "More capacity does not necessarily shorten lock waits. Closing on a load change alone would leave customer latency and the transaction behavior unverified."
        },
        {
          "label": "Coordinate with the application owner to map the digest to the release and review transaction duration using approved diagnostics.",
          "verdict": "best",
          "outcome": "The likely change is investigated with its owning team",
          "explain": "The timing and wait comparison strengthen the release hypothesis. Transaction review can identify why locks remain held while preserving a measured, authorized response."
        }
      ]
    }
  },
  "type": "branch"
}
```

## Summary

- Database load is the average number of active sessions over time.
- Read the load, then filter it by waits.
- SQL statements show the statements that cause the most load in the window.
- Compare the incident window with a normal window before you draw a conclusion.
- Use CloudWatch alarms to detect the change, and Performance Insights to find the cause.
- Do not resize the instance until the waits show CPU or memory is the limit.
