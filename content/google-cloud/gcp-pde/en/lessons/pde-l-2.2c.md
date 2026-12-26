---
id: pde-l-2.2c
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-2.2]
lang: en
title: "Building orchestration: Composer DAGs, sensors and idempotent tasks"
summary: "DAG edges state the true dependency structure of the flow. Sensors convert variable arrival times into safe start conditions. Idempotency per logical date makes retries and backfills safe. Retry policy should match transient versus permanent failures. The orchestrator moves references, storage systems move data."
origin: ai-draft
sources:
  - url: https://cloud.google.com/composer/docs/composer-3/composer-overview
    title: "Cloud Composer overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Composer"]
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
A finance data platform runs forty dependent jobs: extracts, warehouse loads, reconciliation checks, and dashboard refreshes. The old script chain breaks whenever one step finishes early or a file lands late, operators restart whole chains by hand, and rerunning Tuesday accidentally reprocesses Monday. The engineer must rebuild the flow as orchestrated DAGs in Cloud Composer, with sensors that wait for real inputs, retries sized per task, and backfill support that can repair one day without touching history around it.
:::

## What you need to know

### DAGs encode dependencies honestly

An orchestration DAG is a directed acyclic graph of tasks where edges mean must finish first. Extract before load, load before reconcile, reconcile before publish: the graph states the real dependency structure of the finance flow. Airflow, managed by Cloud Composer, schedules DAG runs with a logical date, triggers tasks as dependencies clear, and records state per task instance. The logical date is the business date the run describes, which may differ from wall clock execution time during backfills. Designing the graph honestly matters more than drawing it prettily. Tasks that merely run in sequence by habit create false dependencies that slow the whole chain, while missing edges create race conditions where a check reads a half loaded table. Exam stems about jobs reading incomplete data point at a missing dependency edge or a sensor that should have waited for input readiness.

### Sensors wait for inputs, not clocks

A fixed schedule assumes inputs arrive by the hour. Real suppliers land files at variable times, so a sensor task polls readiness conditions such as a file existing in a bucket, a table partition appearing, or a transfer completing. The schedule then starts the chain early when the clock fires and the sensor blocks until the input is genuine. Polling intervals and sensor timeouts are design values: frequent polling costs API calls, while a timeout shorter than a late supplier guarantees failures that retries must absorb. Poking sensors check on interval, while reschedule mode frees the worker between checks and suits long waits. The exam contrast is clock based hope versus condition based waiting. When the stem says files sometimes arrive late, choose the sensor. When it says the downstream must never start before the file lands, the sensor is mandatory, not decorative.

### Idempotent tasks make retries safe

Orchestrators retry tasks by design, and backfills rerun them deliberately. Both are safe only when each task is idempotent for its logical date: loading Tuesday data twice leaves Tuesday unchanged, sending a notification twice is prevented or accepted by design, and creating a table uses a write disposition that matches the intent. Idempotency lives in the task code and its sink choices, not in the scheduler. Overwrite or merge by business date partition is the warehouse pattern. Appending without a key is the classic duplicate generator. Task timeouts, retry counts, and exponential backoff per task reflect failure economics: a flaky external API earns retries, a deterministic SQL error earns a fast failure and an alert. Exam options that raise retry counts for every task indiscriminately miss this distinction. Match retry policy to transient versus permanent failure shape.

### Backfills and XCom discipline

Backfill in an orchestrator reruns DAG instances for past logical dates. With idempotent tasks and date parameterized inputs, repairing a week becomes selecting those dates. Parameter passing between tasks needs care. Airflow XComs suit small control values such as a file path or a row count, not bulk data, because values pass through the metadata store and large payloads bloat it. Bulk data belongs in buckets and tables, with XComs carrying references. Dynamic task mapping suits per file or per store fan out without writing hundreds of static tasks. The exam checks restraint here: options that pass whole datasets through XComs, or copy production data into task state, fail on scale and safety. Keep control flow in the orchestrator and data in the storage systems built for it.

### DAG failure shapes and alert routing

Orchestrated fleets fail in patterned ways that standards should anticipate. Sensor timeouts indicate supplier lateness and route to supplier operations rather than warehouse engineers. Task retries exhausted on transient API errors route to platform owners with the external dependency named. Logic failures with deterministic SQL errors route to pipeline authors with the failing query attached. Alert routing encodes these paths so the first responder receives the right context. Backfill storms deserve their own guardrail, because repairing a month of dates can starve the nightly chain unless concurrency and quotas are bounded. Airflow pools and priority weights give operators throttle controls for exactly this contention. Exam stems that show everyone paged for every failure test routing discipline as much as detection. Classification by failure shape, owner routing with runbook links, and backfill concurrency limits turn forty DAGs into one manageable fleet.

## How it works in practice

The finance DAG waits for the supplier file with a sensor, loads the day slice with an overwrite task, reconciles counts, and publishes only after the check passes. The Python sketch below defines that skeleton with one task per stage and retries tuned per task.

