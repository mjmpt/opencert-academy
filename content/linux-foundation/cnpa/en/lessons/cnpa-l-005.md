---
id: cnpa-l-005
exam: cnpa
exam_version: Current CNCF CNPA curriculum, unversioned
objective_ids:
- cnpa-1.3
lang: en
title: Map application environments to their infrastructure
summary: Distinguish application stages from the infrastructure and controls that support them.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/
  title: Workloads (Kubernetes)
  checked: '2026-12-13'
  expect:
  - A workload is an application running on Kubernetes
  - Kubernetes provides several built-in workload resources
- url: https://kubernetes.io/docs/concepts/cluster-administration/
  title: Cluster Administration (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Cluster Administration
  - Lower-level detail relevant to creating or administering a Kubernetes cluster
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

A regional health software company is moving a claims service from manually managed virtual machines to Kubernetes. Developers need a place to test schema changes, operations needs a production environment with controlled access, and auditors need evidence that a release passed checks before promotion. The platform team must explain how application environments relate to clusters, namespaces, workloads, and the infrastructure underneath them.

## What you need to know

### Environment is a purpose, not a Kubernetes object

An application environment is a named context for building, testing, staging, or running an application. Development, test, staging, and production are common names, but they describe intended use and operating constraints. Kubernetes does not define a universal `production` object. An organization implements these boundaries using one or more clusters, namespaces, accounts, projects, network segments, policies, and deployment processes.

This distinction matters during design. A namespace can separate names and apply selected resource policies within one cluster. It shares the cluster's control plane, node fleet, and many failure and administration boundaries. A separate cluster can provide a stronger operational boundary, but adds control-plane lifecycle, capacity, networking, identity, and upgrade work. Neither choice is automatically correct. Match the boundary to data sensitivity, blast radius, regulatory requirements, team ownership, and cost.

### Infrastructure layers

Infrastructure includes compute, network, storage, identity, and the managed or self-managed Kubernetes control plane. Nodes may be virtual or physical machines. Pods are scheduled onto nodes; controllers act on API objects to move observed state toward requested state. Storage classes and persistent volumes connect workloads to storage systems. Services and related networking objects provide stable ways to reach changing sets of Pods.

The application layer contains the service's images, configuration, workload definitions, dependencies, and release version. A Deployment is suitable for managing a set of interchangeable application replicas. A StatefulSet addresses workloads that need stable identities or stable storage relationships. A Job represents work that runs to completion. The environment supplies context, such as a database endpoint or approved capacity limit, while the workload declaration describes the application instance to run there.

### Promotion and separation

Promotion means moving a reviewed application version through progressively stricter checks. It does not require copying a developer's live environment into production. A safer pattern builds an immutable image once, records its digest, and deploys that same artifact to test and then production with environment-specific configuration. The release record can link the commit, image digest, approvals, and deployment result.

Environments can be separated by namespace when teams need logical separation and the shared cluster boundary is acceptable. Add scoped access, quotas, network controls, and admission policy as required. A namespace alone does not create a separate cluster, separate control plane, or independent failure domain. For a stronger boundary, use separate clusters or provider accounts and define how shared services, identity, DNS, secrets, and observability cross that boundary.

| Design choice | Useful when | Main tradeoff |
|---|---|---|
| Namespaces in one cluster | Teams need logical organization and shared operations | Shared control plane, node fleet, and cluster-level risk |
| Separate clusters | Workloads need stronger isolation or independent lifecycle | More upgrades, capacity planning, and shared-service integration |
| Separate cloud accounts or projects | Billing, identity, or provider-level policy must be distinct | Cross-account networking and governance need explicit design |

### Configuration and data

Keep environment-specific values explicit. A staging database must not be selected by an accidental default intended for development. Store credentials in a secret-management system and grant each workload only the access it needs. Configuration can be injected through Kubernetes mechanisms, but the platform team still owns the process that creates, rotates, and audits sensitive values.

Data deserves its own migration plan. Test environments should use synthetic, minimized, or approved protected data. A production database backup copied into a broadly accessible development cluster can defeat otherwise sound network separation. Define retention, restore, deletion, and access rules for each stage. A rollout that changes an application schema may need backward-compatible migrations so old and new application versions can overlap during deployment.

### Reliability expectations

Production usually has stricter availability, recovery, observability, and change-control expectations than a personal development environment. The exact targets are organization decisions. A production design should identify which components are managed by the cloud provider, which remain the platform team's responsibility, and how failures are detected. A managed control plane does not automatically make application replicas, storage, or external dependencies highly available.

Testing environments also need deliberate lifecycle rules. An ephemeral preview environment can be created for a pull request and removed when no longer needed. Its automation should handle cleanup of cloud resources and data. A long-lived test environment may instead have stable endpoints and scheduled refreshes. The choice affects cost, reproducibility, and the chance that old resources accumulate.

## How it works in practice

The platform team receives a release request for image `registry.example.invalid/claims@sha256:abc123`. It first checks that the image was built by the controlled pipeline and passed the test suite. In a non-production namespace, an operator reviews the deployment and service objects and observes the rollout:

```sh
kubectl config current-context
kubectl get deployments,services -n claims-test
kubectl rollout status deployment/claims-api -n claims-test
```

The context check is important because the same namespace name can exist in several clusters. The team then runs database compatibility checks and synthetic transaction tests. If the release passes, a change record identifies the image digest, target production cluster, configuration revision, reviewer, and rollback criteria. Production deployment uses the same image digest with production-specific references supplied through the approved configuration path.

After the rollout, the team checks readiness, error rates, and dependency health. If the new version fails, the response follows the service's tested rollback plan. Reverting a Deployment's image does not reverse an incompatible database migration, so database changes require separate compatibility and recovery planning. The team records whether the rollback restored service and whether data repair is needed.

To decide whether a namespace is adequate, the platform lead writes down the required boundary. If the requirement is separate quotas and team-scoped access, a namespace plus policy may meet it. If the requirement is protection from cluster administrators or a cluster-wide control-plane failure, namespaces do not meet it. The team may need another cluster and a separate credential boundary. This makes the design review about a concrete risk instead of a vague label such as “isolated.”

For short-lived pull request environments, automation should create a uniquely named namespace or cluster, install only non-production dependencies, run tests, publish the result, and remove resources. Cleanup must run after both success and failure. A scheduled inventory can find orphaned environments if a runner is interrupted. The platform API should show owners, expiration, and cost center so operators can identify stale resources without guessing.

## Common pitfalls

- **Treating a namespace as a security boundary by itself.** Add access controls and policies, and choose a separate cluster when the required boundary is stronger.
- **Using a different image build for each stage.** Promote the same immutable artifact so test evidence applies to the production candidate.
- **Assuming managed Kubernetes owns the application.** The provider's control-plane responsibilities do not remove workload, data, identity, or recovery duties.
- **Copying production data into test by convenience.** Approve and minimize data before transfer, then control access and retention.
- **Checking only that Pods are running.** Verify service behavior, dependencies, and release-specific health signals.
- **Ignoring cleanup for temporary environments.** Set ownership and expiry, and make cleanup resilient to failed jobs.

## Exam focus

- Explain that environment names express purpose and are implemented through infrastructure and process choices.
- Compare namespace separation with separate clusters in terms of isolation and operational overhead.
- Relate Kubernetes workloads, nodes, storage, and networking to the application environment.
- Describe why the same artifact should move through controlled promotion stages.
- Identify data, identity, availability, and cleanup requirements that differ by environment.

## Summary

- Development, test, and production are environment purposes, not built-in Kubernetes objects.
- Clusters, namespaces, accounts, policies, and workflows implement environment boundaries.
- Workload resources describe application behavior; nodes and provider infrastructure supply execution capacity.
- Promote a reviewed immutable artifact and provide environment-specific configuration separately.
- Assess data handling, failure domains, access, recovery, and lifecycle before choosing an environment design.
