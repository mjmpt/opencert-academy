---
id: ckad-l-1.1b
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.1
lang: en
title: Promoting an image safely between test and production
summary: Artifact identity across environments. Apply the pattern to a concrete Kubernetes
  workload and verify its runtime behavior.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/containers/images/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - A container image represents binary data
- url: https://kubernetes.io/docs/concepts/workloads/pods/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - a group of one or more containers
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
A payroll SaaS team has passed tests in staging and now needs to promote the same build to production during a short change window. A previous release rebuilt the source separately for each environment and produced different dependency layers. The new runbook must preserve artifact identity while making registry access and Pod pull failures diagnosable.
:::

## What you need to know

### Promotion means selecting an existing artifact

The production decision should identify which tested artifact will run. A build pipeline combines source with build inputs and produces an image. Staging tests provide evidence about that image only if the release process can connect the tested digest to the production Pod template. Rebuilding the branch in a second environment creates a new artifact, even when the source commit is unchanged. Dependency resolution, base image movement, timestamps, or build tooling can alter the output.

Promotion can mean granting production access to the same registry object, or copying it to a production registry. In either case, capture the digest before and after the operation. A copy to another registry should be checked for content identity under the transfer method in use. Repository paths can change while content remains the same. A matching tag string is weaker evidence because separate registries can assign that label to different image manifests.

A digest is useful for pinning the desired image in a manifest. It does not prove who built the image, whether tests passed, or whether the artifact is trustworthy. Those claims require separate evidence such as build records, access controls, signatures, or policy checks. For the CKAD objective, focus on what the Pod image field selects and what the node needs to retrieve that selection.

### Environment configuration is not image identity

Staging and production often use different service endpoints, feature settings, or credentials. Kubernetes can supply suitable runtime values through ConfigMaps, Secrets, and other workload settings. Keep those values separate from the executable where practical. This allows operators to answer two distinct questions: did the same image run, and did it receive the intended environment configuration?

Secret values require care. A registry pull secret lets the runtime authenticate to a private registry. An application Secret supplies data to a running workload. They have different purposes, even though both use Kubernetes Secret objects. A pull secret is referenced through the Pod specification or its service account and must be available in the workload namespace. Application credentials should be mounted or exposed only to the containers that need them.

Do not pass production credentials into a build merely because the same pipeline promotes the image. Build inputs can be retained in layer metadata or logs depending on the tool. A tested image should not contain environment-specific credentials. Promotion changes where the already-built artifact runs, while runtime configuration supplies the environment-specific values.

### Pull failures have layers

The node runtime obtains images on behalf of Pods. If a registry is private, the node needs valid authentication and a route to the registry. A `kubectl` command on an administrator's laptop may work because that client has cached credentials. That does not establish that the node can pull. Verify the namespace, secret name, secret type and reference, registry host, repository authorization, and cluster network path.

Pod events provide the first useful clue. A missing manifest differs from a denied repository, and both differ from a timeout. `ImagePullBackOff` describes retry timing after earlier pull attempts failed. It does not identify which input is wrong. Inspect the event details and image string before editing unrelated fields such as probes, commands, or Deployment strategy.

Once the runtime obtains the image, investigate container startup separately. A process may exit because its command is wrong, required configuration is absent, or the application has a defect. Read logs for that process and inspect its state. A readiness failure means the container exists but is not considered ready. Keeping these stages separate produces a useful incident timeline rather than a list of guesses.

### Rollout and rollback evidence

A Deployment update changes the Pod template and results in a new ReplicaSet. The controller replaces Pods according to the strategy in the Deployment. During a rollout, old Pods may continue serving while new Pods start. Check rollout status, conditions, ReplicaSets, labels, and ready Pods to establish what is actually running. A clean manifest diff does not show whether reconciliation completed.

Before a change, confirm that the production cluster can retrieve the intended digest and that the prior artifact remains available for rollback. Registry retention policy can remove an image that a workload still needs to restart. A rollback to a digest is useful only while the registry serves it and the cluster has access. Preserve the old reference in the change record.

After rollout, compare the Pod template image with the intended reference and inspect the container image identity reported by the runtime when available. Record the manifest revision, release digest, rollout result, and relevant events. If the new revision fails, retain evidence before rolling back. This distinguishes a bad artifact from an access issue or an environment configuration mistake.

The exam task may present a valid image reference but a Pod that cannot fetch it. Follow the retrieval path: confirm the registry and repository, establish node authentication, and inspect events. If the image is already running but unhealthy, move to process status and probes. A policy field cannot authorize access, and a pull secret cannot fix a misspelled repository.

## How it works in practice

Assume the staging pipeline has already tested a specific payroll image and recorded its digest. Replace the sample repository and digest below with the verified production reference. The repeated `b` value has valid digest syntax but is illustrative only. It will not identify a real artifact. A production change must use the exact digest from the registry record.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: payroll-api
  namespace: payroll
spec:
  replicas: 3
  selector:
    matchLabels:
      app: payroll-api
  template:
    metadata:
      labels:
        app: payroll-api
    spec:
      imagePullSecrets:
        - name: payroll-registry
      containers:
        - name: api
          image: registry.example.org/payroll/api@sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
          imagePullPolicy: IfNotPresent
          env:
            - name: PAYROLL_ENV
              value: production
          ports:
            - name: http
              containerPort: 8080
