---
id: pca-l-4.1b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-4.1]
lang: en
title: "Troubleshooting and root cause analysis practices"
summary: "How to troubleshoot production systems on Google Cloud and find root causes: observability-driven investigation with logs, metrics and traces, Gemini Cloud Assist, structured incident response, blameless postmortems and preventing recurrence."
origin: ai-draft
sources:
  - url: https://cloud.google.com/logging/docs/overview
    title: "Cloud Logging overview"
    checked: 2026-11-24
    expect: ["cloud logging"]
  - url: https://cloud.google.com/monitoring/docs/monitoring-overview
    title: "Cloud Monitoring overview"
    checked: 2026-11-24
    expect: ["cloud monitoring"]
  - url: https://cloud.google.com/trace/docs/overview
    title: "Cloud Trace overview"
    checked: 2026-11-24
    expect: ["trace"]
  - url: https://cloud.google.com/gemini/docs/cloud-assist/overview
    title: "Gemini Cloud Assist overview"
    checked: 2026-11-24
    expect: ["gemini cloud assist"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Post-incident review uncovers missing SLO alerts and slow triage
On a Monday morning, the order API of a food delivery platform returns errors for 6 percent of requests and latency doubles. The on-call engineer restarts pods, which helps for ten minutes, and then the errors return. Two hours later a senior engineer finds that a database connection pool limit was reduced in a configuration change on Friday. The incident review asks the architect to define troubleshooting practices so the next incident is diagnosed in minutes, and so the team fixes causes rather than symptoms.
:::

## Structure troubleshooting workflows and blameless root cause analysis

### Troubleshooting from evidence

A good investigation moves from **symptom** (what users see) to **scope** (which services, regions, versions, customers) to **change** (what changed recently) to **cause** (why it fails) to **fix** and **prevention**. Avoid acting on guesses: restarting components may hide the evidence and delay the real fix.

### Observability tools

- **Cloud Monitoring**: metrics and dashboards (request rate, errors, latency, saturation), uptime checks, SLOs and alerting.
- **Cloud Logging**: structured logs from services and Google Cloud resources, queried with the Logging query language and **Log Analytics** (SQL over logs).
- **Cloud Trace**: distributed traces that show how long each service call takes in a request.
- **Cloud Profiler**: continuous CPU and memory profiles of production code.
- **Error Reporting**: groups exceptions and shows new errors after deployments.
- **Audit logs** and deployment history: who changed what and when.
- **Gemini Cloud Assist** can help investigate: summarize recent errors, correlate logs and metrics, and suggest likely causes for a resource; engineers confirm with the underlying data.

### The golden signals

For each service watch **latency**, **traffic**, **errors** and **saturation**. A rise in errors with a rise in saturation (CPU, memory, connections) suggests a capacity or configuration limit; errors without saturation suggest a bug or a failing dependency.

### Incident response

A structured process reduces time to recover:

1. **Detect** through alerts on SLO burn rate or symptoms.
2. **Declare** an incident with a severity, an **incident commander** and a communication channel.
3. **Mitigate** first (roll back, shift traffic, scale up, disable a feature flag) to restore service, while preserving evidence.
4. **Investigate** the cause once users are safe.
5. **Resolve** and **communicate** to stakeholders.
6. **Review** in a **blameless postmortem**: timeline, impact, root cause, contributing factors, what went well, action items with owners and dates.

### Root cause analysis techniques

- **Timeline reconstruction** from logs, deployments and changes.
- **Five whys** to move past the first explanation ("the pool was exhausted" leads to "why was it reduced?" and "why did review not catch it?").
- **Comparison**: healthy versus unhealthy instances, versions or regions.
- **Fault tree** for complex failures with several contributing causes.

Root causes are often in process (a change without review, missing tests, unclear ownership), not only in code.

### Making systems easier to troubleshoot

Design choices decide how quickly incidents are understood. Give every request a correlation ID that is logged by every service and returned in error responses. Log in JSON with consistent field names (service, version, region, customer tier, error code). Expose health and readiness endpoints that check dependencies. Add a version label to metrics so you can compare before and after a deployment. Build dashboards per user flow, not only per service. Write runbooks for the top alerts, with the first three checks to make. These steps cost little during development and save hours in every incident.

## Correlate traces, logs, and metrics to cut mean time to recovery

The new practice applied to Monday's incident in a replay exercise:

1. **Alert** at 08:04 on SLO burn rate for the order API.
2. **Dashboard** shows errors at 6 percent, p95 latency doubled, and the database connection metric flat at its maximum: saturation.
3. **Change check**: deployment history shows a configuration release on Friday at 17:30.

```
-- Log Analytics: errors by revision over the last 6 hours
SELECT resource.labels.revision_name AS rev,
       COUNTIF(severity = 'ERROR') AS errors, COUNT(*) AS total
FROM `ops-logs.global._Default._AllLogs`
WHERE timestamp > TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 6 HOUR)
  AND resource.labels.service_name = 'order-api'
GROUP BY rev ORDER BY errors DESC;
```

4. **Trace** of a slow request shows 2.8 seconds waiting for a database connection.
5. **Mitigation** at 08:15: roll back the configuration with Cloud Deploy; errors drop to normal by 08:18.
6. **Postmortem**: root cause is a connection pool limit reduced from 50 to 10 in a shared config file; contributing factors are no load test for config changes and no alert on pool saturation. Actions: config changes go through the same pipeline with a staging load test; alert at 80 percent pool use; owner and due date for each.

Time to mitigate drops from two hours to eleven minutes.

### Building the habit

Run game days: inject a failure in staging (block a dependency, reduce a quota, add latency) and practice the process with a rotating incident commander. Keep a shared library of useful queries and dashboards per service. Track mean time to detect and mean time to mitigate across incidents, and treat recurring incident types as signals for engineering work rather than for more heroics.

Pair every severity-1 postmortem with prioritized follow-up tickets, named owners, and due dates tracked directly in the engineering backlog.

:::predict Why do SRE teams conduct blameless postmortems after major production outages?
Blameless reviews encourage honest fact-sharing so teams fix systemic guardrails, alerts, and runbooks instead of hiding human errors.
:::

:::warning Avoid closing incident tickets without assigning concrete preventive action items
- **Restarting first, investigating later.** Evidence disappears and the cause returns. Mitigate in ways that preserve evidence, and investigate.
- **Ignoring recent changes.** Most incidents follow a change. Check deployment and config history early.
- **Unstructured logs.** They cannot be queried quickly. Log JSON with request IDs.
- **No incident roles.** Everyone debugs, nobody communicates. Assign an incident commander.
- **Blame in postmortems.** People hide information. Keep reviews blameless and focused on systems.
- **Action items without owners.** They never happen. Assign owners and dates and track them.

- **Alert fatigue.** Hundreds of noisy alerts hide the important one. Alert on SLO burn rate and user-facing symptoms, and route low-priority signals to dashboards and tickets instead of pages.
- **Runbooks nobody has read.** Review them in game days so they work under pressure.
:::

:::exam-lens Turn operational incidents into durable reliability improvements
- Use Cloud Monitoring, Logging, Trace, Profiler and Error Reporting to diagnose issues.
- Apply the golden signals and change correlation in troubleshooting.
- Define incident response roles and mitigate-first practice.
- Run blameless postmortems with root cause analysis and tracked actions.

Key takeaways:

- Investigate from symptom to scope to change to cause.
- Observability tools and Gemini Cloud Assist speed up diagnosis; confirm with data.
- Mitigate first to protect users, then find the root cause.
- Blameless postmortems produce owned actions that prevent recurrence.
- Practice with game days and track detection and mitigation times.
- Design for troubleshooting: correlation IDs, structured logs, health endpoints, version labels on metrics and runbooks for the top alerts.
- Alert on symptoms users feel, not on every metric.
:::
