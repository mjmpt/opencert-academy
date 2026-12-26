---
id: cgoa-l-027
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-tooling-3
lang: en
title: Choosing a reconciliation engine for a Kubernetes service
summary: Compare Argo CD and Flux by their reconciliation architecture, source handling, operational interface,
  and ownership boundaries.
origin: ai-draft
sources:
- url: https://argo-cd.readthedocs.io/en/stable/operator-manual/architecture/
  title: Argo CD architectural overview
  checked: '2026-12-13'
  expect:
  - continuously monitors running applications
  - repository server
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/
  title: Argo CD automated sync policy
  checked: '2026-12-13'
  expect:
  - Automated Sync Policy
  - CI/CD pipelines no longer need direct access
- url: https://fluxcd.io/flux/
  title: Flux documentation
  checked: '2026-12-13'
  expect:
  - Flux is a tool for keeping Kubernetes clusters in sync with sources of configuration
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
A regional health services company is standardizing deployments across three Kubernetes clusters. One team wants a visible application inventory and a central approval view. Another wants reconciliation resources managed alongside the platform configuration and operated through Kubernetes APIs. The platform lead must compare Argo CD, Flux, and other engines by control loop and team fit, not by assuming that one product name defines GitOps.
:::

## What you need to know

### The engine’s job

A reconciliation engine observes a declared target, reads the source that represents it, compares that target with live resources, and reports or performs actions to reduce the difference. The engine is not the Git repository, build system, or approval policy. It consumes outputs from those systems and operates with credentials that determine which cluster objects it can inspect or change. A useful design names each responsibility and its owner.

GitOps principles describe desired behavior rather than a required implementation. Several tools can implement continuous reconciliation. The exam objective asks you to recognize Argo CD, Flux, and alternative engines as tooling choices. Explain their roles without treating a specific interface or workflow as mandatory.

### Argo CD architecture

Argo CD exposes a user-facing API server used by its web interface, command-line client, and integrations. Its repository server maintains a local cache of source repositories and renders Kubernetes manifests from a repository URL, revision, path, and template settings. Its application controller watches application resources, compares live state to the target rendered from source, reports an OutOfSync condition, and can invoke synchronization actions. These pieces divide user interaction, source rendering, and cluster reconciliation.

An Argo CD Application identifies a source and destination and carries sync policy. This gives operators an application-level view across resources and can suit teams that need central status. The separation raises operational questions: who may modify Applications, which project limits destinations and source repositories, and which credentials can reach each cluster? A dashboard does not replace access control or review.

Automated sync is a policy choice. If enabled, Argo CD can sync when it detects differences between source manifests and live resources. In automated mode the CI system can update Git without having direct deployment access to the Argo CD API server. Automated sync does not inherently enable pruning or self-healing. Those are distinct policy settings. A team must deliberately decide how deleted manifests and direct cluster edits should be handled.

### Flux architecture

Flux is composed of controllers that reconcile Kubernetes custom resources. A source controller retrieves configured sources, while other controllers build, validate, and apply declared resources. Reconciliation settings are represented through Kubernetes objects, so teams can manage Flux configuration through the same review and access patterns they use for cluster resources. Flux CLI commands can inspect or prompt operations, but the control model is based on controllers observing resources and their referenced sources.

This component-oriented model can fit platform teams that want GitOps configuration itself represented in Kubernetes. It also means operators need to understand which custom resource expresses a source, which object applies configuration, and how dependencies affect reconciliation. A single status view may require combining the states of related objects. Diagnose the object that owns the failing stage instead of assuming every failure belongs to one generic deployment resource.

Flux and Argo CD both support source-driven reconciliation, but their APIs and operational abstractions differ. Both can run in a cluster and act on resources according to configured permissions. Neither automatically makes a repository trustworthy. Review who can alter source references, manifests, credentials, namespaces, and reconciliation policy. The least-privilege boundary should match the application or platform ownership model.

### Alternatives and selection criteria

Other engines and deployment controllers can participate in GitOps workflows. Some specialize in packaging or release promotion; others synchronize a source into a cluster. A tool qualifies here when it continually observes declared state and can report or correct divergence. A CI job that runs once after a commit supports delivery, but is not a continuous reconciler because it does not keep checking for later drift.

Choose based on operating constraints. Consider how the team represents applications, how manifests are rendered, whether controllers run inside or outside the target cluster, how multiple clusters are addressed, what status operators need, and which system owns rollback or promotion. Also examine maintenance, upgrade, backup, credential, and failure recovery procedures. A proof of concept should include source unavailability, invalid configuration, a denied API call, and a manual live edit so that both normal and failure states are understood.

