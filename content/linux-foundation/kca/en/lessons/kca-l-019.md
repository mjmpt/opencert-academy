---
id: kca-l-019
exam: kca
exam_version: Current public KCA domains and competencies; no outline revision date stated
objective_ids:
- kca-5.2
lang: en
title: Use background scans to assess existing resources
summary: Use background evaluation and policy reports to find existing violations and plan safe remediation.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/guides/reports/
  title: Policy Reports (Kyverno)
  checked: '2026-12-13'
  expect:
  - Background scans
  - do not block or delete existing resources
  - reports controller
- url: https://release-1-18-0.kyverno.io/docs/policy-types/cluster-policy/mutate/
  title: Mutate Rules (Kyverno)
  checked: '2026-12-13'
  expect:
  - Resource mutation occurs before validation
  - mutateExisting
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
A regional healthcare group turns on a rule requiring a `cost-center` label on Pods. The admission policy now rejects new noncompliant Pods, but teams still see older workloads without the label. The platform lead needs an inventory of existing violations before opening remediation tickets. The key question is how to evaluate what already exists without confusing a report with enforcement.
:::

## What you need to know

### Admission checks and background evaluation

Admission evaluation happens when an API request creates or updates a resource. It can affect whether that request is accepted, depending on the policy action. Background evaluation is a separate pass over resources already stored in the cluster. Kyverno's reports controller can evaluate resources that predate a policy and record the results. It does not replay the original create request.

This distinction matters during rollout. A deny action can stop a newly submitted object that fails validation. It does not cause a periodic scan to delete or block a running object that was admitted last month. The scan is an assessment mechanism. Operators use its results to discover scope, prioritize work, and measure remediation. A report is not a retroactive enforcement mechanism.

For supported policy types, background evaluation is controlled with `spec.evaluation.background.enabled`. Admission and background settings are separate. A policy can accept admission evaluation while opting out of background scans, or enable both. Before choosing, check whether every condition can be evaluated from the stored resource. Background evaluation does not have the original AdmissionReview identity, such as the user who submitted the request. A rule depending on that identity must not be evaluated in the background.

### Reading policy reports

Kyverno manages policy report custom resources. A namespaced `PolicyReport` describes a namespaced resource and is stored in that resource's namespace. A `ClusterPolicyReport` describes a cluster-scoped resource. The report holds results and a summary; it describes current cluster state rather than a durable history of every evaluation. When the reported resource is deleted, its report is removed. Use an audit or event retention system if a long-term history is required.

Results have distinct meanings. `pass` means evaluation succeeded for the resource. `fail` means it did not satisfy the policy. `skip` means evaluation was bypassed, for example by an applicable exception. `warn` marks a result reported as a warning. `error` means evaluation could not produce a normal result. A missing result does not itself prove compliance. First confirm that the policy matches the resource, that background evaluation is enabled, and that the reporting controller is healthy.

Reports are useful for triage, but they are not the only evidence. A deny action can reject an API request before a resource exists. Reports describe resources that exist. Use events and metrics to investigate blocked requests, and reports to inspect persisted resources. Access to report resources can be granted through Kubernetes RBAC independently from permission to edit policy objects, which allows application owners to review findings without changing the controls.

### Scope, freshness, and remediation

A scan is periodic, not a synchronous guarantee that every report reflects the last second of cluster activity. The reports controller interval is configurable. A remediation dashboard should therefore show when results were collected and should avoid presenting a transient absence as proof that a fix is complete. Compare the resource identity and policy result, then recheck after the next evaluation or use an approved direct evaluation workflow.

A policy's match and exclusion conditions define its scope. A resource outside that scope is not a violation. If a namespace is excluded intentionally, the absence of a failure is expected. Review the policy selector and the resource labels alongside the report. When a rule is changed, a new evaluation can change results even if the resource itself did not change. Record policy revisions in the change system so a compliance trend has context.

### Comparison

| Mechanism | Evaluates | Can block an API request | Main operational use |
|---|---|---:|---|
| Admission evaluation | A create or update request | Depends on configured action | Prevent a new noncompliant object |
| Background scan | Existing stored resources | No | Find and track preexisting findings |
| Kubernetes Events and metrics | Processing and rejected requests | No, they report outcomes | Diagnose denials and controller behavior |
| PolicyReport | Current results for existing objects | No | Triage findings and share status |

## How it works in practice

The platform team starts in audit mode and scans all namespaces. A minimal current `ValidatingPolicy` could use the following shape. The exact validation expression depends on the selected Kyverno policy API and version; the important lesson here is to explicitly enable background evaluation for a policy whose condition depends only on resource data.

```yaml
apiVersion: policies.kyverno.io/v1
kind: ValidatingPolicy
metadata:
  name: pod-cost-center
spec:
  validationActions: [Audit]
  evaluation:
    admission:
      enabled: true
    background:
      enabled: true
  matchConstraints:
    resourceRules:
      - apiGroups: [""]
        apiVersions: ["v1"]
        operations: ["CREATE", "UPDATE"]
        resources: ["pods"]
```

The team applies the policy through its normal reviewed change process. It then inventories namespaced reports and inspects a specific result:

```sh
kubectl get policyreport -A
kubectl get policyreport -n billing -o wide
kubectl describe policyreport <report-name> -n billing
kubectl get policyreport <report-name> -n billing -o yaml
```

The operator checks the report's resource scope before creating a ticket. If a failure belongs to a Pod in a Deployment, the remediation should usually update the owning workload template through its source repository, not patch a single ephemeral Pod. The operator verifies the updated template, observes the replacement Pod, and checks its report after evaluation. The report confirms policy outcome, while the deployment system confirms that the intended source change reached the cluster.

