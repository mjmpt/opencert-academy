---
id: dbde-l-029
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-opt-5
lang: en
title: Trace compute startup, library, and memory failures
summary: Trace compute startup, library, and memory failures.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/compute/troubleshooting
  title: Troubleshoot compute issues
  checked: '2026-12-13'
  expect:
  - topics in this article relate to compute start-up issues
  - library installation errors
  - network configuration must allow compute node instances
- url: https://docs.databricks.com/aws/en/optimizations/spark-ui-guide/spark-memory-issues
  title: Spark memory issues
  checked: '2026-12-13'
  expect:
  - When executors run out of memory
  - doubling the memory per core
  - Too few shuffle partitions
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A financial services team reports that its overnight reconciliation job has failed three times. On Monday, the cluster remained in a starting state; on Tuesday, a newly added Python package failed to install; on Wednesday, executors disappeared during a wide aggregation. The operations lead needs the data engineer to separate a provisioning problem from an environment problem and an execution-time memory problem before changing compute or retrying production work.
:::

## What you need to know

### Separate startup from workload failure

A cluster that does not start has not yet reached the point where application task metrics can explain the failure. Start with the compute event log, cluster status, and startup error details. Compute startup can fail because of cloud capacity, network reachability, instance configuration, or environment setup. Databricks troubleshooting documentation groups startup issues separately from Spark application diagnosis. Preserve the exact error text, time, compute identifier, and affected configuration before editing anything. Repeatedly restarting can replace useful evidence and consume time without addressing the cause.

For a network-related startup issue, verify that compute nodes can reach required Databricks services and artifact endpoints through the configured network path. A successful browser session from an administrator laptop does not prove that worker nodes have the same route, DNS, firewall policy, or proxy behavior. If cloud capacity is the cause, changing application code or increasing Spark memory does not solve it. If the cluster starts but a job fails after tasks begin, move to the Spark UI and logs.

### Diagnose library installation failures

A failed package installation is an environment setup failure. Check the Libraries page or startup logs for the package, version, repository, and underlying error. Determine whether the package is available from the configured repository and whether network rules allow the nodes to contact that repository. Check compatibility with the chosen Databricks Runtime and other pinned packages. A package conflict often follows a dependency change, so compare the current lock or requirements file with the last successful deployment.

Do not respond by installing packages interactively on one long-running cluster and assuming a job cluster will inherit that state. Establish a repeatable, reviewed dependency specification and validate it on a nonproduction compute configuration first. If a single package has a narrow incompatibility, isolate the dependency change and test the job's actual import and execution path. The message “installation failed” is a symptom; the detailed installer output and the environment's network path are the evidence.

### Diagnose executor memory pressure

When executors run out of memory, Spark may remove them and retry their tasks. Repeated failures can slow a stage and eventually fail the job. A generic executor-lost message is not enough to conclude that memory is the cause. Check event logs for cloud instance loss or autoscaling, then examine failed tasks, executor logs, and driver warnings. The Spark UI exposes jobs, stages, tasks, and executor information; use the level that matches the symptom.

A controlled test with more memory per core can help confirm a memory hypothesis. Compare worker shapes while holding the relevant workload constant. If the larger memory ratio changes the failure behavior, memory pressure becomes more likely, but the test does not identify the underlying cause. Too few shuffle partitions, a large broadcast, a UDF that materializes a partition, a window without `PARTITION BY`, data skew, and streaming state can all increase memory demand. Correct the data or execution pattern when it is the cause; a larger node can mask the issue and raise cost.

Driver and executor memory are not interchangeable. The driver coordinates the application and can be stressed by collecting large results or managing many task results. Executors process partitions. A driver-side collection problem will not necessarily be fixed by changing worker size. Check which process failed and where the evidence appears before resizing.

| Symptom | First evidence | Likely investigation path |
|---|---|---|
| Compute stays in starting state | Compute event log and startup error | Network, cloud capacity, instance provisioning |
| Package install fails before task execution | Library details and installer output | Repository reachability, dependency versions, runtime compatibility |
| Executors vanish during a stage | Event log, failed tasks, executor logs | Memory, node loss, skew, shuffle or workload shape |
| Driver becomes unresponsive | Driver logs and Spark UI | Driver memory or CPU pressure, large results, long garbage collection |

## How it works in practice

The engineer records the three run IDs and inspects each separately. For Monday, the event log shows the cluster failed during node acquisition, before the reconciliation task launched. The infrastructure team checks the capacity and network status for the affected time window. The engineer does not alter the job's shuffle settings because those settings cannot repair node provisioning.

For Tuesday, the Libraries tab identifies the new package version and shows an installation error. The engineer compares the dependency file with the prior deployment, checks the package repository's availability from the compute network, and tests a pinned compatible version on a staging job cluster. Only after a successful install and import does the team promote the dependency change.

For Wednesday, the Spark UI points to repeated task failures in a shuffle stage. The engineer checks the compute event log to rule out node reclamation, then inspects failed task details and executor logs. A skewed aggregation key and large partitions point toward an uneven workload. The team tests a more appropriate partition strategy and checks whether a broadcast hint is forcing an oversized relation into memory. A limited worker-shape comparison can validate whether memory capacity contributes.

The escalation record includes the relevant evidence and avoids storing credentials or customer rows:

```text
run_id: 2026-12-12T02:10Z
phase: executor task failure
stage: 14
failure: executor lost after repeated task retries
checks:
  event_log: no resize or instance-loss event
  failed_tasks: concentrated on one key range
  library_setup: succeeded
next_action: validate skew mitigation on a sampled nonproduction run
```

The team reruns a representative, approved sample, compares task distribution and memory metrics, and then schedules a controlled production retry. If evidence instead points to a driver problem, the team inspects driver logs and usage rather than scaling workers. Every change is tied to one diagnosed cause so that the next incident has a useful baseline.

:::predict Three job runs failed differently: Monday stopped during node acquisition before tasks launched; Tuesday's Libraries tab shows a package installation error; Wednesday started, then repeated shuffle-stage task failures with one key range concentrated. Which response should be applied to all three failures?
Do not apply one shared repair. Investigate Monday as compute provisioning, Tuesday as dependency or repository installation, and Wednesday as workload execution, using each run's event, library, task, and executor evidence. Test the suspected fix on an approved staging or sampled run. Keep each run ID and diagnosis distinct so a worker resize does not mask a package or skew issue.
:::

:::warning Common pitfalls
- **Treating every cluster error as an application error.** Establish whether compute reached a running state before examining Spark task behavior.
- **Blindly restarting failed compute.** Capture event logs and installer output before the evidence is replaced.
- **Increasing all node sizes immediately.** Confirm memory pressure and identify whether the driver or executors are affected.
- **Ignoring repository and network access for libraries.** Test from the compute network, not only from a developer workstation.
- **Reading only the final generic exception.** Drill into failed stages, tasks, and executor logs to find the original failure.
:::

:::exam-lens Exam focus
- Classify a failure by whether it occurs during startup, environment setup, or task execution.
- Match startup failures to event logs and infrastructure connectivity checks.
- Use library installation details to investigate package and repository problems.
- Correlate executor loss with failed tasks, logs, event events, and workload shape.
- Distinguish driver pressure from executor memory pressure before choosing a remediation.
:::

## Summary

- Startup, library setup, and Spark execution failures require different evidence.
- Capture event logs and detailed error output before retries change the record.
- Use Spark UI, driver logs, and executor logs at the level where the failure occurred.
- Memory tuning can test a hypothesis, but workload causes such as skew and oversized broadcasts still need investigation.
- Make a targeted change, validate it on a representative run, and document the result.
