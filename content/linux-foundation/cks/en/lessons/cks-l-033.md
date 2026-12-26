---
id: cks-l-033
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-5.2
lang: en
title: Trace a workload from source to its software inventory
summary: Connect build records, SBOMs, and artifact repositories so a response team can identify what entered a
  cluster.
origin: ai-draft
sources:
- url: https://kubernetes-sigs.github.io/bom/cli-reference/
  title: BOM CLI Reference (Kubernetes SIGs)
  checked: '2026-12-13'
  expect:
  - bom document query
- url: https://kubernetes.io/docs/concepts/containers/images/
  title: Images (Kubernetes)
  checked: '2026-12-13'
  expect:
  - imagePullSecrets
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
A regional health provider receives a vulnerability notice for a library used by its appointment service. The deployment team can identify the running image digest, but its build record lists only a mutable tag and no component inventory. Your task is to establish which build inputs and artifacts correspond to the workload, then make that evidence useful during incident response.
:::

## What you need to know

### The chain of evidence

A software supply chain includes source, dependencies, build steps, produced artifacts, storage, and deployment. Each handoff should preserve identifiers that let an operator move from one stage to the next. A commit identifier can locate source, a pipeline run can locate the build, an image digest can identify exact image content, and an SBOM can describe components observed in an artifact. These identifiers answer different questions. A commit does not prove which dependencies were resolved, and an SBOM does not prove that the image was approved.

A container tag such as `appointment:stable` is a label. A registry can move that label to a different image. A digest identifies image content by its cryptographic hash and therefore provides a stable reference for comparison. Record the digest deployed by the workload and retain the relationship to the build run that produced it. The Kubernetes image documentation explains image references and pull behavior, including private registry credentials through `imagePullSecrets`.

### SBOM purpose and limits

A software bill of materials is a machine-readable inventory of software components associated with a product or artifact. It can help answer whether a vulnerable package appears in an image, which versions were included, and which teams may need to respond. It is valuable only when its scope and provenance are understood. An inventory generated from a source directory may differ from one generated from the final image because build steps can add, remove, or transform files.

Treat the SBOM as evidence with context. Preserve the format and tool version, generation time, source revision, target image digest, and pipeline identity. Validate that the file parses and that it names the artifact you intend to deploy. A successful generator exit alone does not establish completeness. Language package managers, operating system package databases, vendored code, and statically linked components may require different discovery methods.

An SBOM also does not determine whether a component is exploitable in your configuration. It narrows investigation and supports prioritization. The security team still checks the advisory, affected version range, reachable code, compensating controls, and remediation path. Avoid presenting a clean inventory scan as proof that an image is safe.

### CI/CD and artifact repositories

A continuous integration pipeline should make build inputs visible and produce outputs in a controlled location. Limit who can change pipeline definitions and who can publish release artifacts. Separate credentials used to read dependencies from credentials allowed to publish production images. Keep build logs and artifact metadata long enough to support incident timelines, while applying the organization’s retention and access rules.

An artifact repository centralizes storage, access policy, retention, and promotion. A common pattern builds once, records the digest, scans and reviews that artifact, then promotes the same digest between repositories or environments. Rebuilding separately for production can produce a different artifact even when the source tag is unchanged. The repository should preserve immutable identifiers and provenance records alongside image content.

The chain is stronger when every link references the next by a stable identifier. A deployment record that says only `appointment:stable` leaves ambiguity. A pipeline record that records source revision, dependency lock information, builder identity, image digest, and SBOM location lets responders reconstruct the path. Store credentials outside source control and scope them to the smallest required action.

### Comparison

| Evidence | What it helps establish | What it does not establish alone |
|---|---|---|
| Source revision | Which source tree was selected | Which dependencies or build steps were used |
| Build record | Which pipeline and inputs ran | Whether the resulting artifact was deployed |
| SBOM | Which components the tool identified | Whether the inventory is complete or a component is exploitable |
| Image digest | Exact image content reference | Who built it or whether policy approved it |
| Repository audit record | Who accessed or promoted an artifact | Whether the running cluster uses that artifact |

