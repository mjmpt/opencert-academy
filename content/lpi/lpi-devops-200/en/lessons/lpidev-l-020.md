---
id: lpidev-l-020
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-702.2
lang: en
title: Configure Compose for environments and startup dependencies
summary: Layer environment-specific settings over a common Compose model and coordinate service readiness without
  embedding deployment secrets.
origin: ai-draft
sources:
- url: https://docs.docker.com/compose/how-tos/multiple-compose-files/
  title: Use multiple Compose files (Docker)
  checked: '2026-12-13'
  expect:
  - The simplest way to work with multiple Compose files is to merge them
  - Using multiple Compose files lets you customize a Compose application
- url: https://docs.docker.com/compose/how-tos/startup-order/
  title: Control startup and shutdown order in Compose (Docker)
  checked: '2026-12-13'
  expect:
  - Compose waits for healthchecks to pass on dependencies marked with service_healthy
  - service_healthy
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
A logistics company uses the same API and worker services in a developer environment, staging, and production. The team has drifted into maintaining three copied Compose files, and a production port edit was accidentally repeated in a test deployment. The release owner wants one common service model with a small, reviewable layer for environment-specific settings and an explicit readiness policy.
:::

## What you need to know

### Keep the shared model and environment differences visible

A Compose file can define the application's common services, networks, and volumes. Additional Compose files can add or override configuration for a particular environment. The command line lists files in order, and later files are applied over earlier ones. This lets a production file adjust a port binding, logging option, or service profile without duplicating every shared service field.

When multiple files are used, relative paths are evaluated from the base file, meaning the first file specified with `-f`. A build context or bind mount in an override may therefore resolve differently than an engineer expects if the base file lives elsewhere. Confirm the rendered configuration from the same directory and with the same file order used by deployment. Do not review only the override in isolation; a reviewer needs to understand the merged result.

An override is not automatically safer because it is smaller. A later field may replace an earlier value, while list-valued fields may combine according to Compose's merge rules. Operators should inspect `docker compose config` output and compare the resulting service definitions.

### Separate interpolation from secret storage

Compose supports variable interpolation, which allows the same file to receive different values in different environments. A `.env` file can provide values for interpolation when invoking Compose, and an `env_file` service setting can load environment variables into a container. These mechanisms have different purposes. Interpolation resolves expressions in the Compose model. A service `env_file` contributes variables to the container environment. Neither feature encrypts the value or grants access control by itself.

Avoid putting production credentials into a tracked Compose file or a shared example `.env`. Use the organization's approved secret delivery method, restrict access to local environment files, and exclude secret files from version control. Consider whether a value should be an environment variable at all: an application may support reading a secret from a mounted file or an external secret provider. The deployment design must follow the application's supported interface.

Environment layering should capture meaningful differences, not hide an uncontrolled fork. Keep the same service names and core topology where practical. In production, a separate file might remove a source-code bind mount, change a host port, select a logging policy, or enable an operational service. A developer override might mount source code and expose a debug endpoint. These settings should be intentional and visible in code review.

### Coordinate startup with actual readiness

Container creation and process start do not establish that a dependency can serve requests. A database may still be initializing after its process begins. Compose's short dependency form can arrange startup order, but the dependent service may start before the database is ready. A health check can test readiness, and a dependency condition of `service_healthy` can hold the dependent service until that check passes.

Health checks should be accurate, bounded, and relevant to the dependency. A check that only tests for a process can report healthy while the application protocol is unavailable. Conversely, an overly strict check can keep the whole project waiting during a temporary condition. Choose its command and timing with the service's documented startup behavior in mind. The health status is a signal for Compose and operators, not a substitute for application-level reconnect logic.

Shutdown order also matters for applications that need to drain work. Dependencies influence the order Compose starts and stops services. A worker may need a graceful termination period to finish or release in-flight tasks, and a database should not be stopped before clients can close connections. Define shutdown behavior with the services' own signal handling and deployment constraints in mind.

### Compare configuration mechanisms

| Mechanism | Main purpose | Review concern |
|---|---|---|
| Base Compose file | Shared topology and defaults | Keep it useful across intended environments |
| Later override file | Environment-specific adjustments | Review the merged model and file ordering |
| Variable interpolation | Substitute deployment values in the model | Confirm where values come from and who can read them |
| Service `env_file` | Add variables to a container environment | Protect the file and avoid treating it as encryption |
| Health check | Report a service readiness condition | Test the actual dependency requirement |
| `depends_on` health condition | Gate dependent startup on health | Still design for failures after startup |

## How it works in practice

