---
id: cca-l-020
exam: cilium-cca
objective_ids:
- cilium-cca-network-observability-2
lang: en
title: Use the Hubble service map and UI during a change window
summary: Open Hubble UI safely, choose a namespace, and use the service map and flow events to inspect observed
  dependencies.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/observability/hubble/hubble-ui/
  title: Service Map & Hubble UI
  checked: '2026-12-13'
  expect:
  - cilium hubble enable --ui
  - cilium hubble ui
  - namespace selector dropdown
- url: https://docs.cilium.io/en/stable/observability/hubble/
  title: Network Observability with Hubble
  checked: '2026-12-13'
  expect:
  - Service Map & Hubble UI
  - Service Map & Hubble UI
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Not stated on the current public exam page or exam-language guide
---

:::brief Scenario
A healthcare software team is preparing a controlled rollout of a new reporting service. During the change window, its readiness probe succeeds, but users report intermittent failures when the reporting pods call an internal API. The operator needs a visual way to inspect observed dependencies and individual flow events, then provide evidence to the change lead without exposing the UI broadly.
:::

## What you need to know

### The UI presents a graph and recent flow evidence

Hubble UI presents observed service relationships as a service map. It can show dependencies at Layer 3 and Layer 4, and Layer 7 details when that information is available. The map is useful for understanding which services have communicated in the observed data. It is not a complete architecture diagram: an edge represents observed communication in the available data, not every intended or possible dependency.

The UI also allows inspection of recent flow events in the selected namespace. A graph can reveal that a reporting workload contacts an unexpected service. Selecting relevant events can then show details that help the operator distinguish a successful exchange from a dropped connection or an application-layer denial. The UI is an observation interface, not a policy editor or change approval mechanism.

### Relay supplies the broader view

Hubble's default API operates at the node where the Cilium agent runs. Hubble Relay makes cluster-level visibility available to the CLI and UI. Therefore, a usable UI does not by itself guarantee that the operator sees all nodes. Check the underlying Cilium and Hubble deployment and API path. If the cluster is expected to provide a Relay-backed view, verify that Relay is deployed and reachable before interpreting missing edges.

The service map also depends on traffic having occurred. A newly deployed service with no requests may not appear as a communicating dependency. During a controlled test, generate a small, approved request between the relevant workloads and inspect the resulting events. Avoid continuous traffic loops in production unless the change plan explicitly permits them and the team understands the load.

Time and namespace selection both affect interpretation. If the operator selects a namespace that contains the client but not the destination, the view may omit context needed to understand the path. Likewise, a map assembled before a rollout may not reflect the new workload behavior. Note the observation period and repeat the inspection after the test request. This makes the evidence useful for comparing before and after states.

### UI access uses a local port-forward

The documented `cilium hubble ui` command opens a local port-forward to the Hubble UI service and keeps running while the forward is active. The command can print an address such as `localhost:12000`. The operator keeps that process open while using the browser, then stops it when the session is complete. A local forward is a convenient administrative access path, but it should be handled as a privileged view of network metadata. Use an approved workstation and avoid turning the local endpoint into an externally reachable service.

If the UI is not enabled, Cilium CLI can enable it in an installation where the relevant components and permissions are present. Some environments install components separately or already have Relay. Match the method to how the cluster is managed. In Helm-managed environments, changing chart values should follow the team's release process rather than making an undocumented manual change during an incident.

## How it works in practice

The change lead authorizes an observation window and identifies the application namespace. The operator verifies component status, ensures the expected UI and Relay components are available, and starts the forward from a workstation with Kubernetes access.

```sh
# If the managed installation needs the UI enabled, use the approved Cilium CLI workflow.
cilium hubble enable --ui

# Start the local access path and keep this process running during inspection.
cilium hubble ui
```

The operator opens the local address reported by the command and selects the reporting namespace using the namespace selector. They inspect the service map for dependencies observed during the rollout, then inspect recent flow events to understand the direction and result of relevant connections. If the map is empty, they check namespace selection, whether test traffic occurred, and whether the UI is receiving data from Relay. They do not conclude that no dependencies exist solely because no edge is displayed.

