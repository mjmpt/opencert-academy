---
id: pde-l-5.1
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-5.1]
lang: en
title: "Optimizing resources: rightsizing compute and scheduling work to off peak"
summary: "Rhythm analysis reveals where capacity is wasted. Bounded autoscaling absorbs variance inside a budget. Off peak scheduling moves deferrable work without harming decisions. Preemptible discounts require rerun tolerance and idempotency. Prove savings with worker hours and unchanged deadlines."
origin: ai-draft
sources:
  - url: https://cloud.google.com/dataproc/docs/concepts
    title: "Managed Service for Apache Spark concepts (Google Cloud)"
    checked: 2026-12-10
    expect: ["Apache Spark"]
  - url: https://cloud.google.com/scheduler/docs/overview
    title: "Cloud Scheduler overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Scheduler"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A data platform bill arrives with three mysteries: a Spark cluster that runs all weekend for a Monday report, Dataflow workers sitting idle between hourly micro batches, and a development environment sized like production. Finance asks for savings without risking the morning reports. The platform engineer must rightsize each workload to its rhythm, schedule deferrable batch work into off peak windows, and add autoscaling and preemptible capacity where interruption tolerance allows, then prove savings with before and after measures.
:::

## What you need to know

### Match capacity to rhythm

Compute optimisation starts with rhythm analysis. A cluster that exists all weekend for a Monday burst wastes the quiet days. Hourly micro batches need capacity for minutes, then release. Development environments need a fraction of production size because their peaks are human and forgiving. Profiling job duration, worker utilisation, and queue wait per workload reveals the shape worth paying for. Rightsizing then applies per rhythm: smaller shapes for development, autoscaling bounds for variable streaming, and scheduled scale down for batch clusters between runs. Exam stems embed rhythm clues such as weekend idle and Monday peaks. The answer that shapes capacity to the stated rhythm beats blanket cuts that endanger the peak the business actually needs.

### Autoscaling absorbs mode changes

Dataflow autoscaling adjusts worker counts to streaming load and batch data volume, while managed Spark clusters support autoscaling policies that add and remove workers within bounds. Autoscaling bounds are design values: minimum workers protect latency floors, maximum workers protect budgets. Without bounds, a runaway job can scale into a memorable invoice, and a backlog storm can starve neighbouring workloads sharing quotas. Monitoring scaling events beside input volume shows whether the bounds match reality. The exam pattern pairs variable load with autoscaling plus explicit bounds. Fixed oversized clusters for variable work fail the cost sentence. Unbounded autoscaling fails the budget sentence. Bounded autoscaling passes both.

### Off peak scheduling moves deferrable work

Not every job must run at peak. Historical backfills, model retraining over mature labels, report precomputation, and compaction can shift to off peak hours or low price windows without harming decisions. Cloud Scheduler and orchestrator schedules place these jobs by clock, while priority controls protect deadline work when windows collide. Time shifting also smooths quota pressure, letting month end peaks borrow capacity from quiet periods. The planning rule is deadline honesty: jobs feeding morning decisions keep their early slots, deferrable work moves. Exam stems mention idle nights and cramped peaks together for this reason. The option that shifts deferrable load off peak while protecting deadline jobs fits the optimisation objective. Uniform delays that risk the 07:00 report fail.

### Preemptible and spot capacity where tolerance exists

Preemptible capacity trades interruption for lower price, suited to batch jobs and tests that can checkpoint or simply rerun. Fault tolerant frameworks with retries and idempotent tasks absorb worker loss without correctness risk, which connects optimisation back to the reliability lessons. Production streaming with tight latency usually avoids preemptible workers or confines them to parts of the job where loss is tolerable. Development and backfill workloads are the natural first candidates. Exam language signals tolerance explicitly: can be rerun, checkpointed, or restarted without harm. Where the stem promises zero interruption tolerance, preemptible options are traps regardless of savings. Match the discount mechanism to the failure tolerance actually stated.

### Utilisation metrics that justify rightsizing

Rightsizing arguments persuade when utilisation evidence replaces opinions about waste. Worker hours by job, queue wait distributions, and autoscaling event logs show whether capacity idles, queues, or oscillates. A cluster with ninety percent idle weekend hours makes its own scheduling case. A streaming job whose workers saturate only during broadcasts justifies bounded autoscaling with data attached. Cost per business output, such as per thousand orders processed, connects engineering efficiency to finance language. Exam stems provide rhythm clues in prose, and the expected answer translates them into measured utilisation before changing shapes. Cutting blindly risks the peaks that matter, while measuring first targets idle spans precisely. Dashboards should trend utilisation beside deadlines, so savings claims survive the question whether service suffered. Optimisation then becomes an evidence habit reviewed monthly, not a one time trimming exercise preceding a budget meeting.

Savings claims need a counterfactual baseline that finance can audit. The platform records pre change worker hours, queue waits, and deadline adherence for a full business cycle, then reports post change deltas against comparable volumes rather than raw hours. A traffic increase that raises total hours while unit cost falls is success, and the report must make that visible instead of inviting a false scandal. Idle capacity charts annotated with schedule changes tell the story in one view. Exam scenarios reward optimisation measured per business output with deadlines intact. Blind hour reductions that coincide with volume drops prove nothing. Baseline first, change second, compare like with like third. Monthly optimisation reviews walk the same charts, retiring knobs that no longer pay and promoting successful patterns into templates. Evidence discipline turns rightsizing from a quarterly argument into a continuous, trusted practice.