The logistics team maintains `compose.yaml` as the shared model and `compose.production.yaml` as the production delta. The base file defines an API, a queue, and a worker. The worker depends on the queue. In a real deployment, the queue image, credential interface, health command, and resource limits must match the selected product and organization's standards.

```yaml
# compose.yaml
services:
  api:
    image: registry.example.net/logistics/api:${APP_VERSION}
    environment:
      QUEUE_HOST: queue
    ports:
      - "8000:8000"
  queue:
    image: redis:7
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 10
  worker:
    image: registry.example.net/logistics/worker:${APP_VERSION}
    environment:
      QUEUE_HOST: queue
    depends_on:
      queue:
        condition: service_healthy
```

The production file can change only the required deployment-facing settings. This sketch binds the API to a selected host interface and supplies a production logging option. The example uses an environment variable for the interface so a deployment can choose it without editing the shared service definition.

```yaml
# compose.production.yaml
services:
  api:
    ports:
      - "${PUBLIC_BIND:-127.0.0.1}:8080:8000"
    restart: unless-stopped
  worker:
    restart: unless-stopped
```

The team invokes both files in a stable order and validates the merged output before deployment:

```console
docker compose -f compose.yaml -f compose.production.yaml config
docker compose -f compose.yaml -f compose.production.yaml up -d
docker compose -f compose.yaml -f compose.production.yaml ps
```

The `-f` order matters because the production file adjusts the base model. The relative build and mount paths, if added later, are interpreted from the first file's location. Review the resolved port mapping: the host-side bind and port must match the edge proxy design. If an operator accidentally runs only `docker compose up`, the base configuration may be selected instead, so deployment scripts should encode the complete command and project directory.

Before a rollout, the release owner checks the image tags and interpolation values in the controlled deployment environment. The owner avoids copying resolved `config` output into a ticket if it could contain confidential values. The health check should pass before the worker starts. The API and worker still include bounded connection retries, because the queue can fail after Compose has declared the initial startup complete.

For a staging rehearsal, the team deliberately makes the queue health test fail and observes that the dependent worker does not start under the configured condition. Then the team restores the check and verifies that the worker starts when the queue becomes healthy. Finally, it stops the queue during an API request and confirms that the API reports a controlled dependency failure and reconnects. These are separate tests: one tests Compose startup coordination, and the other tests runtime resilience.

### Worked diagnostic: inspect the merged model actually used

The production change record expects the API to bind through the edge proxy's approved host interface, but the rendered configuration shows the base file's port mapping. The deploy script invoked `docker compose up -d` without the production override. The service may be running correctly for the base model and still be wrong for production. Run `docker compose -f compose.yaml -f compose.production.yaml config` from the intended project location, review the resolved port and environment values without copying secrets into a ticket, and make the deployment command encode both files in order. Then validate the merged model and the actual listener before deployment. Keep startup coordination separate: a healthy queue at initial startup does not guarantee that the API or worker can reconnect after a later dependency failure.

:::predict The production record requires the override file's host binding, but the resolved configuration contains only the base API mapping. What should the operator check before rerunning deployment?
Check the project directory and the complete ordered `-f` file list used by the deployment command. Render and review the merged configuration, taking care not to expose resolved secrets, then verify the approved binding before applying it. A bare `docker compose up` can select only the base model.
:::

:::warning Common pitfalls
- **Assuming the last file completely replaces the first.** Review Compose's merged result because files overlay and combine according to merge rules.
- **Using a relative path from the override's directory.** Resolve paths from the first file specified and verify the actual configuration.
- **Treating a `.env` file as a secret manager.** Protect its permissions and use the approved production secret delivery mechanism.
- **Assuming process start means readiness.** Use a health check tied to the dependency's actual service condition.
- **Expecting health gating to handle later outages.** Add application timeouts, retry limits, and error handling.
- **Deploying with an incomplete `-f` command.** Keep the exact file sequence in the deployment procedure and release automation.
:::

:::exam-lens Exam focus
- Explain how ordered Compose files produce an environment-specific merged model.
- Identify the base file as the reference point for relative paths in a multi-file invocation.
- Distinguish interpolation values from variables passed into a container.
- Choose a health-conditioned dependency when a service must wait for a readiness check.
- Recognize why runtime retry behavior is still needed after initial startup.
:::

## Summary

- A common Compose model plus ordered overrides makes environment changes explicit.
- Always inspect the rendered model using the same file sequence as deployment.
- Variable substitution and `env_file` have distinct functions and do not provide encryption.
- Health checks can represent readiness and gate startup of dependent services.
- Compose startup coordination does not replace resilient application behavior.
