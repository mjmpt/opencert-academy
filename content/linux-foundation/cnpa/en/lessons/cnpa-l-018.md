---
id: cnpa-l-018
exam: cnpa
exam_version: Current CNCF CNPA curriculum, unversioned
objective_ids:
- cnpa-3.5
lang: en
title: Use GitOps to manage application environments
summary: Structure application configuration for development, staging, and production so each environment deploys
  an intentional version through reconciliation.
origin: ai-draft
sources:
- url: https://fluxcd.io/flux/guides/repository-structure/
  title: Flux repository structure guide
  checked: '2026-12-13'
  expect:
  - repository structure
  - environments
- url: https://fluxcd.io/flux/components/kustomize/kustomizations/
  title: Flux Kustomization configuration
  checked: '2026-12-13'
  expect:
  - .spec.path
  - .spec.interval
  - source revision changes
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
A regional online retailer has separate development, staging, and production clusters for its order service. Engineers currently copy YAML files between folders before each release, and staging has drifted from production in ways nobody intended. The platform team needs a repeatable promotion path that lets each environment use the same application configuration pattern while retaining explicit, reviewed differences.
:::

## What you need to know

### Environment configuration as desired state

An application environment is more than a cluster name. It includes the workload configuration, the services it depends on, and environment-specific settings such as hostnames or resource limits. A GitOps repository can describe these values as code, then map a controller to the directory or artifact for one environment.

The design should make promotion visible. A developer builds and tests an artifact, publishes it under a stable version, and proposes changing the version used by development. After validation, the same version can be promoted to staging and production through reviewed changes. Promotion should not silently rebuild different bytes for each environment. Immutable image references make it easier to establish that staging tested the release that production receives.

### Shared base and explicit overlays

Kustomize provides a base-and-overlay model. The base contains common Kubernetes resources. An overlay applies environment-specific patches or additional resources. For example, all environments may use the same Deployment structure, while production has a higher replica count and a distinct service hostname. The GitOps controller's configured path selects the directory to build.

There is no universally correct repository layout. One repository can hold application source and delivery configuration, or configuration can live separately. A mono-repository can group clusters and applications under predictable directories. A separate repository can enforce a distinct production approval boundary. Choose based on ownership, access control, and how teams promote releases. The key is that each reconciled target has an understandable source and path.

### Promotion and reconciliation

Promotion is a change in what version or configuration an environment declares. It is not necessarily a controller command. A pull request can update a version in the development overlay, and tests can verify the rendered manifests. After the release passes acceptance checks, another reviewed change updates staging. Production follows its approval process. Controllers observe the new source revision and apply the target state.

Controllers reconcile at a configured interval and may also respond to source changes or events. The interval affects how often they retry and inspect state; it is not a promise that an application rollout completes within that time. Kubernetes workload controllers handle rollout behavior, while the GitOps controller handles source-to-object reconciliation. Operators should monitor both layers.

If an environment has drift, determine whether the live change was an emergency intervention, an untracked configuration decision, or an unwanted modification. Reconciliation may restore the repository state. If the live value is now desired, update the source through the team's review process. If it is not desired, allow the controller to restore the declared configuration and investigate the cause of the drift.

### Isolation, secrets, and blast radius

Separate overlays do not automatically provide security isolation. Cluster credentials, namespace boundaries, source access, and controller permissions determine what can change. A development reconciler should not have production write access simply because both directories share a repository. For sensitive environments, use distinct identities and review controls.

Environment files should not contain plaintext credentials simply because the repository is private. Git history can retain removed values. Use an approved secret store or encryption workflow, and ensure the reconciler can decrypt only the secrets required for its scope. Keep non-secret configuration such as service ports and public hostnames visible for review.

## How it works in practice

The retailer uses a Kustomize base and three overlays. The base defines a Deployment and Service. Development sets one replica and a development hostname. Staging and production provide their own values. The directory tree makes the promotion boundary visible:

```text
apps/orders/
  base/
    deployment.yaml
    service.yaml
    kustomization.yaml
  overlays/
    development/
      kustomization.yaml
      patch.yaml
    staging/
      kustomization.yaml
      patch.yaml
    production/
      kustomization.yaml
      patch.yaml
```

The development overlay may patch the image and replicas:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: orders
spec:
  replicas: 1
  template:
    spec:
      containers:
        - name: orders
          image: registry.example.org/orders:4.8.2
