---
id: cka-l-2.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.2]
lang: en
title: "ConfigMaps: external configuration for workloads"
summary: "Create ConfigMaps from literals and files, mount them as volumes or env vars, and update consumers safely."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-pod-configmap/
    title: "ConfigMaps (Kubernetes)"
    checked: 2026-12-11
    expect: ["ConfigMap"]
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2026-12-11
    expect: ["Create a Deployment to rollout a ReplicaSet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Application settings live inside container images, forcing rebuilds for every environment tweak. The team externalises configuration into ConfigMaps: properties files mounted at /etc/app, plus environment variables from key values. Changing behaviour becomes a ConfigMap update and pod restart rather than an image rebuild. ConfigMaps are a named CKA competency with several consumption modes examiners probe.

## What you need to know

### ConfigMaps store key value configuration

A ConfigMap holds string keyed data: literal values, whole files, or binary-ish content in binaryData. Creation paths include kubectl create configmap --from-literal, --from-file, and declarative YAML. ConfigMaps are namespaced and consumed by pods in the same namespace. Size limits keep ConfigMaps for configuration, not bulk data. The scenario stores application.properties from file and feature flags from literals in one ConfigMap. Naming keys predictably matters because mounts and env projections reference keys directly.

ConfigMap keys are the contract. Predictable names make consumption predictable.

### Mounting projects files into containers

Volume mounts project each key as a file under a mount path, with optional item mappings renaming keys or selecting subsets. Environment variables from ConfigMap keys inject values at container start. envFrom imports all keys as environment variables at once. Mounted files update in place when ConfigMaps change, though processes must reload or restart to notice. Env vars never update running containers. The administrator mounts config files for hot-reloadable settings and uses env for startup settings, matching each consumption mode to update behaviour.

Volumes update live, env vars freeze at start. Choose by reload behaviour.

### Updates require rollout awareness

Changing a ConfigMap does not restart pods automatically. Applications reading files must watch or reload; env based apps need pod restarts. Rolling restarts via deployment rollout restart or template hash annotations force convergence. Generic config checksums in pod template annotations automate restarts when ConfigMaps change in GitOps flows. The scenario annotates the Deployment with a config hash so ConfigMap updates roll pods automatically. Exam tasks verify mounted file contents and env values inside running containers, testing consumption literacy.

ConfigMap changes alone do not restart pods. Wire rollout triggers deliberately.

### Immutability option protects hot configuration

ConfigMaps can be created immutable, preventing updates and protecting against accidental mutation of hot configs many pods share. Immutable volume mounts still receive file contents at pod start correctly. Operational trade-off: safety versus update flexibility requiring recreation. The scenario marks production credentials-adjacent config immutable after an accidental staging edit landed in production through a shared ConfigMap mistake. Immutability and namespace scoping together bound blast radius. Knowing the immutable field shows curriculum-level ConfigMap depth.

Immutable ConfigMaps fail updates loudly, which is sometimes exactly the point.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the rebuild-free configuration change, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the rebuild-free configuration change as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Externalise application configuration into a ConfigMap consumed by volume and env.

1. Create a ConfigMap from a properties file and literal flags.
2. Mount the ConfigMap as a volume in the Deployment template.
3. Inject selected keys as environment variables for startup settings.
4. Annotate the pod template with a config checksum for rollout on change.
5. Update the ConfigMap and verify mounted content plus rolling restart.

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
  namespace: production
data:
  application.properties: |
    server.port=8080
    feature.cache=v2
  LOG_LEVEL: "INFO"
```

The ConfigMap carries a whole properties file as one key and a literal log level as another. File content mounts under the chosen path with the key as filename. Environment projection reads LOG_LEVEL at container start. Updates flow to mounted files immediately while restarts remain necessary for env consumers, the split this lesson teaches.

| Consumption | Update behaviour | Best for |
|---|---|---|
| Volume mount | Files update in place | Reloadable file config |
| env valueFrom | Frozen at container start | Startup settings |
| envFrom | Frozen, whole map import | Simple bulk settings |
| Immutable map | Updates rejected | Hot shared configuration |

## Common pitfalls

- **Expecting env updates without restarts.** Env vars freeze at start. Restart pods for env changes.
- **Stuffing bulk data into ConfigMaps.** Size limits and etcd pressure follow. Configuration only.
- **Cross namespace references.** ConfigMaps are namespaced. Pods consume same namespace maps.
- **Renaming keys casually.** Mounts and env projections break silently. Treat keys as API contracts.
- **Editing live ConfigMaps without rollout plan.** Half the fleet reads old config. Roll deliberately.

## Exam focus

- Create ConfigMaps from literals and files.
- Mount ConfigMaps as volumes with item selection.
- Inject ConfigMap values as environment variables.
- Trigger rollouts when configuration changes.

## Summary

- The rebuild-free configuration change comes first: read current cluster state before changing anything.
- **ConfigMaps store key value configuration**: A ConfigMap holds string keyed data: literal values, whole files, or binary-ish content in binaryData.
- **Mounting projects files into containers**: Volume mounts project each key as a file under a mount path, with optional item mappings renaming keys or selecting subsets.
- **Updates require rollout awareness**: Changing a ConfigMap does not restart pods automatically.
- **Immutability option protects hot configuration**: ConfigMaps can be created immutable, preventing updates and protecting against accidental mutation of hot configs many pods share.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
