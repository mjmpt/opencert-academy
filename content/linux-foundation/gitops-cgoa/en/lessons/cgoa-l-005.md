---
id: cgoa-l-005
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-terminology-3
lang: en
title: Distinguish drift from an approved Git change
summary: Trace an out-of-band production change through observation, reconciliation, and a controlled correction.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps Principles
  checked: '2026-12-13'
  expect:
  - desired state declarations
  - continuously observe actual system state
- url: https://fluxcd.io/flux/components/kustomize/kustomizations/
  title: Kustomization | Flux
  checked: '2026-12-13'
  expect:
  - reconciliation
  - health checks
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
A regional retailer receives an alert that a production payment service has lost two replicas after a capacity incident. An operator scales the workload in the cluster to restore service, but the Git repository still declares the old replica count. The platform team must decide whether to retain the emergency value, restore the declared value, or investigate why the controller has not converged.
:::

## What you need to know

### Desired state and actual state

Desired state is the declared outcome that a management system should maintain. In GitOps, a reviewed version of configuration is commonly the source for that declaration. Actual state is what the cluster or managed system currently reports. The two are related, but they are not the same record. A manifest can say three replicas while the API reports five, or the manifest can be updated while the workload remains at three because a controller cannot reach the cluster.

A difference between those observations is state drift. Drift describes a mismatch, not its cause or severity. An operator may have made a deliberate emergency repair. An autoscaler may have changed a field that another controller also manages. An admission policy may have mutated an object. A failed apply may leave only some resources updated. Treating every difference as malicious or every difference as harmless leads to poor incident decisions.

The OpenGitOps principles describe agents that continuously observe actual system state and attempt to apply desired state. The word “attempt” matters operationally. Reconciliation is a control loop, not a guarantee that every desired change succeeds immediately. Permissions, unavailable APIs, invalid manifests, dependency ordering, and health checks can prevent convergence. A healthy workflow exposes these conditions so an operator can distinguish a settled system from one that is retrying or blocked.

### Reconciliation and feedback

A reconciler repeatedly compares declared intent with observations and takes actions intended to reduce the difference. It then observes again. This creates a feedback loop: desired state influences actual state, and new observations inform the next decision. The controller does not normally infer the human reason behind a change. If a person changes a field through a direct console or command, the controller sees a difference and follows its configured policy.

The feedback loop can be continuous without being instantaneous. A source controller may first fetch a repository revision. A separate workload controller may then render and apply it. Health checks can delay a report of readiness. A webhook can prompt an early check, while periodic reconciliation remains important if a webhook is lost. For troubleshooting, identify which stage owns the delay instead of assuming “Git is down” or “the cluster ignored it.”

Drift is also distinct from a Git commit. A commit changes the declared source. A cluster-side edit changes actual state. When an approved commit changes the replica count from three to five, the source and cluster may briefly differ while reconciliation proceeds. That transient difference is expected. Drift usually refers to an actual-state change that is not represented by the controlling declaration or to a persistent mismatch that requires investigation.

### Ownership and competing controllers

Before correcting a mismatch, determine which system owns the field. For example, a deployment controller may own a workload template while a horizontal autoscaler owns the live replica count. If Git declares a fixed replica count and an autoscaler also writes it, the two controllers can repeatedly overwrite one another. The result is not useful convergence. Clarify ownership boundaries and configure the system so one authoritative mechanism controls each field.

A GitOps controller can manage a selected directory or resource set, not necessarily every object in a cluster. Objects outside that scope may be changed manually under separate procedures. Conversely, an object may be in scope but temporarily excluded by suspension, ignore rules, or an apply failure. The operator should check inventory and controller status before interpreting a missing update as drift.

| Observation | Likely interpretation | First response |
|---|---|---|
| Git revision changed, cluster has old value | Reconciliation has not completed or failed | Inspect source revision, controller events, and apply errors |
| Cluster changed, Git did not | Out-of-band edit or another controller owns the field | Identify actor and field owner, then record the intended result |
| Git and cluster agree, health is failing | Desired value converged but service is unhealthy | Investigate application health separately from drift |
| Values alternate between two settings | Competing writers or unstable input | Establish a single owner and remove conflicting automation |

## How it works in practice

The retailer’s declared workload currently requests three replicas. The operator temporarily set five to restore service. First, the incident lead records the resource, timestamp, actor, observed value, and reason. They do not immediately edit Git to match without checking whether the additional capacity is still needed. The service owner confirms that five replicas are required until a scheduled database maintenance window ends.

Next, the platform engineer checks the reconciler’s source revision and status. They verify that the controller is watching the intended repository path and cluster namespace. They inspect events for authorization failures, rejected fields, or health-check failures. If the controller is successfully reconciling the old revision, it may promptly return the workload to three. If that rollback would undermine incident mitigation, the team must commit an approved temporary target before allowing the controller to act.

A safe change can be reviewed and merged through the normal repository process. For illustration, a deployment fragment might be:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: payments
  namespace: production
spec:
  replicas: 5
