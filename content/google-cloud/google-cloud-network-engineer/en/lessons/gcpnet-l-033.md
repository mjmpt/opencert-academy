---
id: gcpnet-l-033
exam: google-cloud-network-engineer
objective_ids:
- gcp-nw-5.2
lang: en
title: Drain load balancer traffic during a backend change
summary: Use health status and connection draining to replace backends without sending new work to instances that
  are leaving service.
origin: ai-draft
sources:
- url: https://cloud.google.com/load-balancing/docs/enabling-connection-draining
  title: Connection draining (Google Cloud)
  checked: '2026-12-13'
  expect:
  - draining timeout on the backend service
  - The timeout duration must be from 0 to 3600 seconds, inclusive
- url: https://cloud.google.com/load-balancing/docs/health-check-concepts
  title: Health checks overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - The overall health state of each backend determines eligibility to receive new requests or connections
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
---

:::brief Scenario
A regional application team is replacing a group of virtual machine backends during a scheduled patch window. A maintenance script currently stops each VM as soon as the deployment begins, and users report interrupted uploads. The network engineer must stop assigning new requests to a backend, allow existing work to finish within a bounded period, and confirm the replacement is serving traffic before closing the change.
:::

## What you need to know

### Health status and connection draining solve different problems

A load balancer backend service uses health checks to determine whether backends can receive new connections. A failed health check is a signal that a backend is not eligible for new traffic according to the load balancer's health logic. It is not a request to wait for an application transaction to finish. Health checking and graceful removal therefore need separate operational decisions.

Connection draining is configured on the backend service. When a backend is removed or becomes unhealthy, the load balancer stops sending new requests to it and allows existing connections to continue for the configured draining period. This is useful for planned replacement, autoscaling scale-in, and repair operations. It does not repair an unhealthy application, guarantee that every request completes, or preserve a connection beyond the configured period. A client with a long upload may still need retry behavior if the connection ends.

The configured timeout is bounded from 0 through 3600 seconds, inclusive. A zero value means there is no waiting period for existing connections. A long timeout can protect longer transactions, but delays completion of a rollout and may keep resources around while they are being retired. Choose a value from observed request duration and application behavior, then test it with realistic traffic. Do not select the maximum by default.

### Plan a safe backend transition

A successful transition has distinct phases. First, the new backend must be provisioned and pass the backend service's health check. Second, the old backend must be removed from service or marked for removal through the deployment mechanism. Third, the load balancer drains existing connections according to the configured interval. Finally, automation can stop or delete the old VM after the drain window and any application-specific shutdown checks.

The sequencing matters. Stopping an instance before it is removed from the backend set can leave the load balancer sending requests until health checks detect failure. Removing the old backend before a replacement is healthy can reduce capacity or cause an outage. A health check only tests its configured protocol, port, path, and success criteria. A green check does not prove that the entire user application workflow, database dependency, or upload workflow works.

Use a rolling deployment when the service has enough healthy capacity to handle the load while one backend drains. For a small pool, first add capacity, wait for health, then remove the old capacity. Review autoscaler limits, instance group behavior, and application session handling. Some workloads keep state locally or require sticky sessions. Draining helps existing connections, but it does not migrate local state to another VM.

### Interpret the operational signals

During the change, compare backend health, request volume, error rate, and latency. A backend can remain healthy while receiving no new requests because the rollout has started. Conversely, an unhealthy status can result from a bad health-check path or firewall rule rather than a failed application process. Check the health-check source ranges and the backend's listener when the status contradicts direct application checks.

Do not infer drain completion only from a deployment job that says “remove backend.” The backend service's drain configuration establishes the wait behavior, while application logs and load balancer metrics show whether work continued or failed. A useful change record captures the old and new backend identities, health transitions, timeout selected, observed drain period, and final application test.

| Control | Primary purpose | Operational question |
|---|---|---|
| Health check | Decide backend eligibility for new traffic | Does the configured probe represent service readiness? |
| Connection draining | Allow existing connections to continue during removal | How long can the application tolerate a backend remaining active? |
| Application shutdown hook | Close local work and release resources cleanly | Does the process flush queues or finish uploads before exit? |
| User-level retry | Recover requests interrupted by failures | Can the client safely repeat this operation? |

## How it works in practice

Assume a backend service named `orders-backend` has a managed instance group with three instances. The team adds one replacement instance, checks the health view, and confirms that the application's readiness endpoint succeeds. It then applies the service's already-reviewed draining configuration and starts the rolling update. A representative CLI inspection is:

```sh
gcloud compute backend-services describe orders-backend \
  --global \
  --format='yaml(name,connectionDraining,backends,healthChecks)'
```

For a regional backend service, use the matching region flag instead of `--global`. Confirm the service scope before issuing a change. The inspection should show the configured `connectionDraining.drainingTimeoutSec`, the backends, and health check references. This read-only check helps catch an unexpected service or scope before a rollout.

If the reviewed change is to set a 90-second drain interval on a global backend service, the update can be expressed as:

```sh
gcloud compute backend-services update orders-backend \
  --global \
  --connection-draining-timeout=90
```

Use the applicable regional command for a regional service. The command adjusts the timeout; the deployment tool still needs to remove or replace the backend in a controlled sequence. Before running it, verify the project and service name and ensure the change is approved for the active window. A timeout value is not a substitute for confirming the replacement is healthy.

The operator watches the deployment and checks the backend service after each instance transition. If active requests complete quickly, traffic should move to the remaining healthy backends. If requests exceed the planned interval, the team can pause the rollout and investigate duration or application shutdown behavior. It should not repeatedly increase the timeout without checking whether requests are stuck. At the end, verify that all intended backends are healthy and run an application-level transaction from a representative client path.

:::warning Common pitfalls
- **Treating a failed health check as graceful shutdown.** A failed probe removes eligibility for new traffic but does not tell the application to finish work. Use an intentional drain and shutdown sequence.
- **Removing capacity before the replacement is healthy.** Confirm the new backend's health and service response before starting removal.
- **Setting the timeout to the maximum automatically.** Base the interval on measured request duration and acceptable deployment time.
- **Assuming the drain moves local session state.** Check whether the workload stores session or upload state on the VM and design recovery separately.
- **Checking only the deployment exit code.** Review health, errors, latency, and an application transaction before closing the change.
- **Changing the wrong service scope.** Identify whether the backend service is global or regional before describing or updating it.
:::

:::predict A backend replacement is underway. The health check reports the old backend unhealthy, but established upload sessions still show bytes in application logs. The change ticket proposes immediate instance deletion because the probe failed. Which evidence should decide whether to wait for connection draining or terminate now?
The active upload evidence means the health check and connection draining answer different questions. The failed probe makes the backend ineligible for new traffic, but it does not prove existing work has completed. Check the configured drain interval, connection state and application shutdown behavior, then preserve the old backend long enough for the supported drain process unless an urgent safety condition requires termination. Do not equate unhealthy with idle. Record the remaining session outcome before closing the change.
:::

:::exam-lens Exam focus
- Distinguish backend health checking from connection draining.
- Select a bounded draining period for planned backend removal.
- Order capacity addition, health validation, drain, and instance shutdown safely.
- Recognize that draining does not migrate application state or guarantee completion of arbitrarily long requests.
:::

## Summary

- Health checks determine whether a backend can receive new connections.
- Connection draining gives existing connections a configured interval during backend removal.
- The timeout range is 0 through 3600 seconds, inclusive.
- Add and validate replacement capacity before removing old capacity.
- Verify load balancer signals and application behavior after the change.
