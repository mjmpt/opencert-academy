---
id: gcd-l-009
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-1.3
lang: en
title: Connect CI/CD across cloud and attached environments
summary: Separate build, artifact, and deployment responsibilities when delivery spans Google Cloud and connected
  infrastructure.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/deploy/docs/overview
  title: Overview of Cloud Deploy
  checked: '2026-12-13'
  expect:
  - any CI tool as long as it outputs one or more container images
- url: https://docs.cloud.google.com/build/docs/private-pools/use-in-private-network
  title: Using Cloud Build in a private network
  checked: '2026-12-13'
  expect:
  - access resources in your private network such as source repositories, artifact repositories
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
A logistics company operates a customer API on Cloud Run, a processing service on GKE, and a reporting workload on an on-premises Kubernetes cluster attached to its Google Cloud fleet. A single release must pass the same checks and retain a consistent artifact identity. The existing pipeline has separate scripts owned by three teams, each with a different image tag and deployment credential.
:::

## What you need to know

### Separate continuous integration from delivery
Continuous integration validates source and creates artifacts. Typical build steps fetch dependencies, run unit and integration tests, perform static analysis, and package the application. Cloud Build executes configured steps and can publish artifacts to Artifact Registry. Continuous delivery takes a selected artifact and deploys it through controlled targets. Cloud Deploy manages a defined progression and records releases and rollouts.

These roles can be combined in one product or split across tools. The architectural objective is a reliable handoff: the build system emits a specific artifact and evidence, and the delivery system consumes that artifact without silently rebuilding it. Avoid tying deployment to a developer workstation or a mutable image label. Use immutable artifact references and retain metadata that connects source revision, build result, and deployment release.

### Design for hybrid connectivity
A hybrid target introduces both a deployment control path and a workload data path. The delivery service must be able to invoke the deployment mechanism, while the deployment worker or connected cluster must reach the required APIs and registries. A GKE attached cluster is a supported Cloud Deploy target type. It supports a consistent operations approach for cloud and on-premises environments, but connectivity and cluster prerequisites remain part of the design.

When a build itself needs a private package source, test database, or runtime endpoint, a Cloud Build private pool can connect to a managed VPC. Ensure the pool project is attached to the correct Shared VPC when required. For on-premises resources, the VPC path may rely on Cloud VPN or Cloud Interconnect. Check routes in both directions, firewall policy, DNS forwarding, and whether the service endpoint is actually reachable from the worker network. Private connectivity does not provide application credentials.

For multicloud delivery, avoid assuming Cloud Deploy directly manages every external runtime as a native target. Its documented built-in targets include GKE, GKE attached clusters, Cloud Run, and custom targets. A custom target or another deployment tool may be appropriate for a non-native destination, but it adds an integration boundary. Define which system owns rollout status, approval evidence, and rollback behavior for that destination.

### Preserve artifact and identity boundaries
Build and deployment identities should be separate when practical. The build identity needs source access, test dependencies, and permission to publish an artifact. The deployment identity needs permission to create the release or deploy to a target. A compromised test step should not automatically gain production deployment authority. Use short-lived, service-managed identity mechanisms where supported and grant only required roles.

Central artifact storage simplifies promotion, but it does not eliminate regional or perimeter requirements. Place repositories where target environments can access them under the organization's data residency and network controls. For private pools, confirm that the repository endpoint is reachable through the selected network path. Validate that the artifact digest stays the same as the release passes through each environment.

| Pipeline concern | Google Cloud pattern | Hybrid or multicloud check |
|---|---|---|
| Build and test | Cloud Build configuration and triggers | Can workers reach private dependencies? |
| Artifact handoff | Artifact Registry image | Is the same digest promoted everywhere? |
| Deployment progression | Cloud Deploy pipeline and targets | Is destination a supported or custom target? |
| Private access | Private pool connection to VPC | Are VPN, Interconnect, routes, and DNS valid? |
| Authorization | Separate build and deploy identities | Does each system enforce its own least privilege? |

## How it works in practice

Start by drawing the path from source commit to production workload. Mark each component that stores or transforms data. The build pipeline should produce a container image and test evidence. Publish the image to a controlled Artifact Registry repository. Create a Cloud Deploy release referencing that exact image and use a progression such as `dev`, `staging`, and `prod`. For an attached cluster or custom destination, document the deployment mechanism and its result signal explicitly.

A build trigger can start on a repository change. The Cloud Build configuration runs the required checks and pushes only after success. The deployment call should happen after artifact publication, not before. The release record must point to the artifact that passed checks. If staging and production deploy different tags, investigate whether a rebuild or retag changed the artifact identity. A tag can move; a digest identifies content.

For a private dependency, select a private pool and establish connectivity before troubleshooting build commands. First confirm DNS resolution from the worker. Then verify routing and firewall access to the destination. Finally verify service authentication. Keep logs useful but redact tokens, private keys, and sensitive configuration. A failed DNS lookup points toward name resolution; a connection timeout points toward routing or filtering; an authorization response indicates the network path reached the service but the identity may lack access.

