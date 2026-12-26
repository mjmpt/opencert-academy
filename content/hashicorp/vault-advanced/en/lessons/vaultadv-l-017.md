---
id: vaultadv-l-017
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-2a
lang: en
title: Build a protected Vault telemetry collection path
summary: Configure Prometheus collection for Vault while preserving authentication and node-level visibility.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/configuration/telemetry
  title: Telemetry configuration (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Vault does not use the default Prometheus path
  - A Vault token is required with capabilities
- url: https://developer.hashicorp.com/vault/api-docs/system/metrics
  title: System metrics API (HashiCorp)
  checked: '2026-12-13'
  expect:
  - This endpoint returns the telemetry metrics for Vault
  - only the active node in a Vault cluster responds with data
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
A payments company has three Vault Enterprise nodes behind an internal load balancer. Its Prometheus server reports scrape failures after a monitoring change, while engineers propose enabling unauthenticated metrics access on every listener. The platform team needs a collection path that works predictably and does not expose operational data to every network client.
:::

## What you need to know

### Telemetry and the scrape endpoint

Vault collects runtime measurements from its process and subsystems. The telemetry stanza configures how Vault makes those measurements available to an aggregation system. Prometheus uses a pull model: it contacts a target on a schedule, receives a sample response, and stores time series. Vault exposes its metrics API at `/v1/sys/metrics`, not Prometheus's usual `/metrics` path. A scrape job that omits `metrics_path` can reach the server successfully and still fail to collect the intended data.

The system metrics API is restricted and must be called from the root namespace. A token needs read and list capabilities for the metrics path. The API can return JSON by default or Prometheus text when the query requests it. Prometheus can send a bearer token from a protected file or configured secret source. Treat that credential as a monitoring identity: grant only the needed capabilities, protect its storage, and rotate it through the normal identity process.

### Per-node behavior in high availability

Telemetry endpoint output belongs to the node that answers the request. The active node usually carries the most useful cluster-wide operational role, and some values are leader-only. A load balancer that distributes scrapes across active and standby nodes may therefore create inconsistent samples or intermittent errors. HashiCorp documents that the metrics endpoint responds with data only on active nodes unless unauthenticated metrics access is enabled for standby nodes. Standbys do not forward this request to the leader.

This behavior matters when a dashboard expects one continuous series. Decide whether to scrape only the active node or to collect node-level data from each node with an explicit design. If you enable unauthenticated access for standby metrics, restrict network reachability to the monitoring plane. The setting is an access control choice, not a way to make standby metrics become leader metrics. Validate the response from each node directly before adding it to a production dashboard.

### Retention and labels

Vault's Prometheus telemetry configuration includes an in-memory retention period. The documented default is 24 hours, and setting the value to zero disables Prometheus telemetry. That in-memory buffer is not durable monitoring storage. Prometheus must still scrape and retain the series according to its own storage configuration. The `disable_hostname` option can avoid hostname-prefixed metric names, which can make queries consistent across nodes. Before changing it, check dashboards and alert rules that already depend on current names.

Metric types also affect alert design. Counters represent accumulated events; rate functions help interpret their change over time. Gauges represent current measurements such as a queue depth. Summaries report observations such as durations. A counter's raw value is rarely a useful threshold by itself because it grows during normal operation. Match the query to the metric's type and unit, then test it against a known activity window.

### Secure collection boundary

A monitoring token should not be embedded in a public dashboard, command transcript, or broad-access configuration repository. Use a protected token file or secret delivery mechanism available to the monitoring service. Network controls should also limit access to the listener. TLS verification should remain enabled so the scraper authenticates the Vault endpoint as well as presenting its own token. Use an internal certificate authority where appropriate and install its CA for Prometheus.

Unauthenticated metrics access can simplify collection, but it changes the boundary: any client that can reach the listener may read those metrics. Metrics can reveal operational patterns, names, rates, and node behavior. If an environment chooses that mode for standby collection, constrain source addresses at the network layer and keep the endpoint off public interfaces. Document who owns that exception and how it is reviewed.

## How it works in practice

First, configure Vault's Prometheus telemetry options in the server configuration. The values below are illustrative and should be merged with the deployment's existing configuration rather than replacing it.

```hcl
telemetry {
  prometheus_retention_time = "12h"
  disable_hostname = true
}
```

The retention value controls the Vault-side in-memory window. A shorter value can be sufficient when Prometheus scrapes reliably, but it does not set Prometheus's own retention. Restart or reload Vault according to the deployment procedure after changing server configuration, then verify the effective behavior on the intended node.

Create a policy for the monitoring identity with access limited to the metrics API:

```hcl
path "sys/metrics" {
  capabilities = ["read", "list"]
}
```

Issue and deliver that token through the organization's controlled process. Avoid placing the literal token in the scrape configuration committed to source control. Configure the scrape job to use HTTPS, a trusted CA, the API path, and the protected token file:

```yaml
scrape_configs:
  - job_name: vault-active
    scheme: https
    metrics_path: /v1/sys/metrics
    tls_config:
      ca_file: /etc/prometheus/certs/vault-ca.pem
    bearer_token_file: /etc/prometheus/secrets/vault-metrics.token
    static_configs:
      - targets:
          - vault-1.internal.example:8200
```

The target should resolve to the active node or to a service that reliably routes this endpoint to that node. Test with the same CA and token arrangement that Prometheus will use. A manual request can confirm the response format and authorization:

```sh
curl --fail --silent --show-error \
  --cacert /etc/prometheus/certs/vault-ca.pem \
  --header "X-Vault-Token: $(cat /etc/prometheus/secrets/vault-metrics.token)" \
  --header "Accept: application/openmetrics-text" \
  https://vault-1.internal.example:8200/v1/sys/metrics
```

Do not paste the expanded request or token into an incident ticket. If the response is rejected, check the token policy, namespace context, listener address, TLS trust, and whether the target is active. If the request succeeds but the dashboard is empty, check scrape target health, the selected path, and whether the metrics names changed after a hostname configuration adjustment.

### Compare collection choices

| Choice | Result | Appropriate use |
|---|---|---|
| Authenticated active-node scrape | Protected metrics from the active node | Default starting point for a cluster dashboard |
| Unauthenticated standby access | Standby returns its own telemetry | Node-level visibility when network access is tightly limited |
| Load-balanced scrape across roles | Response may vary with node role | Avoid unless routing and query semantics are deliberately designed |

```oca-lab
{
  "id": "vaultadv-l-17-case-branch",
  "type": "branch",
  "title": "Separate a failed scrape from a failed dashboard",
  "prompt": "Review all evidence in each node before choosing. Each decision has one best response and one response to avoid.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "A Vault metrics collector returns an empty result. The collector uses the default Prometheus path and sends no Vault token. The deployment notes specify a Vault metrics endpoint and a token with capabilities. What should the administrator verify first?",
      "choices": [
        {
          "label": "Change the endpoint to the documented Vault path and verify the request uses an appropriately scoped token.",
          "verdict": "best",
          "outcome": "The collector uses the documented endpoint with limited access.",
          "explain": "Both path and authentication differ from the deployment requirements, so this tests the intended endpoint under authorized access.",
          "next": "resolution"
        },
        {
          "label": "Grant the collector a broad administrative token and expose the endpoint to all monitoring networks.",
          "verdict": "avoid",
          "outcome": "The monitoring system gains unnecessary privileges.",
          "explain": "Broad privileges and wider exposure are unnecessary and increase risk."
        }
      ]
    },
    "resolution": {
      "prompt": "An authorized request to the documented endpoint returns metrics, but the dashboard remains empty. The collector log shows a successful response and the downstream ingestion log shows rejected samples. Where should the next investigation focus?",
      "choices": [
        {
          "label": "Investigate the ingestion rejection and format or pipeline handling, while retaining the successful Vault response as evidence.",
          "verdict": "best",
          "outcome": "The ingestion rejection is investigated with the response preserved.",
          "explain": "The evidence places the current failure after Vault returned metrics."
        },
        {
          "label": "Restart Vault because an empty dashboard proves the server is not emitting telemetry.",
          "verdict": "avoid",
          "outcome": "Restarting Vault disrupts service while the ingestion issue remains.",
          "explain": "The authorized response contradicts that conclusion. Restarting Vault would not address the observed downstream rejection."
        }
      ]
    }
  },
  "trademark": "Illustrative Vault operations exercise. HashiCorp and Vault are trademarks of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::predict The metrics endpoint returns data when queried with the team's standard Prometheus path, but Vault documentation for this deployment says the endpoint uses a different path and requires a token with capabilities. What should the administrator check first when the collector reports an empty scrape?
Check the configured Vault metrics path and the collector's authenticated request, including whether the token has the required capabilities. A scrape aimed at the standard Prometheus path can miss Vault metrics even when the server is healthy. Compare the collector request and response with a controlled authorized request, then check the telemetry format and downstream ingestion separately. Do not broaden token policy or expose the metrics endpoint publicly just to silence an empty scrape.
:::

:::warning Common pitfalls
- **Using `/metrics`.** Vault's documented API path is `/v1/sys/metrics`; set `metrics_path` explicitly.
- **Assuming the standby forwards requests.** It does not forward this endpoint to the leader. Select targets based on the desired node data.
- **Enabling unauthenticated access globally.** This makes metrics readable by reachable clients. Restrict listener reachability and document the need.
- **Embedding a token in committed YAML.** Store it in a protected secret file or delivery system and limit the identity's capabilities.
- **Treating Vault retention as durable storage.** Prometheus must scrape and retain the samples independently.
- **Alerting on a counter's raw total.** Use a rate over a useful time window for event frequency and understand reset behavior.
:::

:::exam-lens Exam focus
- Configure the Prometheus path and authorization needed for the Vault metrics API.
- Explain why active and standby node responses can differ.
- Distinguish Vault's in-memory metrics retention from the monitoring system's durable storage.
- Choose authenticated collection or restricted unauthenticated standby access based on the operational requirement.
:::

## Summary

- Vault metrics are exposed at `/v1/sys/metrics`, and Prometheus needs the non-default path.
- A token with read and list capabilities can authorize metrics requests.
- Metrics are node-specific, and standby access behavior depends on listener configuration.
- Secure the token, TLS trust, listener reachability, and monitoring storage as separate controls.
- Interpret counters, gauges, and summaries according to their measurement type.