## How it works in practice

The engineer imports a bounded Spark autoscaling policy for the batch platform and moves weekend compaction into Saturday early hours. The gcloud call below creates the policy from its versioned file so a runaway job cannot scale without limit.

```bash
gcloud dataproc autoscaling-policies import batch-policy \
  --project=data-prod-01 \
  --region=us-central1 \
  --source=autoscaling-policy.yaml
```

Weekend cluster hours collapse because the environment now scales down between Monday sized bursts, and the development cluster drops to a smaller shape on a schedule. Off peak compaction finishes before Monday load arrives, so deferring it costs no decision time. Savings reports compare worker hours before and after with morning report latencies unchanged, which satisfies finance without creating a new incident class. Optimisation succeeded by rhythm, bounds, and tolerance, never by hope.

Instrumenting utilisation across the platform, the engineer publishes worker hours and queue wait per pipeline with weekday shading. The weekend cluster shows a flat idle line that justifies scheduled shutdown, while the Monday burst justifies its preserved peak shape with the same chart. Finance accepts the savings plan because deadlines stay drawn on the same evidence. Next quarter optimisation starts from refreshed utilisation instead of starting arguments over.

### Comparison

| Workload rhythm | Capacity pattern | Guardrail |
| --- | --- | --- |
| Variable streaming load | Autoscaling within min and max bounds | Budget alarm on scale events |
| Weekend idle batch cluster | Scale down between runs | Scheduled start before peak |
| Deferrable backfill | Off peak schedule slot | Deadline work keeps priority |
| Rerunnable tests and backfills | Preemptible workers | Idempotent tasks with retries |

Never cut the peak the business depends on. Cut the idle around it, and bound the scaling that absorbs the peak.

:::predict The Spark cluster consumed 62 worker hours from Friday evening through Sunday, but its only required output is the Monday 06:30 report; weekday queue wait is under four minutes and the report met its deadline in 18 of 18 runs. What capacity change should the platform engineer test first?
Test scheduled shutdown for the idle weekend window with enough startup lead time to protect Monday 06:30. Weekend hours identify waste; weekday evidence does not support a blanket reduction. Compare worker hours and deadline adherence across equivalent weeks.
:::

```oca-lab
{
  "id": "pde51-weekend-rightsize",
  "type": "branch",
  "title": "Right-size the Monday report cluster",
  "prompt": "A Spark cluster used 62 worker hours on a quiet weekend. Its Monday report met 18 of 18 deadlines, and weekday queue wait stayed below four minutes.",
  "start": "window",
  "nodes": {
    "window": {
      "prompt": "The Monday startup begins at 06:10 and a test run needs 12 minutes. What evidence should approve a weekend schedule change?",
      "choices": [
        {
          "label": "Trial scheduled weekend shutdown with startup margin, readiness checks, and worker-hour comparison.",
          "verdict": "best",
          "outcome": "Cost falls while deadline evidence remains visible.",
          "explain": "Repeated starts must finish before 06:30. Compare equivalent weeks and retain rollback criteria.",
          "next": "finish"
        },
        {
          "label": "Cut every worker pool by half immediately.",
          "verdict": "avoid",
          "outcome": "The evidenced waste window is missed.",
          "explain": "Weekday capacity has no demonstrated slack. A broad cut risks queue delay without targeting weekend idle hours."
        }
      ]
    },
    "finish": {
      "prompt": "How should the team assess the first scheduled runs?",
      "choices": [
        {
          "label": "Compare worker hours and report completion over repeated runs, including slow starts.",
          "verdict": "best",
          "outcome": "Savings and deadline protection are both measured.",
          "explain": "One startup test leaves little margin. Repeated evidence is needed before calling the change stable."
        },
        {
          "label": "A single successful start proves future starts will be identical, so remove readiness monitoring.",
          "verdict": "avoid",
          "outcome": "Startup variance becomes invisible.",
          "explain": "Keep a publish readiness signal and review slower starts before removing safeguards."
        }
      ]
    }
  }
}
```


:::warning Common pitfalls
- Running production sized clusters in development all month.
- Autoscaling with no maximum bound on a runaway job.
- Shifting deadline reports into off peak slots they cannot miss.
- Using preemptible workers for zero tolerance streaming paths.
- Claiming savings without before and after worker hour measures.
:::

:::exam-lens Exam focus
- Profile rhythm first, then shape capacity to peaks and idle spans.
- Bound autoscaling with minimums for latency and maximums for budget.
- Move deferrable work off peak while protecting deadline jobs.
- Use preemptible capacity only where reruns are safe.
:::

## Summary

- Rhythm analysis reveals where capacity is wasted.
- Bounded autoscaling absorbs variance inside a budget.
- Off peak scheduling moves deferrable work without harming decisions.
- Preemptible discounts require rerun tolerance and idempotency.
- Prove savings with worker hours and unchanged deadlines.