Suppose the map shows reporting pods reaching the internal API, but the recent events include dropped traffic from only one reporting pod identity. The operator notes the time, endpoints, and verdict and compares them with the rollout's changed labels and policy selectors. A map that shows a connection establishes observed communication, but not that every request succeeded. The operator checks application logs and readiness behavior in parallel before recommending a remediation.

For a clean handoff, the operator records the selected namespace, approximate observation interval, relevant endpoints, and any flow details needed for the incident. They avoid screenshots containing unrelated namespaces or sensitive workload names. Once the review is complete, they stop the port-forward and attach concise, access-controlled evidence to the change record.

| Tool or view | Best use | Scope consideration | Operational caution |
|---|---|---|---|
| Hubble CLI | Repeatable targeted queries and filtering | Local agent or configured Relay endpoint | Check endpoint names and API context |
| Hubble UI service map | Visual review of observed dependencies | Requires access to data exposed through its Hubble connection | A missing edge may mean no observed traffic in scope |
| Recent flow events | Inspect individual observed exchanges | Limited by selected namespace and available data | Correlate with application logs and timestamps |
| Kubernetes application logs | Understand application-level outcomes | Application and logging scope | Logs do not independently establish network verdict |

If the UI cannot connect, troubleshoot the access chain in order: Cilium status, Hubble enablement, Relay deployment and reachability, then the local port-forward and browser address. This is more useful than repeatedly refreshing a blank graph. If the environment intentionally does not deploy the UI, use Hubble CLI with an approved API endpoint to answer the same observation question.

When a dependency edge is present, inspect its associated events rather than relying on graph appearance alone. A relationship may include successful and failed exchanges over the displayed period. The event details help identify which endpoint initiated traffic and whether Cilium forwarded or dropped it. Keep the diagnostic statement precise: report that events were observed with a particular verdict, then ask the application owner to correlate request identifiers or timestamps with application behavior.

### Worked diagnostic: separate an observed edge from a successful request

During the change window, the service map shows a reporting-to-internal-API edge, and one selected flow event has a forwarded verdict. The user still reports an error. The edge proves that communication was observed in the selected data scope; the forwarded event proves that Cilium forwarded that exchange. Neither shows that the API returned the expected application result. Record the selected namespace and time interval, then correlate the event timestamp with the application request log and the reporting service's response. If the user failure occurred outside the displayed interval, repeat the observation for a bounded, approved test. Keep the port-forward open only for the inspection and stop it once the evidence is captured.

:::predict The Hubble map contains an edge from `reporting` to `internal-api`, and a selected event is marked forwarded. The reporting application still records a failed request at the same time. What can you conclude, and which evidence should you inspect next?
You can conclude that Cilium observed and forwarded a matching network exchange in the selected scope. You cannot conclude that the application operation succeeded. Correlate the timestamp and request with application logs or a service-level check, and inspect any related flow events before proposing a network-policy change.
:::

:::warning Common pitfalls
- **Treating the graph as the full service architecture.** It depicts observed dependencies in the available flow data.
- **Assuming the UI sees every node automatically.** Confirm Relay-backed cluster visibility and its health.
- **Leaving the local forward running after the incident.** Stop it when observation ends and keep evidence in approved channels.
- **Enabling components with an unmanaged configuration change.** Follow the cluster's Cilium or Helm change process.
- **Using a green readiness probe as evidence that all calls succeed.** Inspect flow events and application behavior for the reported path.
:::

:::exam-lens Exam focus
- Recognize the service map as a view of observed, not intended, dependencies.
- Know how the UI is enabled and opened with the Cilium CLI.
- Select a namespace and inspect recent flow events relevant to an incident.
- Understand why Relay and generated traffic affect what appears in the UI.
:::

## Summary

- Hubble UI presents service dependencies and recent flow events.
- The graph is based on observed communication in its data scope.
- Hubble Relay provides the broader cluster view used by the UI.
- `cilium hubble ui` establishes a local port-forward that runs until stopped.
- An empty graph requires checks of scope, namespace, traffic, and component health.
- Use application evidence alongside Hubble when assessing user impact.
