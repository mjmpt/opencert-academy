---
id: cgoa-l-017
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-related-practices-2
lang: en
title: Connecting infrastructure as code to GitOps
summary: Use infrastructure as code to declare infrastructure, and GitOps reconciliation to keep managed infrastructure
  aligned with reviewed state.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps principles
  checked: '2026-12-13'
  expect:
  - Versioned and Immutable
  - Software agents automatically pull the desired state declarations from the source.
- url: https://developer.hashicorp.com/terraform/intro/core-workflow
  title: Core Terraform workflow overview
  checked: '2026-12-13'
  expect:
  - Author infrastructure as code.
  - When the feedback loop of the Write step has yielded a change that looks good
  - Provision reproducible infrastructure.
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/
  title: Argo CD automated sync policy
  checked: '2026-12-13'
  expect:
  - Automated Sync Policy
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
A regional retailer is opening a distribution site. Its platform team uses Terraform to create networks and Kubernetes clusters, while application teams deploy services. A console-created firewall rule disappeared during an infrastructure run, and a manually changed image was overwritten during reconciliation. The change manager asks how infrastructure as code (IaC) relates to GitOps and where each system should own desired state.
:::

## What you need to know

### IaC describes infrastructure intent

Infrastructure as code is the practice of describing infrastructure with machine-readable files that can be reviewed and versioned. Terraform configuration, for example, describes resources and their relationships. A plan compares configuration with Terraform's recorded state and provider observations, then previews proposed changes. An apply performs an approved plan. The configuration is not itself a live control loop. Running a plan does not continuously watch the cloud account, and a successful apply does not guarantee that another operator will not make a later console change.

IaC can provision foundational components such as networks, clusters, databases, access policies, and DNS. It can also manage application platform resources when a provider exposes them. The useful boundary is ownership. A resource should have one authoritative management path. If Terraform and a Kubernetes reconciler both try to own the same field, one may repeatedly undo the other's work. Split responsibilities by resource or field, document that split, and make the transition explicit when ownership changes.

### GitOps adds a reconciliation operating model

OpenGitOps describes desired state as declarative, versioned and immutable, automatically pulled by agents, and reconciled against actual state. The repository is a source for desired state, not a command log. An agent observes the managed system and attempts to make it match that declaration. This creates a continuing control loop after the initial deployment. A change to a committed declaration can cause the agent to take action, so repository access and review rules become operational controls.

IaC and GitOps overlap because both can place declarations in version control and use automated changes. They are not synonyms. IaC describes how code manages infrastructure resources. GitOps describes how agents consume versioned desired state and continually compare it with reality. A team may use Terraform with a reviewed plan and apply workflow without a continuously running GitOps agent. A team may use GitOps for Kubernetes workloads while another IaC tool provisions the cluster. Some platforms can reconcile infrastructure resources from Git, which combines the approaches, but the boundary and ownership still need to be clear.

Terraform's write, plan, apply loop is usually initiated by a person or workflow. The plan previews a proposed change, and apply provisions it. GitOps controllers such as Argo CD observe configured Git sources and cluster state, then sync differences according to policy. That control loop only covers resources it manages. It does not replace Terraform's state model.

### State, drift, and authority

Terraform state maps configuration addresses to remote objects and records attributes used to plan future actions. A GitOps controller typically compares rendered repository declarations with live objects in its target system. These are different views of state. A cloud console edit may appear as Terraform drift when a later plan reads the changed field. A Kubernetes edit may appear as an out-of-sync difference to a controller. Detection depends on the system observing the field and the resource being in its scope.

When drift appears, do not immediately assume the right response is to overwrite it. First identify whether the change is an approved incident fix, an unauthorized change, or a harmless normalization by an API. If it is intended to remain, update the authoritative declaration and review the resulting plan or manifest change. If it was temporary, restore the declared value through the normal workflow. During an incident, an emergency edit may be necessary, but it should be recorded and reconciled afterward so the next run is predictable.

Immutable state means that a prior reviewed version remains identifiable. Infrastructure can still change, but teams create a new commit instead of silently rewriting the only record. Pinning a source revision and recording an image digest improve traceability. Avoid mutable tags where deployment requires a stable input.

### Choosing a useful boundary

The split is a design choice, not a universal rule. A platform may use Terraform for cloud resources and GitOps for both workloads and selected infrastructure custom resources. Another team may run Terraform from a controlled pipeline and use GitOps only for applications. Keep dependencies explicit. For example, the cluster must exist and expose the controller before that controller can reconcile workloads into it. Document bootstrap and teardown responsibilities, credentials, state backends, and recovery steps.

