---
id: cgoa-l-014
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-principles-3
lang: en
title: Let the in-environment agent pull approved state
summary: Design pull-based delivery so an agent retrieves desired state using bounded credentials.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps Principles
  checked: '2026-12-13'
  expect:
  - Software agents automatically pull the desired state declarations from the source
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/
  title: Argo CD Automated Sync Policy
  checked: '2026-12-13'
  expect:
  - the pipeline makes a commit and push to the Git repository with the changes to the manifests
  - CI/CD pipelines no longer need direct access to the Argo CD API server to perform the deployment
- url: https://fluxcd.io/flux/concepts/
  title: Flux Core Concepts
  checked: '2026-12-13'
  expect:
  - The origin of the source is checked for changes on a defined interval
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A software company deploys customer billing services to a private Kubernetes cluster. Its security review finds that the external CI runner holds credentials that can change production resources. The platform team wants CI to validate and publish reviewed configuration while an agent inside the cluster retrieves approved desired state and performs delivery.

## What you need to know

### Pull describes who initiates access

In a pull-based GitOps arrangement, an agent in or near the managed environment initiates requests to retrieve desired state from a source. The source might be Git, an OCI registry, or another supported store. The agent observes changes and applies the declared configuration according to its policy. OpenGitOps states that software agents automatically pull desired state declarations from the source.

This describes the direction of the configuration retrieval. It does not mean that no traffic ever enters the cluster, that the system needs no credentials, or that every change is automatically approved. The cluster still needs network access to the source, and the agent needs permissions to read it. The controller also needs permissions to modify resources inside its management boundary. Use separate, scoped identities and protect source credentials. Pull can reduce the need for an external CI system to hold production write credentials, but it does not remove access-control design.

### CI and the reconciler have different jobs

A CI pipeline can run tests, validate manifests, build an image, scan artifacts, and open or update a pull request. After review and merge, the desired-state source contains the approved version. A reconciler then retrieves that state and applies it. Argo CD documents this model: the pipeline commits and pushes manifest changes to the tracked Git repository, while it need not have direct access to the Argo CD API server for deployment.

The separation creates a clear boundary. CI produces evidence and proposes or publishes changes. The in-environment controller watches the approved source and manages the target resources. CI may still need credentials to publish an artifact or update a repository. Those credentials should be limited to their purpose. A compromised build runner should not automatically gain broad cluster administration if the architecture can avoid that privilege.

### Polling, events, and convergence

A pull agent commonly checks a source on an interval, and some systems can also use a webhook or notification to prompt an earlier check. Flux describes sources as checked on a defined interval, with a new artifact produced when a matching newer version is available. The interval affects how quickly the agent notices a change. It is not a guarantee that an application becomes healthy within that period. Rendering, API admission, scheduling, image pulls, and readiness all affect the result.

Pulling desired state and reconciling actual state are related but separate actions. Retrieval obtains a revision or artifact. Reconciliation compares managed resources with that desired content and attempts to apply differences. A source may be reachable while reconciliation fails because the manifest is invalid or the controller lacks permission. A healthy Git poll therefore does not prove a successful rollout. Inspect source status, controller events, resource health, and application telemetry.

### Pull and push trade-offs

A push deployment sends a change from an external system toward the target environment. A pull design lets the target-side agent initiate retrieval. Network teams may prefer this arrangement when inbound connectivity to private clusters is restricted. It also centralizes reconciliation near the resources being managed. Push can still be appropriate when an organization has a controlled deployment service and clear credential boundaries. The principle does not prescribe one specific product or network topology.

Pull systems have their own operational dependencies. The agent must remain available, have source connectivity, trust the source identity, and possess adequate but limited cluster permissions. If the source is unavailable, the current workload usually continues running, but new desired changes cannot be fetched. This is a degraded delivery path, not proof that the application itself has stopped. Alert on stale source revisions and failed reconciliation so operators know whether the cluster is converged to current approved intent.

### Comparison

| Concern | Pull-based delivery | Push-based delivery |
|---|---|---|
| Initiator of deployment configuration access | Agent retrieves from source | External pipeline or service sends changes toward target |
| Typical credential location | Source-read identity at the agent; target permissions at controller | Deployment credentials held by sender, plus target authorization |
| Private network fit | Often fits restricted inbound access when outbound source access is allowed | Requires a reachable deployment path into the target boundary |
| Main operational check | Source freshness and controller reconciliation status | Sender result and target-side rollout status |
| Security decision | Scope agent and source credentials | Scope pipeline identity and deployment credentials |

## How it works in practice

The billing team configures CI to run schema checks and manifest validation on each proposed change. A pull request review approves the new configuration and image digest. After merge, the in-cluster agent retrieves the tracked revision. Its controller applies the desired resources, reports status, and continues checking for later changes. CI has repository permissions appropriate to its build and update tasks, but it does not receive a cluster-admin kubeconfig.

A simplified Argo CD automated sync policy can be represented as:

```yaml
spec:
  source:
    repoURL: https://git.example.org/platform/billing-config.git
    targetRevision: main
    path: clusters/prod/billing
  destination:
    server: https://kubernetes.default.svc
    namespace: billing
  syncPolicy:
    automated: {}
```

This fragment is illustrative and omits the surrounding Application fields, authentication, and project policy. A moving target such as `main` means the controller follows the current branch tip. A release process that requires an explicitly pinned revision should select a stable revision according to the product’s supported configuration and the team’s promotion process. Do not copy the snippet as a complete production manifest.

For a real rollout, verify the chain in order. Confirm the pull request passed required checks and received the required review. Confirm the merge created the intended source revision. Check that the agent can authenticate to the source and has fetched the revision. Then inspect synchronization status, Kubernetes events, readiness, and service-level indicators. If the agent cannot reach the source, investigate DNS, egress policy, TLS trust, and repository credentials. If it fetched successfully but resources are not healthy, inspect rendering errors, admission denials, quota, scheduling, and image availability.

A direct CI deployment may remain in use for a system that has not adopted an in-cluster reconciler. Treat the migration as a credential and ownership change. First establish the repository structure, controller permissions, and drift policy. Test against a nonproduction namespace. Remove obsolete write credentials only after the new path is proven and its emergency procedures are documented. Do not run two independent deployment authorities against the same resources without defining which one owns the desired state.

## Common pitfalls

- **Equating pull with approval.** Protect the source with review and policy checks before the agent can consume production changes.
- **Giving the agent broad permissions by default.** Scope its source access and cluster role to the resources it manages.
- **Assuming CI has no credentials in a pull model.** CI may still need repository or artifact-publishing access; limit each identity.
- **Treating a successful fetch as a healthy deployment.** Check reconciliation, resource readiness, and application signals.
- **Ignoring source staleness during an outage.** Alert on repeated fetch failures and old observed revisions.
- **Running competing deployment controllers.** Define ownership and migration sequencing before enabling reconciliation.

## Exam focus

- Identify the agent as the component that automatically retrieves desired declarations.
- Explain how pull-based delivery changes credential placement and network initiation.
- Separate CI validation and source updates from controller reconciliation.
- Diagnose source-fetch success separately from application convergence.

## Summary

- Pull means the managed-environment agent initiates retrieval from a configured source.
- CI can validate and publish approved changes without direct production deployment access.
- Retrieval freshness and resource reconciliation are separate operational signals.
- Pull reduces some inbound access needs but still requires scoped identities and connectivity.
- A migration needs explicit resource ownership to avoid competing deployment authorities.
