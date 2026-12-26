---
id: kca-l-024
exam: kca
objective_ids:
- kca-5.7
lang: en
title: Schedule safe cleanup with Kyverno cleanup policies
summary: Use CleanupPolicy or ClusterCleanupPolicy to select existing resources, refine selection with conditions,
  schedule deletion, distinguish TTL labels, and verify controller permissions and scope.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/policy-types/cleanup-policy/
  title: Cleanup Policy
  checked: '2026-12-13'
  expect:
  - A CleanupPolicy being Namespaced
  - schedule field defines, in cron format
- url: https://release-1-18-0.kyverno.io/docs/policy-types/cleanup-policy/
  title: Policy Types Overview
  checked: '2026-12-13'
  expect:
  - A CleanupPolicy being Namespaced
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public KCA domains and competencies; no outline revision date stated
---

:::brief Scenario
A research organization runs short-lived preview Deployments in a shared Kubernetes cluster. Engineers sometimes forget to remove previews after a trial, but an overly broad cleanup job could delete production workloads. The platform operator needs a scheduled policy whose scope, selectors, and conditions can be reviewed before it is allowed to delete anything.
:::

## What you need to know

### Cleanup policies act on existing resources

Kyverno provides `CleanupPolicy` and `ClusterCleanupPolicy` resources for declarative cleanup. A `CleanupPolicy` is namespaced. A `ClusterCleanupPolicy` is cluster-scoped and can select resources across namespaces. Both use a `match` and optional `exclude` structure to choose existing resources. Optional conditions further refine which selected objects qualify, and an optional context can provide data used in that evaluation.

A cleanup policy is not the same as a validation policy. Validation decides whether a request should pass or fail. Cleanup evaluates resources already present and deletes matches when its schedule runs. The schedule uses cron format. Because the action is deletion, a reviewer should be able to state exactly which objects match and why before enabling the policy.

### Select narrowly, then refine

Begin with resource kind and a stable ownership label. For a namespaced cleanup policy, the namespace itself is a strong boundary. For a cluster policy, include namespace restrictions or an explicit namespace exclusion where required. A label selector should identify resources deliberately marked as disposable, rather than relying on a broad name prefix that could overlap production.

Conditions can inspect properties of the target resource and refine the candidate set. For example, a cleanup rule could require both a preview label and a target property indicating an inactive state. Conditions do not make a broad match safe by themselves if their logic is hard to understand. Keep the criteria small, document the ownership label, and evaluate examples that should match and should not match.

Cleanup policies work against resources that exist at evaluation time. `subjects`, `Roles`, and `ClusterRoles` cannot be used in match or exclude because those describe admission-time identity information. `operations` may be present but are ignored. Cleanup is schedule-triggered, not triggered by a create or update admission request.

### Use the least privilege required by the cleanup controller

Deleting resources requires Kubernetes permissions. Kyverno follows least privilege, so a cleanup controller may need additional `get`, `list`, `watch`, and `delete` permissions for the particular resource kinds it will clean. The documentation notes that Kyverno validates required permissions when a cleanup policy is installed and can report missing permissions. Do not solve an authorization error by granting broad cluster administrator access. Add only the resource and verbs required, and confirm the controller identity and deployment configuration.

Permissions are part of the safety boundary. A policy that matches only Pods should not need delete rights over Secrets or Namespaces. When a policy's resource kinds change, revisit the controller permissions as part of the review. RBAC review should include both positive cases, which the controller must delete, and negative cases, which it must not be able to affect.

### Cleanup policies and TTL labels

Kyverno has two cleanup approaches. A cleanup policy continuously evaluates a declared selector and condition on a schedule. A reserved label, `cleanup.kyverno.io/ttl`, marks an exact resource for deletion at a time derived from the label. The label accepts an absolute ISO 8601 time or a remaining duration such as `5m`, `4h`, or `1d`. The relative duration is calculated from when Kyverno observes the label. An unrecognized value produces a warning.

Choose a cleanup policy when the rule is about a class of existing resources, for example all preview Deployments with an expired marker. Choose a TTL label when a specific object should expire and the creator can set an expiry value. In both cases, the Kyverno identity needs the necessary delete permission. The TTL label is not a substitute for scope review, because an accidentally labeled production object is still a deletion target.

### Scope and deletion behavior

A namespaced `CleanupPolicy` offers a natural namespace boundary. Use `ClusterCleanupPolicy` only when central administration must apply across namespaces. A cluster-wide selector should have a positive ownership label and a deliberate exclusion strategy. If resource names or namespaces are generated dynamically, verify the label contract at the point where resources are created.

Kubernetes deletion can affect dependent objects according to owner references and deletion propagation behavior. Cleanup design should identify whether removing a target may cascade to dependent objects. Kyverno's cleanup documentation includes deletion propagation policy behavior, so teams should select and test the behavior appropriate to their resource relationships. Do not interpret a successful policy installation as proof that deletion impact has been reviewed.

