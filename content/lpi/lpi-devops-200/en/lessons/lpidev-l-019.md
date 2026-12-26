---
id: lpidev-l-019
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-702.2
lang: en
title: Model an application as cooperating Compose services
summary: Translate a small application architecture into services, networks, and persistent storage that Compose
  can create together.
origin: ai-draft
sources:
- url: https://docs.docker.com/learn/content/run-a-multi-container-app-with-compose/
  title: Run a multi-container app with Compose (Docker)
  checked: '2026-12-13'
  expect:
  - Compose is declarative
  - Service names, resolvable on the network
- url: https://docs.docker.com/compose/how-tos/networking/
  title: Networking in Compose (Docker)
  checked: '2026-12-13'
  expect:
  - Each container can now look up the service name
  - The host port is only used when accessing the service from outside the network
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
A regional property company runs a small maintenance portal with a web process and a PostgreSQL database. The current runbook starts containers by hand, so a replacement host comes up with different names and the web process points at a stale database address. The operations team wants one project definition that describes the services and the connections between them.
:::

## What you need to know

### A project describes the application unit

Docker Compose reads a Compose file and uses it to create or update an application project. The file is declarative: it describes the desired services and their configuration. A service is a named workload definition, usually backed by an image, plus settings such as environment, ports, mounts, and networks. Compose turns those definitions into containers and supporting resources. The service name is the stable handle used by operators and by other services on a project network.

This distinction matters during recovery. A container is an instance created from a service definition. If it is replaced, its container ID and address can change while the service remains named `db`. Application configuration should therefore use the service name rather than a container IP. A name keeps the connection configuration useful after recreation, scale changes, or host migration. It does not make the application connection immortal: clients still need to handle a dropped connection and retry appropriately.

The Compose file is not a Dockerfile. A Dockerfile describes how to build one image. A Compose file describes which services run, which image or build context each uses, and how they interact. A project may use published images for infrastructure services and a locally built image for its own application. Keeping those roles clear avoids treating a multi-service topology as one large image.

### Networks define communication boundaries

Compose creates a project network for services unless the configuration specifies another arrangement. Services attached to the same network can resolve one another by service name. The web service can connect to `db` on the database's container port; outside clients reach the web service through a published host port. Those are different paths. A port mapping such as `8080:8000` maps host port 8080 to container port 8000. It does not mean that peer containers should use host port 8080 to reach the application.

Publishing a port exposes a service through the host's network interface and should be deliberate. A database used only by the application normally needs no host port mapping. Removing that mapping reduces accidental access paths while leaving service-to-service traffic on the project network. Firewall policy and host exposure still need review for ports that are published.

### Persistent state belongs in a volume

Container writable layers are attached to a particular container lifecycle. If Compose recreates the database container, state in that layer is not a safe persistence plan. A named volume gives the database a storage location with a lifecycle distinct from its container. The service can be replaced while the volume remains available, provided operators do not request volume removal and the new container uses the same volume.

A volume is not a backup. It does not protect against mistaken deletion, corruption, host loss, or an incompatible database upgrade. Document backup and restore separately. For production data, confirm the database's expected mount path, ownership, initialization behavior, and recovery procedure before applying a new service definition.

### Startup order is not readiness

Compose can express service dependencies. A basic dependency can order creation and startup, but the process being started does not prove that the database is ready to accept connections. Applications should retry transient connection failures. Where the database service has a meaningful health check, a dependency can be conditioned on that health status so the dependent service starts after the check reports healthy. A health check must test the actual readiness condition, not merely that a process exists.

Do not use a dependency declaration as a substitute for application resilience. The database can become unavailable after initial startup. The web service still needs connection timeouts, retry limits, and useful error reporting. A healthy Compose startup is an initial coordination result, not a guarantee of continued availability.

### Compare service communication choices

| Need | Compose mechanism | Operational consequence |
|---|---|---|
| Web process reaches database | Shared project network and service name | Stable name survives container replacement |
| User reaches web process from host | Published host-to-container port | Creates an external host access path |
| Database keeps files across recreation | Named volume mounted at database data path | Storage lifecycle is separate from container lifecycle |
| Application waits for database health | Health check and health-conditioned dependency | Improves initial ordering but does not replace retries |

