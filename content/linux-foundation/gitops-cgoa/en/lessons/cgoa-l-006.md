---
id: cgoa-l-006
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-terminology-3
lang: en
title: Diagnose a reconciliation feedback loop
summary: Use source, apply, and health evidence to locate why a reconciler has not converged.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps Principles
  checked: '2026-12-13'
  expect:
  - Software agents automatically pull
  - continuously observe actual system state
- url: https://fluxcd.io/flux/components/kustomize/kustomizations/
  title: Kustomization | Flux
  checked: '2026-12-13'
  expect:
  - health checks
  - suspended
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
A healthcare analytics team merges a reviewed configuration change that points a service to a new internal endpoint. The repository shows the new commit, but the production dashboard still reports the old endpoint and the service cannot reach its dependency. The on-call engineer needs to determine whether the controller has not fetched the revision, has failed to apply it, or has applied it while the workload remains unhealthy.
:::

## What you need to know

### The loop has observable stages

A reconciliation loop is easier to troubleshoot when divided into stages. First, a source mechanism retrieves or detects the desired revision. Next, a controller selects and renders the declared resources. It then compares desired objects with observations, attempts changes, and reports conditions. Finally, health checks and workload telemetry show whether the application behaves as expected. Implementations use different component names, but the questions are broadly similar: which revision is available, which objects are in scope, what action failed, and what does the system report now?

The OpenGitOps principles say that agents automatically pull desired-state declarations and continuously observe actual state while attempting to apply the desired state. This pull-oriented model reduces the need for a build system to hold broad credentials for every target environment. It does not remove identity, authorization, network, or repository availability concerns. The agent still needs a permitted path to its source and sufficient rights for the resources it manages.

Reconciliation is feedback, not a one-time deployment command. A controller observes after acting because APIs can reject requests, other actors can modify objects, and a workload can fail after its configuration is accepted. Conditions and events describe controller progress. Application metrics, readiness, and logs describe effects at a different layer. A successful apply should not be treated as proof that a service is healthy.

### Separate desired configuration from evidence

A repository commit is evidence of declared intent. It is not evidence that a specific cluster has fetched or applied it. A controller status tied to a revision is stronger evidence that source retrieval occurred. An applied-object observation shows that a resource field changed. A readiness condition or application probe shows whether the workload became usable. Keep these records distinct during diagnosis.

A stale display can also arise because the engineer is looking at the wrong cluster, namespace, application, or branch. Confirm target identity before changing access or restarting components. Then trace the revision and path configured for the reconciler. In a multi-environment repository, production may consume a generated artifact or a protected branch rather than the branch used for review. The visible merge alone does not establish that production watches that reference.

Some systems can be suspended or configured to ignore selected differences. These are policy controls. Suspension can be useful during a planned maintenance window, but it also means the normal loop is not actively advancing desired state. An ignore rule can be appropriate for a field owned by another controller, but broad ignore behavior can hide meaningful changes. Check for these controls before concluding that the reconciler is broken.

| Evidence | What it establishes | What it does not establish |
|---|---|---|
| Merge commit exists | A declaration was accepted into that Git ref | That production watches or fetched it |
| Source status names the commit | The source component retrieved that revision | That manifests rendered or applied |
| Apply condition is successful | The controller reports its apply step completed | That the service is healthy |
| Workload readiness is true | The platform reports a readiness condition | That every business transaction succeeds |
| Application telemetry is normal | Observed service behavior meets selected signals | That future reconciliation will remain successful |

### Convergence and non-convergence

A system converges when repeated control-loop activity brings relevant actual state into alignment with the declared target and the required health criteria. Convergence is scoped. A reconciler may manage only selected resources, while external systems own DNS, secrets, or cloud dependencies. A controller can report success for its scope while an upstream dependency remains unavailable.

Non-convergence can be temporary or persistent. A brief delay may reflect source polling, queueing, or workload startup. A persistent condition needs evidence-driven diagnosis. Typical categories include inaccessible source, invalid or unsupported configuration, insufficient permissions, API unavailability, dependency ordering, immutable fields, competing writers, or health-check failure. Avoid assuming a single universal retry schedule or status label because these vary by controller and configuration.

## How it works in practice

The on-call engineer starts with target identity. They verify the production cluster context, namespace, application, and Git reference from the deployment configuration. They compare the merge commit with the revision reported by the source component. If the source status is old, they inspect repository credentials, network access, branch selection, and source-controller events. They do not rotate credentials until logs indicate an authentication failure.

If the source has the new commit, the engineer checks whether the reconciler selected the expected path and whether rendering completed. A missing file, invalid schema, or wrong directory can prevent the intended object from appearing in the desired set. They inspect the controller’s conditions and events for the first failure, not only the latest repeating message. They also check whether reconciliation is suspended or a policy excludes the resource.

Suppose the manifest applies and the endpoint field is correct, but the service stays unhealthy. The investigation moves to workload-level evidence. The new endpoint may be unreachable because a network policy or DNS record was not updated. The pod can be ready at the Kubernetes level while the business dependency is failing. The team checks application logs and a safe connectivity probe, then proposes the missing dependency change through its owning repository. Reverting the endpoint without understanding the dependency could restore service briefly while reintroducing the original problem.

A useful incident worksheet is:

