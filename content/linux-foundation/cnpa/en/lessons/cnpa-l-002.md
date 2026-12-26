---
id: cnpa-l-002
exam: cnpa
exam_version: Current CNCF CNPA curriculum, unversioned
objective_ids:
- cnpa-1.1
lang: en
title: Reconciliation and safe declarative change
summary: Follow the reconciliation loop from a changed desired value through controller action, status reporting,
  and operational verification.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/architecture/controller/
  title: Controllers
  checked: '2026-12-13'
  expect:
  - Each controller tries to move the current cluster state closer to the desired state
  - control loops
- url: "https://kubernetes.io/docs/concepts/overview/working-with-objects/"
  title: Declarative Management of Kubernetes Objects Using Configuration Files
  checked: '2026-12-13'
  expect:
  - "desired state"
  - configuration files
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
A healthcare software team owns a deployment that serves appointment requests. After a node failure, the deployment has fewer available Pods than specified, and an operator has also changed the live replica count during mitigation. The platform engineer must identify which value is approved, understand how controllers respond, and restore a controlled path to a healthy service.
:::

## What you need to know

### Reconciliation is a continuing control loop

A Kubernetes controller watches resources and takes action when needed to move current state closer to a desired state. The loop is not a one-time script that runs only when an operator enters `kubectl apply`. Controllers continue observing the objects they manage. A Deployment controller, for example, responds to a Deployment specification by ensuring that the appropriate ReplicaSet and Pods exist. Other components schedule Pods and run their containers.

This division matters during troubleshooting. The Deployment controller coordinates API objects; the scheduler, kubelets, and runtime do other work. An accepted change may remain unsatisfied because of capacity, image access, or failed readiness. Status and events help locate the blocker.

Controllers handle ongoing change as workloads are created, removed, rescheduled, and updated. Ask whether they can make progress. An external dependency or policy can block convergence, and repeatedly applying the same file will not fix that blocker.

### Desired and current state can differ for several reasons

A difference between intent and observation is not automatically an incident. It can be a normal transition during rollout, an API default, an external change, an unavailable dependency, or an accidental edit. Determine which case applies before changing values. Compare the repository, the live object’s spec, its status, relevant events, and the change record. This comparison separates the requested value from what components report and from what an operator may have modified.

Controllers manage specific resources and relationships. A Deployment controller manages its ReplicaSets, while a Job controller creates Pods and updates Job status. Owner references and labels help controllers distinguish objects, even when they share a type. Manually deleting a managed Pod may only cause its parent to create a replacement.

Some controllers interact with external systems. Cloud infrastructure, storage providers, quotas, and API access can affect convergence. Treat Kubernetes status as one source of evidence, then inspect the relevant integration signals.

### Ownership and source of truth

Every managed field should have a clear owner. A team may manage workload manifests through a Git repository, a deployment pipeline, or a platform API. The exact mechanism varies, but operators should know which workflow is authoritative before making a live edit. Multiple writers can produce confusing outcomes. One system may set a field while another repeatedly restores a different value. Agree on ownership boundaries and communicate deliberate exceptions.

An imperative emergency adjustment can be reasonable when service restoration requires immediate action. It should have a ticket, an owner, an expiration or review point, and a follow-up change to the durable configuration if the adjustment remains necessary. Without that follow-up, the next reconciliation or rollout may reverse the emergency action. Record both the operational reason and the final approved configuration so later teams do not mistake a temporary mitigation for policy.

Declarative management also does not mean every field must be copied into every file. Kubernetes applies defaults, controllers write status, and tools may manage selected fields. Avoid committing generated or sensitive values that the resource owner does not control. Use API references and the team’s field ownership conventions to determine which configuration belongs in the manifest.

## How it works in practice

The team’s approved checkout configuration asks for four replicas. During an incident, an operator directly scaled the Deployment to six. The node failure then left only three replicas available. Before applying anything, the engineer confirms the cluster context and namespace, checks the ticket, reads the manifest, and inspects the Deployment and its events.

