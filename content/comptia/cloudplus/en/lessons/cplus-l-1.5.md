---
id: cplus-l-1.5
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.5]
lang: en
title: "Managed services, microservices and the cost of coupling"
summary: "Separates what a managed service removes from what a microservice split removes, then shows how fan-out and service discovery change failure and latency in a distributed design."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/overview/what-is-kubernetes/
    title: "What is Kubernetes (Kubernetes)"
    checked: 2027-01-02
    expect:
      - "service discovery and load balancing"
      - "declarative configuration and automation"
      - "portable, extensible, open source platform"
  - url: https://docs.aws.amazon.com/whitepapers/latest/microservices-on-aws/microservices-on-aws.html
    title: "Microservices on AWS (AWS whitepaper)"
    checked: 2027-01-02
    expect:
      - "small, loosely coupled services"
      - "communicate through well-defined apis"
      - "api driven, event driven, and data streaming"
  - url: https://kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2027-01-02
    expect:
      - "cluster ip"
      - "headless service"
      - "virtual ip address mechanism"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Ridgeline Analytics invoice pipeline

Ridgeline Analytics runs its invoice ingestion as one application on four servers: the parser, the validation rules, the notification sender, and the archive writer all deploy together. A change to one validation rule now needs a full release and a four-hour regression pass. A single upload also fans out to nine downstream steps, and when one step times out the whole batch retries, tripling the load on the queue. The platform lead has been asked to break the application apart without adding a new on-call burden.

:::

## What a managed service takes off your rota

A managed service is a service where the provider operates the control plane and the undifferentiated work around it: patching, backups, failover, capacity. The customer keeps the configuration, the identities, the data, and the decision to use the service at all. That sentence is the whole idea, and it is the part that gets skipped in a discussion about responsibility.

Kubernetes is a useful case because it sits near the line. The project describes itself as portable, extensible, and open source, a platform for containerized workloads and services that supports declarative configuration and automation. It also says plainly what it is not: not a traditional, all-inclusive platform as a service. The features it does provide, such as service discovery and load balancing, storage orchestration, automated rollouts and rollbacks, self-healing restarts, secret management, and horizontal scaling, are building blocks. Logging, monitoring, and alerting are left to the operator to integrate.

A managed Kubernetes service moves the control plane to the provider. The cluster API is patched and scaled for you, and the nodes, the workload definitions, the upgrade timing, and the add-ons remain yours. A managed database goes further: the provider runs the engine, the failover, and the backup schedule, and you still own the schema, the queries, the indexes, and who can connect.

The trade is real and worth stating. You give up some control over version timing, network placement, and extensions. You gain a rota that does not include a database failover at 03:00. Managed services are a good default for anything that is not the product, and a poor default for a workload whose performance depends on kernel settings or a specific engine build.

## Microservices are a coupling decision first

The AWS whitepaper describes microservices as small services, loosely coupled, that talk to each other through well-defined APIs and are run by autonomous teams. It lists the usual benefits, including scalability, resilience, flexibility, and faster development cycles, and it names three patterns: API driven, event driven, and streaming data. It also says something that is easy to skim past: a monolith or another approach may be more appropriate, and the choice should be made case by case on scale, complexity, and use case.

Loose coupling has a testable meaning. A change inside one service should not force a redeploy of another. That requires an explicit contract, whether an API version, an event schema, or a queue message format, and a rule for what happens when the contract changes. If two services share a database and both write to the same table, they are not loosely coupled no matter how they are deployed.

| Property | One application | Microservices | Managed service |
|---|---|---|---|
| Unit of deployment | The whole application | One service | Not yours to deploy |
| Failure domain | Whole application | One service, plus its callers | Provider failure, scoped by the service |
| Scaling unit | The application | The busiest service | Provider scales, within quota |
| Team ownership | One team owns the release | Each service has an owner | Provider owns operations |
| Main added cost | Slow releases | Network calls, tracing, consistency | Less control, per-unit pricing |

## Fan-out, retries and the multiplier on failure

Fan-out is one incoming event that triggers work in several places. The pattern is normal in modern designs and the AWS whitepaper treats event-driven architecture as one of its three core patterns. The arithmetic is what makes it interesting. If the four required downstream services fail independently and every synchronous call is necessary, the caller's availability is the product of their availabilities, not the minimum. Correlated failures or optional calls change that calculation. The caller still waits for the slowest required synchronous response. Add retries and every failing dependency can multiply attempted work.

