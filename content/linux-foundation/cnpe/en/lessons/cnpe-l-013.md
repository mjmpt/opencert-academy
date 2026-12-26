---
id: cnpe-l-013
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-2.2
lang: en
title: Connect CI build evidence to a Kubernetes release
summary: Design a delivery handoff in which CI validates source, publishes an immutable image, and updates the Git
  revision consumed by Kubernetes delivery.
origin: ai-draft
sources:
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/ci_automation/
  title: Automation from CI Pipelines (Argo CD)
  checked: '2026-12-13'
  expect:
  - CI Pipelines
- url: https://kubernetes.io/docs/concepts/containers/images/
  title: Images (Kubernetes)
  checked: '2026-12-13'
  expect:
  - imagePullPolicy
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Deployments (Kubernetes)
  checked: '2026-12-13'
  expect:
  - rolling update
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
A regional online retailer has a Kubernetes platform shared by six product teams. Its build job pushes an image tagged `latest`, then a deployment job runs `kubectl set image` against production. The team cannot reliably connect a running Pod to a reviewed commit, and a rollback sometimes pulls the newer image behind the same tag. The platform group needs a controlled pipeline handoff that leaves an auditable release record.
:::

## What you need to know

### Separate build, publication, and deployment

A CI/CD pipeline is a sequence of checks and controlled changes. Continuous integration validates a source revision and produces a build artifact. Continuous delivery makes an approved artifact available for release. Deployment changes the running environment. These stages can share a workflow, but their responsibilities should remain visible. A successful compile does not prove that a container can start, and a successful push does not mean production should receive it.

For Kubernetes, a common artifact is a container image in a registry. A CI runner can build and push the image using credentials scoped to that registry. The deployment process consumes a reference in a manifest, chart, or other declarative configuration. Keeping the release reference in source control lets reviewers see which artifact is proposed. The cluster then receives the intended Pod template through the normal delivery controller.

### Prefer immutable release identity

A tag is a human-readable name. If a registry allows a tag to be moved, `payments:stable` can identify different image content over time. That creates ambiguity when a team compares a running Pod with a build record or tries to reproduce an earlier release. A digest identifies image content by its content hash. A versioned tag can also be useful operationally, but teams should enforce a policy that prevents overwriting release tags or record the digest alongside it.

Kubernetes image pull behavior interacts with this choice. The default pull policy depends on the image tag and whether the field was set when the object was first created. Explicitly choosing a policy makes intent clearer, but it does not make a mutable tag immutable. For repeatability, update the workload's image reference to the artifact that passed checks, preferably by digest or a protected unique version. Do not expect changing a registry tag alone to trigger a new Deployment revision: the Pod template must change for the Deployment controller to create a rollout.

### Use Git as the deployment handoff

In a GitOps pattern, CI generally builds and tests an artifact, then proposes or commits an image reference change to a configuration repository. A controller such as Argo CD observes the desired state in Git and synchronizes it to the cluster. CI does not need broad, long-lived cluster credentials merely to trigger a deployment. Argo CD documentation describes CI automation options and cautions that the controller can notice source changes without CI issuing a direct cluster command.

There are different ways to make the handoff. A pipeline can open a pull request that changes a digest. A release bot can commit to a protected environment branch after policy checks. A repository update can trigger reconciliation through polling or a configured webhook. The essential controls are the same: the proposed reference must be traceable to a successful build, an authorized reviewer must approve production promotion, and the deployment controller must have narrowly scoped access to its target resources.

The build should not place registry passwords in a manifest or commit a kubeconfig into the application repository. Use the CI platform's protected secret facility for registry login, short-lived credentials where available, and separate identities for build and cluster reconciliation. A build identity needs permission to publish the intended repository. The deployment controller needs permission to apply its assigned namespace or application resources. Neither identity needs general administrator access to every cluster.

### Quality gates and provenance

Useful gates include compilation, unit tests, static checks, dependency and image scanning, and a manifest validation step. The specific checks depend on the service risk. A gate should fail the release when its required evidence is missing, rather than merely posting a warning that nobody owns. Record the source commit, build run, artifact digest, scan result, and deployment revision in linked systems. This is stronger evidence than a mutable tag or a screenshot of a green pipeline.

Image scanning has limits. It evaluates a particular image and scanner database at a particular point in time. A passing result is not a guarantee that the application is safe, nor does it test every runtime interaction. The pipeline should preserve the report and define what happens when a new critical finding appears after publication. Similarly, manifest validation can catch structural mistakes but cannot prove capacity, network reachability, or service health in the target cluster.

### Compare release handoff options

| Handoff | Strength | Main concern |
|---|---|---|
| CI runs `kubectl apply` | Direct and easy to understand in a small setup | CI needs cluster credentials and must handle access boundaries |
| CI changes a Git configuration branch | Review and history sit beside the desired state | Branch protections and promotion flow must be designed |
| CI changes a mutable tag only | Few configuration edits | The exact artifact and rollout trigger can be unclear |
| GitOps controller reconciles a pinned reference | Clear desired state and separation of duties | Controller health and source freshness must be monitored |

