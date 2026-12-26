---
id: pcd-l-3.1d
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-3.1]
lang: en
title: "Roll out Cloud Run revisions with measured traffic changes"
summary: "Use revision traffic allocation, telemetry, and rollback to release a change without treating deployment readiness as user success."
origin: ai-draft
sources:
  - url: https://cloud.google.com/run/docs/rollouts-rollbacks-traffic-migration
    title: "Rollouts, rollbacks, and traffic migration"
    checked: 2026-12-19
    expect: ["Gradual roll out for revisions", "percentages must add up to 100"]
  - url: https://cloud.google.com/run/docs/configuring/healthchecks
    title: "Configure health checks for Cloud Run"
    checked: 2026-12-19
    expect: ["startup probe", "liveness probe"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A booking provider changes its checkout service to calculate a new fee. Unit tests pass, but the new revision changes a response field used by an older mobile client. The release manager wants to send a small share of production traffic to the new revision, compare behavior, and return traffic to the old revision quickly if the error rate rises.
:::

## What you need to know

### Revisions preserve deployable service versions

Cloud Run creates revisions when the service's code or configuration changes. A revision represents a specific deployment state. Revisions can receive traffic according to a configured split. Traffic percentages for revisions must add up to 100 percent. A staged change lets the team expose a candidate gradually while retaining the ability to route back.

A new revision can be deployed without immediately sending user traffic to it. This separates artifact deployment from exposure. The release owner can first verify readiness, then adjust the split. A revision that is ready to receive traffic has not necessarily passed a user behavior or business metric test.

Set rollout steps and decision criteria in advance. A small initial share reduces potential impact but also yields fewer observations. A low-volume endpoint may need a longer observation period to collect meaningful evidence. Compare request count, errors, latency, dependency saturation, and business outcomes. Monitor by revision where possible so a regression is attributable.

### Health checks answer a limited operational question

Cloud Run startup probes determine whether a container has started successfully. Liveness probes determine whether an instance should be restarted. These probes are not a complete substitute for a user-facing synthetic request or dependency health dashboard. A process can be live while returning incorrect results or failing downstream calls.

Probe paths should be lightweight and safe. A liveness endpoint should not perform an expensive database scan or create a new record on each call. If a temporary database interruption causes every instance to fail liveness and restart, the probe can amplify the incident. Decide what should trigger restart versus alert and recovery at the application layer.

### Rollback changes traffic, but not every dependency

To roll back, route traffic to the known-good revision or deploy a previous known-good configuration. Keep the prior image, settings, and compatible data behavior available. A database migration may not be reversible just because application traffic changes. Use backward-compatible schema changes or a documented migration rollback plan.

Use gradual rollouts for application changes, and use incident failover controls for regional failures. A revision split is not a disaster recovery architecture. Make sure release automation records the desired split so manual emergency changes can be reconciled later. Confirm that the old revision can still access required secrets, network paths, and APIs.

| Rollout stage | Action | Evidence to review |
|---|---|---|
| Deploy | Create candidate revision without broad exposure | Build identity, config, readiness |
| Initial share | Route limited traffic to candidate | Errors, latency, request count |
| Expand | Increase candidate traffic after review | Quality, dependency load, compatibility |
| Complete | Route all traffic after acceptance | Sustained metrics and client behavior |
| Roll back | Return traffic to known-good revision | Confirm route, data compatibility, recovery |

## How it works in practice

The release ticket names the candidate revision, previous revision, initial traffic percentage, observation period, minimum request count, and stop criteria. After the candidate is ready, the operator assigns a small share. Automated checks send synthetic requests, while dashboards compare candidate and current revision errors and latency. The owner increases exposure only after the agreed threshold is met.

```sh
gcloud run services update-traffic booking-api \
  --region=us-central1 \
  --to-revisions=booking-api-00042-abc=10,booking-api-00041-def=90
```

This command illustrates a 10/90 revision split. Use the actual revision names and verify that the split totals 100 percent. After the update, inspect service traffic configuration and send a test request. Do not assume the command succeeded merely because it returned without an error.

If the candidate returns errors or a compatibility issue appears, the operator sets all traffic to the previous revision and verifies recovery. The team records the revision and time of rollback, preserves logs, and pauses further release. A schema change or queued event format may still affect the old revision, so the rollback procedure includes checks for data and message compatibility.

Traffic allocation should be observed at the revision level, not inferred from total service traffic. If one revision receives fewer requests than expected, check the configured split and client or load balancer paths. Make sure both revisions use compatible environment configuration, secret versions, and database schema. Otherwise, a rollout comparison may measure configuration drift rather than code quality.

Set an observation period that covers a representative demand pattern. A few quiet minutes may not expose a peak-only defect. For a service with low traffic, a fixed percentage can take too long to gather enough evidence. In that case, combine synthetic tests with staged exposure and make the uncertainty explicit. Keep the prior revision available until the product owner accepts the new behavior.

Traffic management also affects stateful clients. Session affinity can route sequential requests from a client to the same revision instance when configured, but it is not a substitute for shared session storage or durable state. A revision rollout may still send a client to another instance or the affinity may not apply in every situation. Keep session state external and test client behavior during a traffic change.

### Resolve the competing evidence

After shifting traffic to a new revision, errors rise for requests reading a new database column. Routing back may restore service, but an incompatible schema change remains a competing cause. Compare traffic, request logs, and migration history. Route stable traffic to the known-good revision, then verify compatibility with the current schema. Traffic rollback does not reverse database changes or undo processed messages. Prefer expand-and-contract migrations when revisions overlap. Preserve logs for diagnosis and decide from user impact and health evidence, not deployment completion alone.

```oca-lab
{
  "id": "gcp-pcd-rollback-schema-check",
  "type": "branch",
  "title": "Assess rollback after migration",
  "start": "diagnose",
  "nodes": {
    "diagnose": {
      "prompt": "A new revision fails after a database column migration.",
      "choices": [
        {
          "label": "Verify the previous revision against the current schema before directing traffic back to it.",
          "next": "verify",
          "verdict": "best",
          "outcome": "Recovery is checked against current data shape.",
          "explain": "Traffic rollback can restore code behavior, but schema changes and committed side effects need separate checks."
        },
        {
          "label": "Route traffic back and assume the database change was also undone.",
          "verdict": "avoid",
          "outcome": "Old code may still fail against the changed schema.",
          "explain": "Revision traffic changes do not reverse database migrations."
        }
      ]
    },
    "verify": {
      "prompt": "The previous revision reads existing rows but cannot save a new row under the current schema. How should the recovery lead proceed?",
      "choices": [
        {
          "label": "Keep the incompatible revision out of service and coordinate a tested application or schema correction.",
          "verdict": "best",
          "outcome": "The recovery plan accounts for failed writes.",
          "explain": "Read-only tests missed the incompatible write path. Both operations matter for this service."
        },
        {
          "label": "Restore all traffic because the read check passed.",
          "verdict": "avoid",
          "outcome": "New records could still fail to save.",
          "explain": "Traffic routing cannot restore the database schema expected by the previous code."
        }
      ]
    }
  }
}
```

Keep rollback readiness current by retaining the prior image or source build, configuration, and observability links. A rollback plan should name the operator and decision signal. Practice it in a safe environment before relying on it during an outage.

:::warning Common pitfalls
- **Sending all traffic before measuring.** Use a controlled exposure plan when risk warrants it.
- **Setting percentages that do not total 100.** Validate the full traffic allocation.
- **Treating a healthy probe as proof of correct API behavior.** Use synthetic and user-facing checks.
- **Making probes depend on fragile downstream operations.** Keep restart checks focused and lightweight.
- **Assuming traffic rollback reverses a database migration.** Plan schema compatibility separately.
- **Increasing traffic with too few observations.** Wait for volume or state that evidence is inconclusive.
:::

:::predict Traffic rollback restores the old revision, but migration already ran. What confirms recovery?
Check old code compatibility with the current schema and inspect committed side effects.
:::

:::exam-lens Exam focus
- Explain how revision traffic splitting supports gradual release and rollback.
- Calculate and verify traffic percentages.
- Distinguish startup and liveness probes from application quality checks.
- Monitor by revision and define stop conditions before rollout.
- Identify data compatibility risks that survive a traffic rollback.
:::

## Summary

- A revision preserves a particular service configuration and code version.
- Traffic splits control exposure and must account for the complete allocation.
- Readiness and health probes do not establish business correctness.
- Compare candidate and current telemetry before expanding traffic.
- Keep rollback compatible with schema, secrets, and downstream dependencies.
