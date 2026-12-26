---
id: lpidev-l-017
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-702.1
lang: en
title: Operate containers through their lifecycle
summary: Use runtime commands to start, inspect, troubleshoot, stop, and replace containers deliberately.
origin: ai-draft
sources:
- url: https://www.lpi.org/our-certifications/exam-701-objectives/
  title: Exam 701 objectives (Linux Professional Institute)
  checked: '2026-12-13'
  expect:
  - Operate and access containers
- url: https://docs.docker.com/engine/containers/run/
  title: Running containers (Docker Docs)
  checked: '2026-12-13'
  expect:
  - Docker runs processes in isolated containers
- url: https://docs.podman.io/en/latest/markdown/podman-run.1.html
  title: podman-run manual
  checked: '2026-12-13'
  expect:
  - Run a process in a new container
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
A media company deploys a thumbnail worker in containers on two Linux hosts. One worker exits repeatedly after a configuration change, and the on-call engineer sees several old container names in the inventory. The incident procedure needs a safe sequence to identify the failed instance, collect evidence, correct its launch configuration, and confirm the replacement is healthy.
:::

## What you need to know

### Create, start, and stop are different actions

`docker run` creates a container from an image and starts its configured process. The process may run in the foreground or in detached mode. When the main process exits, the container stops, but the object remains available for inspection unless an option or later cleanup removes it. `docker start` starts an existing stopped container with the configuration it already has. It does not revise the image, environment, mounts, or port mappings captured when that container was created.

When a configuration change is needed, operators commonly create a replacement container with corrected options and then retire the old instance after checking service health. Editing a running process interactively may be useful for diagnosis, but it is not a durable configuration change. Reproducible launch settings should be stored in a reviewed command, Compose file, or other deployment definition. This makes later replacement predictable and enables another administrator to reconstruct the intended service.

The lifecycle is not the same as a virtual machine lifecycle. A container wraps a process with isolation and filesystem configuration. If the process ends, the container can stop even though the host and engine remain healthy. Determine whether the failure is in the application, its runtime configuration, a dependency, or the host before restarting repeatedly.

### Inspect before changing

Use `docker ps` to see running containers and `docker ps -a` to include stopped ones. `docker inspect` reports structured details such as the configured image, environment, mounts, networks, and state. `docker logs` reads the container process output captured by the engine. These commands answer different questions: a status line is a quick inventory, inspect reveals configuration, and logs provide application output.

`docker exec` runs an additional process inside a running container. It is useful for a targeted diagnostic command when the image includes the necessary tool. It does not repair the image or persist a deployment correction. Avoid installing untracked packages or changing files interactively in production as a routine fix. Such actions create state that disappears on replacement and are difficult to audit. Prefer logs, health checks, metrics, and controlled diagnostic containers when the application image is intentionally minimal.

Podman provides analogous lifecycle and inspection commands, including `podman ps`, `podman inspect`, `podman logs`, and `podman exec`. Rootless Podman runs under a user context and has a different relationship to host privileges and storage than a rootful service. Establish which account owns the container before attempting inspection or cleanup. A command run by another user may show a different container inventory.

### Stop, remove, and cleanup

Stopping a container requests that its process terminate according to the runtime's behavior and configured stop handling. Removing a container deletes the container object and its writable layer. It does not mean that every related image or named volume is also removed. Treat image cleanup and volume cleanup as separate changes because they have different effects and different data-retention risks.

A forced removal can terminate a running process without the normal shutdown sequence. Use it only when the incident procedure supports that consequence. Before cleanup, record the container ID, image identity, exit status, mounts, and relevant logs. Do not remove a data volume merely because its application container is being replaced. Confirm backups and the data owner's approval before a volume removal operation.

A restart policy can ask an engine to restart a container under configured conditions. It is not a substitute for diagnosing a crash loop. Repeated restarts may hide the initial error and amplify load against a failing dependency. Check whether a restart is expected, inspect recent logs, and compare the current instance settings with the deployment definition.

## How it works in practice

For the failed thumbnail service, first identify the exact stopped object and inspect its recent output:

```sh
docker ps -a --filter name=thumbnail
docker inspect thumbnail-worker
docker logs --tail 80 thumbnail-worker
```

Assume the logs show a missing required setting, and the change record confirms a variable name correction. Do not repeatedly start the old object, because its stored environment remains unchanged. Start a corrected candidate with an explicit name and reviewed settings:

```sh
docker run -d --name thumbnail-worker-v2 \
  --env THUMBNAIL_QUEUE=preview \
  registry.example.net/media/thumbnail:4.7.2
```

Check its state and logs, then use an application health check or a controlled test request to confirm behavior. If the worker uses a persistent volume, verify the expected mount before directing work to it. Only after the replacement is healthy should the old container be stopped and removed according to the rollout plan. Keep the old image available until the rollback window closes if policy requires it.

A useful incident record includes the old and new image references, the container IDs, changed launch settings, timestamps, health evidence, and rollback action. This separates observed facts from assumptions. If the new instance exits again, compare its inspect output and logs with the known-good instance. Do not infer that a process is healthy solely because the container has a running status; the application may be unable to serve requests while its process remains alive.

