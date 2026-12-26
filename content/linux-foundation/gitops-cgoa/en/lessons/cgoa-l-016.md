---
id: cgoa-l-016
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-related-practices-1
lang: en
title: Configuration as Code gains a control loop in GitOps
summary: Compare versioned configuration with the pull, reconciliation, and feedback practices that make it GitOps.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps principles
  checked: '2026-12-13'
  expect:
  - desired state expressed declaratively
  - Software agents automatically pull the desired state declarations
- url: https://fluxcd.io/flux/concepts/
  title: Flux core concepts
  checked: '2026-12-13'
  expect:
  - Sources produce an artifact
  - Reconciliation refers to ensuring that a given state
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/
  title: Argo CD automated sync policy
  checked: '2026-12-13'
  expect:
  - By default, changes that are made to the live cluster will not trigger automated sync
  - selfHeal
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
A regional retailer keeps Kubernetes deployment settings in a Git repository and reviews every change through a pull request. The platform team calls this Configuration as Code, but different clusters still require an operator to run deployment commands manually. A new audit asks how the team can make the approved configuration arrive consistently and how it can detect later changes made directly to a cluster.
:::

## What you need to know

### Configuration as Code

Configuration as Code (CaC) represents system configuration in files that can be reviewed and reused. Those files may define application settings, infrastructure parameters, policy, or deployment manifests. Storing them in version control gives a team a history of proposed and accepted changes. Reviewers can discuss a diff, test it, and identify who approved it.

CaC improves repeatability, but a repository by itself does not deploy anything. A person might copy a file to a server, run a script, or invoke a deployment command after approval. Those steps can be reliable, but they are a separate execution process. A repository may also contain configuration that is stale, incomplete, or never applied to a target. Version history records intent and collaboration; it is not direct evidence that a running service matches a particular commit.

### What GitOps adds

GitOps uses declarative desired state as the managed system’s source of truth and applies a set of operational principles. Desired state is versioned, agents pull it automatically, and software agents continuously observe actual state and attempt to apply the desired state. The repository is therefore connected to an active control process, rather than only serving as a place to store configuration.

The pull model has a practical security and operational consequence. A controller in or near a cluster can retrieve an approved revision and use its own scoped credentials to apply it. A central CI job does not necessarily need broad, long-lived credentials to push into each target. Pull does not eliminate credential risk: repository credentials, controller service accounts, and permissions still need protection. The team should grant the controller only the scope needed to manage its declared resources.

GitOps is not defined by a specific product or by Kubernetes alone. It is a method and a set of principles that can be implemented with different controllers and state stores. Flux and Argo CD are examples in the Kubernetes ecosystem, but their APIs and defaults differ. A team should reason from the desired behavior and verify the selected tool’s policy rather than treating a command or product name as the definition.

### The relationship between practices

CaC and GitOps overlap in their use of declarative files and reviewable changes. CaC can exist without GitOps when the files are stored and applied manually or by a push-based job. GitOps normally uses configuration managed as code, but adds automatic pull and continuous reconciliation. The terms describe related levels of operating discipline, not competing file formats.

Configuration management products can also apply declared configuration to machines on a schedule or through an agent. That may share reconciliation ideas with GitOps. To decide whether a workflow follows GitOps principles, ask where desired state is versioned, which agent pulls it, how the target is compared with that state, and what feedback reports divergence. A scheduled script that reads a repository can automate configuration without implementing all these controls. Labels matter less than the actual flow and its ownership model.

### CI and configuration delivery

Continuous integration (CI) can validate a proposed configuration: parse manifests, run policy checks, build a package, or run tests. CI helps decide whether a revision is eligible for deployment. In a pull-based GitOps design, the reconciler discovers and applies a revision after it becomes available in the configured source. CI may create a pull request that updates an image tag or promote a tested artifact between environments. The controller then pulls the merged desired state.

These roles can be combined in one platform, but they remain conceptually distinct. A green CI run does not prove a cluster applied the revision. A healthy controller does not prove that the code passed the organization’s required tests unless those checks gate the source change. A complete delivery path connects validation, approval, source revision, reconciliation status, and runtime health.

## How it works in practice

The retailer currently stores a deployment manifest in `clusters/east/storefront.yaml`. Its review process ensures the change is understandable, and CI checks YAML syntax. An operator then runs a command from a workstation to apply the file. This is CaC with validation and manual delivery. To introduce a GitOps reconciler, the team maps the repository path to a controller resource, configures the controller’s source access, and defines the scope and sync policy.