```sh
kubectl config current-context
kubectl get deployment appointments -n patient-services -o yaml
kubectl get pods -n patient-services -l app=appointments
kubectl describe deployment appointments -n patient-services
kubectl get events -n patient-services --sort-by=.metadata.creationTimestamp
```

The live Deployment may show `spec.replicas: 6`, while the repository still requests four. Its status might show six desired, three updated, and three available, depending on rollout timing. The engineer should not infer that six is the approved steady state from the live spec alone. The incident record and source repository establish whether six was a temporary mitigation or a deliberate capacity decision.

The team checks whether three Pods are Pending, failing readiness, or unable to pull an image. If Pending Pods cannot schedule because the surviving nodes lack capacity, increasing the replica request further will not restore service. The operator may need to follow the incident plan for node recovery or traffic reduction. If Pods are running but failing readiness, inspect application logs and dependency health before treating the replica count as the cause.

Once service is stable, the service owner decides whether the normal target should remain four or become six. That decision is made with capacity and cost owners. A reviewed configuration change records the steady-state choice. If six was only needed for a short response, the team can restore four through its normal workflow after confirming capacity and load. This makes the live object and source configuration converge for an explicit reason.

The operator then observes the controller’s response rather than assuming success. Check the Deployment’s conditions, the ReplicaSet, Pod readiness, events, and application-level health. A Deployment progressing condition is useful evidence but does not prove that customers can complete a transaction. The application’s service checks and incident metrics complete the verification. Record the change revision, apply outcome, and health evidence in the ticket.

For a GitOps-managed environment, a repository change may be the correct steady-state adjustment. The sync controller applies a revision, then Kubernetes controllers reconcile workloads. If a value changes back, inspect delivery history and ownership settings to identify the active writer.

When a rollout is stuck, avoid deleting controller-managed objects as a first response. Collect evidence, identify the controller owner, and use the supported rollback or repair workflow. A ReplicaSet may preserve rollout history, while its Pods are disposable execution instances. Deleting the Deployment can remove the managed relationship and cause a wider outage. Any destructive operation requires understanding the object ownership and the consequences for dependent resources.

## Compare imperative action and reconciliation

| Work style | What triggers action | How later drift is handled | Best fit |
|---|---|---|---|
| One imperative edit | A person requests an operation | Usually requires another manual action | Immediate, bounded operational tasks |
| Declarative apply | A manifest is submitted | Kubernetes controllers continue managing resources | Managed object configuration |
| Delivery controller | A repository revision or policy change | It may resubmit declared configuration | Teams using that delivery model |
| Status and event review | An operator investigates behavior | Inspection alone makes no change | Diagnosis and verification |

Kubernetes controllers reconcile API objects. A separate delivery controller may synchronize objects from a repository. Identify the layer responsible for a changed value before deciding which workflow should restore it.

### Separate the writers before changing a value

The appointments incident contains at least three plausible explanations. Six replicas may be an intentional, approved response to a traffic increase. Six may be an undocumented console override that conflicts with the repository. Or the replica count may be correct while the node failure prevents the scheduler from placing replacement Pods. These explanations require different actions. Lowering the count could discard needed capacity; raising it could create more Pending Pods; repeatedly applying four could erase an active mitigation without restoring service.

The engineer builds a small evidence table in the incident ticket. The repository revision requests four. The live Deployment spec requests six. Its status says six desired and three available. The incident log says an operator scaled to six at 10:14, but the ticket has no expiry or follow-up owner. Pod inspection shows two Pending Pods with a scheduling event referring to insufficient node resources, while the three available Pods pass readiness. That evidence supports both an emergency override and a capacity constraint. It does not support blaming image pull or readiness for the two Pending Pods.

The resolution has two tracks. The incident commander and service owner first decide whether the three healthy Pods can safely carry the current traffic, using service metrics and the established response plan. The infrastructure owner handles node capacity or approved load reduction. Once stable, the service owner chooses the normal target with capacity evidence, records it in the repository, and synchronizes through the declared delivery path. The operator then verifies the Deployment, its Pods, and a representative appointment request.

