---
id: ckad-l-4.5
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.5
lang: en
title: ConfigMaps for application configuration
summary: Store non-confidential settings in ConfigMaps and consume selected values
  as environment variables or files.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/configuration/configmap/
  title: ConfigMaps (Kubernetes)
  checked: '2026-12-12'
  expect:
  - store non-confidential data in key-value pairs
- url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-pod-configmap/
  title: Configure a Pod to Use a ConfigMap
  checked: '2026-12-12'
  expect:
  - Configure a Pod to Use a ConfigMap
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
A regional news service keeps editorial endpoints and cache durations in image files. A routine configuration change currently requires rebuilding and promoting the application image, delaying a harmless change. The platform team wants a versioned configuration object that can be consumed by selected containers and verified during rollout.
:::

## What you need to know

### ConfigMaps hold non-confidential configuration

A ConfigMap stores non-confidential data as keys and values. It decouples settings from the container image, letting the same image run in development and production with different endpoints or feature settings. It is namespaced, so a Pod can refer to a ConfigMap in its own namespace. A ConfigMap is not a secure store. Do not put credentials, private keys, or tokens in it.

The data field contains UTF-8 strings. The binaryData field is intended for base64-encoded binary values. A key can be exposed in several ways: as individual environment variables, as a group of environment variables, as a mounted volume, or as a command argument assembled from a value. Choose the exposure form expected by the process. A process that reads a configuration file will not automatically interpret environment variables, and a process that reads an environment variable will not inspect an arbitrary mounted file.

### Create a ConfigMap declaratively

Use a manifest when configuration belongs in reviewed source control. For simple values, `kubectl create configmap` can also import literals or files. The `--from-file` form uses the filename as the key unless an explicit key is supplied. Inspect the resulting object before connecting it to a workload. Avoid putting private content in command history or manifests committed to a public repository.

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: newsroom-settings
data:
  EDITION: regional
  CACHE_SECONDS: "45"
  application.yaml: |
    endpoint: https://api.example.invalid
    retries: 3
```

The example has three keys. `application.yaml` is one string value containing multiple lines. Quoting the numeric-looking cache duration keeps it a string, which matches how environment variables and text configuration are consumed. The hostname is illustrative. A production manifest should contain the real service endpoint approved for that environment.

### Consume selected keys as environment variables

`env` with `valueFrom.configMapKeyRef` gives a container control over which keys it receives and under what variable names. `envFrom.configMapRef` imports every eligible key from the referenced map. The first is explicit and limits accidental exposure when the ConfigMap grows. The second is convenient when the map is purpose-built for one process. A missing required key prevents successful container startup; `optional: true` changes missing-object or missing-key handling and should be deliberate.

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: edition-preview
spec:
  containers:
    - name: web
      image: nginx:1.27
      env:
        - name: EDITION
          valueFrom:
            configMapKeyRef:
              name: newsroom-settings
              key: EDITION
        - name: CACHE_SECONDS
          valueFrom:
            configMapKeyRef:
              name: newsroom-settings
              key: CACHE_SECONDS
```

The container sees the values in its process environment. Changing the ConfigMap does not change environment variables in an already running process. Replace or restart the Pods so newly created containers receive updated values. A Deployment rollout is generally safer than manually deleting one Pod at a time because its controller maintains the desired replica count.

### Mount a ConfigMap as files

When software expects a file, define a volume with `configMap.name`, then mount it at the application's configuration directory. By default, each key becomes a file whose name is the key and whose contents are the value. `items` can select keys and map them to specific paths. `defaultMode` controls file permissions. A volume mount can hide existing files beneath the mount path, so select a dedicated directory or use a carefully planned subPath mount.

```yaml
spec:
  containers:
    - name: web
      image: nginx:1.27
      volumeMounts:
        - name: settings
          mountPath: /etc/newsroom
          readOnly: true
  volumes:
    - name: settings
      configMap:
        name: newsroom-settings
        items:
          - key: application.yaml
            path: app.yaml
```

Here `/etc/newsroom/app.yaml` receives the `application.yaml` value. The mount is read-only to the container. Kubelet updates projected ConfigMap volume data eventually after an update, but applications may need to reopen or reload files. A `subPath` mount does not receive automated updates. For predictable rollout behavior, version the ConfigMap name or trigger a Deployment rollout when configuration changes.

### Update and verify configuration safely

Configuration changes should have a reviewable source, a clear target workload, and a runtime check. Update the manifest, apply it, then inspect the object and Pod template. Use `kubectl describe configmap newsroom-settings` for keys and metadata, and `kubectl get pod edition-preview -o yaml` to see references and mounts. Avoid printing sensitive values in shared terminals, though ConfigMaps are explicitly non-secret data.