The change process becomes:

1. A developer proposes an image update in a branch.
2. CI checks the manifest, policy, and image reference.
3. A reviewer approves the pull request; merge creates the accepted source revision.
4. A controller pulls that revision and renders the configured path.
5. The controller compares target resources, applies differences, and reports the observed revision and health.
6. Later changes to managed live fields can be detected; the configured policy determines whether the controller corrects them automatically.

An illustrative policy excerpt for Argo CD shows the distinction between automated sync and self-healing:

```yaml
spec:
  syncPolicy:
    automated:
      enabled: true
      selfHeal: true
```

This fragment is illustrative and omits the Application source and destination. Exact schema and version behavior must be checked against the installed release. Automated sync means the controller can apply eligible Git changes without an operator initiating each sync. Self-heal concerns live drift: Argo CD documents that live-cluster changes do not trigger automated sync by default, and its selfHeal option enables automated sync when live state diverges from Git. Pruning is a separate choice because it can delete managed resources removed from source.

The retailer should test the workflow first in a non-production cluster. Confirm that the controller can read the repository, that its target namespace is correctly bounded, and that its status identifies the expected commit. Make a harmless controlled live edit to a managed field and observe whether the selected policy detects or corrects it. Then test an invalid manifest and a denied API operation. The goal is to learn whether feedback is actionable, not merely to prove a successful install.

For production, retain the pull request and CI results as evidence of validation and approval. Retain the controller’s applied revision and health condition as evidence of delivery. Use application-level checks for customer impact. If the team has emergency manual procedures, document when those procedures are allowed and how operators return the durable configuration to Git. Otherwise, a correct reconciliation loop may reverse a temporary change before responders understand why.

### Comparison

| Practice or control | What it provides | What it does not prove alone |
|---|---|---|
| Configuration files in Git | Review history and repeatable declarations | That a target has applied the current revision |
| CI validation | Evidence that configured checks passed for a revision | That the controller retrieved or applied it |
| Pull-based reconciler | Automated retrieval and application within its scope | That service behavior meets user needs |
| Drift correction policy | A response to live changes outside desired state | That every correction is safe or authorized |
| Runtime health monitoring | Evidence about application behavior | That configuration history and approvals are complete |

:::predict A retailer’s repository has a reviewed manifest and green syntax checks. An operator still applies it manually. A later live edit persists because automated sync is enabled but self-healing is not. Which part is configuration as code, which part is GitOps delivery, and what evidence establishes whether drift correction is configured?
The files and review history are configuration as code. The controller pulling an approved revision and applying it is the GitOps delivery path. A persistent live edit is consistent with automated sync that does not self-heal live drift. Verify the installed policy and controller status instead of inferring behavior from a green sync. Change drift correction through review, then make a controlled non-production edit and observe the response. Retain the source revision and controller condition as delivery evidence, and check runtime health separately.
:::

:::warning Common pitfalls
- **Calling any configuration repository GitOps.** Check whether an agent pulls state and reconciles the managed target.
- **Assuming version control applies files.** Identify the delivery actor and the evidence that confirms application.
- **Treating CI and reconciliation as the same job.** CI validates or prepares revisions; a reconciler applies desired state and reports target status.
- **Assuming pull means no credentials.** The controller still needs protected source access and narrowly scoped target permissions.
- **Enabling self-heal and prune as one undifferentiated switch.** Drift correction and deletion of removed objects are distinct policy decisions.
- **Using a green sync as a service health guarantee.** Confirm rollout conditions and user-facing service checks separately.
:::

:::exam-lens Exam focus
- Explain that CaC stores configuration as reviewable files, while GitOps adds an agent-driven operating loop.
- Identify automatic pull, continuous reconciliation, and feedback as core distinctions.
- Separate CI validation from a reconciler’s application of desired state.
- Understand that product settings for auto-sync, self-heal, and pruning express different behaviors.
- Evaluate the source, target ownership, credentials, and runtime evidence in a proposed workflow.
:::

## Summary

- CaC makes configuration reviewable and repeatable, often through version control.
- GitOps connects versioned declarations to agents that pull and reconcile them.
- A commit and a successful CI run do not by themselves prove target convergence.
- Reconciliation status and service health provide different evidence.
- Scope, credentials, emergency procedures, self-healing, and pruning need explicit policy.