## How it works in practice

For the maintenance portal, the team commits a file beside the application source. The web image is built from the current directory. PostgreSQL uses a pinned image tag selected by the team. The database has a named volume, and only the web service publishes a host port. The sample is an architectural pattern; replace the image versions, credentials handling, health test, and application variables with values approved for the environment.

```yaml
services:
  web:
    build: .
    ports:
      - "8080:8000"
    environment:
      DATABASE_HOST: db
      DATABASE_PORT: "5432"
    depends_on:
      db:
        condition: service_healthy
  db:
    image: postgres:17
    environment:
      POSTGRES_DB: maintenance
      POSTGRES_USER: portal
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    volumes:
      - database-data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U portal -d maintenance"]
      interval: 10s
      timeout: 5s
      retries: 5

volumes:
  database-data:
```

The `web` process uses `db` as its host because Compose service discovery resolves that name on the project network. Port 5432 is the database container port. No host mapping is declared for the database, so users outside the project cannot connect by reaching a published database port. Port 8080 on the host forwards to port 8000 in the web container. The application still must listen on the container interface, not only on its loopback interface.

Before bringing the stack up, the operator places `DB_PASSWORD` in an approved environment source and checks that it is not committed to version control. The example uses interpolation to make the value external to the file, but interpolation itself is not a secret store. Production secret handling depends on the deployment environment and the application’s supported secret mechanism.

From the project directory, an operator can validate the rendered configuration and then start the services in the background:

```console
docker compose config
docker compose up -d
docker compose ps
docker compose logs --tail=50 web db
```

`config` helps catch malformed YAML and shows the resolved model, so the operator must avoid exposing resolved secrets in shared logs. `up -d` creates and starts the project. `ps` reports its containers, while `logs` helps diagnose startup. If the web process fails to connect, inspect whether the database health check succeeds, whether both services share the expected project network, and whether the application uses the service name and container port.

During a rehearsal, the team recreates only the database container in a test environment and confirms that the named volume still contains the expected records. The test also confirms that the application reconnects after the database address changes. This validates two different properties: persistent storage preserves data, and service discovery gives the web process a stable target name. Neither test proves that backups can restore a lost volume, so that remains a separate recovery exercise.

### Worked diagnostic: decide whether the dependency is ready

Compose reports that the web and database containers started, but the web logs show a connection failure immediately after startup. The database's health check is still failing. A created container and a started process do not prove that the database is ready for requests. Inspect the database logs and health state, verify both services share the project network, and confirm the web configuration uses the service name and container port. After the database health check succeeds, retry a bounded application request and inspect the web logs. If records are missing after a container recreation, verify the named volume mount rather than recreating the database with an empty volume. Do not infer successful backup recovery from persistence alone.

:::predict Compose shows both services started, but the database health check is failing and the web logs show connection errors. Should the team publish the database port or treat startup as successful?
Neither. Check database logs and health, network membership, and the web service's name and port settings. Startup order does not establish readiness. Once the health check passes, test an approved application request; inspect the named volume separately if data is missing.
:::

:::warning Common pitfalls
- **Configuring a peer with a container IP.** Use the service name because replacement can assign a different address.
- **Publishing every service port.** Publish only the host access paths that users or operators need.
- **Putting database files in the container layer.** Mount an intentional persistent volume and test its backup and restore process.
- **Assuming `depends_on` means the application can never race.** Use a real health check where appropriate and keep application retries.
- **Treating a volume as a backup.** Preserve independent, tested backups for data recovery.
- **Assuming Compose builds an image from any service definition.** Use `build` for a build context or `image` for an image reference, and understand which one the service uses.
:::

:::exam-lens Exam focus
- Distinguish a service definition from the container instance created from it.
- Select service-name communication for services on a Compose network.
- Separate host-published ports from container ports used between services.
- Choose persistent storage for state that must survive container recreation.
- Explain why startup ordering and application retry behavior solve different problems.
:::

## Summary

- A Compose project describes cooperating services and the resources connecting them.
- Service names provide stable network discovery even when container addresses change.
- Host port publishing is for access through the host; peer services use container ports.
- Named volumes separate persistent data from the lifecycle of a database container.
- Dependencies and health checks coordinate initial startup, while applications still handle later failures.
