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
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/configuration/configmap/
    title: "ConfigMaps (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["subPath", "environment variables", "immutable"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/configure-pod-configmap/
    title: "Configure a Pod to use a ConfigMap (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Add ConfigMap data to a specific path", "ConfigMapKeyRef"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Change window: update the report interval without replacing the image
An inventory reporting service reads a configuration file beneath `/etc/report-config`. A second container in the workload reads `REPORT_LEVEL` from its environment. Both settings come from a ConfigMap in the same namespace. The incident log says a file change became visible, but the environment variable remained at its old value. The change owner asks you to identify the two delivery paths and verify which processes actually adopted the change.
:::

## Choose the ConfigMap delivery mechanism

A ConfigMap is a namespaced API object for configuration that does not require secret handling. Store UTF-8 strings in `data` and binary values in `binaryData`. A literal and the contents of a file can both be values. In a volume example, a key can hold an entire application configuration file, with line breaks preserved. Within `data`, a number must be represented as a string. For example, quote `"30"` in a YAML entry for a setting that the application parses as seconds.

A Pod can read individual settings through `env[].valueFrom.configMapKeyRef`. This maps an API key to the environment name that the program expects. `envFrom` imports a whole ConfigMap, subject to valid environment names and the rules for conflicting names. Use individual references when an application only needs one or two values or the container has an established interface. Use a volume when the program reads a file or when you want to verify file projection independently from how the process reads it.

| Consumer path | Good fit | Effect of an in-place ConfigMap update |
|---|---|---|
| `configMapKeyRef` | One value mapped to a named environment variable | A running process keeps the value it received at startup |
| `envFrom` | A collection of values that already match the application's environment names | Replace the Pods to inject the new values |
| ConfigMap volume mounted as a directory | One or more config files | The kubelet eventually updates projected files. The application still has to read them |
| ConfigMap volume mounted with `subPath` | A fixed file in a directory whose other contents must remain visible | The mounted file does not receive later ConfigMap updates |

A ConfigMap may also be read by a program that calls the API directly with authorized credentials. That is a different integration. For an ordinary Pod volume or environment reference, the referenced object must be in the Pod's namespace. Create the object before the Pod unless the consumer is deliberately written to handle an optional reference. An optional reference can let a container start with absent configuration, so decide which defaults are safe before enabling it.

## Project a named key using the upstream volume example

The Kubernetes [ConfigMap volume tutorial](https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/configure-pod-configmap/#add-configmap-data-to-a-specific-path-in-the-volume) shows how the `items` list maps one key to a filename. This example adapts that pattern to a reporting workload and also reads a separate key as an environment variable. The test Pod prints two non-sensitive settings and exits. Use the example only in a sandbox with the `stage` namespace already defined. Reserve a separate mount directory because a mounted volume can hide image files already present at the chosen path.

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: report-settings
  namespace: stage
data:
  log-level: info
  report.ini: |
    interval=30
---
apiVersion: v1
kind: Pod
metadata:
  name: report-config-check
  namespace: stage
spec:
  restartPolicy: Never
  containers:
    - name: check
      image: registry.k8s.io/busybox:1.27.2
      command: ["/bin/sh", "-c", "printf 'REPORT_LEVEL=%s\\n' \"$REPORT_LEVEL\"; cat /etc/report-config/worker.ini"]
      env:
        - name: REPORT_LEVEL
          valueFrom:
            configMapKeyRef:
              name: report-settings
              key: log-level
      volumeMounts:
        - name: config
          mountPath: /etc/report-config
          readOnly: true
  volumes:
    - name: config
      configMap:
        name: report-settings
        items:
          - key: report.ini
            path: worker.ini
```

Save the two documents in `report-config-check.yaml`. `report.ini` is the data key. `worker.ini` is the name made visible to the container beneath the mount directory. Because `items` selects just that key, the `log-level` entry does not become an extra file. The Pod consumes it through the separate environment reference. The projected file is read-only to the container. Make the change on the ConfigMap or adopt a new version of that resource.

```bash
kubectl apply -f report-config-check.yaml
kubectl -n stage get pod report-config-check
kubectl -n stage logs pod/report-config-check
```

Expected output contains `REPORT_LEVEL=info` and `interval=30`. This one-shot Pod provides a point-in-time check, so a completed Pod will not report new content after an update. For a live service, check a running Pod or measure the application after it reloads. If your app reads the file only during startup, plan a rollout even when the expected file change is visible. The state of the resource in the API and the state used by an existing process can differ legitimately.

## Verify the update from the application's side

Apply a change to the ConfigMap and read it back in the correct namespace. For a directory mount, allow time for the kubelet sync and cache propagation. Avoid treating the update as immediate. Confirm the file mounted in the intended container before diagnosing application behavior. If the expected file contents appear but the report cadence does not change, check whether the application supports reloading configuration. A supervised restart of the Deployment may be the supported way to reread it.

If the service consumes environment values, create replacement Pods by updating its Pod template or use the approved restart procedure. `kubectl rollout restart deployment/<name>` can trigger a replacement rollout while retaining its current resource references. In a declarative pipeline, one alternative is to create a named version such as `report-settings-v2`, then update the Deployment to point to it. This ties the chosen configuration object to the revision. Keep the prior object for a rollback until its consumers and retention requirements have been checked.

An immutable ConfigMap protects its data fields against in-place edits. To change to a new value, create another ConfigMap and update the consumers. Deleting and recreating with the old name is disruptive if workloads still reference it. Versioned names also make it possible to review the old and new changes side by side before replacing Pods.

If the test Pod never starts, inspect its events with `kubectl -n stage describe pod report-config-check`. Distinguish an object lookup failure, a missing non-optional key, and a container image issue. A missing object in a different namespace can look like a spelling error. Verify the namespace, object name and exact key path. If the source is correct and a live Pod continues to see an old file, check whether its volume mount uses `subPath` before asking for a longer cache period.

:::predict The API shows a new `log-level`, and the running container was created before the update. Its `REPORT_LEVEL` comes from `configMapKeyRef`. Which state changes without recreating the Pod?
The ConfigMap object changes in the API. The environment value already passed to the container process stays as it was. Replace the Pod to read the new value during container startup.
:::

Suppose two replicas start at different times during a rollout while someone edits a shared ConfigMap in place. They could load different values even though they have the same image and Pod template. For a setting that must be consistent across a replica set, publish the configuration change as part of the rollout. Confirm the new revision references the same named version on each Pod and that all old endpoints have left service before reporting a consistent state.

:::exam-lens Read the requested interface before choosing an injection mechanism
Pin the correct namespace, key and target path. Environment references deliver startup configuration. A directory mount delivers files that can refresh. The application still controls whether it reads the refreshed values.
:::
