---
id: ghactions-l-005
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-5
lang: en
title: Service containers as test dependencies
summary: Configure service containers, ports, readiness checks, and options to give each workflow job a reliable
  disposable dependency.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/using-containerized-services/about-service-containers
  title: About service containers (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - "connect databases, web services, memory caches, and other tools to your workflow"
  - "Steps in a job can communicate with all service containers that are part of the same job"
- url: https://docs.github.com/en/actions/using-containerized-services/creating-postgresql-service-containers
  title: Creating PostgreSQL service containers (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - port 5432
  - health-cmd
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
A billing team has moved integration tests from a developer laptop to GitHub Actions. The tests expect PostgreSQL with a known database, username, and password. On some runs, the test process starts before PostgreSQL accepts connections, so the first connection fails and the suite reports a misleading application defect. The workflow currently installs PostgreSQL directly on the runner, leaving stale data and version differences between jobs. The team wants a fresh database for each job and a clear way to express its network and startup behavior. This lesson builds that job boundary and shows how to diagnose failures without weakening the application tests.
:::

## What you need to know

### A service belongs to a job

A service container is a dependent container that GitHub Actions starts for a job. Common uses include a database, cache, or message service for integration tests. Its lifecycle is tied to the job, so a later job cannot reuse it or its data. Declare services under `jobs.<job_id>.services` with a YAML key such as `postgres`. Steps use that key as the service hostname when the job runs directly on the runner.

The network address depends on where the job process runs. For a job on the runner machine, publish a service port with a `ports` mapping. The runner connects through `localhost` and the mapped host port. For a container job, job and service containers share a network, and the service label is a DNS hostname. The job can connect to `postgres:5432` without publishing the port to the runner host. Confusing the service's internal port with the host port causes connection failures.

### Ports and configuration

The `ports` field maps a service container port to an available host port or to a specified host port. A simple mapping such as `5432:5432` makes the PostgreSQL port available at the same port on the runner. A mapping written as `5432` asks the platform to assign a host port, which is useful when fixed host ports could collide. For a runner job, read the assigned port through the `job.services.<service_id>.ports` context and pass it to the test process. The service container continues to listen on its internal port; the mapping changes how the host reaches it.

Service-level `env` values configure the container process. They are separate from step environment variables. For PostgreSQL, the image entrypoint uses initialization variables such as database and user values. Do not treat those settings as a secret store: workflow files and logs may expose literal values, and ephemeral test credentials should never be production credentials. Give integration tests a disposable database identity with only the permissions the test requires. If the test needs a secret, use the repository or environment secret mechanism and avoid printing it.

### Readiness and health checks

Starting a container does not necessarily mean its service is ready to accept application connections. A database may still be initializing its data directory or applying startup configuration. GitHub's documented PostgreSQL pattern uses container options for a health check, including a command, interval, timeout, and retry count. The container runtime reports health status, and the job can wait for readiness before running the dependent step. A health check must test the actual condition that matters. A process-exists check can pass while the database is still rejecting connections.

Readiness should be bounded. Too few retries creates intermittent failures on slower runners; an unbounded wait wastes time when an image is misconfigured. Use the image's supported probe and allow expected initialization, then fail clearly if readiness never arrives. Health checks do not prove migrations, permissions, or test data are correct, so retain those checks in test setup.

### Container options and isolation

The `options` field supplies additional Docker create options for a service. GitHub documents using it for health-check configuration. Keep options purposeful and valid for the container runtime. A container option does not replace a service's image, environment, port mapping, or volume declaration. Avoid adding host-sensitive flags without a documented need, because hosted runner environments can differ and some flags reduce isolation.

Services are disposable job dependencies. A clean instance improves reproduction and prevents one run inheriting another run's rows. Seed fixtures in workflow or test setup rather than relying on manual runner data. Steps in one job can share the service; a dependent job has its own execution context and should define its own service.

### Compare the connection patterns

| Job layout | Test process connects to | Port mapping | Useful when |
|---|---|---|---|
| Job runs on runner machine | `localhost:<host-port>` | Publish service port | Existing test tools run directly on the runner |
| Job runs in a container | `<service-label>:<container-port>` | Usually not needed for job-to-service traffic | Toolchain and test dependencies are containerized together |
| Service without readiness probe | Address may resolve before service accepts connections | Depends on job layout | Only appropriate when another reliable readiness gate exists |

## How it works in practice

The team runs tests directly on an Ubuntu runner. PostgreSQL listens on 5432 inside its service container, and the workflow maps that to 5432 on the runner. The health check executes `pg_isready` against the local server. The values below are disposable test credentials. The application receives the connection information through step environment variables rather than embedding them in test source.

```yaml
jobs:
  integration:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16
        env:
          POSTGRES_DB: app_test
          POSTGRES_USER: app_test
          POSTGRES_PASSWORD: local_test_only
        ports:
          - 5432:5432
        options: >-
          --health-cmd "pg_isready -U app_test -d app_test"
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
    steps:
      - uses: actions/checkout@v4
      - name: Run integration tests
        env:
          DB_HOST: localhost
          DB_PORT: ${{ job.services.postgres.ports[5432] }}
          DB_NAME: app_test
          DB_USER: app_test
          DB_PASSWORD: local_test_only
        run: ./scripts/integration-tests.sh
```

First, confirm that the job is runner-based. That makes `localhost` the correct host from the test process. The expression reads the host port assigned for the service's container port, so the example remains compatible with an assigned host port if the mapping is changed. Second, start tests only after the service reaches healthy status. Third, let the application perform its ordinary connection and schema checks. If startup fails, inspect the service container logs and health state before changing application retry logic. A repeated connection refusal usually points to readiness or address selection; an authentication rejection suggests environment values or initialization behavior; a missing table points to fixture or migration setup.

If the test job instead uses `container: node:22`, update the connection host to `postgres` and its port to `5432`. The service label is the network name within the shared job network. Publishing a host port is then unnecessary for this path. Do not use `localhost` from inside the job container to reach the separate PostgreSQL container: localhost refers to the job container itself.

For a failure review, capture the failing step, connection host and port, health status, and whether the run initialized the schema. Avoid replacing a readiness probe with a long fixed sleep. Keep test data deterministic and create it in each job. If tests run in parallel, use database fixtures safely or give tests distinct schemas.

:::predict Evidence: the integration job runs directly on `ubuntu-latest`, PostgreSQL listens on container port 5432, and the health check has not passed when the first test connects to `localhost`. What should be verified before changing application retry logic?
Answer: verify the service health state and the host-port mapping, then let the job wait for readiness; a runner-based job uses `localhost` and the mapped host port, while a container job would use the service label and container port.
:::

:::warning Common pitfalls
- **Using `localhost` from a container job.** Use the service label and its internal port on the shared network.
- **Assuming the container is ready when it starts.** Add a meaningful health probe and keep application connection checks.
- **Mapping the wrong side of a port pair.** Distinguish the service's container port from the runner's host port.
- **Using production credentials for tests.** Create disposable identities and keep secrets out of logs and source.
- **Depending on state from a prior job.** Initialize data and schema for each job that declares the service.
- **Treating a health check as full application validation.** Verify authentication, migrations, and fixtures in the test process.
:::

:::exam-lens Exam focus
- Select a service container for a database or other job dependency.
- Determine when the job uses a service label versus `localhost`.
- Interpret container and host ports in a port mapping.
- Add a health check that waits for meaningful readiness.
- Separate service environment configuration from step configuration.
:::

## Summary

- A service container provides a job-scoped dependency such as PostgreSQL.
- Runner-based jobs reach published service ports through localhost; container jobs use the service label.
- Readiness probes address startup timing, while tests still validate application behavior.
- Container options, environment, and ports solve distinct configuration needs.
- Initialize test data per job and use credentials intended only for testing.