```

This fragment communicates an intended value. It is not proof that five healthy replicas are running. The team checks the rendered configuration, ownership of the replica field, and the change approval before merge. After the controller observes the new revision, they confirm the applied object and readiness. If the platform uses an autoscaler, they instead configure an appropriate minimum and maximum there, and avoid declaring a conflicting fixed count as the authoritative live value.

When the incident ends, a second reviewed change restores the intended capacity policy. The team watches reconciliation and workload readiness, then closes the incident with links to the original emergency action, the two source revisions, and the observed results. This record explains why actual state differed and how the difference was resolved. It also gives auditors a way to trace an emergency operation without treating the console as a durable configuration store.

For a persistent mismatch, compare the live object with the rendered desired object. Check controller logs and events around the last attempted reconciliation. A failed health check may indicate that resources applied but the application did not become ready. A source-fetch error means the controller may still be using an older artifact. A permission error means it cannot apply some or all resources. Each condition has a different correction, and blindly repeating an apply can obscure the original failure.

### Evidence to capture

Capture the source revision, reconciliation condition, relevant event, resource identity, and observed field values. Avoid copying secret-bearing object output into a ticket. Record whether the discrepancy was accepted, corrected, or escalated. If a human must perform a break-glass action, record the expiry or follow-up that returns ownership to the normal workflow. This makes feedback operationally useful rather than merely automatic.

```oca-lab
{
  "id": "gitops-cgoa-005-ownership-branch",
  "type": "branch",
  "title": "Resolve replica ownership",
  "prompt": "Use controller and workload evidence to restore a clear, safe ownership path.",
  "start": "capacity-incident",
  "nodes": {
    "capacity-incident": {
      "prompt": "A retailer's payment service lost two replicas during a capacity incident. An operator scaled it up directly. The controller then returned the count to the repository value, and service latency rose again. What should the responder check first?",
      "choices": [
        {
          "label": "Scale the live workload higher again and suspend every controller managing the namespace.",
          "verdict": "avoid",
          "outcome": "The intervention is broad and likely temporary",
          "explain": "A live edit may be reversed again, while suspending all namespace controllers can affect unrelated services. First identify the specific owner and the evidence for the capacity limit."
        },
        {
          "label": "Confirm the target, declared replica value, controller owner and status, then compare workload and dependency signals around both changes.",
          "next": "durable-change",
          "verdict": "best",
          "outcome": "Ownership and impact are grounded in evidence",
          "explain": "The repeated change suggests the controller is enforcing its declared value, but it does not prove that value is suitable. Verify ownership and correlate replica count with service and dependency health before selecting a durable setting."
        }
      ]
    },
    "durable-change": {
      "prompt": "The workload and dependency metrics show that the higher count reduced latency. The owning team confirms the repository value is stale and approves a permanent increase. What should happen next?",
      "choices": [
        {
          "label": "Leave the source unchanged and schedule a script to patch the live count after every reconciliation.",
          "verdict": "avoid",
          "outcome": "Competing writers conceal the intended state",
          "explain": "A repeated script creates an avoidable fight with the reconciler and makes ownership unclear. Put the approved value in the source that owns the workload."
        },
        {
          "label": "Submit the replica change to the owning source for review, then verify the applied revision, replica count, readiness, and latency.",
          "verdict": "best",
          "outcome": "The approved intent and observed service result can be audited",
          "explain": "The evidence supports a lasting source change. Reviewing it in the owning repository makes the controller's desired value durable, and checking workload plus service signals confirms the result."
        }
      ]
    }
  }
}
```

:::predict gitops-cgoa-005: The payment service's live replica increase improved latency, but reconciliation restored the lower repository value and latency rose. The owning team has confirmed the source value is stale and approved a permanent increase. What is the durable correction?
Change the replica declaration in the owning repository through its normal review path. Then correlate the applied revision and live replica count with readiness, latency, and dependency health. The evidence supports a permanent desired-state change, not a recurring direct patch. Avoid adding a script that fights the reconciler, since that creates competing writers and obscures which value is authoritative.
:::

:::warning Common pitfalls
- **Calling every mismatch an incident.** A short interval between a commit and controller application is normal. Check status and the expected reconciliation path.
- **Assuming the controller understands intent.** It acts on declarations and policy, not on the operator’s unwritten reason for an emergency edit.
- **Changing Git to copy an unexplained live value.** Verify the actor, field owner, and service requirement before making the value authoritative.
- **Ignoring another controller.** Autoscalers and admission systems can write fields. Resolve ownership before expecting stable convergence.
- **Confusing application health with configuration drift.** Matching objects can still run an unhealthy service. Use health signals as separate evidence.
:::

:::exam-lens Exam focus
- Define state drift as a discrepancy between declared desired state and observed actual state.
- Explain reconciliation as repeated observation and attempted correction.
- Distinguish an approved source change from a direct system edit.
- Identify competing controllers and failed reconciliation as different causes of persistent mismatch.
:::

## Summary

- Desired state and actual state are separate observations.
- Drift signals a mismatch, but does not explain its cause.
- Reconciliation uses feedback to try to bring actual state toward declared intent.
- Controller status, events, scope, and field ownership narrow the diagnosis.
- Record emergency changes and return them to a reviewed source workflow.
