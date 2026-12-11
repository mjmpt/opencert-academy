---
id: dbx-l-6.2
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-6.2]
lang: en
title: "Selecting key metrics to monitor for a specific LLM deployment scenario"
summary: "['Monitoring metrics match deployment promises and decisions.', 'Sampled production quality uses evaluation scorers on live traces.', 'Tail latency and batch completion metrics protect scenario specific promises.', 'Cost is tracked in the unit each workload is consumed by.', 'Drift signals trigger evaluation cycles through named owners.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/production-monitoring
    title: "Set up production monitoring (Databricks docs)"
    checked: 2026-12-10
    expect: ["production monitoring"]
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
    title: "Evaluate and improve agents with MLflow (Databricks docs)"
    checked: 2026-12-10
    expect: ["scorers", "Evaluation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Three deployments share one dashboard template by habit. A public chat assistant, an overnight batch classifier, and an internal coding helper each report the same averaged satisfaction widget, while latency incidents, batch failures, and cost spikes go unseen. The engineer must select key monitoring metrics per deployment scenario, matched to the decisions each service must support.

## What you need to know

### Metrics follow the decision each deployment supports

A monitoring metric earns collection when a named decision depends on it: page on latency breach, hold a prompt promotion on quality drop, reschedule a batch job on failure rate, or alert finance on token spend. Deployment scenarios differ in those decisions, so metric sets differ. Public chat prioritises interactive latency, sampled answer quality, refusal correctness, and per request cost. Batch classification prioritises job completion, row failure rate, label distribution drift, and cost per thousand rows. Internal coding help prioritises acceptance and latency inside the editor workflow. Copying one template across scenarios guarantees blind spots, which the scenario dashboard demonstrates. Exam stems name the deployment shape and expect its metric set, not a generic list.

### Quality metrics in production are sampled scorer judgements

Production monitoring cannot label every answer by hand, so sampled traces receive scorer evaluations on a schedule the team can afford. Sampling design states which traffic slices get scored, which scorers run, and what threshold triggers investigation. Unsampled slices carry known blind spots the team accepts explicitly. The same scorers from evaluation keep production numbers comparable with release numbers, per domain three. A stem describing a service that monitors only token volume has chosen cost visibility over quality visibility, which may be right for a stable batch job and wrong for a public assistant. Match sampling intent to scenario risk.

### Operational metrics protect the service promise

Latency percentiles, error rates, timeout rates, queue or capacity saturation, and endpoint availability measure whether the service keeps its responsiveness promise. Averages hide tail pain, so percentile thinking from domain three carries into monitoring choices. Batch scenarios replace interactive percentiles with completion windows, throughput, and deadline misses. Cost metrics join operational metrics per endpoint and workload class, so spikes route to the team that can act. Exam options often offer a single average satisfaction number for a latency sensitive service. That number cannot trigger the operational decisions the scenario needs, and spotting the mismatch is the assessed skill.

### Drift signals connect monitoring back to evaluation

Input distribution drift, retrieval miss patterns, and scorer trend breaks tell the team the world changed around a shipped version. Those signals trigger evaluation cycles with fresh labelled samples harvested from production traces. Monitoring without a route back into evaluation becomes a dashboard graveyard. State the trigger thresholds and the owner who converts a drift signal into an evaluation task. Cost drift joins the same loop when traffic mix changes. The exam expects this closed loop: scenario matched metrics, sampled quality with shared scorers, operational promises measured at percentiles, and drift routed into the next evaluation set.

## How it works in practice

The example builds metric sets per scenario as data. Each set names the metric family that protects that deployment promise, replacing the shared template from the scenario.

```python
SCENARIO_METRICS = {
    'public chat': ['p95 latency', 'sampled quality', 'refusal checks', 'cost per request'],
    'batch classification': ['completion window', 'row failures', 'label drift', 'cost per thousand rows'],
    'internal coding helper': ['editor latency', 'acceptance rate', 'error rate', 'cost per session'],
}
```

Compare the rows against the shared template failure. The public chat row can page on tail latency and quality scorer drops. The batch row can page on deadline misses and failure rows before morning review discovers empty output. The coding row measures acceptance inside the editor, which a satisfaction widget never sees. Each row also names its cost unit, because cost decisions are made per request, per thousand rows, or per session depending on how the service is consumed. When an exam stem describes a deployment, sketch its row before reading options. Options offering another scenarios metrics, or one blended average, fail the scenario match this objective tests. Keep evaluation and monitoring connected by using the same scorers and the same trace shape in both phases. Then a production quality drop can be compared directly with the offline result that justified release, and a scorer change does not create two different definitions of good. When a stem contrasts a pre-release experiment with live traffic analysis, that continuity is usually the intended distinction, and the wrong options swap the two phases. Monitoring reviews should start from decisions taken, not graphs admired. For each alert that fired, record whether it led to a rollback, an investigation, a dataset addition, or no action, and why. Signals that never change a decision are candidates for removal or threshold tuning, because they consume attention that real breaks need. Signals that repeatedly fire without owners are staffing findings, not tooling findings. This decision centred review keeps dashboards honest as traffic and features evolve. It also creates the trend history that lets a team defend alert budgets. In short, audit the monitoring system with the same rigour it applies to the monitored service. Alert thresholds need ownership exercises before real incidents. Run a tabletop drill where a sampled quality trend breaks, a latency percentile breaches, and a cost spike appears in the same week, and walk each signal to its owner and playbook. Drills expose thresholds nobody watches, playbooks naming departed staff, and metrics with no decision attached. Fix those gaps while they are hypothetical. Exam stems sometimes present monitoring artefacts that exist on paper while nobody responds in practice. The assessed habit pairs every metric with a decision, an owner, and a rehearsed response, which is what turns scenario matched metric selection into operational value.

### Comparison

| Deployment scenario | Promise to protect | Key metric family |
| --- | --- | --- |
| Public interactive chat | Responsive, grounded, safe answers | Tail latency, sampled quality, refusal and safety rates, cost per request |
| Overnight batch scoring | Complete, correct files by morning | Window completion, row failures, label drift, cost per batch |
| Internal developer tooling | Fast help inside the editing flow | Editor latency, acceptance, errors, cost per session |
| Executive reporting assistant | Trusted figures on schedule | Data freshness, figure checks, latency, audience cost |

Metric sets are scenario specific because the promises and decisions differ per deployment.

## Common pitfalls

- Copying one dashboard template across deployments with different promises.
- Reporting average latency that hides tail pain for interactive users.
- Monitoring token volume while never sampling answer quality in production.
- Ignoring batch completion and failure metrics until morning review finds gaps.
- Collecting drift signals with no owner or route back into evaluation.

## Exam focus

- Derive monitoring metrics from the promise and decisions of each deployment scenario.
- Sample production traces with the same scorers used in evaluation.
- Measure operational promises at percentiles and per workload cost units.
- Route drift and quality breaks into evaluation tasks with named owners.

## Summary

- Monitoring metrics match deployment promises and decisions.
- Sampled production quality uses evaluation scorers on live traces.
- Tail latency and batch completion metrics protect scenario specific promises.
- Cost is tracked in the unit each workload is consumed by.
- Drift signals trigger evaluation cycles through named owners.
