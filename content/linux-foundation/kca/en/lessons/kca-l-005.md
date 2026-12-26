---
id: kca-l-005
exam: kca
objective_ids:
- kca-1.4
lang: en
title: Distribute Kyverno policy bundles as OCI images
summary: Recognize how Kyverno CLI packages policy files into OCI images for controlled distribution.
origin: ai-draft
sources:
- url: https://main.kyverno.io/docs/kyverno-cli/reference/kyverno_oci_push/
  title: kyverno oci push (Kyverno)
  checked: '2026-12-13'
  expect:
  - Push policies that are included in an OCI image to OCI registry
  - kyverno oci push [dir or file] [flags]
- url: https://main.kyverno.io/docs/kyverno-cli/reference/kyverno_oci/
  title: kyverno oci (Kyverno)
  checked: '2026-12-13'
  expect:
  - Pushes, pulls, validates, inspects, and resolves Kyverno CEL Policy Bundles in OCI registries
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public KCA domains and competencies; no outline revision date stated
---

:::brief Scenario
A healthcare software team maintains admission policies in a reviewed Git repository. Three Kubernetes clusters need the same approved policy set, but operators have been copying YAML files by hand. A platform engineer proposes publishing the set as an OCI image in the company registry so each cluster team can retrieve and validate the same named artifact.
:::

:::predict KCA case: A release pipeline publishes a Kyverno policy bundle, but staging reports that the expected policy content is absent. Evidence: the push command completed, the registry reference points to the new tag, and the source directory contains policy.yaml while the bundle inspection output lists a different directory path. Which evidence should be reconciled before changing registry permissions?
Compare the bundle build input and the inspected bundle contents with the intended source directory. The push result establishes that an artifact was sent, not that it contains the expected files. Verify the image reference, tag, and directory or file passed to the CLI, then inspect or pull the exact artifact using the documented Kyverno CLI workflow. Registry permissions are a weaker explanation when the push succeeded and the retrieved artifact is readable.
:::

## What you need to know

### OCI image in a Kyverno workflow

OCI means Open Container Initiative. OCI defines formats and interfaces used by container images and registries. Kyverno can use an OCI registry to distribute a collection of Kyverno policies as an image. This is a delivery mechanism for policy content. It does not mean the policy YAML becomes a running container, and it does not install Kyverno into a Kubernetes cluster.

An OCI image reference identifies an artifact in a registry. A team might publish to a private registry under a path associated with its platform repository. The registry handles storage and access. The Kyverno CLI provides commands to push, pull, inspect, validate, and resolve Kyverno policy bundles. These verbs describe distinct operations. Pushing publishes local content. Pulling retrieves content. Inspection helps an operator see what is in an artifact. Validation checks its structure or content using the relevant command behavior. Resolving helps turn a reference into a particular artifact identity.

Keep the artifact and the policy evaluation environment conceptually separate. A policy bundle is the object being distributed. Kyverno running in a cluster evaluates policies according to its installation, configured controllers, and Kubernetes admission requests. Publishing a bundle alone does not cause a cluster to consume it. A deployment process still needs an explicit, reviewed step that retrieves or applies the intended policies through the supported workflow.

### Bundle contents and identity

The OCI push command accepts a policy file or a directory. When a directory is used, it can contain multiple policy resources. The optional `kyverno-bundle.yaml` at the directory root names the bundle and assigns resources to named sets. That metadata helps teams express how files group together for consumers. Without a manifest, the CLI still supports pushing policy files, but the team has less explicit bundle organization.

OCI registry permissions remain important. A repository that permits unauthenticated writes can allow a user to replace what downstream clusters retrieve. Use the organization's registry identity and access controls. Ensure that the build identity can publish only to the intended repository, while deployment identities receive only the access they need. The registry is part of the software supply chain, so record who can publish and how reviewers approve changes.

An image tag is a convenient human-readable reference, but a mutable tag can point to different content later. Where a workflow requires repeatability, record the resolved artifact identity and use the registry's immutable digest reference if supported by that workflow. Verify the digest and content through the documented Kyverno CLI operations before a production rollout. The learning objective is to recognize the OCI image's role in a Kyverno workflow, not to assume every registry or CLI version handles references identically.

### Why teams distribute policies this way

An OCI artifact can travel through existing registry controls and promotion stages. A team can publish a candidate bundle to a development repository, validate it, and then promote the approved content for production. This can make policy delivery resemble delivery of other software artifacts. It also gives cluster operators a common reference rather than a collection of manually copied files.

This process does not remove the need for source review. Keep policy source in version control, review changes to both the policy and bundle metadata, and associate the published artifact with a source revision. A registry artifact should be traceable to approved source. If an operator cannot establish where a policy image came from, pause deployment and resolve provenance before applying it.

Use the correct command for the decision being made. `kyverno oci validate` answers whether a bundle passes the CLI's bundle checks under the selected options. `kyverno oci inspect` reports metadata about a pushed bundle. `kyverno oci pull` retrieves the policies into a directory. `kyverno oci resolve` can convert a tag reference to its immutable digest form. A pipeline should not label an inspection as full content validation, or assume a local validation proves that a registry copy has not changed. Each check has a defined scope.