```python
from airflow import DAG
from airflow.providers.google.cloud.sensors.gcs import GCSObjectExistenceSensor
from airflow.operators.bash import BashOperator
from airflow.utils.dates import days_ago
from datetime import timedelta

default_args = {"retries": 2, "retry_delay": timedelta(minutes=10)}

with DAG("finance_daily", start_date=days_ago(1), schedule="0 2 * * *", default_args=default_args) as dag:
    wait_for_file = GCSObjectExistenceSensor(bucket="supplier-landing-01", object="orders/{{ ds }}/orders.csv")
    load_day = BashOperator(task_id="load_orders", bash_command="load_orders.sh {{ ds }}")
    wait_for_file >> load_day
```

The sensor releases the load only when the real supplier object exists for the logical date, so a late file delays the diagnosis instead of corrupting the load. The load script overwrites the matching date partition, which makes both the automatic retry and a manual backfill safe for the same day. Reconciliation and publish tasks hang off the same edge pattern in the full DAG, with the publish task blocked until counts agree. Operators now restart one task for one date instead of rerunning a fragile script chain.

Classifying the last month of finance DAG failures, the team finds sensor timeouts, transient API errors, and two logic faults dominating. Routing rules send timeouts to supplier operations with landing evidence attached, transient errors to platform on call, and logic faults to authors with query text. A backfill concurrency limit of two dates prevents repairs from delaying nightly closes. Pages drop by seventy percent while genuine deadline risks still arrive with context attached, which restores operator trust in the channel.

### Comparison

| Orchestration element | Job it does | Failure without it |
| --- | --- | --- |
| Dependency edges | Order tasks by real need | Checks read half loaded tables |
| Sensor | Wait for genuine input readiness | Clock starts work before files land |
| Per task retries | Absorb transient failures only | Permanent errors loop pointlessly |
| Idempotent tasks | Make retries and backfills safe | Duplicate loads after every restart |

If a rerun changes the result, the task was not idempotent. The scheduler cannot fix that from outside.

```oca-lab
{
  "id": "pde-pde-dag-object-readiness",
  "type": "branch",
  "title": "Repair the late object dependency",
  "prompt": "A dated Cloud Storage object arrives eleven minutes after the scheduled publish task starts; manual rerun reads the correct object.",
  "start": "diagnose",
  "nodes": {
    "diagnose": {
      "prompt": "A dated Cloud Storage object arrives eleven minutes after the scheduled publish task starts; manual rerun reads the correct object.",
      "choices": [
        {
          "label": "Add an expected-object readiness sensor and make publish depend on it, with a bounded timeout and alert.",
          "verdict": "best",
          "outcome": "Controlled repair selected",
          "explain": "The timestamps prove the task raced the input. Waiting for the named object expresses the real dependency and gives operations a visible timeout.",
          "next": "repair"
        },
        {
          "label": "Increase every task retry count and leave the schedule unchanged.",
          "verdict": "avoid",
          "outcome": "Evidence remains unresolved",
          "explain": "Retries can repeatedly read the stale object because readiness is not modeled. More attempts do not encode which dated input is required."
        }
      ]
    },
    "repair": {
      "prompt": "The sensor sees the expected object, but replaying the DAG duplicates a published date in the reporting table. What additional property is needed?",
      "choices": [
        {
          "label": "Disable retries so the workflow cannot run twice.",
          "verdict": "avoid",
          "outcome": "Release evidence is insufficient",
          "explain": "Disabling retries harms recovery and does not prevent an operator rerun. Idempotent writes make both automated and manual recovery safe."
        },
        {
          "label": "Make publish idempotent by replacing or merging the dated output using a stable key, then reconcile the run identifier.",
          "verdict": "best",
          "outcome": "Verification protects release",
          "explain": "Readiness fixed the race, while stable date-scoped writes address duplicate side effects on replay."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Scheduling by clock when supplier files arrive at variable times.
- Appending day slices without keys so retries duplicate data.
- Passing bulk datasets through XComs instead of storage references.
- Retrying deterministic SQL errors instead of failing fast with alerts.
- Backfilling by editing tasks rather than selecting logical dates.
:::

:::exam-lens Exam focus
- Model real dependencies as DAG edges and logical dates.
- Use sensors for input readiness instead of fixed clock assumptions.
- Make every task idempotent per logical date before enabling retries.
- Keep bulk data in storage, control values in the orchestrator.
:::

:::predict The orchestration log shows a downstream publish task began at 06:00, but the upstream object arrived at 06:11 and the task read yesterday’s object; manual rerun succeeded. What should the DAG wait on?
Make the downstream task depend on a sensor or explicit readiness check for the expected dated object, then keep the publish task idempotent. The timestamps show a dependency race, not a transient compute shortage or a reason to add an arbitrary longer sleep.
:::

## Summary

- DAG edges state the true dependency structure of the flow.
- Sensors convert variable arrival times into safe start conditions.
- Idempotency per logical date makes retries and backfills safe.
- Retry policy should match transient versus permanent failures.
- The orchestrator moves references, storage systems move data.
