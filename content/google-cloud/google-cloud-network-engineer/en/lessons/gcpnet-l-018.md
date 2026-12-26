---
id: gcpnet-l-018
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-3.1
lang: en
title: Configure backends, health checks, and capacity
summary: Tie backend health and scaling behavior to a reliable load-balancer rollout.
origin: ai-draft
sources:
- url: https://cloud.google.com/load-balancing/docs/backend-service
  title: Backend services overview
  checked: '2026-12-13'
  expect:
  - backend service
  - health check
- url: https://cloud.google.com/load-balancing/docs/health-check-concepts
  title: Health checks overview
  checked: '2026-12-13'
  expect:
  - health check probes
  - healthy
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
A media company is moving a customer API behind a regional external Application Load Balancer. The first deployment shows one backend healthy and the second unhealthy, even though its virtual machines are running. The on-call engineer needs to determine whether the probe, firewall, application, or capacity configuration is wrong before shifting users.
:::

## What you need to know

### The backend service is the operational boundary

A backend service collects the backends that receive traffic and their balancing configuration. It is also associated with health checks and other settings that affect how traffic is served. The exact backend types and features supported depend on the load-balancer product. Instance groups and network endpoint groups represent different ways to identify serving capacity. A network endpoint group can describe endpoints in a form suited to a particular deployment, while an instance group represents managed or unmanaged VM membership. Do not select one solely because it is familiar. Check that the selected load balancer supports the backend type and that the endpoint model matches the workload.

The backend service is not the application itself. It cannot repair a broken dependency, incorrect process configuration, or exhausted database. Treat the service as a traffic control object that uses backend health and capacity signals to decide where traffic can go. Application owners still need service-level monitoring and a health endpoint with a clearly documented meaning.

### Health checks are probes, not full synthetic tests

A health check periodically probes backend endpoints over a configured protocol. The load balancer uses the result to determine whether a backend is eligible to serve traffic. Probe protocol, port, request path, response expectations, intervals, and thresholds must align with the service and the selected load balancer. A successful TCP handshake is weaker evidence than an application-level check. An HTTP endpoint can test more of the request path, but it should remain stable and fast.

Probe reachability depends on network policy. Firewalls must permit health-check traffic from the documented probe source ranges to the configured backend port. A VM can be running and still be unhealthy if the rule is missing, the process binds only to localhost, the port differs, or the handler returns an unexpected response. Check health status and probe logs before changing unrelated load-balancer settings.

A probe should avoid dependencies that would remove every backend during a shared downstream incident. For example, if the health handler fails whenever a noncritical analytics service is unavailable, the load balancer may withdraw healthy API instances and amplify the outage. Conversely, a health response that always returns success can keep a useless backend in rotation. Agree on a readiness definition that protects users without making a temporary side dependency the availability gate.

### Capacity, balancing, and scaling

Health and capacity answer different questions. Health asks whether the backend meets the probe criteria. Capacity settings influence how much traffic it is allowed or expected to serve. Autoscaling changes the number of instances in response to configured signals, but takes time and is bounded by the autoscaling configuration and available quota. A sudden spike may arrive before new instances are ready. Keep baseline capacity for expected load and test scaling behavior under realistic conditions.

Balancing mode and utilization or rate settings are product-specific. Understand the configured target and its unit. A per-instance request target is not equivalent to a CPU target. Do not mix application-level concurrency assumptions with a setting that measures a different quantity. For heterogeneous backends, unequal capacity may be intentional, but document why one group should receive more traffic.

Session affinity can influence whether repeated requests from a client reach the same backend. It is not a substitute for shared session storage when an application must survive backend loss. If a backend becomes unhealthy, affinity cannot make it eligible. Stateless services are easier to redistribute and scale. Where stateful behavior exists, identify where sessions, uploads, and jobs live before relying on load balancing.

| Signal or setting | What it tells you | What it does not prove |
|---|---|---|
| Health check result | Probe criteria currently pass or fail | End-to-end user workflow succeeds |
| Backend capacity target | Intended serving contribution or utilization | New instances are ready immediately |
| Autoscaler activity | Group is adding or removing capacity | Application dependencies have spare capacity |
| Session affinity | Requests may favor a prior backend | Sessions survive that backend failing |

### Read status in context

A backend marked unhealthy should trigger a structured check. Confirm the health check association and parameters, inspect the backend's serving process, verify the expected port and path, then evaluate firewall reachability. If only one zone or group fails, compare its deployment and network policy with the healthy peer. If every backend fails simultaneously after a configuration change, suspect a shared setting or probe definition before rebuilding all instances.

Use the load-balancer's metrics and logs together with VM or container metrics. A health transition explains eligibility, while latency, error rate, saturation, and application logs help explain service quality. Preserve timestamps so the probe events can be compared with the deployment and firewall change. This prevents a false fix based on a later symptom.

## How it works in practice

For the media API, use a small verification sequence. First, record the backend service name, backend groups, health-check name, protocol, port, and request path. Compare those values with the process configuration on both groups. Second, inspect the health status per endpoint and compare healthy and unhealthy instances. Third, verify that the documented probe sources can reach the serving port through VPC firewall policy. Fourth, test the health path from an appropriate diagnostic location and inspect application logs for the probe request.

A useful operational checklist looks like this:

```text
[ ] backend type is supported by this load balancer
[ ] health check protocol, port, path, and response match the service
[ ] probe traffic is allowed by the required firewall rules
[ ] process listens on the backend interface, not only loopback
[ ] healthy backends have enough configured capacity
[ ] autoscaling signal and limits match expected demand
```

If the probe uses HTTP on port 8080 but the application listens on 8081, correct the probe or application configuration after confirming the intended contract. Do not open every port as a diagnostic shortcut. If the path returns a redirect or an authentication page, use a dedicated health endpoint designed for the probe instead of weakening security for the entire application.

Before increasing production traffic, verify that both regional groups are healthy and that their minimum capacity can handle the planned share. Send a limited test, observe errors and latency, then expand. Simulate one backend group becoming unavailable in a controlled environment. Confirm the remaining group has enough capacity and that alerts identify the event. Keep the rollback action clear, such as reverting the backend service or deployment revision.

:::warning Common pitfalls
- Assuming a running VM is a healthy backend. Validate probe reachability and application response.
- Allowing all ingress while debugging. Permit only required health-check sources and serving ports.
- Making a health endpoint depend on every downstream system. Choose a readiness contract that avoids cascading withdrawal.
- Treating autoscaling as instant capacity. Maintain a suitable baseline and test warm-up behavior.
- Using affinity as durable session storage. Store critical session state in a resilient shared system.
:::

:::predict All three backend VMs are unhealthy, the health-check firewall rule is absent, and local application requests succeed. What is the first correction?
Restore the documented probe path through the required firewall rule, then observe backend health before changing application settings. Local requests do not prove probes can reach the serving port.
:::

:::exam-lens Exam focus
- Distinguish backend membership, health eligibility, and capacity behavior.
- Diagnose unhealthy backends by checking the probe, process, and firewall path.
- Relate autoscaling delay and limits to load planning.
- Recognize the limits of affinity and health checks.
:::

## Summary

- Backend services organize serving capacity and its traffic settings.
- Health checks determine eligibility using configured probes.
- Firewall reachability and application response both affect health.
- Autoscaling, health, and backend capacity are separate operational signals.
- Validate failure behavior and remaining capacity before production rollout.
