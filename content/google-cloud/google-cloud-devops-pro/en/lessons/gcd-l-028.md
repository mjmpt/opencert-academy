---
id: gcd-l-028
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-3.3
lang: en
title: Rollback safely and restore service capacity
summary: Rollback safely and restore service capacity. Apply the operational controls through evidence, bounded
  changes, and measured feedback.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/deploy/docs/roll-back
  title: Roll back a target
  checked: '2026-12-13'
  expect:
  - Cloud Deploy creates a new rollout resource based on a previous release
  - last release with a successful rollout
  - last known good release
- url: https://docs.cloud.google.com/deploy/docs/overview
  title: Overview of Cloud Deploy
  checked: '2026-12-13'
  expect:
  - triggering a rollout against the last successfully deployed release
  - Cloud Deploy collects metrics and audit details
- url: https://docs.cloud.google.com/run/docs/about-instance-autoscaling
  title: About instance autoscaling in Cloud Run services
  checked: '2026-12-13'
  expect:
  - Cloud Run autoscaling adjusts the number of container instances
  - custom CPU and concurrency targets
  - maximum instances limit is a limit for each revision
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
A claims processing service experiences higher failure rates after a release. Cloud Deploy shows the production rollout completed, while the incident dashboard shows failures in a newly activated code path. The release manager must return to a known-good release, ensure traffic has actually recovered, and preserve a safe route forward for the next deployment.
:::

## What you need to know

### Rollback is a controlled deployment
Rollback means restoring a prior application behavior through a controlled change process. It is not simply deleting the latest artifact or restarting instances. In Cloud Deploy, rolling back a target creates a new rollout based on a previous release. By default, the rollback uses the last release with a successful rollout to that target. An operator can identify another release when required. The new rollout provides an auditable deployment action and lets the pipeline report its progress.

Before rollback, identify the target, current release, last known-good release, and changes that might make the old code unsafe. Database migrations, message formats, and external API changes can break backward compatibility. A rollback is safe only when the old application can operate against the current data and surrounding services. Prefer expand-and-contract schema changes: add compatible structures first, deploy code that can use both, and remove old structures only after the rollback window closes.

Rollback restores software, but it does not automatically restore every other state change. It may not reverse data written by the new version, undo a configuration change outside the delivery pipeline, or clear a poisoned queue. State the expected recovery boundary in the incident plan. If the new version performed irreversible writes, pause processing or use a compensating procedure approved by the data owner. Never assume that redeploying old code reverses business transactions.

### Verify service recovery
A rollout status is not the same as user recovery. Watch the service SLI, error ratio, latency, saturation, and critical business transaction after rollback. Compare the same regions and request classes that showed the incident. Confirm that the target is serving the expected release and that traffic routing points to it. If Cloud Run is involved, verify the serving revision and instance capacity. A successful deployment can still leave a service unhealthy if a dependency remains impaired or a queue backlog has grown.

Capacity can change during recovery. If the prior revision receives all traffic, its configured maximum and downstream pool may become limiting. Check request concurrency, instance count, database connections, and rate limits. Add capacity only when the older release is correct and the bottleneck is capacity. If failures continue with the known-good release, investigate other causes rather than repeatedly rolling back.

A rollback also consumes time and creates operational risk. Keep release artifacts immutable, retain the release metadata and delivery parameters, and rehearse the procedure. The incident runbook should identify who can initiate a rollback, what approvals apply, how to notify stakeholders, and which signals prove recovery. For a high-severity outage, use the pre-authorized path while recording actions in the incident timeline.

### Comparison

| Recovery action | Purpose | Evidence needed | Risk to consider |
|---|---|---|---|
| Cloud Deploy rollback | Re-deploy prior release to a target | Known-good release and compatible state | Prior code may not handle new data |
| Traffic shift | Route requests away from a bad revision | Healthy alternative with capacity | Alternative may have different dependencies |
| Scale out | Increase serving capacity | Correct software, constrained capacity | Can amplify downstream load |
| Forward fix | Deploy a corrected release | Root cause understood and fix reviewed | Takes longer before recovery |

## How it works in practice