For the on-premises cluster, verify the attached cluster is healthy and reachable through its documented connection model. Define a deployment target and ensure the Cloud Deploy target type is supported for that environment. If a non-Google cloud target needs a custom deployment action, keep its credentials in an approved secret mechanism and scope them to that target. The deployment controller should report completion and failure in a form the release manager can audit.

The release manager uses the same approval criteria across environments where possible. Development can deploy automatically. Staging can require automated test success. Production can require a human approval and a change ticket. The target sequence records the intended progression, while IAM determines who can invoke it. Do not rely on a naming convention alone to prevent production changes.

During a failure, locate the exact boundary: source trigger, build step, artifact publication, release creation, target rollout, or application health. Each boundary has a different owner and evidence source. A build success does not prove deployment success, and a rollout success does not prove business correctness. Use telemetry and end-to-end checks after rollout. If rollback is needed, identify whether the target supports restoring a previous release and whether the data layer remains compatible.

:::warning Common pitfalls
- **Building once per cloud target.** This can produce different artifacts from the same commit.
- **Assuming a successful build proves rollout health.** Verify deployment and service telemetry separately.
- **Treating private networking as authorization.** Grant and audit IAM independently.
- **Expecting native support for every cloud.** Confirm target support or define a custom integration contract.
- **Sharing production credentials with tests.** Separate identities and restrict permissions.
:::

:::exam-lens Exam focus
- Design a CI-to-CD handoff around an immutable artifact.
- Choose private pools when builds require private network resources.
- Recognize supported Cloud Deploy destinations and the role of custom targets.
- Separate network connectivity, artifact access, and deployment IAM.
- Identify the correct pipeline boundary when a hybrid deployment fails.
:::

### Case review: Hybrid delivery boundary

A Cloud Deploy rollout to an attached cluster is marked failed, while the same release completed on Cloud Run. Both targets reference the same image digest. The attached cluster status is healthy, and the build log confirms image publication. Competing explanations include registry reachability from the cluster, deployment identity authorization, or a target-specific manifest problem. Inspect the rollout’s target events and the cluster-side status before rebuilding. A common digest reduces the likelihood of an artifact-content difference, but target-specific configuration can still be wrong. If events show image pull timeouts, validate the cluster path to Artifact Registry and its credentials. If the API rejects a resource, compare the rendered manifest with the attached cluster’s supported configuration. A healthy cluster membership signal does not prove that the workload rollout succeeded. Keep the Cloud Run result and attached-cluster result distinct in the release record so a partial deployment is not reported as full success.

:::predict Cloud Run succeeds with the release digest, but the attached-cluster rollout reports image pull timeout. What is the next focused check?
Validate registry reachability and image-pull authorization from the attached cluster path.
:::

```oca-lab
{
  "id": "gcd-devops-009-attached-rollout-branch",
  "type": "branch",
  "title": "Triage an attached cluster rollout",
  "start": "rollout",
  "nodes": {
    "rollout": {
      "prompt": "Cloud Run succeeded with digest sha256:7ab3, while the attached-cluster rollout using the same digest reports image pull timeout. Cluster membership is healthy. What should you check?",
      "choices": [
        {"label": "Check the attached cluster's registry route and image-pull authorization for that repository.", "next": "evidence", "verdict": "best", "outcome": "The failure is investigated at the target-specific artifact access boundary.", "explain": "The digest is shared and the event is an image pull timeout. Cluster membership health does not prove registry access from the workload nodes."},
        {"label": "Rebuild the image and promote the new tag to both targets.", "verdict": "avoid", "outcome": "A rebuild changes artifact identity without addressing the reported timeout.", "explain": "Cloud Run already consumed the referenced digest. First determine whether the attached target can reach and authenticate to the registry."}
      ]
    },
    "evidence": {
      "prompt": "The cluster can reach the registry, but its pull identity receives a denied response for the image repository. What is the focused correction?",
      "choices": [
        {"label": "Grant the workload's image-pull identity the required repository read access, then retry the same digest.", "verdict": "best", "outcome": "Authorization is corrected at the identified repository boundary.", "explain": "Reachability is established and the registry returns denial. A scoped repository permission tests the remaining cause while preserving artifact identity."},
        {"label": "Grant cluster-wide administrator access to the deployment identity.", "verdict": "avoid", "outcome": "The remedy exceeds the demonstrated repository access need.", "explain": "A denied image read calls for repository access, not broad cluster administration. Keep deployment and workload permissions separate."}
      ]
    }
  }
}
```

## Summary

- CI validates source and creates artifacts; CD promotes selected artifacts to targets.
- Cloud Build can produce images for Cloud Deploy or another delivery service.
- Private pools address private network access for build steps when correctly connected.
- Hybrid delivery requires routing, DNS, firewall, identity, and target readiness.
- Preserve the image digest and separate build permissions from production deployment authority.
- Define how custom or multicloud targets report success, approval, and rollback.