The controller's role is to keep acting on stored intent; it cannot invent a safe capacity decision or resolve a missing infrastructure dependency. If the live count changes back after a sync, that is evidence of another writer, not proof that Kubernetes ignored the edit. Review the delivery controller's revision and field ownership. A clear owner for each field makes future reconciliation predictable and makes emergency deviations visible.


```oca-lab
{
  "id": "cnpa-002-reconcile-branch",
  "type": "branch",
  "title": "Resolve the replica mismatch",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Ticket evidence: the repository requests 4 replicas; the live Deployment requests 6 after a 10:14 incident action; status reports 6 desired and 3 available; two Pods are Pending with insufficient node resources; three are Ready. What should the responder do next?",
      "choices": [
        {"label": "Confirm current traffic and the incident decision with the owner, then have the infrastructure owner investigate the reported capacity constraint.", "next": "decision", "outcome": "The live override and scheduling evidence are preserved for separate decisions.", "verdict": "best", "explain": "The evidence supports an emergency scale change and a capacity problem. Verify whether six remains needed while investigating why two Pods cannot schedule."},
        {"label": "Immediately apply the repository value of 4 and close the incident because the manifest is authoritative.", "outcome": "An unverified live mitigation is removed while only three Pods are available.", "verdict": "avoid", "explain": "Source control identifies intended configuration, but the incident record and current service capacity must be reviewed before removing an active mitigation."}
      ]
    },
    "decision": {
      "prompt": "New evidence: traffic has returned to baseline, the owner confirms six was temporary, and the infrastructure team resolves the node capacity constraint. The service now has six Ready Pods. What closes the configuration gap safely?",
      "choices": [
        {"label": "Leave the repository at 4 and rely on the Deployment to remember the incident scale-up.", "outcome": "The durable source and chosen steady state remain inconsistent.", "verdict": "avoid", "explain": "A live value is not a durable record. A later apply or delivery sync can restore four without the incident context."},
        {"label": "Record the owner-approved steady state of 4 through the managed configuration path, then verify availability and an appointment request.", "outcome": "The approved target and observed service result are recorded together.", "verdict": "best", "explain": "The temporary need has ended, capacity is restored, and the owner confirmed the steady state. A reviewed update plus service verification closes both intent and outcome."}
      ]
    }
  }
}
```
:::predict The live replica count is six, the repository says four, and two requested Pods are Pending with an insufficient-capacity event. What should be verified before changing either replica value?
Confirm the incident owner's intent and current traffic, then investigate the scheduling evidence with the infrastructure owner. The live value may be a temporary mitigation, while the Pending condition is a separate capacity or placement issue. Applying four immediately could erase a needed response, and raising the count cannot create unavailable node capacity.
:::

:::warning Common pitfalls
- **Assuming reconciliation is immediate.** Controllers may need time and dependencies. Inspect conditions and events before repeating the request.
- **Treating a live value as approved policy.** Confirm the source configuration and incident record, especially after emergency changes.
- **Blaming the Deployment controller for every failure.** Scheduling, kubelet, image registry, admission, and application dependencies have separate roles.
- **Confusing Kubernetes reconciliation with GitOps synchronization.** Identify which controller or delivery tool owns the field being changed.
- **Deleting a Pod to repair its parent resource.** The parent controller may recreate it without solving the underlying issue.
- **Leaving an emergency override undocumented.** Set an owner and review point, then codify or revert the final value.
:::

:::exam-lens Exam focus
- Describe a controller as a control loop that moves current state toward desired state.
- Distinguish Kubernetes object reconciliation from repository synchronization.
- Identify common reasons a requested state may not converge.
- Select status, event, and owner evidence before changing a managed resource.
- Explain why unmanaged live edits can be overwritten by a declared configuration.
:::

## Summary

- Controllers continuously observe resources and act toward their desired state.
- Reconciliation can be blocked by dependencies, policies, capacity, or component failures.
- Kubernetes controllers and GitOps delivery controllers operate at different layers.
- Confirm the source of truth before changing a field with competing writers.
- Use status, events, related objects, and service checks to verify outcomes.
- Record emergency changes and reconcile the final approved value into managed configuration.
