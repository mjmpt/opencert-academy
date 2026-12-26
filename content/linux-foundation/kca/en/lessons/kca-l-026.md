---
id: kca-l-026
exam: kca
exam_version: Current public KCA domains and competencies; no outline revision date stated
objective_ids:
- kca-6.1
lang: en
title: Read Kyverno policy reports
summary: Interpret report scope and result states, then use reports to guide remediation without treating them as
  audit history.
origin: ai-draft
status: draft
sources:
- url: https://kyverno.io/docs/guides/reports/
  title: Policy Reports
  checked: '2026-12-13'
  expect:
  - Reports represent the current state of resources in the cluster
  - pass
  - fail
- url: https://kyverno.io/docs/policy-types/overview/
  title: Policy Types Overview
  checked: '2026-12-13'
  expect:
  - PolicyReport / ClusterPolicyReport
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
---

:::brief Scenario
A software company enabled an audit policy requiring approved image registries across its production namespaces. The security team sees several failed results and wants to know which workloads need changes, while an application lead assumes a green report proves that no request was ever blocked. The on-call administrator must explain what the report represents, identify the affected resources, and send precise findings to the workload owners.
:::

## What you need to know

### Reports summarize policy evaluation results

Kyverno policy reports are Kubernetes custom resources generated and managed by Kyverno. They record results from applying policies to resources. A namespaced `PolicyReport` describes a namespaced resource and is created in that resource's namespace. A `ClusterPolicyReport` describes a cluster-scoped resource. This distinction helps operators choose the right query and understand the resource scope represented in a report.

A report is a view of current resource state, not a durable history of every evaluation. If the associated resource is deleted, its report is removed. Use an audit platform, event pipeline, or other retained logging system when an investigation requires historical evidence. Do not use the report alone to answer who changed a resource last week or whether an admission request was rejected and later retried.

Reports can contain results from admission processing and background scans. Depending on enabled reporting features, they can also include mutation, generation, image verification, and exception-related results. A report's summary provides counts, while its `results` entries identify the evaluated policy and outcome. The `scope` identifies the resource the result concerns. Reading only a summary count is insufficient when the operator must assign a remediation ticket.

### Know the result states

Kyverno documents five common result values. `pass` means evaluation succeeded for the resource. `fail` means the resource did not satisfy the policy. `skip` means evaluation was bypassed, such as when a matching `PolicyException` applies. `warn` represents a noncompliant result reported as a warning, for example when a policy is marked unscored. `error` means an evaluation error prevented a normal result. These states should not be collapsed into a simple compliant or noncompliant total.

A `skip` is not proof that the resource satisfies the policy. It means the evaluation was bypassed under the applicable behavior. An `error` is not a pass and should be investigated because the engine could not provide a normal result. A `warn` communicates a reported concern but can differ from a failed result in scoring and policy configuration. Interpret each state in the context of its policy and report entry.

A resource that does not match a policy is not automatically a violation. CEL match conditions determine whether a policy applies, and exceptions can affect reporting. When a report has no entry for a resource, verify selection and report coverage before concluding that it passed. Absence of a result may mean the policy did not apply, reporting is not enabled for that case, or the resource is outside the queried scope.

### Admission feedback and background scans answer different questions

Admission evaluation happens when Kubernetes processes a create or update request. A validating policy configured to audit can allow a noncompliant resource while recording a failed result. A policy configured to deny can reject a noncompliant admission request. Reports describe resources that exist in the cluster, so a denied request may not appear as a report entry for an existing object. Use Kubernetes Events and Kyverno metrics to investigate blocked requests, as the report guide recommends.

Background scans inspect existing resources. They can identify objects that were created before a policy existed or before the object was brought into compliance. A background scan does not block or delete those resources, even when the policy uses a denial action for new admission requests. That distinction lets a team discover and prioritize existing violations without mistaking a scan for enforcement.

| Evidence source | What it helps answer | What it does not establish by itself |
|---|---|---|
| `PolicyReport` | Current results for namespaced resources | Complete historical audit trail |
| `ClusterPolicyReport` | Current results for cluster-scoped resources | Results for every namespaced object |
| Kubernetes Events and metrics | Admission blocks and runtime signals | Full remediation history |
| Background scan result | Current compliance of existing objects | That the object was blocked or deleted |

### Query and inspect with resource scope in mind

Start with the namespaced and cluster-scoped report resources separately. Querying every namespace is useful for a fleet summary, but follow up with the exact report and resource scope. `kubectl describe` or YAML output exposes details that a compact table omits. Use a JSON query to filter failures when triaging multiple reports, then verify the resource identity and policy name before opening a ticket.

Report results can change as resources change and scans run. Capture needed evidence in the organization's approved incident or compliance system if retention matters. A saved report export is still only a snapshot, so include the time, cluster identity, policy identity, namespace, and resource name in operational notes. Avoid sharing broad report dumps if they contain unrelated namespace or workload details.

## How it works in practice

The security team starts with a fleet view, then drills into the production namespace with failures:

```sh
kubectl get policyreport -A
kubectl get clusterpolicyreport
kubectl get policyreport -n production -o wide
kubectl describe policyreport production-workloads -n production
```

The `-A` query lists namespaced reports across namespaces. The second command lists reports for cluster-scoped resources. The wide view helps identify associated resources. The describe output gives detail for one namespaced report. The team records the cluster context before running these commands so findings are not attributed to the wrong environment.