## How it works in practice

For the health provider, begin with the live Pod specification and record the full image reference, including its digest when present. Compare it with the container status image ID and the deployment controller’s template. This separates the requested reference from the content the node reports as running. Follow the digest into the artifact repository and locate the publishing pipeline run. Confirm that the run’s source revision and build parameters match the approved change.

Next inspect the SBOM attached to that build. The Kubernetes SIG BOM CLI reference describes commands for generating and querying SBOM documents. In a controlled build environment, a team might generate a document and query it as part of a review step:

```sh
bom generate --help
bom document query --help
```

These help invocations check the installed tool’s supported flags without assuming a particular output format or project configuration. The actual pipeline should pin a reviewed tool version and use the organization’s approved generation settings. Save the resulting document as an artifact, calculate or record its digest, and attach metadata linking it to the image digest and pipeline run. Avoid writing registry credentials into shell arguments or logs.

For the vulnerability notice, query the inventory for the affected package and compare its version with the advisory’s affected range. If the component is present, identify every image digest produced from the same dependency inputs. Search deployment records by digest, not only by tag. If an SBOM is missing or its target digest does not match, mark the evidence gap and regenerate it from the exact artifact where possible. Do not silently substitute an inventory from a nearby source revision.

Finally, record the operational decision: affected deployments, validation owner, replacement digest, rollout time, and post-deployment check. Retain the prior evidence according to policy so a later review can explain the timeline. A vulnerability workflow should include both technical remediation and communication to service owners.

During a response, record the Pod UID, namespace, container name, node, image reference, and runtime imageID from the same observation window. A Deployment can change while an older Pod continues running, so the current template is not a substitute for the Pod's resolved content. Preserve the registry manifest and build record before retention jobs remove them. If a registry mirror rewrites references, document the source and mirror digests and the mapping that the runtime reports. A component name alone is not enough to decide exposure: compare the component version and platform with the affected advisory, then determine whether the vulnerable code is present and reachable in the deployed workload. Keep that assessment attached to the digest, since a rebuilt image can have a different inventory even when the application tag is unchanged.

:::predict The running Pod reports digest sha256:ab12, while mutable tag release now resolves to sha256:cd34; build 812 has an SBOM whose subject digest is sha256:ab12. Which artifact should response investigate?

Investigate sha256:ab12 because the Pod reports that content digest. Correlate imageID with build 812 and the SBOM subject, preserving build provenance instead of inferring deployed content from the moved tag.
:::

:::warning Common pitfalls
- **Treating a tag as immutable.** Resolve and record the digest at promotion and deployment time.
- **Assuming an SBOM is complete by definition.** Check its generation scope, tool, and artifact association.
- **Generating an inventory only from source.** Compare it with evidence from the final image when build steps can alter contents.
- **Rebuilding for each environment.** Promote the same reviewed digest when policy permits.
- **Putting publish credentials in pipeline output.** Use protected secret storage and narrowly scoped identities.
- **Treating a passing scan as a safety guarantee.** Confirm advisory applicability and runtime context separately.
:::

:::exam-lens Exam focus
- Distinguish source, build, inventory, repository, and deployed-image evidence.
- Use an SBOM to find component presence and version, while recognizing its limits.
- Trace an image digest back to the pipeline and approved source revision.
- Preserve evidence that helps responders identify affected workloads.
:::

## Summary

- Supply-chain records need stable links between source, build, inventory, artifact, and deployment.
- A digest identifies image content more reliably than a movable tag.
- An SBOM supports component discovery but does not prove completeness or safety.
- Artifact repositories provide controlled storage and promotion points.
- Build once and promote the reviewed artifact to reduce variation.
- Record evidence gaps explicitly and investigate them before drawing conclusions.