For Podman, substitute the appropriate `podman` commands and confirm which user owns the container. A rootless user's inventory is not necessarily the same inventory visible to a system-level administrator. Keep the same diagnostic sequence: inventory, inspect, logs, corrected configuration, health validation, then controlled retirement.

### Lifecycle command comparison

| Command family | Primary use | Does it change launch configuration? |
| --- | --- | --- |
| `run` | Create and start a new container | Yes, for the new instance |
| `start` | Start an existing stopped container | No |
| `inspect` | Read configuration and runtime state | No |
| `logs` | Read captured process output | No |
| `exec` | Run a diagnostic process in a running container | No durable deployment change |
| `stop` and `rm` | End and remove an instance | Removes instance state when removed |

### Worked diagnostic: replace the instance when launch settings change

The stopped `thumbnail-worker` logs show a missing `THUMBNAIL_QUEUE` setting, and `docker inspect` confirms that the old container was created without it. Starting the same object will reuse its stored configuration. Record the container ID, image, mounts, exit status, and relevant logs, then create a replacement from the reviewed definition with the corrected setting. Verify the expected volume before directing work to the replacement, and confirm application health with the documented signal or a controlled request. Retire the old container only under the rollout plan after the replacement is healthy. Do not remove the data volume as part of ordinary container cleanup. For Podman, also confirm the user context because rootless and rootful inventories may differ.

```oca-lab
{
  "id": "lpidev-l-017-container-lifecycle",
  "type": "branch",
  "title": "Replace a failed worker safely",
  "prompt": "Use stored container configuration and health evidence to choose the next action.",
  "start": "config",
  "nodes": {
    "config": {
      "prompt": "The stopped thumbnail worker logs report a missing queue setting. Inspect shows that the container was created without the corrected variable. What should the operator do?",
      "choices": [
        {
          "label": "Run `start` again and expect it to load the new value from the operator's shell.",
          "verdict": "avoid",
          "outcome": "Leave the creation-time queue setting unchanged",
          "explain": "The stopped object was created without the corrected queue variable. `start` reruns that stored configuration; a value in the shell does not rewrite it."
        },
        {
          "label": "Record the old image, ID, logs, and mounts, then create a replacement from the reviewed definition with the corrected setting.",
          "next": "health",
          "verdict": "best",
          "outcome": "Launch a replacement with the reviewed queue setting",
          "explain": "Create a new instance from the reviewed definition so the corrected environment is captured. Keep the failed instance evidence available for comparison."
        }
      ]
    },
    "health": {
      "prompt": "The replacement is running, but no application health check has been performed. What should happen before retiring the old container?",
      "choices": [
        {
          "label": "Verify the expected mount, logs, and an approved application health signal; then retire the old container under the rollout plan.",
          "verdict": "best",
          "outcome": "Verify the worker and its mounted data before retiring the old instance",
          "explain": "Running status is not application health. Check logs and the approved health signal, confirm the expected mount, and retain the volume during replacement."
        },
        {
          "label": "Remove both containers and the named volume as one cleanup action.",
          "verdict": "avoid",
          "outcome": "Keep the named volume outside routine container cleanup",
          "explain": "Removing the failed and replacement containers is separate from deleting persistent data. Confirm the volume's owner, backup, and approval before any deletion."
        }
      ]
    }
  },
  "trademark": "Illustrative, simulated container lifecycle exercise."
}
```

:::predict `thumbnail-worker` is stopped, and its logs show the queue setting is missing. The updated value is in the reviewed deployment definition, but not in the existing container. Should the operator use `start` or create a replacement?
Create a replacement with the reviewed launch settings. `start` reuses the stopped container's original configuration. Inspect its mounts and retain the volume while validating the replacement, then retire the old instance according to the rollout plan.
:::

:::warning Common pitfalls
- **Using `start` after changing an environment variable in a terminal.** Recreate the container with the corrected setting.
- **Inspecting only running instances.** Include stopped containers when investigating an exit.
- **Treating `exec` changes as permanent.** Put required changes into the image or deployment definition.
- **Deleting a volume during routine container cleanup.** Verify its contents, backup, and owner separately.
- **Assuming “running” means service-ready.** Test the application endpoint or its documented health signal.
- **Running Podman commands as the wrong account.** Confirm rootless or rootful ownership before troubleshooting.
:::

:::exam-lens Exam focus
- Select commands for inventory, configuration inspection, logs, and an in-container diagnostic.
- Distinguish starting an existing container from creating a replacement.
- Explain why container removal and volume removal are separate decisions.
- Diagnose a process exit using evidence before repeating restarts.
:::

## Summary

- `run` creates a new instance; `start` reuses an existing stopped instance.
- Inspect configuration and logs before changing or removing a container.
- Interactive diagnostics do not replace a reviewed deployment definition.
- Validate application health, not just container process state.
- Protect persistent volumes during container replacement and cleanup.