Direct deployment is not inherently unsafe. It can be a reasonable choice where teams have a strong identity model and auditable pipeline approvals. In a multi-tenant platform, a GitOps controller often makes the boundary easier to manage because each application can be restricted to a source path, project, and destination. The platform team still needs to decide who may modify that source and who can approve production changes.

## How it works in practice

Suppose a service build comes from commit `a81c4f2`. CI runs tests, builds the image, pushes it, and captures the registry digest from the push result. The pipeline scans that exact digest, not a tag that could later move. It then proposes a configuration change. A human reviewer compares the change with the release ticket and scan output.

The following illustrative workflow shows the decisions, not a vendor-specific CI syntax:

```text
source commit a81c4f2
  -> unit and manifest checks
  -> build image
  -> push registry.example.invalid/payments
  -> capture sha256 digest
  -> scan the digest and retain report
  -> open config change for production
  -> reviewer approves
  -> Argo CD reconciles the approved Git revision
```

The workload configuration can pin that exact image content:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: payments
  namespace: retail
spec:
  replicas: 3
  selector:
    matchLabels:
      app: payments
  template:
    metadata:
      labels:
        app: payments
    spec:
      containers:
      - name: payments
        image: registry.example.invalid/payments@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
        imagePullPolicy: IfNotPresent
        ports:
        - name: http
          containerPort: 8080
```

The digest here is a syntactically illustrative placeholder, not a usable artifact. In a real change, CI writes the digest returned by the registry. The team confirms that the image repository is correct, the Pod template contains the new reference, and the change is limited to the intended environment. A manifest render or server-side validation can catch some errors before merge. The pull policy must be chosen with the registry and release process in mind. It does not replace pinning content.

After the configuration change reaches the watched revision, Argo CD compares the declared resources with the cluster and syncs according to its configured policy. The team inspects the application sync state and the Deployment rollout. Kubernetes creates a new ReplicaSet when the Pod template changes, then gradually replaces old Pods according to the Deployment strategy. The application still needs readiness checks and service-level observation. A controller reporting successful synchronization means desired objects were applied; it does not by itself prove that users can complete their transactions.

For a failed release, first determine the configuration revision and digest currently declared. Compare that with the Deployment's Pod template and the image IDs reported by the running Pods. Then review rollout status and events. If the image fails to start or readiness never succeeds, stop promotion and restore the prior known-good configuration revision. Reverting Git is usually clearer than editing the live object by hand, because the controller would otherwise restore the committed desired state. Record any emergency manual repair and reconcile it back into source.

### Diagnostic follow-up: verify artifact identity at each handoff

A production Deployment reports the new configuration revision, but one running Pod still reports the prior image ID. Compare the approved source commit, the digest captured from the registry push, the image reference in the rendered environment configuration, the Deployment Pod template, and each running Pod's image ID. Do not infer the running artifact from a mutable tag or from a green CI job. The handoff has separate build, publication, configuration, reconciliation, and runtime evidence.

If the environment repository has the correct digest but a Pod is still old, inspect rollout status, events, and readiness to determine whether replacement is still in progress or blocked. If the Pod template uses an older digest, check whether the intended configuration change reached the watched revision. If the digest differs from the CI push result, stop promotion and investigate repository, tag, or pipeline mapping. Restore the prior known-good configuration revision through Git when the candidate cannot be validated; record any emergency live repair and reconcile it back into source.

A release record should link the change ticket, source commit, build and scan result, registry digest, environment commit, controller revision, and runtime image IDs. The record should also note which health checks passed. This enables an operator to locate a mismatch without rebuilding or republishing an image unnecessarily.

:::predict CI succeeded and the environment repository contains the intended digest, but a running Pod reports a different image ID. Which handoff records should be compared before deciding whether to republish or roll back?
Compare the registry push digest, environment commit and rendered Pod template, controller revision, rollout events, and running Pod image IDs. The mismatch could be in reconciliation or rollout, so do not republish until the handoff boundary is identified.
:::

:::warning Common pitfalls
- **Building and deploying from different commits.** Pass the source revision through the build metadata and release record.
- **Reusing `latest` for production.** Pin the approved content with a digest or enforce unique protected release tags.
- **Assuming a successful push is a successful release.** Observe synchronization, rollout health, and application behavior.
- **Giving every CI job cluster-admin access.** Scope identities to their actual registry or namespace duties.
- **Scanning a tag and deploying a different artifact.** Scan and promote the same digest.
- **Editing the live Deployment during a GitOps incident.** Reconcile the repair into the watched source to prevent it being overwritten.
:::

:::exam-lens Exam focus
- Trace source revision, build output, image reference, and cluster state as separate pipeline evidence.
- Choose where approval belongs before production promotion.
- Recognize why immutable artifact identity improves rollback and auditability.
- Distinguish controller synchronization from application health.
:::

## Summary

- CI validates code and creates a release artifact; deployment changes Kubernetes desired state.
- An image digest gives a stable content identity for promotion and rollback.
- A Git change can hand an approved release to a Kubernetes GitOps controller.
- Build, registry, and cluster identities should have separate scoped permissions.
- Verify rollout and service health after synchronization, then retain linked release evidence.
