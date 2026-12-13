---
id: lpidev-l-003
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-701.1
lang: en
title: Cloud native runtime and delivery practices
summary: Prepare software for replaceable runtime instances and coordinate development with safe operational feedback.
origin: ai-draft
sources:
- url: https://www.lpi.org/our-certifications/exam-701-objectives/
  title: Exam 701 objectives, version 2.0.0 (LPI)
  checked: '2026-12-13'
  expect:
  - Understand the properties of cloud native applications
  - Understand the concept of DevOps and its implications to software developers and operators
- url: https://12factor.net/build-release-run
  title: The Twelve-Factor App, Build, Release, Run
  checked: '2026-12-13'
  expect:
  - strictly separate build and run stages
- url: https://12factor.net/disposability
  title: The Twelve-Factor App, Disposability
  checked: '2026-12-13'
  expect:
  - fast startup
- url: https://agilemanifesto.org/principles.html
  title: Principles behind the Agile Manifesto
  checked: '2026-12-13'
  expect:
  - working software
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A small software company releases a scheduling service once every few months. Each release requires an engineer to copy files onto a server, edit configuration by hand, and restart processes in a fixed order. A failed release is difficult to reproduce, and developers rarely see production errors. The operations lead wants repeatable delivery and shared responsibility without treating every change as an emergency.

## What you need to know

### Build once, configure at runtime

A cloud native application is designed to use automated, replaceable infrastructure and to tolerate change in its runtime environment. The phrase does not guarantee that the application runs well in any cloud or that a container alone makes it cloud native. The design includes configuration, deployment, health, scaling, observability, and failure handling.

Keep environment-specific values out of the build artifact. Build the application from a known source revision, then create a release that combines that artifact with configuration references. The run stage starts the release in an environment. This separation makes the same artifact usable in testing and production while each environment supplies its own endpoints and credentials. Secrets belong in an appropriate secret store or deployment mechanism, not in source control or an image layer.

A container packages an application with its required user-space dependencies. It does not include every runtime dependency: the host kernel and platform still matter. Build images reproducibly, avoid mutable assumptions about a running host, and provide only the configuration the application needs. A process should start with the environment supplied by its orchestrator and stop cleanly when asked. Data that must survive replacement belongs outside the container's writable layer.

### Make runtime behavior observable

Operators need signals that answer whether a service is available and what users experience. Logs describe events, metrics show numeric behavior over time, and traces connect work across service boundaries. Add useful context such as a request identifier while removing credentials and sensitive payloads. Metrics should use bounded labels. A metric label containing a unique customer ID can create unbounded cardinality and increase storage cost.

A liveness check answers whether a process should be restarted. A readiness check answers whether it should receive requests. They are not interchangeable. If readiness fails during startup, a platform can withhold traffic while the process initializes. If a liveness check depends on a slow downstream database, a temporary database outage could cause repeated restarts that make recovery harder. Choose checks based on the action the platform takes and keep them fast.

Capacity and scaling need measurable signals. CPU use alone may not represent backlog or user latency. Queue depth, request duration, saturation, and error rate can reveal different bottlenecks. A service that starts more replicas may also increase pressure on a shared database. Scaling one tier in isolation can move the bottleneck rather than remove it.

### Connect delivery with operational ownership

DevOps describes practices that reduce the handoff between software development and operations. It includes shared feedback, automation, and responsibility for how a service behaves after release. It is not a job title, a single tool, or a demand that one team perform every task. Developers can improve diagnostics and deployment safety; operators can share reliability constraints and production feedback early.

Agile work uses short feedback cycles to adapt based on working software and changing needs. A small increment is easier to validate than a large batch that combines unrelated changes. Continuous integration can run tests and checks on each change. Continuous delivery keeps a releasable artifact ready, while deployment to production may still require an approval step. Automation should make the path repeatable, and a human review should focus on risk and policy rather than copying commands.

A reliable release path includes tests, artifact creation, configuration validation, deployment, health observation, and a response plan. Canary rollout or a small initial traffic slice can limit exposure. A rollback is useful only if the previous release remains compatible with current data and external effects. For a database change, a forward fix or expand and contract sequence may be safer than reverting code alone.

## How it works in practice

The company builds a versioned container image from a commit. The build job runs unit tests and static checks, then publishes an immutable image reference such as `registry.example/scheduler:4f81a2c`. The deployment configuration supplies the database endpoint and secret reference at runtime. Production does not rebuild the image with a different source tree. This preserves a clear link between the artifact tested and the artifact deployed.

A deployment manifest might supply configuration as environment variables without embedding secret values:

```yaml
containers:
  - name: scheduler
    image: registry.example/scheduler:4f81a2c
    env:
      - name: DATABASE_URL
        valueFrom:
          secretKeyRef:
            name: scheduler-db
            key: url
    readinessProbe:
      httpGet:
        path: /ready
        port: 8080
```

The exact schema depends on the platform. The principle is to reference protected configuration and give the runtime a readiness signal. The `/ready` handler should indicate that this instance can safely receive work. It should not return success merely because the process exists, nor should it expose internal diagnostics publicly.

The pipeline deploys one instance to a test environment, runs a request through the public interface, and checks logs, metrics, and readiness. It then starts a limited production rollout and watches latency, error rate, and the scheduling backlog. If a threshold is crossed, the release pauses. The team has documented how to halt rollout, compare the new and previous versions, and communicate the incident owner. Release automation shortens repetitive steps; it does not remove the need for judgment.

Each sprint, developers review incidents and operational feedback alongside feature requests. If a timeout caused duplicate appointments, the team adds an idempotency rule and a regression test. If operators cannot distinguish a queue outage from a worker crash, developers add a metric and structured event. The work is planned with product changes rather than placed indefinitely in an operations queue. This is a practical DevOps feedback loop.

| Practice | Primary purpose | Operational check |
|---|---|---|
| Immutable build artifact | Preserve tested bits across environments | Record source revision and artifact digest |
| Runtime configuration | Adapt deployment without rebuilding | Validate required values and protect secrets |
| Readiness signaling | Route traffic only to capable instances | Test startup and dependency failure behavior |
| Continuous integration | Detect integration defects early | Run checks consistently on each change |
| Progressive rollout | Limit impact while observing change | Define pause and recovery thresholds |

## Common pitfalls

- **Building a different artifact for production.** That breaks the link to tested output. Promote the same versioned artifact through environments.
- **Treating a container as a complete isolation boundary.** The host kernel and platform remain shared dependencies. Define resource and security boundaries explicitly.
- **Using liveness to test every dependency.** A downstream outage can trigger restart loops. Separate process viability from traffic readiness.
- **Putting credentials in images or repositories.** Image layers and history can retain them. Inject references to managed secret material at runtime.
- **Calling automation a rollback plan.** Reverting application bits may not reverse data or external effects. Test compatibility and recovery steps.
- **Measuring only deployment frequency.** Faster releases do not prove users are better served. Track reliability and user-facing outcomes as well.

## Exam focus

- Explain how build, release, and run stages differ.
- Identify runtime configuration and durable data that should remain outside disposable instances.
- Distinguish readiness from liveness and select the right signal.
- Describe DevOps as shared feedback and operational responsibility.
- Connect short delivery cycles with automated checks and controlled rollout.

## Summary

- Cloud native design assumes instances can be replaced and environments can vary.
- Promote a tested artifact and provide environment-specific configuration at runtime.
- Use logs, metrics, and traces to connect operational symptoms with service behavior.
- Readiness and liveness checks trigger different platform actions.
- DevOps and agile practices create short feedback loops with explicit reliability ownership.