```text
Target: production / analytics namespace
Desired revision: 8f2d... on protected production ref
Observed source revision: 8f2d...
Rendered endpoint: https://api.internal.example
Applied endpoint: https://api.internal.example
Reconciler condition: apply complete
Workload readiness: true
Dependency probe: DNS resolves, TCP connection denied
Owner of network policy: platform-network repository
```

This evidence places the failure after configuration application and before successful dependency communication. The team files a change with the network-policy owner and tracks its own reconciliation separately. They do not label the incident “GitOps failed” when the declared endpoint reached the workload correctly.

After a correction, verify each stage again. Confirm the new revision, selected resources, apply result, live fields, readiness, and service-level probe. If the problem recurs, compare timestamps and revisions. Repeated oscillation often indicates multiple actors managing the same field or a generated value that changes on each render. A stable loop has one clear source of desired state for each managed field and observations that can explain each attempted correction.

### Safe operational controls

Use read-only inspection first. Avoid deleting controller state or forcing broad synchronization during an incident unless the failure mode and recovery procedure are known. A forced action can apply unrelated pending changes or remove resources if deletion behavior is enabled. For changes that affect service availability, use a small reviewed patch and observe the outcome. Keep secrets out of diagnostic transcripts, and record only the identity and status needed to explain the failure.

```oca-lab
{
  "id": "gitops-cgoa-006-stage-branch",
  "type": "branch",
  "title": "Locate the endpoint failure",
  "prompt": "Follow revision, apply, and health evidence in order before changing production.",
  "start": "revision-check",
  "nodes": {
    "revision-check": {
      "prompt": "A reviewed endpoint change is merged. Production still shows the old endpoint. The source status names the prior commit, while the repository contains the new commit. What is the best first investigation?",
      "choices": [
        {
          "label": "Confirm the production target and watched reference, then inspect source retrieval status, events, and access evidence for the new commit.",
          "next": "health-check",
          "verdict": "best",
          "outcome": "The earliest unverified stage is investigated",
          "explain": "The target reports the prior revision, so apply and workload health are downstream questions. Establish whether the correct production reconciler can see and fetch the intended reference before changing the endpoint again."
        },
        {
          "label": "Restart the application pods and force an apply before checking which revision production watches.",
          "verdict": "avoid",
          "outcome": "A downstream action is taken without revision evidence",
          "explain": "A restart cannot make an old source revision contain the merged change. Confirm target identity and source retrieval first."
        }
      ]
    },
    "health-check": {
      "prompt": "Production now reports the new revision and successful apply. The live endpoint is correct, readiness is true, but the dependency probe shows DNS resolution followed by a denied TCP connection. What should the responder do?",
      "choices": [
        {
          "label": "Keep the endpoint change, inspect the responsible network policy and service telemetry, and submit a scoped correction to its owning team.",
          "verdict": "best",
          "outcome": "The remaining failure is handled at the dependency layer",
          "explain": "Source retrieval and apply succeeded, and the endpoint is present. The denied connection points beyond GitOps application to a dependency path. Preserve the stage evidence and route a focused change to the policy owner."
        },
        {
          "label": "Revert the endpoint immediately because the service probe failed, without checking policy ownership.",
          "verdict": "avoid",
          "outcome": "A correct configuration may be rolled back while the cause persists",
          "explain": "The current evidence shows the new endpoint was applied and the connection is denied. Reverting can hide the network cause and restore an obsolete target."
        }
      ]
    }
  }
}
```

:::predict gitops-cgoa-006: Production reports the new revision and successful apply. The live endpoint is correct and readiness is true, but a dependency probe resolves DNS then gets a denied TCP connection. Which layer should the engineer investigate?
Investigate the dependency network path, including the policy and its owner, while retaining the evidence that source retrieval and apply succeeded. Readiness is not proof that the dependency is reachable. A scoped correction should go through the owning network configuration path, followed by checks of the reconciled policy, connection probe, and application behavior. Reverting a correct endpoint without investigating the denied connection can restore stale configuration and leave the underlying access failure unresolved.
:::

:::warning Common pitfalls
- **Treating a merged commit as a completed deployment.** Confirm the revision observed by the target controller and the applied object.
- **Restarting controllers before reading conditions.** Preserve the first failure evidence and correct its cause.
- **Stopping at a successful apply.** Verify workload readiness and a service-level signal separately.
- **Using the wrong target context.** Confirm cluster, namespace, source reference, and reconciler scope before remediation.
- **Ignoring suspension or ownership policy.** These controls may intentionally pause or delegate parts of the loop.
- **Forcing a broad sync to clear a warning.** Understand its impact and scope before triggering changes during production response.
:::

:::exam-lens Exam focus
- Describe the feedback path from source retrieval through observation and attempted correction.
- Distinguish source, render, apply, and health failures using evidence.
- Explain why successful reconciliation does not guarantee application health.
- Recognize suspension, scope, and competing ownership as relevant context.
:::

## Summary

- A Git commit records intent, while controller and workload evidence show what happened in a target.
- Reconciliation includes repeated observation and attempts to reduce differences.
- Diagnose the earliest failing stage before changing credentials or restarting controllers.
- Applied configuration and service health are separate facts.
- Recheck revision, resources, status, readiness, and service behavior after remediation.
