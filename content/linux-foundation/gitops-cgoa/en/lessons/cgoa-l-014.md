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

:::brief Scenario
A software company deploys customer billing services to a private Kubernetes cluster. Its security review finds that the external CI runner holds credentials that can change production resources. The platform team wants CI to validate and publish reviewed configuration while an agent inside the cluster retrieves approved desired state and performs delivery.
:::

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

### Worked case: separate source access from target authority

A security review finds that a shared CI runner can update production workloads in a private billing cluster. The platform team proposes moving reconciliation to an in-cluster agent. Before migration, they map the existing identities: CI can write manifests and use a deployment credential; the cluster agent will need source read access and target permissions; reviewers approve production changes. The team also records the current resource owner and an emergency path. Without that map, removing one credential could leave an outage path or create two controllers with overlapping authority.

During the pilot, CI validates a proposed manifest and publishes an image. Reviewers approve the repository change. The in-cluster agent can resolve the repository host and establish TLS, but source status reports an authentication failure. One explanation is a bad credential; another is a repository path that denies the agent identity. The repository audit shows that the identity is valid but has read access only to the development project. The team narrows the needed scope and grants read access to the billing configuration repository. It does not reuse CI’s write credential.

After retrieval succeeds, the controller reports that the desired revision is current, but an attempted update is denied by target authorization. This evidence shows that source access and cluster permissions are separate controls. The platform owner reviews the target role against the resources the agent is expected to manage, grants only the required scope, and tests in the pilot namespace. The operator then checks synchronization status, resource readiness, and billing telemetry. CI’s old deployment credential is removed only after the pilot path is proven and ownership is clear.

The migration also checks failure behavior. If the source becomes unavailable, existing workloads may continue while the agent cannot retrieve newer intent. The on-call team needs a stale-revision alert and a documented way to determine the last applied revision. If the agent is healthy but a rollout fails, its status and target events should distinguish admission, quota, scheduling, image retrieval, and readiness. These signals make the pull model supportable instead of merely changing where credentials live.

The final review records which identity reads source, which identity can update target resources, who approves the repository change, and who can authorize emergency action. It also confirms there is one declared owner for the managed resources. Removing CI’s direct target credential reduces one path to production, but does not make the system secure by itself. Repository protection, agent scope, source trust, target authorization, observability, and recovery procedures remain part of the design.

:::predict In a pilot, the in-cluster agent reaches the repository but is denied because its identity has access only to the development project. After read access is corrected, it fetches the approved revision but target updates are denied. Which permissions should be changed?
Treat these as two separate authorization boundaries. Grant the agent the required read access to the billing configuration source, then review and narrowly scope its target permissions for the managed resources. Do not copy CI’s broad deployment credential into the agent. Verify fetch status after the first change and reconciliation plus resource health after the second.
:::

:::warning Common pitfalls
- **Equating pull with approval.** Protect the source with review and policy checks before the agent can consume production changes.
- **Giving the agent broad permissions by default.** Scope its source access and cluster role to the resources it manages.
- **Assuming CI has no credentials in a pull model.** CI may still need repository or artifact-publishing access; limit each identity.
- **Treating a successful fetch as a healthy deployment.** Check reconciliation, resource readiness, and application signals.
- **Ignoring source staleness during an outage.** Alert on repeated fetch failures and old observed revisions.
- **Running competing deployment controllers.** Define ownership and migration sequencing before enabling reconciliation.
:::

:::exam-lens Exam focus
- Identify the agent as the component that automatically retrieves desired declarations.
- Explain how pull-based delivery changes credential placement and network initiation.
- Separate CI validation and source updates from controller reconciliation.
- Diagnose source-fetch success separately from application convergence.
:::

## Summary

- Pull means the managed-environment agent initiates retrieval from a configured source.
- CI can validate and publish approved changes without direct production deployment access.
- Retrieval freshness and resource reconciliation are separate operational signals.
- Pull reduces some inbound access needs but still requires scoped identities and connectivity.
- A migration needs explicit resource ownership to avoid competing deployment authorities.
