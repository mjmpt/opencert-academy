---
id: lpidev-l-021
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-702.2
lang: en
title: Update Compose services with controlled replacement
summary: Rebuild or pull the intended service image, recreate only the required containers, and verify state and
  connectivity after the change.
origin: ai-draft
sources:
- url: https://docs.docker.com/compose/how-tos/production/
  title: Use Compose in production (Docker)
  checked: '2026-12-13'
  expect:
  - docker compose build web
  - stops, destroys, and recreates just the web service
- url: https://docs.docker.com/reference/cli/docker/compose/up/
  title: docker compose up reference (Docker)
  checked: '2026-12-13'
  expect:
  - stopping and recreating the containers
  - preserving mounted volumes
- url: https://docs.docker.com/compose/how-tos/networking/
  title: Networking in Compose (Docker)
  checked: '2026-12-13'
  expect:
  - the old container is removed
  - same name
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
A regional clinic deploys an appointment API and a background reminder worker with Compose on a single Linux host. A security patch is ready for the API, but the worker is processing a queue and the database contains live appointments. The change owner must update the API, avoid an unnecessary dependency restart, and confirm the application is healthy before closing the maintenance ticket.
:::

## What you need to know

### A service update can replace its container

Compose compares the requested service configuration and image with the containers that already exist. When a service configuration or image changes, `docker compose up` can stop and recreate the affected container. Mounted volumes are preserved through that container replacement. This is the normal way to apply an updated service definition; `docker compose restart` only restarts existing containers and does not apply changed configuration such as environment values.

Replacement is an operational event. The old container stops, the new one starts with the requested configuration, and the old container's writable layer is not the new container's durable state. Important data should therefore live in a persistent volume or an external data service. Before changing a database image, inspect the vendor's upgrade guidance and backup state. A Compose recreation is not a database migration plan.

If the service uses a locally built image, build that service before starting it with the updated image. If the service uses a registry image, pull the approved image version first or configure the deployment command to pull according to the release policy. Pinning a known version makes the change reviewable. A mutable tag can point to different content later, which weakens reproducibility.

### Scope the change to intended services

An operator can name one or more services with `docker compose up`. Dependencies may also be started if they are needed. For a service-only redeploy where dependencies are already running, `--no-deps` prevents Compose from also starting linked services. That is useful when the change is intentionally limited, but it does not prove that the existing dependencies are compatible or healthy. Verify them before relying on this narrower operation.

Avoid `--force-recreate` for a routine update unless there is a specific reason to replace an unchanged container. It can cause needless interruption and obscure which configuration difference triggered a replacement. Similarly, `--no-recreate` can leave a service running with the old image or settings, so it is inappropriate when the purpose is to apply a new image or configuration.

When replacing one service, account for its consumers. Compose networking gives clients a stable service name, but a recreated container can have a different IP address. Existing TCP sessions to the old address close. The application must resolve the name again and reconnect. Long-lived connections, in-flight jobs, and retries should be part of the rollout plan.

### A successful command is not full verification

After `up` returns, inspect the service state and health. Review logs, run the application's health endpoint or synthetic transaction, and confirm dependencies are reachable. Compare container image identifiers or version output with the intended release when that evidence is available. If an updated service repeatedly exits or fails health checks, preserve logs and the deployment record before deciding whether to roll back.

Rollback requires a known prior image and compatible data format. Reverting the Compose file and image tag may restore the previous application code, but it cannot necessarily reverse a database schema migration or external side effect. Plan database changes separately and take a verified backup when the change can affect persistent data. A release design should state the recovery decision before the maintenance window begins.

### Compare common update commands

| Action | Use when | What it does not do |
|---|---|---|
| `docker compose build api` | The service image is built from local source | It does not replace the running container |
| `docker compose pull api` | The service references a registry image | It does not start the new container |
| `docker compose up -d api` | Apply changed configuration or image and run the service | It does not validate application behavior beyond startup state |
| `docker compose restart api` | Restart the existing container without changing its configuration | It does not apply edits to the Compose model |
| `docker compose up --no-deps -d api` | Recreate or start the target without starting linked dependencies | It does not check dependency compatibility for you |

## How it works in practice

The clinic service is built from the repository. The release commit changes the API code and keeps the Compose service name unchanged. Before the maintenance window, the owner reviews the diff, checks that the image build succeeds, confirms the database backup is current, and records the previous image or commit for rollback. The team has already tested connection retries against a database restart in staging.

The operational commands for a locally built service are:

```console
docker compose config
docker compose ps
docker compose build api
docker compose up --no-deps -d api
docker compose ps
docker compose logs --tail=100 api
```

The first configuration check catches a malformed change before the build. The initial `ps` records the baseline. `build` creates the new API image from the reviewed build context. The targeted `up` applies the API service and does not start its linked dependencies. Compose may stop and recreate the API container because the image changed, while mounted volumes remain mounted. This sample assumes the project already has a stable deployment command and that the API's dependency is already available.

For a service backed by a registry image, the release process can instead update the version in the Compose file and then pull and start that service:

```console
docker compose pull api
docker compose up --no-deps -d api
```

The release owner should avoid an unreviewed mutable tag such as `latest`. Record the resolved artifact digest or other release identifier according to the team's image policy. If several services must change together for compatibility, update them as one reviewed deployment rather than forcing each one independently.