| Delivery form | What it provides | Operational consideration |
|---|---|---|
| YAML files in a repository | Readable source and ordinary code review | Each consumer must retrieve the intended revision |
| OCI policy bundle | Registry-hosted artifact containing policies | Registry authorization and artifact identity matter |
| Kyverno installation chart | Kyverno controllers and cluster resources | This installs the engine, not merely a policy bundle |

## How it works in practice

The platform team keeps a small policy directory in its repository. It includes a policy file and optional bundle metadata. A local validation step can run before the push. The publishing job runs after review and authenticates to the registry using a narrowly scoped service identity. The CLI syntax documented by Kyverno is:

```sh
kyverno oci push ./policy.yaml -i registry.example.org/platform/policies:reviewed
```

For multiple policy files in the current directory, the documented form is:

```sh
kyverno oci push . -i registry.example.org/platform/policies:reviewed
```

The `-i` flag supplies the image reference. Before adopting these exact commands, the operator confirms the installed CLI's help output and the registry's authentication method. The documentation's examples demonstrate the command form, while repository host, path, and tag are organization-specific values. The team does not place credentials in the command line or commit them with the policy source.

After the push completes, the pipeline records the source commit, publishing identity, and artifact reference. A separate validation job retrieves or inspects the artifact using the CLI commands available in its pinned version. The job checks that expected policy names are present and that the artifact corresponds to the reviewed revision. A reviewer then approves promotion to the production registry path or environment. Cluster delivery occurs only after this gate.

The optional `kyverno-bundle.yaml` is a root-level file that gives a bundle a name and assigns resources to named sets. Use the version-matched documentation for its full schema. Reviewers should confirm both the policy resources and their bundle assignments. A policy omitted from the intended set may not be consumed as the team expects, even though its YAML exists in the source directory.

For a rollout, the operator first tests retrieval and validation in a nonproduction registry path. Then the team checks access control and confirms the approved image reference. Deployment automation consumes that exact artifact, applies the policies through its established procedure, and watches for admission or policy-report effects. If content is unexpected, the operator stops promotion, revokes or corrects the publication as appropriate, and traces the source commit. Do not repair a supply-chain issue by silently copying local YAML over the artifact because that breaks traceability.


```oca-lab
{
  "id": "kca-005-branch",
  "type": "branch",
  "title": "Trace the policy bundle from source directory to registry artifact",
  "start": "bundle-input",
  "nodes": {
    "bundle-input": {
      "prompt": "The push succeeded, but inspection of the exact registry tag shows another directory and omits policy.yaml. Which next check best isolates the cause?",
      "choices": [
        {
          "label": "Rotate registry credentials and push the same reference again.",
          "outcome": "This does not address the observed contents.",
          "verdict": "avoid",
          "explain": "The push succeeded and the artifact is readable, so first inspect what the command packaged."
        },
        {
          "label": "Compare the CLI push input and bundle inspection path with the intended source directory.",
          "outcome": "The source-to-artifact boundary is checked first.",
          "verdict": "best",
          "explain": "A successful push proves transport, not that the intended files were packaged.",
          "next": "bundle-verify"
        }
      ]
    },
    "bundle-verify": {
      "prompt": "The command input points to a sibling directory, while the registry tag and pull are correct. A corrected local bundle inspection now lists policy.yaml. What is the strongest next verification?",
      "choices": [
        {
          "label": "Treat the local inspection as proof and ask staging to retry the unchanged tag.",
          "outcome": "The destination artifact remains unverified.",
          "verdict": "avoid",
          "explain": "Local contents do not prove that the registry tag was updated with the corrected input."
        },
        {
          "label": "Push the corrected input to the reviewed staging reference, then inspect that exact artifact and confirm policy.yaml is present.",
          "outcome": "The corrected bundle is verified at the destination.",
          "verdict": "best",
          "explain": "Verify contents after publication using the exact reference that staging will consume."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a policy image as a Kyverno installation.** The artifact distributes policy content. The cluster still needs Kyverno controllers installed and configured.
- **Assuming a successful push means policies are active.** A separate consumer must retrieve and apply the intended content.
- **Using a broad registry credential.** Scope publishing and reading identities to the repositories and tasks they need.
- **Relying only on a mutable tag.** Record the artifact identity used for promotion and validate the retrieved content.
- **Skipping source review because the image is in a trusted registry.** Review policy and bundle changes before publishing.
- **Assuming bundle metadata syntax is universal.** Check the CLI and Kyverno documentation version used by the pipeline.
:::

:::exam-lens Exam focus
- Recognize an OCI registry as a distribution location for Kyverno policy bundles.
- Distinguish pushing a policy bundle from installing Kyverno controllers.
- Identify `kyverno oci push` and its image reference as the publishing operation.
- Explain why the source directory, bundle metadata, registry access, and artifact identity matter.
:::

## Summary

- Kyverno CLI can push policy files or a directory of policies into an OCI image.
- An optional root `kyverno-bundle.yaml` names a bundle and assigns resources to named sets.
- OCI storage distributes policy content; it does not install the policy engine or activate policies by itself.
- Review source, scope registry permissions, and validate the artifact before production consumption.