```text
checkout -> inventory   (synchronous)
checkout -> payments    (synchronous)
checkout -> email       (queue, asynchronous)
checkout -> loyalty     (queue, asynchronous)

fan_out            = 4 downstream services
attempts_per_call  = 3
worst_case_calls   = 4 x 3 = 12 per checkout
```

Twelve calls per checkout is not a reason to avoid fan-out. It is a reason to move the steps that do not have to be synchronous onto a queue, to set timeouts shorter than the caller's own deadline, to retry with backoff, and to make each consumer idempotent so a duplicate delivery does not double a charge. A dead-letter queue gives the failures somewhere to land where a person can see them. Without those four habits, a single slow dependency turns into a queue that grows faster than it drains, and the retry storm looks like a capacity problem when it is a design problem.

## Service discovery with names instead of addresses

In a split design, callers cannot hard-code an address, because instances start, stop, and move. Service discovery is the lookup that turns a stable name into a current address, and the registry behind it has to know which instances are healthy.

Kubernetes implements this with the Service object. A Service gets an IP address, the cluster IP, used by the platform's virtual IP address mechanism, and a DNS name that resolves to it. Pods in the same namespace can look up the service name alone; pods in other namespaces qualify it as service.namespace. Environment variables are the older path, and they require the Service to exist before the client pod starts, which is exactly the ordering problem DNS avoids. A headless service, created by setting the cluster IP to none, returns the individual pod addresses through DNS instead, with no proxying or load balancing in the middle, and is the option to choose when another discovery system is already in use.

```yaml
apiVersion: v1
kind: Service
metadata:
  name: invoice-parser
  namespace: ingestion
spec:
  selector:
    app: invoice-parser
  ports:
    - name: http
      port: 80
      targetPort: 8080
```

That file is the contract. The caller asks for invoice-parser.ingestion and does not care which pod answers or what its address is. Kubernetes describes a key aim of its Service object as letting an application use discovery without being rewritten for an unfamiliar mechanism, and the practical benefit is the same: the caller's configuration stays stable while the deployment behind the name changes. Session affinity is available when a client must reach the same pod for a sequence of requests, but it is a constraint on scaling, so use it only where state demands it.

## Where the complexity moves when you split

Splitting does not delete work. The whitepaper lists the cross-service concerns that a monolith gets for free: distributed monitoring and logging, tracing, auditing, consistency between data stores, and asynchronous communication. Each of those becomes a design item with an owner.

Consider Ridgeline's pipeline. One release becomes four deployments, which means four pipelines, four version histories, and a compatibility matrix. One log file becomes four streams that must be correlated by a request identifier. One transaction becomes a sequence of calls that can fail halfway, so the design needs a way to detect and repair partial work. One health check becomes a dependency graph.

None of that argues against the split. It argues for splitting where the benefit is concrete: a component with a different scaling profile, a component with a different release cadence, a component owned by a different team, or a step that can move off the request path onto a queue. Keeping the rest together is a legitimate design choice, and the whitepaper's advice to weigh the specific needs of the application is the same advice.

:::predict A team splits a monolith into nine services, adds three queues, and reports that the mean time to restore a failed release has doubled. Is that result surprising?

No. Each new service is a new failure domain, each network call is a new timeout, and each queue is a new place for a message to sit. The benefit of the split is independent scaling and independent releases, and the price is a larger surface to observe. The fix is not to merge everything back. It is to add request tracing, name an owner for each service, set timeouts and retries deliberately, and write down what the pipeline does when one step fails.

:::

## Deciding what stays together

A short set of questions keeps a design honest. Does this component need to scale on a different schedule than its neighbour? Does it have a different release cadence or a different team? Is it already a managed service that the provider can operate better than the team can? Does it sit off the request path, where a queue removes the coupling for free?

If the answer to all four is no, splitting buys complexity and sells it back as architecture. If one answer is yes, the split has a reason you can defend in a design review, and the extra pipeline and dashboard have a purpose.

:::exam-lens Four terms, four different questions

Objective 1.5 mixes four ideas that sound similar and answer different questions. A managed service asks who operates it. A microservice asks how the application is divided. Fan-out asks how many downstream calls one event triggers. Service discovery asks how a caller finds a current instance. The decision rule: identify which question the scenario is really asking before you look at the options. The common wrong turn is calling Kubernetes a platform as a service, when the project says it is not one, or claiming a managed service removes the customer's duties for configuration, identity, and data. A second wrong turn is treating fan-out as free, when every additional synchronous call adds latency and another way to fail.

:::