If the change is delivered through a Deployment, change its Pod template or use the team’s rollout mechanism. `kubectl rollout status deployment/newsroom` reports controller progress. Confirm the new Pod is Ready and that the application reports the expected edition. The API accepting a ConfigMap update does not prove that a process reloaded it. Check the actual consumer behavior and retain a rollback point for the previous configuration.

## Worked example

During a scheduled regional launch, the team changes `EDITION` from `global` to `regional` and lowers the cache duration. The Pod currently consumes `EDITION` through an environment variable. The operator updates the ConfigMap and applies it, but the existing process continues to report `global`. This is expected because environment variables are set when the container starts. The operator updates the Deployment template or initiates a controlled rollout, waits for available replicas, and checks the application endpoint for the regional response.

For a file-based setting, the application reads `/etc/newsroom/app.yaml` at startup. The team mounts a ConfigMap volume at `/etc/newsroom`. If it mounts the entire directory over a directory containing image-provided defaults, those existing files become hidden from the container view. A dedicated directory avoids that surprise. If only one file should be replaced, `items` maps a specific key. A subPath mount avoids hiding the directory, but it does not refresh when the ConfigMap changes. The operator therefore restarts the workload when updating that file.

The team also handles rollback. It stores the manifest in version control and reviews the diff before applying. If the new endpoint causes errors, it restores the prior data, rolls the Deployment, and confirms the previous endpoint works. This is a configuration rollback, not an image rollback, because the image itself did not change. Separating these release dimensions makes the cause and recovery path clearer.

## Comparison: environment variables and volume files

| Method | Best fit | Update behavior | Frequent concern |
| --- | --- | --- | --- |
| `configMapKeyRef` | A process expects a named environment variable | Existing process environment stays unchanged | Requires Pod recreation for a changed value |
| `envFrom` | A process needs most keys from a dedicated map | Existing process environment stays unchanged | Imports more keys than intended |
| ConfigMap volume | Application reads configuration files | Projected files update eventually | Application may not reload; mount can hide files |
| ConfigMap `subPath` mount | One file must appear at an exact path | Does not receive automated updates | Requires Pod restart after changes |

:::warning Common pitfalls
- **Putting credentials in a ConfigMap.** ConfigMaps are for non-confidential data. Use a Secret for sensitive values.
- **Expecting environment variables to refresh.** They are fixed at container start. Roll Pods to consume a new value.
- **Mounting over a populated directory.** The mount can obscure files from the image. Pick a dedicated path.
- **Assuming subPath updates.** A subPath mount does not receive automated projected updates. Restart the Pod after a change.
- **Using `envFrom` with unrelated keys.** Every eligible key is imported. Prefer explicit references when the map is shared.
- **Confusing an accepted API update with application adoption.** Verify the Pod and application state, not just the ConfigMap object.
- **Leaving key names ambiguous.** Keep names stable and descriptive, especially when several teams own adjacent settings.
:::

:::exam-lens Exam focus
Recognize that ConfigMaps separate non-confidential configuration from image content. Given a manifest, identify whether data reaches a container through an environment variable or file. Select a key explicitly, mount a map as a volume, and understand why an existing environment does not change after a map update. Check that the ConfigMap is in the Pod namespace and that referenced key names match exactly. For file updates, consider whether the application reloads data and whether subPath prevents projected updates.

ConfigMaps hold non-confidential string configuration. A Pod consumes keys as environment variables or as files in a mounted volume. Environment values require a new container to change, and subPath-mounted files do not get automated projected updates. Keep maps purpose-specific, mount them at deliberate paths, and verify both rollout and application behavior.
:::

## Summary

- ConfigMaps hold non-confidential configuration as keys and values.
- Use `configMapKeyRef` for selected environment variables and `envFrom` for a purpose-built map.
- ConfigMap volumes project keys as files, while a mount can obscure existing image files.
- Environment variables need replacement Pods to change; `subPath` files do not update automatically.
- Verify rollout and application behavior after changing configuration.

:::predict A Deployment still reports Ready after a ConfigMap change, but a diagnostic endpoint shows the old feature mode and the Pod environment contains `MODE=legacy`. The ConfigMap now says `MODE=stable`. Which mechanism explains the evidence, and what should the administrator verify next?

The process environment was set when the container started, so updating the ConfigMap does not change the existing environment. Confirm the Pod uses the intended ConfigMap key, then roll out replacement Pods and verify the new process environment and application response.
:::
