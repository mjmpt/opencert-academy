---
id: aiio-l-1.7b
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-1.7]
lang: en
title: "Lifecycle components: registries, pipelines, and deployment"
summary: "Explain model registries, container images, CI validation, deployment targets, and rollback inside the AI lifecycle."
origin: ai-draft
sources:
  - url: https://docs.nvidia.com/deeplearning/tensorrt/latest/index.html
    title: "NVIDIA TensorRT Documentation (NVIDIA Docs)"
    checked: 2026-12-09
    expect: ["gpu", "inference", "tensorrt", "cuda"]
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/
    title: "Workload Resources (Kubernetes Documentation)"
    checked: 2026-12-09
    expect: ["kubernetes", "memory", "data"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Two teams deploy models with the same name but different content, and the on call engineer cannot tell which build is live after a rollback. The registry shows one entry while the serving hosts run two different images. You must specify the registry, pipeline, and deployment records that make every live model identifiable, auditable, and reversible.
:::

## What you need to know

### Core ideas for this decision

**Model and image registries**: Registries store versioned model artefacts and container images with immutable identifiers, so a name plus version resolves to exactly one object. Mutable tags such as latest break audit, because the content behind the tag can change between deploys. Deploy by immutable version, never by moving tag.

**Pipeline validation**: Continuous integration builds the serving package, runs functional and accuracy checks, and scans the image before staging. A pipeline that only builds without testing promotes unproven artefacts faster, which is the failure in the ticket. Gate promotion on pipeline evidence.

**Deployment targets**: The same package may target a central GPU cluster, a cloud service, or edge devices, and each target needs its own resource and hardware profile. Declaring the target platform in the record prevents a desktop built engine from being scheduled onto incompatible hardware. Record the target hardware for every engine.

| Record | Question it answers |
|---|---|
| Immutable version | Exactly what is deployed? |
| Pipeline report | What checks passed? |
| Target profile | Where can it run? |
| Serving config | How does it behave? |
| Rollback entry | What changed and why? |

### How the pieces fit together

**Configuration as an artefact**: Serving settings such as batch limits, precision, replica counts, and timeouts change behaviour as much as weights do. Storing configuration with the package makes a rollback restore the whole behaviour, not only the model file. Version serving configuration with the model.

**Rollback and audit records**: A rollback record states which version was replaced, which version returned, and what evidence triggered the change. Audit history in the registry turns incident response from memory into a queryable record. Query the registry during incidents, not chat logs.

### Reading evidence and choosing safely

#### Case review: rollback restored the image but not the behavior

During a release, a team deploys image tag `stable` to two GPU pools. One pool serves a newly converted engine with a changed batch limit; the other still has a previous engine because its pull was delayed. A latency alarm triggers rollback. The orchestrator reports that the old image tag is running, yet requests remain slow on one pool. The incident channel blames the model weights, while the platform operator suspects a fabric problem.

Both explanations are possible, but neither follows from the tag name. A mutable tag can point to different content over time, and the same container image can behave differently with another engine or serving configuration. A fabric issue should be supported by communication or network measurements, not inferred from latency alone. Start by collecting the immutable image digest, model artifact identifier, engine build, configuration version, and target hardware for each pool. Compare these with the registry promotion record and the deployment history.

If the slow pool has the previous image digest but still retains the changed batch configuration, the rollback was partial. If both pools have matching artifacts and settings but only one has longer network waits, fabric evidence deserves closer review. In this case, the registry records a configuration revision applied outside the image release. The service is not reproducible from the image tag, and the incident’s first resolution is to restore the complete known-good tuple: model, image, engine, configuration, and target profile. Verify behavior using the same request set and compare latency and output checks across both pools.

The follow-up is procedural. CI should test a package assembled from immutable inputs, validate the engine against its declared target, and carry the configuration revision into deployment. The registry should preserve promotion and rollback events, including the version replaced and the reason. A container digest alone is insufficient if behavior also depends on separately managed settings. A name is useful to humans, but it is not evidence that two nodes execute identical content. This case makes the registry, pipeline, deployment record, and rollback plan parts of one operational control.

## How it works in practice

:::predict Two serving pools display the same mutable image tag after rollback, but one remains slow. Registry history shows a configuration revision changed independently of the image. Which comparison can establish whether rollback restored the prior behavior?
Compare the immutable model and image identities, engine build, configuration revision, and target profile on both pools with the known-good promotion record. Then replay the same representative requests and inspect the same latency and output measures. The shared tag alone cannot prove that the pools have the same executable package or settings.
:::

The rollout history command is the audit view the ticket lacked. It shows revision numbers for the deployment, which map back to registry versions in a disciplined pipeline.

```bash
kubectl get deploy -n serving -o wide
kubectl rollout history deploy/model-service -n serving
cat <<'EOF'
deploy-by: immutable-version
rollback-target: previous-known-good
EOF
```

With immutable versions, the two machines running different content become visible immediately: their rollout revisions differ even though the service name is the same. The pipeline report then shows whether either revision passed evaluation, and the rollback entry states which revision staff intended to restore. Without those records, incident response degenerates into guessing from timestamps and file sizes. The fix is procedural as much as technical: promote by version, record target and configuration, and keep the previous version deployable until the new one has proven itself under live traffic.

:::warning Common pitfalls
- **Deploying a moving tag.** Latest can point at different content on different hosts at the same moment.
- **Keeping no pipeline report.** A build without checks is not evidence of quality.
- **Storing config in a wiki page.** Configuration must travel with the artefact that it controls.
- **Deleting the old version at promotion.** Rollback needs a retained known good release.
- **Targeting hardware by guess.** Converted engines are built for specific device capabilities.
:::

:::exam-lens Exam focus
A tag can point to different image contents over time. Compare the resolved digests and the effective settings on both pools. Rolling back the image may leave a changed batching policy in place. If the ticket asks whether rollback succeeded, require evidence from each pool after the change. Send the same request mix to both and record the serving version, output checks and latency distribution for each group.
:::

## Summary

- Model and image registries: Deploy by immutable version, never by moving tag.
- Pipeline validation: Gate promotion on pipeline evidence.
- Deployment targets: Record the target hardware for every engine.
- Configuration as an artefact: Version serving configuration with the model.
- Rollback and audit records: Query the registry during incidents, not chat logs.