For structured triage, the administrator filters failed entries from report JSON:

```sh
kubectl get policyreport -n production -o json \
  | jq '.items[] | {scope, failures: [.results[]? | select(.result == "fail")]}'
```

The output is a starting point, not the remediation ticket itself. The administrator checks each result's policy and resource reference, then reads the live object and policy to determine why it failed. A stale report view or a policy exception may change how the entry should be handled. The workload owner receives the resource name, namespace, failed policy, expected registry rule, and a safe correction path.

Suppose a report shows a failed image policy for `payments/api` in `production`. The operator verifies the pod template image and the policy's allowed registry. If the current object still uses an unapproved registry, the owner updates the Deployment template through the normal source-controlled release. If the object is already corrected, the operator waits for or triggers the supported reconciliation path and checks the updated report. A green report after the update demonstrates current evaluation, not that no earlier request was denied.

If the team sees an `error`, it checks policy evaluation details and Kyverno health rather than closing the finding as compliant. If it sees `skip`, it confirms whether an approved exception applies and whether its scope is expected. If an operator reports that a request was rejected but the reports show no matching failure, the administrator examines admission events and metrics because the rejected object may not exist to be represented as a report subject.

```oca-lab
{
  "id": "kca-l-026-evidence-branch",
  "type": "branch",
  "title": "Diagnose the report evidence",
  "prompt": "Use the supplied evidence to choose a narrow, verifiable administrative response.",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "A Pod create was denied at 10:03. It is absent from the API. An Event names rule `approved-image`; a current PolicyReport has no matching entry. What evidence should be examined first?",
      "choices": [
        {
          "label": "Use the Event and request details to inspect the failed rule, then correlate its timestamp with admission metrics and retained logs.",
          "verdict": "best",
          "outcome": "The investigation uses evidence for a request that never became a stored resource.",
          "explain": "Reports describe current persisted resources. Admission Events and retained telemetry are better evidence for a denied create.",
          "next": "step2"
        },
        {
          "label": "Treat the missing report item as proof that the request passed.",
          "verdict": "avoid",
          "outcome": "The failed admission is omitted from the investigation.",
          "explain": "Reports describe current persisted resources. Admission Events and retained telemetry are better evidence for a denied create."
        }
      ]
    },
    "step2": {
      "prompt": "The Event captures the denied image and the rule condition. Metrics show admission duration rose after rollout, while background duration stayed flat. What is the safest next action?",
      "choices": [
        {
          "label": "Reproduce the request in an isolated namespace, compare the policy change and image value, and verify a corrected request before wider policy edits.",
          "verdict": "best",
          "outcome": "A controlled reproduction tests the suspected rule without removing protection elsewhere.",
          "explain": "The signals isolate admission work but do not justify broad disablement. A targeted reproduction can confirm the cause and the corrected path."
        },
        {
          "label": "Disable the policy cluster-wide because the aggregate latency increased.",
          "verdict": "avoid",
          "outcome": "Every namespace loses the control before the slow rule is identified.",
          "explain": "The signals isolate admission work but do not justify broad disablement. A targeted reproduction can confirm the cause and the corrected path."
        }
      ]
    }
  },
  "trademark": "Illustrative Kyverno administration exercise. Kyverno is a trademark of the Kyverno project. OpenCert Academy is not affiliated with or endorsed by the project."
}
```

:::predict A team reports a denied Pod create at 10:03. The Pod does not exist afterward. A current PolicyReport for the namespace has no entry for it, while an admission Event names rule `approved-image` and says the registry check failed. Is the empty report evidence that admission passed?
No. A denied admission object may not persist as a report subject, so the current report cannot establish that the request passed. The Event is direct evidence of the rejected request and identifies the rule to inspect. Check the submitted image and policy condition, correlate the timestamp with controller metrics or retained logs, and have the owner correct the manifest through the normal release path. Then observe a new admission result and inspect the report for the persisted resource if one is created. Keep current state separate from historical request evidence.
:::

:::warning Common pitfalls
- **Treating reports as an audit log.** They track current resource state; use retained logging for historical investigations.
- **Treating `skip` as `pass`.** Confirm the exception or bypass reason before accepting the outcome.
- **Treating `error` as compliant.** Investigate evaluation errors because no normal result was produced.
- **Searching only namespaced reports.** Query cluster-scoped reports separately when relevant.
- **Expecting a denied request in the report.** Investigate Events and metrics for blocked admission attempts.
- **Assuming no report means a pass.** Check policy selection, report coverage, and resource scope.
:::

:::exam-lens Exam focus
- Distinguish `PolicyReport` from `ClusterPolicyReport` by the resource scope they describe.
- Interpret `pass`, `fail`, `skip`, `warn`, and `error` without conflating them.
- Explain the difference between admission results and background scan results.
- Use Kubernetes queries to locate and inspect report details.
- Identify when Events or metrics are more appropriate than reports.
:::

## Summary

- Kyverno reports are current-state resources generated from policy evaluations.
- Namespaced and cluster-scoped resources use different report kinds.
- Result states carry distinct meanings and should be read individually.
- Background scans find existing issues but do not block or delete objects.
- Denied admission requests may require Events and metrics for investigation.
- Reports do not replace a retained audit system.