```

The actual overlay must follow valid Kustomize structure and include its base reference. The example emphasizes that a release version is explicit. Staging and production can reference the same image while setting different scaling or routing values. Avoid copying an entire development manifest into production because duplicated configuration tends to diverge.

A Flux Kustomization can target a single overlay directory. In production, the platform team creates one object per application and environment or uses a reviewed hierarchy where a parent reconciles child configuration. The selected path should not accidentally include neighboring overlays. Inspect the built result before approval. In CI, a renderer can run Kustomize against each overlay and policy checks can reject unsafe namespaces or missing resource requests.

For promotion, the release coordinator records version `4.8.2` as accepted in development. A pull request changes the staging image reference to `4.8.2`; test jobs validate that overlay, and a reviewer checks the diff. After service acceptance, a separate request changes the production reference. The GitOps agent fetches the committed source, builds the target path, applies objects, and reports reconciliation status. Release notes link to the source revision so incident staff can identify what was promoted.

Suppose a developer manually changes production replicas from four to two during a capacity incident. If the production overlay still says four, the next reconciliation may restore four. The incident procedure should either record the temporary suspension and owner or make the change through a reviewed source update. After the incident, compare actual and declared state, return the controller to normal operation, and verify that the intended replica count is live.

## Comparison

| Environment pattern | Strength | Risk to manage |
| --- | --- | --- |
| Separate copied manifests per environment | Easy to see each complete file | Values and fixes can diverge over time |
| Shared base with overlays | Common structure with visible differences | Patches can become complex or hide inherited values |
| One mutable manifest edited during release | Few files to maintain | Concurrent environments may not have a reproducible declared version |
| Separate repositories per environment | Independent access and approval controls | Promotion can become manual and source history fragmented |

The right layout depends on team boundaries and control requirements. Whatever layout is chosen, a reviewer should be able to identify the exact configuration and artifact version reconciled by each environment.

### Worked case: promote one tested order service

A release proposes order service version `2.8.4`. Development is already running it, staging reports version `2.8.3`, and production reports `2.8.2`. The repository has a shared base and three overlays. A developer says the staging controller is broken because the release commit merged yesterday. The platform engineer checks each controller's source, configured path, observed revision, rendered image, and readiness before changing any files.

Development points to the shared base plus its own overlay and has reconciled the release commit. Staging points to `clusters/stage/orders`, but the release change updated `apps/orders/overlays/stage`. Production points to the correct production path and remains on its previously approved version. The staging controller is healthy and has no reconciliation error. Its source revision is current relative to the configured path; the version change simply lives outside that path. This evidence makes controller failure less likely than a repository path mismatch.

The team considers a second explanation: perhaps staging has the correct manifest but the registry returned an older image for a mutable tag. It compares the desired image reference and the running digest. Both correspond to `2.8.3`, so this is not a tag resolution issue. The promotion change is corrected in the directory actually reconciled by staging. It references the same immutable digest that development tested. A review checks the patch and confirms that staging-specific hostname and replica settings remain intact.

After merge, staging reports the new source revision and the expected digest. The team waits for readiness, then runs the service's representative order flow and checks error and latency signals. Only after these pass does the release owner propose production promotion. Production receives a separate reviewed overlay change to the same digest. The production overlay retains its own replica count and hostname. The team does not copy an entire staging file into production, because that would carry staging-specific values and erase intentional differences.

The case illustrates why a repository layout is an operational interface. A controller watches a configured path, not a developer's mental model of where a file ought to live. Promotion evidence should show the source revision, path, rendered configuration, artifact identity, and environment check. Differences between environments are deliberate when they are explicit and reviewed. Shared configuration reduces accidental divergence, while overlays preserve required environment-specific settings. A healthy controller can faithfully reconcile the wrong path, so controller health alone does not prove that the intended change is selected.

:::predict Staging is healthy and reconciled the latest source revision, but its configured path still renders version 2.8.3. The new digest appears only in a sibling directory. What is the next diagnostic action?
Compare the controller's configured path with the repository change and rendered staging output. Correct the promotion in the watched path, preserve staging-specific settings, and verify the resulting digest and order flow before proposing production. Restarting a healthy controller cannot make it consume a directory it does not watch.
:::

:::warning Common pitfalls
- **Promoting by rebuilding instead of changing a version reference.** Environments may receive different artifacts. Promote a known, immutable build when the release process supports it.
- **Copying complete manifests between environments.** Shared settings drift. Keep common resources in a base and make intentional differences explicit.
- **Assuming separate directories isolate permissions.** They do not. Scope cluster identities and controller permissions independently.
- **Treating a reconciliation interval as rollout duration.** The controller interval is not a readiness guarantee. Monitor the workload and service health separately.
- **Keeping secrets in overlay files.** Private repositories still preserve history. Use the approved secret handling mechanism.
- **Ignoring a manual production change.** The controller can overwrite it. Record the incident, update desired state if appropriate, and verify convergence.
:::

:::exam-lens Exam focus
- Explain how a GitOps source and selected path connect repository configuration to a specific environment.
- Describe promotion as a reviewed desired-state change that identifies a known application version.
- Compare shared base and environment overlays with copied manifests and separate repositories.
- Distinguish source reconciliation from workload rollout and application readiness.
- Recognize that paths do not replace identity, permission, and secret boundaries.
:::

## Summary

- Each environment needs an explicit desired configuration and a clear source path.
- A shared base reduces duplication while overlays describe intentional environment differences.
- Promotion should preserve the identity of the tested artifact and record approval in source history.
- GitOps controllers apply declared state, while Kubernetes controllers manage workload behavior.
- Drift and incident changes need a documented path back to an accurate source of truth.
- Repository layout, credentials, permissions, and secrets jointly determine environment safety.