| Work item | IaC workflow commonly handles | GitOps workflow commonly handles |
|---|---|---|
| Cloud network and cluster creation | Resource declarations, plan review, apply, state protection | May reconcile these only when a suitable agent and ownership model exist |
| Kubernetes application rollout | Can create selected resources through a provider | Pulls manifests, compares live state, and syncs according to policy |
| Drift response | Refreshes provider-visible data during planning | Reports or reconciles differences within the controller's scope |
| Change evidence | Commit, plan, approval, and apply result | Commit or immutable revision, reconciliation status, and audit events |

## How it works in practice

The retailer decides that Terraform owns the virtual network and cluster, while Argo CD owns application resources inside the cluster. The team first codifies the firewall rule that was added through the cloud console. It reviews the Terraform plan to confirm that the rule will be retained and that no unrelated resources are replaced. Only an authorized operator or pipeline applies the plan. State access remains limited because state can contain sensitive attributes and is needed for subsequent changes.

For the application change, the build pipeline tests the service and publishes an image using a unique digest. It updates a deployment manifest in a separate configuration repository. The merge request reviewer checks both the manifest diff and its target environment. After merge, Argo CD observes the new Git revision and applies the desired state, subject to the configured sync policy. The pipeline does not need to hold permanent credentials to the production cluster merely to change the desired image.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: inventory-api
  namespace: retail
spec:
  replicas: 3
  selector:
    matchLabels:
      app: inventory-api
  template:
    metadata:
      labels:
        app: inventory-api
    spec:
      containers:
        - name: api
          image: registry.example.invalid/inventory@sha256:0123456789abcdef
```

The example shows a desired replica count and an immutable image reference. It is a manifest, not a complete security policy. The team must separately define image provenance, namespace access, resource limits, health checks, and rollout behavior. A deployment can be syntactically valid and still be unsafe. Admission controls and review checks should assess the requirements of the service.

If the live deployment is edited manually, the controller reports a difference if it observes the changed field. A self-healing policy may restore the repository value. The operator should not keep repeating console edits, because the controller will continue to restore declared state. Instead, investigate why the manifest is wrong, make a reviewed repository change, and observe the reconciliation result. If the production change was an emergency workaround, record its reason and convert or revert it through the source repository.

:::predict A team has an infrastructure plan proposing three network changes and a GitOps controller managing application manifests. After the infrastructure job succeeds, the controller reports its source is current, but one service endpoint cannot connect. Does healthy GitOps status establish that the infrastructure change completed correctly?
No. The controller status covers the resources and source it manages. It does not validate an independent infrastructure job or end-to-end connectivity. Compare the approved plan with the job result and actual network state, then inspect the endpoint path and service checks. A successful plan is not an applied change, and an applied infrastructure change is not a healthy application path. Keep ownership and evidence clear across infrastructure delivery and application reconciliation.
:::

:::warning Common pitfalls
- **Calling every configuration repository GitOps.** Git storage alone is insufficient. Identify the agent that pulls state and continuously compares it with the managed system.
- **Letting two controllers own the same field.** Assign ownership by resource or field, then review provider and controller behavior where boundaries meet.
- **Expecting Terraform plans to reconcile continuously.** Plans are workflow actions. They do not become a persistent controller unless another system schedules and operates them.
- **Assuming GitOps provisions every dependency.** A controller cannot reconcile a cluster that does not exist. Keep bootstrap responsibilities explicit.
- **Treating a live change as the new desired state automatically.** Decide whether the change was approved, codify it when appropriate, and preserve the incident record.
- **Using a mutable artifact reference.** Prefer an immutable version or digest where reproducible deployment matters, then track the source commit that selected it.
:::

:::exam-lens Exam focus
- Explain how IaC gives infrastructure resources declarative, reviewable definitions.
- Distinguish a plan and apply workflow from continuous agent reconciliation.
- Identify when IaC and GitOps can complement each other in one delivery path.
- Recognize the risk of overlapping ownership and unmanaged drift.
- Describe why source history and immutable inputs support controlled change.
:::

## Summary

- IaC describes and manages infrastructure through versioned configuration and a tool-specific lifecycle.
- GitOps uses agents to pull versioned desired state and continuously compare it with actual state.
- Teams can combine these practices when they assign clear ownership and dependencies.
- Terraform state and a GitOps controller's live comparison are related but distinct records.
- Resolve drift through the authoritative declaration, with incident context and review preserved.