| Decision area | Argo CD emphasis | Flux emphasis | Review question |
|---|---|---|---|
| Main abstraction | Application resources and an application status surface | Composable Kubernetes resources reconciled by controllers | Which unit matches team ownership? |
| Source rendering | Repository server renders a selected source revision | Source and apply controllers divide retrieval and application stages | Where will a rendering error appear? |
| Configuration management | Application and project policy define source and destination | Custom resources can describe sources and reconciliation | Who is allowed to change these objects? |
| Automation | Automated sync policy controls automatic synchronization | Controllers reconcile configured resources | What happens after a direct cluster edit? |
| Integration | API, CLI, web UI, and webhook paths are available | Kubernetes APIs, CLI, events, and notification components are available | Which interfaces are needed for operations? |

## How it works in practice

The health services company chooses Argo CD for the application teams because they need an application-level status view. The platform group keeps cluster bootstrap configuration in Flux because it already manages platform resources declaratively. This is a deliberate split, not a requirement to install both tools. The teams first define ownership so that two controllers cannot manage the same object fields or repeatedly overwrite each other.

For an Argo CD application, a review might check source, revision, destination, and automated behavior. The following is a fragment, not a complete Application manifest:

```yaml
spec:
  source:
    repoURL: https://git.example.invalid/health/apps.git
    targetRevision: main
    path: regions/east/claims
  destination:
    server: https://kubernetes.default.svc
    namespace: claims
  syncPolicy:
    automated:
      enabled: true
      prune: false
      selfHeal: false
```

The reviewer confirms that the repository and path are intended, that the destination is the correct cluster, and that automated synchronization is enabled while deletion and self-healing remain disabled. The team then verifies actual behavior in a nonproduction namespace. In particular, it tests what status appears after a manifest changes and how an operator handles an out-of-band edit. This makes policy explicit instead of relying on an assumed default.

For the Flux-managed platform area, the team separates source retrieval from application reconciliation. It inspects the status of both objects when a change is delayed. A source failure suggests repository access, authentication, or revision trouble; an apply object failure may instead point to rendering, validation, dependency, or API authorization. Events and controller logs provide evidence for the relevant stage. The on-call runbook records the object names and commands used to inspect them, without copying credentials into incident tickets.

Before expanding either tool, the lead documents ownership by namespace, source path, and object set. A policy review identifies which controller service account can write each resource type. A change to a source URL or destination receives the same scrutiny as a change to the workload because it can redirect a controller’s authority. The team also tests controller outage behavior: existing workloads continue according to Kubernetes behavior, while new repository changes wait until the controller can resume. Recovery should not require an undocumented manual push.

:::predict The application dashboard shows an Argo CD application as OutOfSync. The repository server rendered the expected revision, and the application controller event records a forbidden response when updating a resource in the `payments` namespace. A Flux controller manages a separate `platform` namespace. Is changing engines the evidence-based first response?
No. The evidence points to an authorization boundary in the Argo CD application controller's target namespace. Confirm the intended destination, service identity, and narrowly scoped permission for the reported resource operation. The healthy render makes a source rendering defect less likely, while the Flux controller's separate namespace is not implicated by this event. Switching engines would not by itself correct a denied API request and could add competing ownership. Resolve the ownership and access policy, then observe the same application revision and resource status. Use engine selection to fit operational needs, not as a substitute for locating the failed reconciliation stage.
:::

:::warning Common pitfalls
- **Treating a familiar interface as the definition of GitOps.** Compare reconciliation behavior and ownership, not dashboard appearance.
- **Assuming automated sync means pruning.** Check the separate settings for deletion and live-edit correction.
- **Giving a controller broad cluster-admin rights for convenience.** Match write privileges to the resources and namespaces it owns.
- **Having two engines manage the same fields.** Assign exclusive ownership or define a safe handoff before enabling both controllers.
- **Debugging only the final apply object.** In component-based systems, locate the failed source, render, dependency, or apply stage.
- **Calling a commit-triggered job a reconciler.** Confirm that some controller continues to observe and report drift after the job exits.
:::

:::exam-lens Exam focus
- Identify the roles of the Argo CD API server, repository server, and application controller.
- Describe Flux as cooperating controllers that reconcile Kubernetes resources from sources.
- Compare application-oriented and composable-resource operating models.
- Distinguish a continuous reconciler from a one-time CI deployment job.
- Evaluate controller scope, source trust, and ownership when selecting a tool.
:::

## Summary

- Reconciliation engines compare a declared target with live resources and report or correct differences.
- Argo CD separates its API, source rendering, and application reconciliation responsibilities.
- Flux represents source and apply stages with cooperating controllers and Kubernetes resources.
- Automated synchronization, pruning, and self-healing are distinct decisions in Argo CD policy.
- Tool selection should follow operational boundaries, access controls, and status needs.