```

Before applying, confirm `payroll-registry` exists in the `payroll` namespace and grants read access to this repository. Compare the manifest digest with the staging test record. Then apply the reviewed change and watch reconciliation:

```bash
kubectl get secret payroll-registry -n payroll
kubectl apply -f payroll-api.yaml
kubectl rollout status deployment/payroll-api -n payroll
kubectl get rs,pods -n payroll -l app=payroll-api
kubectl describe pods -n payroll -l app=payroll-api
```

If a new Pod remains pending before container creation, inspect its events. A pull denial suggests credentials or repository authorization. A not-found event points toward the registry path or digest. A timeout calls for checking connectivity. Once a container is running, examine its readiness and logs. Do not claim promotion succeeded until the new Pods are ready and the Deployment reports completion.

For rollback, restore the previous recorded digest through the same deployment process, then watch the controller finish. Avoid using a tag that may have moved since the prior release. If the image was copied between registries, keep both references and the verification record so an operator can trace the transfer.

| Release choice | Operational effect | Evidence to inspect |
|---|---|---|
| Rebuild from source | Produces a new artifact that needs its own tests | Build inputs and fresh digest |
| Promote same registry object | Production pulls the previously tested content | Staging record and selected digest |
| Copy to another registry | Changes location and may change repository name | Transfer result and destination digest |
| Change runtime configuration | Alters Pod settings without rebuilding the image | Deployment diff and referenced ConfigMaps or Secrets |
| Roll back to prior digest | Selects a previously recorded image version | Registry retention, access, and rollout status |

```oca-lab
{
  "id": "ckad-1-1b-payroll-promotion-branch",
  "type": "branch",
  "title": "Resolve the payroll image promotion",
  "prompt": "Use the release record and Pod event to choose a safe next action.",
  "start": "pull-review",
  "nodes": {
    "pull-review": {
      "prompt": "Payroll staging passed on digest `sha256:bbbb...`. Production references that digest, but its Pod event says `unauthorized`; a different namespace can pull it. What should the operator verify first?",
      "choices": [
        {
          "label": "Check that the `payroll` namespace contains the intended registry secret and that the Pod or service account references it.",
          "next": "rollout-check",
          "verdict": "best",
          "outcome": "The failure is investigated at the registry authorization boundary",
          "explain": "The event reports denied access, and a successful pull elsewhere is evidence that the object is available. Registry credentials and references are namespace-scoped, so check the production Pod's access path before changing the tested digest."
        },
        {
          "label": "Rebuild the image from the same source and replace the recorded digest immediately.",
          "verdict": "avoid",
          "outcome": "A new untested artifact is introduced without addressing the observed denial",
          "explain": "The current event says authorization failed, not that image content is missing or faulty. A rebuild produces a different artifact and does not grant the production workload registry access."
        }
      ]
    },
    "rollout-check": {
      "prompt": "The namespace secret is corrected and the new Pod starts. What evidence closes the promotion check?",
      "choices": [
        {
          "label": "Confirm the Pod uses the recorded digest, reaches Ready, and the Deployment rollout completes; retain the event and release record.",
          "verdict": "avoid",
          "outcome": "The artifact is confirmed but the user-facing service remains unverified",
          "explain": "A running container does not establish readiness or a completed rollout. Check the controller and ready replicas, then verify the release record still identifies the tested digest."
        },
        {
          "label": "Check the Pod image reference and Ready condition, then verify `kubectl rollout status` completes for the Deployment.",
          "verdict": "best",
          "outcome": "Artifact identity and controller convergence are both confirmed",
          "explain": "The Pod reference connects production to the tested artifact, while readiness and rollout status show that the Deployment has converged. Keep the prior digest available for a controlled rollback."
        }
      ]
    }
  },
  "trademark": "Illustrative Kubernetes administration exercise. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

:::predict The payroll rollout is stalled with new Pods in `ImagePullBackOff`; the event reports `unauthorized`, the Deployment still selects the staging-tested digest, and a Pod in another namespace pulled it successfully. What production-side check best distinguishes an access scope problem from a bad artifact reference?
Inspect the `payroll` namespace for the expected registry secret and confirm `imagePullSecrets` or the referenced service account makes it available to the Pod. The same digest pulled elsewhere is evidence against a missing artifact, and the event identifies authorization as the current failure. Check the full repository path as well, but do not rebuild or switch to a mutable tag before resolving the namespace credential. After correcting access, observe a new pull and verify ready replicas and rollout completion.
:::

:::warning Common pitfalls
- Rebuilding after staging and assuming source equality guarantees artifact equality. Promote the tested digest or repeat the full test process for the new build.
- Comparing tag labels across registries. Compare verified digests and record both repository locations when copying.
- Relying on workstation registry login. Ensure the Pod's namespace and service account provide credentials usable by the node runtime.
- Treating `ImagePullBackOff` as the root cause. Read the Pod event that preceded the retry state and correct the specific path, permission, or connectivity problem.
- Assuming an applied Deployment is already serving the new image. Check rollout status and inspect the ready Pods and ReplicaSets.
- Deleting the prior release record after cutover. Retain its digest and ensure registry retention supports the rollback window.
:::

:::exam-lens Exam focus
- Explain why promotion should preserve the digest of the image that passed staging tests.
- Separate image identity from environment-specific runtime configuration.
- Identify where a private registry credential must be available for a Pod pull.
- Use Pod events to distinguish missing artifacts, denied access, and network faults.
- Confirm whether a Deployment rollout completed and which revision is ready.
- Explain why digest identity alone does not establish provenance or security approval.
:::

## Summary

- Rebuilding source creates a new image that requires its own test evidence.
- A digest identifies selected content, while a tag is a registry label that can move.
- Production configuration and registry authentication serve different purposes.
- Node pull access depends on namespace-scoped references and registry reachability.
- Events diagnose image retrieval; logs and probes help after process startup.
- A promotion is complete only after the Deployment rollout and running Pods are verified.
