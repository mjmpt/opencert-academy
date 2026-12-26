---
id: ghactions-l-042
exam: github-actions
objective_ids:
- gha-secure-10
lang: en
title: Scale workflows without multiplying waste or risk
summary: Improve workflow throughput by measuring bottlenecks, choosing safe parallelism, and preserving actionable
  outputs.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/using-workflows/workflow-syntax-for-github-actions
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - max-parallel
  - fail-fast
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/dependency-caching
  title: Dependency caching (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Caching these files can speed up your workflow runs
  - a job should always be able to re-download or regenerate these files
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/control-workflow-concurrency
  title: Control the concurrency of workflows and jobs (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - 'cancel-in-progress: True'
  - same concurrency group
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/workflow-artifacts
  title: Workflow artifacts (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - "pass files between jobs in a workflow"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Scenario
A device company tests each release on three operating systems and four runtime versions. Pull requests now wait long enough that developers rerun jobs, while the self-hosted runner pool is saturated during business hours. The team needs shorter feedback time without overwhelming runners, hiding failures, or dropping the evidence needed to diagnose a broken combination.
:::

## What you need to know

### Find the bottleneck before changing the graph

A workflow's wall-clock duration is not the sum of all job durations when jobs run concurrently. It is determined by the critical path, including queued time, setup, execution, artifact transfer, and dependencies between jobs. Start with run history and job timing. If most time is spent waiting for a runner, adding matrix combinations may worsen the queue. If setup repeatedly downloads the same dependencies, a cache may reduce setup time. If one test suite dominates execution, divide independent tests only when the split preserves useful failure reporting.

Use a matrix when the same job definition must test multiple independent combinations. For example, an operating system and a runtime version can form separate jobs. Matrix parallelism increases demand on available runner capacity. Set `max-parallel` when the service or self-hosted fleet cannot absorb every combination at once. A lower cap can increase total completion time, but it can protect shared capacity and reduce queue contention for critical deployment jobs.

### Preserve meaningful failure behavior

Matrix `fail-fast` controls whether GitHub cancels in-progress and queued matrix jobs after a matrix job fails. Keeping fail-fast enabled can conserve time when one failure makes the rest of the matrix unhelpful. Disabling it allows all combinations to finish, which can be valuable when a release qualification needs a complete compatibility picture. Choose based on what information the run must produce. Do not disable it merely to make a run appear more complete if the remaining jobs are expensive and redundant.

Workflow `concurrency` can prevent obsolete runs from consuming resources. A concurrency group can cancel an earlier run when a newer run for the same branch or pull request arrives. This is useful for superseded validation, such as a push that is replaced by another commit. It is risky for deployment workflows where an in-progress operation must complete or where cancellation can leave external systems partly updated. Scope concurrency deliberately and keep deployment sequencing explicit.

### Optimize setup and data movement

Dependency caches can reduce repeated downloads, but jobs must continue to work after a cache miss. Build caches should use keys that reflect dependencies and relevant platform differences. A cache that crosses incompatible operating systems or compiler versions can produce unreliable results. Keep artifacts for outputs that must be consumed by another job or inspected after the run. Upload only the files needed downstream. Large, broad artifact paths increase transfer time and storage without improving diagnosis.

Reuse work within a job when steps share the same checkout and tool installation. Across jobs, hosted runners are separate environments, so generated files need an explicit transfer mechanism such as an artifact. A job dependency (`needs`) establishes ordering; it does not automatically transfer the filesystem. Avoid rebuilding the same expensive output in multiple downstream jobs if one validated artifact can safely be shared.

### Runners and limits

GitHub-hosted and self-hosted runners have different capacity and maintenance characteristics. A self-hosted runner can provide specialized software or network access, but its pool is finite and must be monitored and patched. Larger parallel matrices can saturate it. Hosted capacity and job limits also constrain throughput. Optimize the number and duration of jobs against actual queue and runtime data, not a goal of maximum parallelism.

Reduce redundant work through path filters, reusable workflows, and targeted test selection when those controls are correct for the change. A path filter that accidentally omits shared build logic creates false confidence. Keep at least one broad integration path for dependencies whose impact crosses directories. Use cancellation only when the old work is truly obsolete. Keep security checks on the critical path even when optional documentation or reporting tasks run separately.

## How it works in practice

The device team tracks a three by four matrix. Each combination is independent, but the self-hosted pool can run only four jobs comfortably. It sets a concurrency cap of four and retains fail-fast for normal pull requests. For release candidates, the team uses a separate validation trigger with fail-fast disabled, so maintainers receive results for every supported combination. The distinction reflects the purpose of the runs: fast early feedback versus complete release evidence.

```yaml
jobs:
  test:
    strategy:
      fail-fast: true
      max-parallel: 4
      matrix:
        os: [ubuntu-latest, windows-latest, macos-latest]
        runtime: ['20', '22', '24']
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: ${{ matrix.runtime }}
          cache: npm
      - run: npm ci
      - run: npm test
```

This matrix creates nine combinations and allows at most four to execute concurrently. A team with a limited self-hosted fleet can set `runs-on` to its runner labels and tune the cap to its measured capacity. The example uses current hosted labels and action syntax as documentation context. A repository's pinning policy may require full commit SHAs in place of tags.

The team then separates build and test outputs intentionally. A package job produces the release candidate once, uploads it, and platform-specific validation jobs download it. If each platform requires a distinct package, the build matrix can create those outputs and attach clear names. The release step waits for all required jobs and consumes the exact artifacts. This avoids an accidental pattern where every validation job rebuilds a slightly different candidate and the release combines unrelated outputs.

Before raising the parallelism cap, compare queued duration, execution duration, and host saturation over several runs. If queue time rises while execution time stays steady, adding combinations will not improve completion. If a dependency download dominates setup, check whether a safe cache helps. If artifact transfer dominates, trim the upload paths or create smaller outputs. If the slowest test is sequential and CPU-bound, more matrix jobs may compete for the same resources without shortening that test.

For pull requests, a concurrency group based on the workflow and branch can cancel a superseded run. For release deployment, use a stable environment or release-specific group and avoid canceling work that has already changed production. Write the cancellation policy next to the workflow design, and verify behavior with two controlled test commits before relying on it. Run logs should show that only obsolete validation was canceled.

### Comparison table

| Optimization | Helps when | Main tradeoff |
|---|---|---|
| Matrix parallelism | Combinations are independent and runner capacity is available | More simultaneous jobs consume more capacity |
| `max-parallel` cap | A pool or service must be protected | Lower concurrency can extend wall-clock time |
| Dependency cache | Repeated downloads or regeneration dominate setup | Misses and stale inputs still need safe handling |
| Artifact reuse | Downstream jobs need identical produced files | Upload and download add time and storage |
| Concurrency cancellation | New validation makes older branch runs obsolete | Cancellation is unsafe for some deployments |
| Targeted test selection | Change impact can be mapped accurately | Bad filters can omit necessary checks |

### Worked diagnostic: optimize the measured critical path

The device matrix has three operating systems and four runtime versions, so it creates twelve combinations before any include or exclude rules. Before raising parallelism, compare queued time, setup time, test duration, and artifact transfer. If the self-hosted pool is saturated and the queue is the bottleneck, adding concurrent combinations can make feedback slower. A cap of four matches the stated comfortable capacity, though it may extend total wall-clock time.

Choose fail-fast based on the purpose of the run. For ordinary pull requests, stopping redundant matrix work after a decisive failure can conserve capacity. For release qualification, completing all combinations may be worth the cost because maintainers need the full compatibility picture. Keep required security checks on the critical path. Use concurrency cancellation only for superseded validation, not a deployment that may already have changed an external system.

:::predict Evidence: a twelve-combination test matrix spends most of its delay queued on a self-hosted pool that runs four jobs comfortably; execution time is stable. Would increasing max-parallel to twelve address the bottleneck?
No. The measured bottleneck is queue saturation, so raising the cap would increase demand rather than shorten the queue. Keep a cap aligned with measured capacity, then investigate setup, cache, artifact transfer, or test duration as separate contributors to the critical path.
:::

:::warning Common pitfalls
- **Maximizing parallel jobs without checking capacity.** Queue time can grow when a fixed runner pool is oversubscribed.
- **Assuming `needs` shares files.** It orders jobs. Upload and download an artifact to transfer outputs.
- **Canceling every older workflow.** A deployment may already have side effects that need orderly completion.
- **Disabling fail-fast for every run.** Complete matrices consume resources. Reserve that behavior for runs that need full diagnostic coverage.
- **Caching outputs without a reliable key.** Include dependency and platform inputs, and keep a clean path after a cache miss.
- **Filtering checks too aggressively.** Shared tooling changes may affect paths that appear unrelated. Preserve broad integration coverage.
:::

:::exam-lens Exam focus
- Relate critical-path time, queued time, and runner capacity to workflow duration.
- Use matrix parallelism for independent combinations and cap it with `max-parallel` when needed.
- Explain how `fail-fast` changes remaining matrix work after a failure.
- Select caches for recoverable reusable inputs and artifacts for produced data.
- Apply concurrency cancellation only when earlier runs are genuinely obsolete.
:::

## Summary

- Measure queue, setup, execution, and transfer time before optimizing.
- Parallelism shortens independent work only when runner capacity is available.
- `max-parallel` protects constrained pools but can increase total run time.
- `fail-fast` and concurrency determine which work continues after changes or failures.
- Cache dependencies safely and transfer required outputs with artifacts.
- Keep the evidence and security checks required by the workflow's purpose.