### Operational safeguards

Start with a narrow nonproduction namespace and inspect candidate resources. Where available, use cluster inventory and policy status or events to confirm that the policy is accepted and its controller has access. A scheduled rule can run after installation, so make a controlled maintenance window part of the first activation. Monitor deletion events and compare actual targets with the expected set.

A rollback plan cannot restore a deleted object automatically. For declarative resources, GitOps may recreate them, but recreated state does not guarantee recovery of data or runtime history. For persistent data, do not rely on labels alone. Establish backup and retention requirements outside the cleanup policy and ensure the matched kind is appropriate for automated deletion.

## How it works in practice

The following example targets only Deployments labeled as removable and having fewer than two replicas. It is cluster-scoped, so the owner label must be reserved for disposable deployments and protected from ordinary production use. The schedule runs at five-minute intervals.

```yaml
apiVersion: kyverno.io/v2
kind: ClusterCleanupPolicy
metadata:
  name: clean-preview-deployments
spec:
  match:
    any:
      - resources:
          kinds:
            - Deployment
          selector:
            matchLabels:
              lifecycle: preview
              cleanup-approved: "true"
  conditions:
    any:
      - key: "{{ target.spec.replicas }}"
        operator: LessThan
        value: 2
  schedule: "*/5 * * * *"
```

Before applying this policy, inventory every Deployment with both labels. Confirm that production automation cannot set `cleanup-approved: "true"`. Check what happens when `spec.replicas` is absent, since a condition must be safe for the actual resource shapes. Test the policy in a disposable namespace and review the controller's permission messages. Then inspect deletion events after a controlled activation. If the purpose is to expire each preview at a distinct time, consider setting the TTL label on each resource instead of repeatedly selecting a class.

For example, an exact object can carry a relative TTL:

```yaml
metadata:
  labels:
    cleanup.kyverno.io/ttl: "4h"
```

This means four hours from Kyverno observing the label, not a calendar deadline based on the creator's local clock. If a fixed cutoff is needed, use an accepted ISO 8601 absolute value. Verify timestamp formatting and timezone assumptions with the official documentation before use.

## Comparison

| Mechanism | Selection model | Time model | Typical use |
|---|---|---|---|
| `CleanupPolicy` | Namespaced selector, exclusions, optional conditions | Cron schedule | Clean a class of resources in one namespace |
| `ClusterCleanupPolicy` | Cluster-scoped selector, exclusions, optional conditions | Cron schedule | Centrally clean an explicitly labeled class across namespaces |
| `cleanup.kyverno.io/ttl` label | One labeled resource | Absolute time or duration from observation | Expire a specific object |

:::predict A cleanup policy is scheduled for preview resources. At the review window, the selector matches 18 objects, including two with the `keep=true` label; the dry inspection shows one object owned by a team that still has an active ticket. The policy has no owner annotation and the controller reports no deletion errors. Should the administrator let the scheduled run proceed?
No. A successful controller signal only shows that the controller is operating; it does not prove that the selected set is safe. Pause the change through the approved operational control, establish why the two protected resources match, and verify the selector and conditions against the live object fields. Confirm ownership and retention with the ticket owner. Add a narrow exclusion or correct the selection, record an accountable owner and review point, then inspect the candidate set again before allowing deletion. Keep a record of what was selected and why.
:::

:::warning Common pitfalls
- **Using a cluster-wide match without a positive ownership label.** Add a narrow selector and test it against a complete inventory.
- **Treating cleanup as admission-time behavior.** It evaluates existing resources on a schedule; admission operations do not trigger it.
- **Using RBAC that is too broad.** Grant the cleanup controller only required verbs on required resource kinds.
- **Confusing TTL duration with creation time.** Relative TTL is based on when Kyverno observes the label. Use an absolute time when that is the requirement.
- **Assuming a policy install is harmless.** A valid policy can begin deleting on its schedule. Review candidates before activation.
- **Ignoring dependencies and recoverability.** Check deletion propagation and backups before targeting resources that hold data or own dependents.
:::

:::exam-lens Exam focus
- Distinguish namespaced `CleanupPolicy` from cluster-scoped `ClusterCleanupPolicy`.
- Explain how `match`, `exclude`, conditions, context, and cron schedule work together.
- Recognize that cleanup runs against existing resources and is schedule-triggered.
- Compare policy-based selection with the reserved TTL label.
- Identify the least privilege permissions and safeguards needed for deletion.
:::

## Summary

- Cleanup policies delete existing matching resources on a cron schedule.
- Use labels, namespace scope, exclusions, and conditions to constrain deletion.
- Cluster-scoped cleanup requires especially clear ownership boundaries.
- TTL labels target an individual resource with absolute or relative expiration.
- The cleanup controller needs narrow delete permissions, and deletion impact must be tested.
