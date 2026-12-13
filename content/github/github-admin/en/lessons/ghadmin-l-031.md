---
id: ghadmin-l-031
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-4.5
lang: en
title: Diagnose Actions runner performance from evidence
summary: Compare workflow and runner evidence to isolate queue, job, and host delays.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/monitor-workflows/use-workflow-run-logs
  title: Using workflow run logs (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - view, search, and download the logs for each job
  - You can see the time it took for each step to run
- url: https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/monitor-and-troubleshoot
  title: Monitoring and troubleshooting self-hosted runners (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - The runner is connected to GitHub and is ready to execute jobs
  - Log files are kept in the _diag directory
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A regional software company reports that its release workflow now takes forty minutes, although the build usually finishes in twelve. Developers see jobs waiting and assume the compiler is slow. The Actions administrator must distinguish queue delay, workflow-step delay, and runner host trouble before changing capacity.

## What you need to know

### Separate waiting from execution

A workflow run is a set of jobs, and each job runs through steps on a runner. A long wall-clock duration does not by itself identify a slow runner. The job may wait for an available runner, spend time downloading dependencies, execute a slow build, or wait for another job through `needs`. Record timestamps for the run, job, and individual steps. Compare the same workflow on comparable commits and runner types. A performance claim becomes useful when it names the delayed phase and its evidence.

The run page summarizes whether work is queued, in progress, or complete. A completed run can be successful, failed, canceled, or neutral. For diagnosis, open the relevant job and inspect its step durations and log output. Setup and completion steps are included in the job logs too. On GitHub-hosted runners, setup information identifies the runner image and links to the preinstalled tool list. This helps distinguish a tool availability change from a source-code regression.

### Check runner state and host evidence

For a self-hosted runner, the settings page shows its name, labels, and status. Idle means connected and available. Active means executing work. Offline can mean the host is down, the runner application is stopped, or the application cannot communicate with GitHub. A runner that remains active after the job is complete deserves investigation. A fleet with many offline instances can leave jobs queued even when the configured capacity looks sufficient.

The runner application writes diagnostic logs under `_diag`. A new `Runner_` log is created when the application starts. Job-specific worker logs provide details about execution. Preserve logs from ephemeral runners outside the instance before it is discarded. Otherwise, an autoscaled host may disappear before an administrator can inspect evidence. Do not copy secret-bearing log fragments into a public issue or ticket. Share a restricted link to the relevant run or a sanitized excerpt.

### Match symptoms to likely layer

Use the symptom to pick the next observation. Queue time that grows while all matching runners show Active suggests capacity saturation or jobs held by concurrency rules. One slow checkout step suggests repository or network transfer, rather than a slow compiler. A runner that repeatedly disconnects points toward host service or network health. A sudden duration increase after an image change calls for checking installed tools and setup output. These are hypotheses; verify them against logs and controlled comparisons before scaling or editing workflows.

| Observation | Evidence to inspect | First administrative response |
|---|---|---|
| Job waits before its first step | Run timestamps, runner status, labels, concurrency | Check eligible capacity and job constraints |
| One step consumes most runtime | Expanded step log and duration | Inspect that command, inputs, and dependencies |
| Self-hosted runner is offline | Settings status and `_diag` logs | Check host and runner service connectivity |
| Failures follow a runner image change | Set up job details and tool inventory | Compare image tools with the workflow requirements |

### Use safe, repeatable diagnosis

Start with read-only evidence. Avoid changing runner labels, workflow concurrency, or host size until the cause is reasonably clear. A broad label change can route privileged jobs onto an unintended machine. A larger host will not fix a job blocked by an environment approval. A retry may confirm a transient failure, but repeated reruns can hide a deterministic defect and consume capacity. Capture the run URL, commit, job name, runner type, and relevant time window in the incident record.

Network checks should preserve transport security. GitHub documents a runner connectivity check using its configuration script and diagnostic output. A failed endpoint check is a reason to compare the host network path, proxy, DNS, and certificate store with the documented requirements. Disabling TLS certificate verification weakens privacy and integrity, so it is not an operational fix. If a certificate inspection device is present, install the organization-approved certificate chain correctly or resolve the interception policy with the network team.

## How it works in practice

The administrator compares a recent slow release with a known-good run from the same branch. The summary shows a nine-minute gap before the build job starts. Once running, checkout takes twenty seconds and compilation takes eleven minutes, close to the usual duration. Other jobs in the same runner group also have long waits. This points to capacity or eligibility, not a compiler regression.

Next, the administrator opens repository settings, then Actions and Runners. Two runners have the required label and both are Active. The host monitoring dashboard shows each machine running a separate long job. A third runner is Offline. Its `_diag` application log ends after a connection error. The admin checks whether the machine is reachable and whether the runner service is running, then validates the network path using the documented check command with an approved credential supplied interactively. The credential itself is not pasted into a ticket or shell transcript.

For the in-progress job, the admin opens the run, selects the build job, and expands its steps. The build duration is normal. The job log includes the setup and completion records, while the self-hosted machine has a corresponding worker log. The timestamps line up: work did not stall during a compiler step. The report therefore identifies queue saturation and one disconnected runner as separate contributors.

The incident record names the time range, runner labels, affected job, and evidence. The platform team restores the disconnected host after confirming its network and service health. It then watches subsequent queue time before considering an additional runner. If the queue remains high during normal load, the team can make a capacity decision using measured demand. If only one workflow is delayed, the team reviews its job constraints and concurrency settings rather than adding machines for every repository.

For a hosted-runner comparison, inspect the setup step and the tool inventory link. If the workflow installs a large dependency on every run, measure that installation step separately. A cache or artifact strategy may help, but should be evaluated with correctness and cache-key boundaries in mind. Record before-and-after runs on comparable commits. Avoid attributing an improvement to a configuration edit when other variables changed at the same time.

## Common pitfalls

- **Treating total run duration as runner execution time.** Compare queue timestamps, job duration, and individual step durations.
- **Scaling before checking eligibility.** Confirm labels, concurrency, approvals, and available runner status first.
- **Using an old run as the only baseline.** Compare the same branch, similar input size, and compatible runner image.
- **Discarding ephemeral diagnostics.** Forward the needed runner logs before the machine is removed.
- **Turning off TLS verification to make a check pass.** Repair certificate trust or network policy instead.
- **Posting full logs in a broad channel.** Review logs for sensitive values and share the minimum evidence needed.

## Exam focus

- Distinguish time waiting for an eligible runner from time spent in a job step.
- Interpret Idle, Active, and Offline self-hosted runner states.
- Select run logs, runner diagnostics, or host checks based on the observed symptom.
- Recommend a measured capacity or workflow change only after isolating the delay.

## Summary

- Workflow duration combines queueing, dependencies, setup, and step execution.
- Job and step timestamps identify where time is spent.
- Runner status and `_diag` logs help explain self-hosted runner availability.
- Preserve ephemeral diagnostics and protect information in logs.
- Keep TLS verification enabled while resolving network and certificate faults.