The release manager checks the production target history and identifies release `release-2026-12-13-07` as the most recent successful release before the incident. The team confirms the current database change was additive and the earlier code can tolerate it. It records the incident ticket and target name, then initiates rollback using the delivery pipeline directory:

```sh
gcloud deploy targets rollback production \
  --delivery-pipeline=claims-pipeline \
  --release=release-2026-12-13-07 \
  --rollout-id=incident-4821-rollback
```

The release and rollout identifiers are examples. In a real change, confirm their exact values from the pipeline history and follow the organization’s approval rules. Cloud Deploy creates a rollout for the selected target. The operator watches rollout status, then checks the deployed version and runtime metrics. If the command omits `--release`, Cloud Deploy uses the last known good release for that target, but an explicit identifier can reduce ambiguity during an incident.

The incident commander keeps one operator on deployment and another on verification. The verifier checks the error ratio, latency, business completion rate, and dependency health. The team samples a known transaction end to end. It checks queue age and retries because those can remain high after the new code is gone. It does not close the incident simply because the rollout is green.

If the old version is healthy but saturated, the team first confirms downstream headroom. It can then make a bounded capacity adjustment and measure its effect. If a third-party endpoint remains down, adding replicas may increase pressure without improving success. In that case, use the service’s documented degraded mode, queue noncritical work, or reduce traffic in coordination with the product owner. These choices preserve essential service while the dependency recovers.

After stability returns, keep the faulty release and its telemetry for analysis. Record the user impact, detection gap, rollback duration, data compatibility check, and recovery signals. Build a remediation item with an owner and measurable completion condition. A blameless review asks which conditions made the failure possible and which controls can reduce recurrence. Examples include safer staged rollout, automated metric gates, compatibility testing, or clearer release ownership. The final change should improve the system, not merely add a generic instruction to be more careful.



The team should preserve the rollback evidence while the incident is active. Capture the release identifier, rollout state, target, traffic distribution, and relevant metric window. This allows responders to distinguish a rollback effect from a simultaneous dependency recovery. Keep access narrowly scoped, since incident records can include customer identifiers or operational details. Link the record to the approved change and follow the organization’s retention rules.

A rehearsed rollback also identifies hidden prerequisites. The team can use a nonproduction target to verify that the release remains available, the pipeline identity has permission, and alerting recognizes the restored version. Rehearsal should test the decision path and verification steps, not only the CLI syntax. Record how long each step takes and whether the intended operator can perform it under the team’s access controls. Update the runbook when a release process or schema policy changes.
:::warning Common pitfalls
- **Assuming rollback reverses data.** Check writes and schema changes, and use an approved compensation plan where needed.
- **Selecting the wrong target or release.** Verify environment and successful history before execution.
- **Declaring recovery from rollout status alone.** Confirm user-facing SLIs and a real transaction.
- **Scaling a defective version.** Establish correctness before adding capacity.
- **Skipping the post-incident action.** Convert findings into owned changes with measurable outcomes.
:::

:::exam-lens Exam focus
- Explain how a managed delivery rollback creates a rollout from a prior release.
- Verify target, release, state compatibility, and post-deploy health.
- Separate rollback from traffic shifting and capacity expansion.
- Recognize data and dependency conditions that a code rollback will not undo.
- Use incident evidence to improve release controls and recovery time.
:::

:::predict Cloud Deploy marks a rollout complete, but the new production release has more payment timeouts than usual and the prior release remains available. Does the completion status establish that the rollout is healthy?
No. Completion describes rollout progression, not application health. Use the service indicators and release-specific evidence, then roll back to the known-good release through the deployment process and verify traffic actually returns and timeouts fall. A transient dependency slowdown is plausible, so compare dependency telemetry and unaffected revisions; the concentration on the new release still supports containment while investigating. Record the rollback and retain the failed release for diagnosis.
:::

## Summary

- Cloud Deploy rollback is an auditable deployment of a previous release.
- Confirm that old code is compatible with current data and dependencies.
- Verify service outcomes after the rollout completes.
- Add capacity only after confirming the version is correct and dependencies can accept load.
- Turn incident findings into owned reliability improvements.
