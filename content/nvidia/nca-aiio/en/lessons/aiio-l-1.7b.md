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

## Scenario

Two teams deploy models with the same name but different content, and the on call engineer cannot tell which build is live after a rollback. The registry shows one entry while the serving hosts run two different images. You must specify the registry, pipeline, and deployment records that make every live model identifiable, auditable, and reversible.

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

Start from the management plane the exam expects you to name correctly. Hardware, firmware, driver, container runtime, orchestrator, and application are related but they are not interchangeable, and each layer fails in its own way. When output disagrees, trust the layer closest to the symptom: check device state for a GPU symptom, check pod state for a scheduling symptom, and check fabric counters for a network symptom. Change one layer at a time, use the native tool for that layer, and avoid editing generated configuration directly when a command is provided to manage it.
A second habit protects the conclusion: separate what the tool measured from what the workload experienced. Device counters, pod states, and switch ports each describe one layer, and the user visible symptom lives at the join between layers. Writing the claim at the correct layer prevents the classic overstatement where a healthy link is reported as a healthy job, or a ready pod is reported as a serving model. Exam scenarios reward that precision because distractors routinely promote evidence from the wrong layer.

### Reading evidence and choosing safely

When you verify, look for three agreements: the submitted configuration says what you intended, the running system reports the same value, and the user visible behaviour matches the ticket. Many AI settings are read once at job start, so a correct file with a stale job looks broken until the job is resubmitted, while a running setting that was never saved looks fixed until the next allocation. Naming which of those three agreements failed tells you whether to edit, resubmit, or restart, instead of repeating the same command and hoping the output changes.
Documentation is part of the fix, not paperwork after it. The next engineer inherits the command, the before and after values, and the layer that moved, which is enough to reproduce the reasoning without repeating the incident. Keep screenshots out of the record when a field or a counter proves the point, and state the expected condition in advance so success is judged against a criterion rather than recognised by vibes after the fact.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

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

## Common pitfalls

- **Deploying a moving tag.** Latest can point at different content on different hosts at the same moment.
- **Keeping no pipeline report.** A build without checks is not evidence of quality.
- **Storing config in a wiki page.** Configuration must travel with the artefact that it controls.
- **Deleting the old version at promotion.** Rollback needs a retained known good release.
- **Targeting hardware by guess.** Converted engines are built for specific device capabilities.

## Exam focus

- For lifecycle components: registries, pipelines, and deployment, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Model and image registries: Deploy by immutable version, never by moving tag.
- Pipeline validation: Gate promotion on pipeline evidence.
- Deployment targets: Record the target hardware for every engine.
- Configuration as an artefact: Version serving configuration with the model.
- Rollback and audit records: Query the registry during incidents, not chat logs.
