---
id: genl-l-4.2
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-4.2]
lang: en
title: "Monitoring data collection, experiments, and software processes"
summary: "['Collection volume and schema, experiment progress, and service levels are different health pictures.', 'Thresholds derive from recorded baselines and fire on sustained deviation, not single minutes.', 'Staleness signals catch silent jobs that produce no errors to alert on.', 'Runbooks define safe actions and escalation triggers before incidents happen.', 'Review alerts and costs regularly, and monitor the monitoring path itself.']"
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
## Scenario

At 07:40 the morning report shows support tickets down by half, but nobody celebrated because the data collection job silently dropped a field overnight. In the same week a fine-tuning run sat at zero utilisation for six hours and a chatbot breach of its latency target went unnoticed until users complained. The senior engineer hands you the monitoring notes and asks what should have alerted, what a runbook would say, and who acts at each threshold.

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

## Common pitfalls

- Monitoring only the live service: Collection and experiment failures stay invisible until their damage reaches users. Each process needs its own health picture and owner.
- Alerts on single odd minutes: One strange minute pages people for noise. Alert on sustained deviation from a recorded baseline.
- No staleness checks: Silent jobs emit no errors. Time since last success is often the most important signal of all.
- Runbooks that authorise improvisation: Panicked changes destroy evidence. Runbooks list safe actions and escalation triggers, not creative repairs.
- Keeping every alert forever: Noisy alerts train teams to ignore the channel. Review and retire alerts that never lead to action.

## Exam focus

- Separate the health pictures for data collection, experiments, and live services, with an owner for each.
- Explain baselines, sustained deviation thresholds, two level alerting, and staleness checks.
- State runbook contents: signal meaning, first logs, safe associate actions, senior decisions, evidence to attach.
- Include monitoring costs, heartbeat checks for the monitoring path itself, and periodic alert reviews.

## Summary

- Collection volume and schema, experiment progress, and service levels are different health pictures.
- Thresholds derive from recorded baselines and fire on sustained deviation, not single minutes.
- Staleness signals catch silent jobs that produce no errors to alert on.
- Runbooks define safe actions and escalation triggers before incidents happen.
- Review alerts and costs regularly, and monitor the monitoring path itself.