After replacement, `docker compose ps` shows whether the new container remains running and whether a health check reports the expected state. The owner checks recent logs for startup errors, requests a synthetic read-only API operation, and confirms that the worker can still process a test reminder. Container IDs may differ from the baseline. The service name should remain the endpoint used by its peer, so consumers can resolve the replacement through Compose networking.

Suppose the API starts but cannot authenticate to the database. The operator should not repeatedly restart every service. First inspect the API logs and the effective configuration, then verify the database service state and the credential delivery source. If the new release introduced the failure, return to the recorded known-good image and configuration after considering any data format changes. Record the observed failure, commands run, image identifier, and decision in the ticket. This creates a useful handoff rather than a bare statement that deployment failed.

For a high-availability requirement on one host, ordinary Compose replacement may still involve an interruption while a container stops and its replacement starts. A service name and health check do not themselves create a rolling deployment across replicas or hosts. If the availability objective cannot accept that interval, use an architecture and deployment controller that provide the required rollout behavior, or design a compatible blue-green process with explicit routing and state handling.

### Worked diagnostic: recreate the changed service, then verify consumers

The `api` image was rebuilt from an approved commit, but `docker compose restart api` leaves the existing container configuration in place and does not apply the new image. Record the current service and image identity, then use the reviewed service update path to apply the built artifact. Use `--no-deps` only if linked dependencies are already running and suitable. After Compose replaces the API container, check its state and logs, issue a synthetic read-only request, and confirm that the worker can still reach it by service name. Existing TCP sessions can close across replacement even when the service name remains stable, so verify client reconnection. Keep the prior image and rollback plan available, and consider data-format changes before treating a tag reversal as a complete rollback.

```oca-lab
{
  "id": "lpidev-l-021-compose-update",
  "type": "branch",
  "title": "Apply and verify a targeted Compose update",
  "prompt": "Distinguish a restart from applying a changed image, then check the service path.",
  "start": "image",
  "nodes": {
    "image": {
      "prompt": "The API image was rebuilt from the approved commit, but `docker compose restart api` leaves the old image identity in place. What is the next operation?",
      "choices": [
        {
          "label": "Restart the entire Compose project several times until the new image is detected.",
          "verdict": "avoid",
          "outcome": "Avoid a restart that keeps the old API image",
          "explain": "`restart` starts the existing container with its existing image and configuration. It does not apply the rebuilt release artifact."
        },
        {
          "label": "Use the reviewed targeted `docker compose up` workflow for the API, with `--no-deps` only if dependencies are already suitable.",
          "next": "verify",
          "verdict": "best",
          "outcome": "Recreate only the API service from the reviewed model",
          "explain": "Targeted `up` applies the changed service. Use `--no-deps` only after confirming linked dependencies already run and are suitable."
        }
      ]
    },
    "verify": {
      "prompt": "The API container has been recreated and is running. What confirms the maintenance goal before closing the ticket?",
      "choices": [
        {
          "label": "Check API logs and image identity, run a synthetic read-only request, and confirm the worker can still reach the API by service name.",
          "verdict": "best",
          "outcome": "Confirm the updated API answers and its worker reconnects",
          "explain": "Inspect the new image and logs, run the approved read-only request, and verify the worker's service-name connection after container replacement."
        },
        {
          "label": "Close the change because the Compose command returned successfully and the container is running.",
          "verdict": "avoid",
          "outcome": "Keep the change open until the service path is checked",
          "explain": "A successful Compose command and running process do not confirm request handling or consumer reconnection. Collect those checks before closeout."
        }
      ]
    }
  },
  "trademark": "Illustrative, simulated Compose service update exercise."
}
```

:::predict The API image changed, but `docker compose restart api` returns successfully and the container still reports the old image identity. What operation applies the changed service model, and what should be checked after it?
Use the reviewed `docker compose up` path for the intended API service after building or pulling the approved image. Then inspect state and logs, test the API, verify dependent service connectivity and reconnection, and retain the known-good prior artifact for the planned rollback window.
:::

:::warning Common pitfalls
- **Using `restart` to apply a changed image or environment.** Recreate the service with `up` after updating its model or image.
- **Recreating every dependency for a small patch.** Target the intended service and use `--no-deps` only when dependencies are already suitable.
- **Assuming the old container's writable layer survives.** Persist required state outside that container layer.
- **Assuming stable DNS preserves existing TCP sessions.** Clients must reconnect after service replacement.
- **Treating a running status as application acceptance.** Check health, logs, and a representative application operation.
- **Planning rollback only as a tag reversal.** Consider schema changes, external effects, and backup restoration limits.
:::

:::exam-lens Exam focus
- Choose build or pull according to where the service image comes from.
- Use a targeted `up` operation to apply a service's changed image or configuration.
- Distinguish restart behavior from recreation behavior.
- Explain when `--no-deps` limits an update and what operational checks remain necessary.
- Identify data persistence, reconnection, and rollback concerns during service replacement.
:::

## Summary

- Compose applies changed service configuration by recreating affected containers.
- Build or pull the approved image before applying a service update.
- A targeted update can reduce unrelated service disruption, subject to dependency checks.
- Mounted volumes persist across container replacement, but backups and migrations remain separate concerns.
- Verify service health and application behavior, and plan rollback around both code and data.