For an investigation, the team can extract failures from report objects:

```sh
kubectl get policyreport -n billing -o json \
  | jq '.items[] | {scope, failures: [.results[]? | select(.result == "fail")]}'
```

This query is a triage aid, not a complete compliance export. It covers namespaced reports in one namespace, and report data is current state. A broader workflow should include cluster-scoped reports where relevant, account for scope and timestamps, and send durable evidence to the approved audit store.

The rollout proceeds in stages. First, confirm that the resource selector covers the intended workloads. Second, enable background evaluation and wait for the reporting interval. Third, group findings by owning team and workload controller. Fourth, remediate through normal change control. Fifth, inspect the next results and compare outstanding failures. Only after the team understands impact should it consider stricter admission behavior for new requests. A report does not automatically make that policy change safe; the owner still reviews exceptions and operational impact.

:::predict At 10:00 a background scan shows one failed `PolicyReport` result for `billing/api-7`, while a newly created matching Pod is admitted. The policy uses audit behavior, background evaluation is enabled, and the report timestamp predates a manifest change that added the required label. A teammate proposes deleting the report to clear the dashboard. What evidence and action best resolve the ticket?
The report describes an earlier evaluation of a persisted resource; it is not proof that the current manifest change failed and it is not a historical ledger. Confirm the resource identity, current labels, policy revision, and report evaluation time. Check whether the background controller has run since the change, then wait for or initiate an approved fresh evaluation and inspect the resulting status. Preserve the finding in the ticket as stale until fresh evidence is available. Deleting the report would remove a symptom without establishing compliance, and the report may be recreated by evaluation. The admitted Pod is separate evidence about an admission request under audit behavior. Verify that request's match and result independently. If the fresh report remains failed, inspect the exact rule result and field path before asking the application owner to change the manifest.
:::

```oca-lab
{
  "id": "kca-l-019-background-report-branch",
  "type": "branch",
  "title": "Triage a stale background finding",
  "prompt": "Use report freshness and admission evidence to choose a safe follow-up.",
  "start": "freshness",
  "nodes": {
    "freshness": {
      "prompt": "Evidence: `billing/api-7` has one failed PolicyReport result from 10:00. At 10:20 its manifest was updated with the required label. Audit admission is enabled, background evaluation is enabled, and a new matching Pod was admitted. What is the best next step?",
      "choices": [
        {
          "label": "Delete the report so the dashboard is clear and close the ticket as fixed.",
          "verdict": "avoid",
          "outcome": "The evidence is removed without confirming the resource state.",
          "explain": "Deleting a report does not prove compliance and a later evaluation may recreate the finding. Preserve timestamps and get current evidence."
        },
        {
          "label": "Record the report timestamp and policy revision, then obtain a fresh background evaluation and inspect the new result for the same resource.",
          "next": "interpret",
          "verdict": "best",
          "outcome": "The finding is checked against current state.",
          "explain": "The existing report predates the manifest change. Fresh evaluation can determine whether the current resource complies; admission under audit is separate evidence."
        }
      ]
    },
    "interpret": {
      "prompt": "Evidence: the fresh result for `billing/api-7` is pass, the resource still has the required label, and the report timestamp is later than the manifest update. What should the ticket state?",
      "choices": [
        {
          "label": "Document the policy revision, resource identity, and fresh pass result, then close the finding with the evidence attached.",
          "verdict": "best",
          "outcome": "Closure is supported by current resource and evaluation evidence.",
          "explain": "The current resource and a later evaluation agree. Recording identity, revision, and timestamp makes the resolution reviewable."
        },
        {
          "label": "Treat the original failed result as permanent history and keep the finding open despite the fresh pass.",
          "verdict": "avoid",
          "outcome": "A stale result is given precedence over current evidence.",
          "explain": "Policy reports describe current evaluation results rather than an immutable history. Retain the old timestamp in the audit trail, but use the fresh result to assess present compliance."
        }
      ]
    }
  },
  "trademark": "Illustrative policy reporting exercise. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation or Kyverno."
}
```

:::warning Common pitfalls
- **Treating a scan as retroactive denial.** Background results inform remediation; they do not stop or remove stored objects.
- **Assuming the report is a historical audit log.** Reports describe current state and are removed with deleted resources. Export evidence when retention is required.
- **Using requester identity in a background rule.** A scan lacks the original AdmissionReview user. Disable background evaluation or redesign the condition around resource data.
- **Reading no report as a pass.** Check policy matching, enablement, controller health, and scan timing before drawing that conclusion.
- **Using reports to explain rejected requests.** Rejected objects may not exist. Inspect Events and metrics for admission failures.
- **Fixing a generated Pod directly.** Change the owning workload template so the desired correction survives replacement.
:::

:::exam-lens Exam focus
- Distinguish admission evaluation from periodic evaluation of existing resources.
- Explain why a deny action does not make background scans destructive.
- Identify when a policy must disable background evaluation because it needs request identity.
- Interpret `pass`, `fail`, `skip`, `warn`, and `error` as separate outcomes.
- Choose reports for existing resources and Events or metrics for blocked requests.
:::

## Summary

- Background scans evaluate persisted resources and record policy outcomes.
- Scans do not block or delete existing resources, even when admission uses denial.
- Background rules must rely on information available from the resource itself.
- Policy reports represent current results, not a retained history.
- Check scope, controller health, and scan timing before interpreting missing results.
- Use reports for triage and separate audit storage when long-term evidence is needed.
