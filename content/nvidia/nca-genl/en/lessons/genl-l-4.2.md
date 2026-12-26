---
id: genl-l-4.2
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-4.2]
lang: en
title: "Monitoring data collection, experiments, and software processes"
summary: "Collection volume and schema, experiment progress, and service levels are different health pictures. Thresholds derive from recorded baselines and fire on sustained deviation, not single minutes. Staleness signals catch silent jobs that produce no errors to alert on. Runbooks define safe actions and escalation triggers before incidents happen. Review alerts and costs regularly, and monitor the monitoring path itself."
origin: ai-draft
sources:
  - url: https://docs.nvidia.com/nim/large-language-models/latest/
    title: "NVIDIA NIM for Large Language Models (NVIDIA)"
    checked: 2026-12-10
    expect: ["large language models", "inference microservice"]
  - url: https://docs.python.org/3/library/index.html
    title: "Python Standard Library (Python.org)"
    checked: 2026-12-10
    expect: ["python standard library"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
At 07:40 the morning report shows support tickets down by half, but nobody celebrated because the data collection job silently dropped a field overnight. In the same week a fine-tuning run sat at zero utilisation for six hours and a chatbot breach of its latency target went unnoticed until users complained. The senior engineer hands you the monitoring notes and asks what should have alerted, what a runbook would say, and who acts at each threshold.
:::

## What you need to know

### Three processes, three health pictures

Data collection, experiments, and live services fail in different ways, so each needs its own health picture. A collection pipeline is healthy when expected volume arrives on schedule, records match the agreed schema, values fall in plausible ranges, and downstream indexing consumes what was collected. An experiment is healthy when the job is running, checkpoints advance, evaluation scores move as planned, and accelerator utilisation shows compute being spent rather than idle. A live service is healthy when latency percentiles, error rates, queue times, and cost per request stay inside the levels users were promised. Monitoring one picture and assuming the others is the classic blind spot: a perfect dashboard for the chatbot says nothing about a stalled training job. Name the owner of each picture on the team rota. Unowned monitoring is monitoring that nobody reads, and unread alerts are decoration.

### Baselines, thresholds, and staleness checks

Useful thresholds come from baselines, not from round numbers invented during an incident. Record normal volume by hour and weekday for collection jobs, normal loss and evaluation ranges for experiments, and normal latency distributions for services. Alert on sustained deviation from baseline, such as volume falling below the expected band for several intervals, rather than on a single odd minute. Add staleness checks that many teams forget: time since the last successful collection run, time since the last checkpoint, and age of the newest indexed document. Staleness catches the failures that produce no errors at all, because a silent job emits nothing to alert on. Set two levels where stakes justify it, a warning that invites inspection and a critical level that pages a person. Every threshold needs a written reason, so the next engineer can tell a deliberate tripwire from an inherited accident.

### Runbooks and escalation

An alert without a runbook creates a crowd of people watching a graph. Each monitored process needs a short runbook: what the signal means, which logs and dashboards to open first, which safe actions an associate may take, and which decisions belong to the senior engineer. Safe actions might include restarting a stuck collection job with the same configuration, pausing a diverged training run at its checkpoint, or shedding optional traffic when a service saturates. Unsafe improvisations, such as editing production limits or restarting everything at once, destroy the evidence needed to understand the fault. Escalation rules state the trigger, the person or rota paged, and the information to attach: timeline, configuration, recent changes, and the exact graphs. Record every incident with its detection time and its fix. Teams that log incidents get quieter over time. Teams that rely on memory repeat the same night twice.

### Reviews, costs, and quiet failure modes

Monitoring itself needs review, because systems change and yesterday's thresholds decay. Hold a short periodic review of alerts fired, alerts that should have fired, and dashboards nobody opens. Retire noisy alerts that train people to ignore the channel, and add checks for failure modes found in incidents. Watch cost signals alongside health signals: GPU hours burned by stalled jobs, token spend per thousand requests, and storage growth from logs and checkpoints. A process can be healthy and still wasteful, which is a fault of a different kind. Also monitor the monitors where practical, with heartbeat records from each job, so a dead monitoring path is visible instead of silent. The associate habit this objective builds is disciplined attention: baseline, threshold, runbook, escalation, and review, applied to data jobs, experiments, and services alike.

### Alert ownership prevents silent decay

Monitoring decays quietly unless someone owns the alert list itself. Keep a rota naming who responds to each process at each severity, and review response times after incidents without turning the review into blame. Track which alerts fired, which led to action, and which were acknowledged and forgotten. An alert that never leads to action is either noise to retire or a risk nobody owns, and both findings deserve a decision. Test the escalation path periodically with a deliberate low risk signal, because pager rotations, changed phone numbers, and stale runbook links fail exactly when needed. Revisit thresholds after every significant change to load, data volume, or model behaviour, since baselines drift as systems succeed. Record incidents in a shared log with detection time, first action, root cause, and the monitoring change it inspired. Over a quarter, that log becomes the team memory of failure. Teams without it pay tuition repeatedly for the same lessons.

## How it works in practice

Reconstruct the incident week with monitoring in place. First, give the collection job a baseline: expected records by hour, schema checks at ingest, and a staleness alert if no successful run lands by the agreed time. The dropped field becomes a schema failure at ingest, and the missing volume becomes a same morning alert instead of a puzzling report. Second, give the fine-tuning job a heartbeat: checkpoint age and utilisation checked every interval, with a runbook action to inspect logs and pause at the last good checkpoint. Third, give the chatbot service percentile alerts on time to first token and error rate, so the latency breach pages a person before users form a queue of complaints. Fourth, write one page per runbook with safe actions, escalation triggers, and the evidence to attach. Fifth, review the alert list weekly for noise and gaps. Nothing in this plan requires new science. It requires baselines written down, thresholds agreed in advance, and owners named before the next quiet failure.

```python
# Illustrative alert evaluation against agreed baselines
metrics = {
    'records_collected': 4120,
    'expected_records_min': 9000,
    'checkpoint_age_minutes': 12,
    'checkpoint_max_age_minutes': 45,
    'error_rate': 0.004,
    'error_rate_max': 0.020,
}
volume_ok = metrics['records_collected'] >= metrics['expected_records_min']
stale_ok = metrics['checkpoint_age_minutes'] <= metrics['checkpoint_max_age_minutes']
errors_ok = metrics['error_rate'] <= metrics['error_rate_max']
print('volume ok:', volume_ok)
print('checkpoint fresh:', stale_ok)
print('errors ok:', errors_ok)
if not (volume_ok and stale_ok and errors_ok):
    print('action: open the runbook for the failed check and attach the timeline')
```

### Comparison

| Process | Core signals | First response in the runbook |
| --- | --- | --- |
| Data collection | Volume versus baseline, schema validity, freshness, indexing lag | Inspect the job log, confirm the source change history, rerun only with the recorded configuration |
| Experiments | Checkpoint age, loss and evaluation movement, utilisation, throughput | Check the latest checkpoint and logs, apply the pause rule if divergence thresholds are met |
| Live service | Latency percentiles, error rate, queue time, cost per request | Confirm replica health, check recent changes, escalate at the severity threshold |
| Monitoring itself | Heartbeat age per job, alert volume, dashboard use | Restore the alert path first, then re-read the silent interval as unmonitored time |

:::warning Common pitfalls
- Monitoring only the live service: Collection and experiment failures stay invisible until their damage reaches users. Each process needs its own health picture and owner.
- Alerts on single odd minutes: One strange minute pages people for noise. Alert on sustained deviation from a recorded baseline.
- No staleness checks: Silent jobs emit no errors. Time since last success is often the most important signal of all.
- Runbooks that authorise improvisation: Panicked changes destroy evidence. Runbooks list safe actions and escalation triggers, not creative repairs.
- Keeping every alert forever: Noisy alerts train teams to ignore the channel. Review and retire alerts that never lead to action.
:::

:::exam-lens Exam focus
- Separate the health pictures for data collection, experiments, and live services, with an owner for each.
- Explain baselines, sustained deviation thresholds, two level alerting, and staleness checks.
- State runbook contents: signal meaning, first logs, safe associate actions, senior decisions, evidence to attach.
- Include monitoring costs, heartbeat checks for the monitoring path itself, and periodic alert reviews.
:::

### Distinguish a quiet pipeline from a broken dashboard

At 09:00 the collection dashboard shows no new records, while the experiment tracker reports no errors and the inference service remains within its latency target. One explanation is a healthy but quiet source. Another is a stalled collection job whose failure never reached the dashboard. A third is a monitoring export problem. Treat these as separate hypotheses. Check the source watermark and expected schedule, inspect the job's last successful completion and output count, and compare the raw operational record with the monitoring view. If the source itself has no new events and its owner confirms a planned quiet period, zero volume may be normal. If the source has new events but the job watermark is old, collection is stalled. If the job output is current but the dashboard is stale, investigate telemetry delivery.

This case shows why one green status cannot represent three different processes. Data collection needs volume, schema, freshness, and rejection measures. Experiments need run state, progress, artifact location, and resource use. Serving needs availability, latency, error rates, and capacity. A shared dashboard can summarize these views, but it should preserve their separate definitions and owners. Otherwise, a healthy serving endpoint can hide stale training data, and an experiment that has stopped making progress can look quiet rather than failed.

Build thresholds from observed baselines across normal operating cycles. Record the measurement window, expected range, and duration required before an alert fires. A single short dip may reflect normal batching or a transient dependency. A sustained deviation, missed scheduled completion, or unexpected schema change deserves attention. Staleness checks are particularly useful because a process can exit successfully while producing no useful output. Compare the latest event time, row count, or artifact timestamp with the source schedule, and alert when the age exceeds the agreed service expectation.

Before an alert is enabled, name the responder and document the first safe checks. A collection runbook might verify source availability, credentials through approved administration, job status, and output location. It should define when to pause downstream use, when to rerun an idempotent job, and when to escalate to the source owner. Do not prescribe retries without considering duplicate records or partial writes. For experiment monitoring, preserve the run identifier and artifact version so an owner can distinguish a slow run from a lost run. For inference, state the customer impact threshold that triggers incident handling.

Finally, monitor the monitoring path. A test event can verify that collection, alert evaluation, notification delivery, and acknowledgement all work. Track missing telemetry and notification failures as service issues with owners. Review alert volume and false alarms with responders. If an alert is routinely ignored, either its threshold is poor or its action is unclear. Adjust it using incident evidence, then document the change. Monitoring is dependable only when the signal, delivery route, and response procedure are all checked.

:::predict The daily collection dashboard shows zero new records, but the upstream source has a current watermark and the scheduled job log reports a successful run with 640 output rows. The dashboard timestamp is 90 minutes old. Which component should you investigate first, and what evidence supports that choice?
Investigate telemetry delivery and dashboard ingestion first. The source watermark and successful job output show collection completed and produced records, while the old dashboard timestamp indicates the monitoring view did not receive or display current data. Compare the job's output count and completion time with the raw telemetry event and dashboard refresh logs. Keep the experiment and inference service status separate until those checks establish whether they share the same monitoring path.
:::

```oca-lab
{
  "id": "nca-genl-4-2-dashboard-staleness-branch",
  "type": "branch",
  "title": "Triage a stale collection dashboard",
  "start": "signal",
  "nodes": {
    "signal": {
      "prompt": "The source watermark is current, the job reports 640 output rows, and the dashboard timestamp is 90 minutes old. What is the best first check?",
      "choices": [
        {"label": "Compare the job completion event with telemetry delivery and dashboard refresh records.", "verdict": "best", "outcome": "The monitoring path is isolated for review", "explain": "The source and job evidence indicate successful collection. The old dashboard timestamp points toward telemetry transport or dashboard ingestion. Compare timestamps and counts across those boundaries before rerunning collection.", "next": "confirm"},
        {"label": "Rerun the collection job immediately and assume the dashboard will catch up.", "verdict": "avoid", "outcome": "A duplicate run may obscure the monitoring defect", "explain": "The job already reports 640 rows and a current completion. A rerun can create duplicate work while leaving the stale telemetry path unexplained. Check the monitoring records first."}
      ]
    },
    "confirm": {
      "prompt": "The raw completion event exists, but the dashboard consumer has no event after 07:30. What should the operator do next?",
      "choices": [
        {"label": "Inspect the approved telemetry consumer status and route the missing event to its monitoring owner with timestamps and job identifier.", "verdict": "best", "outcome": "The failure is assigned with useful evidence", "explain": "The event exists before the dashboard boundary and is absent after it. The consumer path is now the leading fault domain, and the event time plus run identifier lets its owner investigate a bounded failure."},
        {"label": "Change the collection threshold so the dashboard treats zero as healthy.", "verdict": "avoid", "outcome": "A symptom is hidden without restoring visibility", "explain": "The missing event remains missing. Altering a threshold could suppress future alerts and would not restore the monitoring data or prove collection health."}
      ]
    }
  }
}
```

## Summary

- Collection volume and schema, experiment progress, and service levels are different health pictures.
- Thresholds derive from recorded baselines and fire on sustained deviation, not single minutes.
- Staleness signals catch silent jobs that produce no errors to alert on.
- Runbooks define safe actions and escalation triggers before incidents happen.
- Review alerts and costs regularly, and monitor the monitoring path itself.
