---
id: prom-l-010
exam: pca-prom
objective_ids:
- pca-prom-fundamentals-config-scraping
lang: en
title: Configure scrape jobs for changing services
summary: Build and validate scrape configuration, select targets, and diagnose failed or misleading scrapes.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/prometheus/latest/configuration/configuration/
  title: Configuration
  checked: '2026-12-13'
  expect:
  - scrape_configs
  - How frequently to scrape targets from this job
- url: https://prometheus.io/docs/introduction/first_steps/
  title: First steps with Prometheus
  checked: '2026-12-13'
  expect:
  - Prometheus configuration is YAML
  - Prometheus expects metrics to be available on targets on a path of /metrics
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
---

:::brief Scenario
A managed hosting provider has added two checkout instances behind a load balancer. The monitoring change request asks for both instances to appear independently in Prometheus so an unhealthy node does not disappear behind an aggregate endpoint. You must update discovery and scrape settings while preserving the existing job identity and avoiding an accidental scrape storm.
:::

## What you need to know

### Configuration layers

Prometheus reads a YAML configuration file. The `global` section provides defaults, including the scrape interval and rule evaluation interval. A `scrape_configs` list defines jobs. Each job has a name and a way to discover targets, such as static configuration or a service discovery mechanism. Job-level settings can override global defaults. A configuration can also reference rule files and configure related scrape behavior.

A scrape job is an operational unit. Its `job` label identifies the configured job, while `instance` normally identifies the scraped target address. These labels help distinguish multiple targets and support queries such as `up{job="checkout"}`. If a target is discovered under a temporary address, relabeling can map its metadata into stable labels or drop targets that do not meet selection criteria. Labels should represent bounded properties such as region, role, or environment, rather than request IDs or other unbounded values.

### Pulling and endpoint behavior

For each active target, Prometheus makes an HTTP request to collect its metrics. A target normally exposes the Prometheus text format at `/metrics`, unless the job specifies another metrics path. The endpoint must be reachable from the Prometheus server. Firewall direction matters: opening access from Prometheus to the target is generally relevant for a pull scrape; permitting only the target to initiate connections will not make the scrape succeed.

The `scrape_interval` controls how often a target is scraped. A shorter interval gives more frequent observations and creates more samples, network requests, and processing work. A longer interval reduces collection frequency but can miss brief changes between scrapes. Scrape timeout must not exceed the interval. Use a job-specific interval only when the target’s operational need warrants a deviation from the global default.

A successful scrape yields `up` with value 1 for the target. A failed scrape yields 0 and exposes scrape health details in the target status page. This health signal is distinct from application health: the application may be serving users while its metrics path is blocked, or its `/metrics` handler may work while a business dependency is failing. Design separate application metrics and alerts for those cases.

### Discovery choices

Static targets are simple and predictable for a small fixed environment. They require a configuration update when addresses change. Service discovery can refresh the target set from a platform or inventory source, which reduces manual address maintenance. Discovery is not magic: permissions, labels, filters, and network reachability still need validation. Choose discovery that matches the platform and the team’s ownership model.

| Method | Best fit | Operational tradeoff |
|---|---|---|
| `static_configs` | A few stable endpoints or a local test | Address changes require configuration maintenance |
| Service discovery | Dynamic instances managed by a platform | Requires correct access, filters, and metadata handling |
| File-based discovery | An external process maintains a target list | The file producer and update process become dependencies |

### Scrape configuration is not access control

Prometheus configuration can set TLS and authentication options for outbound scrape requests. Those settings protect the connection or identify the scraper to a target, but they do not automatically secure Prometheus’s own web interface. Keep server-side access controls and network policy separate from target scrape credentials. Treat credentials as secrets and avoid placing them in broadly readable configuration repositories. Use the supported secret file options or deployment secret mechanism where appropriate.

The configuration reload path also matters. Some deployment patterns reload configuration on a signal or through an enabled lifecycle endpoint; others restart the service. Confirm the selected method in the runtime deployment before assuming a file edit has taken effect. Validate syntax before a rollout and inspect the active configuration or target page afterward.

## How it works in practice

For the hosting provider, first determine whether both application instances expose metrics directly. If they do, configure separate target addresses or use the platform’s discovery integration. Do not scrape only the load balancer if the ticket requires per-instance health. Check that the exporter port is reachable from the Prometheus network and that each endpoint returns expected metrics.

A small static example gives each target a distinct instance label automatically:

```yaml
global:
  scrape_interval: 30s

scrape_configs:
  - job_name: checkout
    metrics_path: /metrics
    static_configs:
      - targets:
          - checkout-01.internal:8080
          - checkout-02.internal:8080
        labels:
          environment: production
```

The explicit `metrics_path` is shown for clarity because `/metrics` is the normal endpoint path. It can be omitted when the target uses that default. The shared `environment` label describes both targets, while `instance` differentiates each address. In a real deployment, resolve the hostnames from the Prometheus server’s network namespace, not just from an operator laptop.

Before deploying, run the configuration checker supplied with the Prometheus distribution against the file. A successful parse catches malformed YAML and invalid configuration fields, but it does not prove DNS, firewall access, authentication, or application instrumentation. Deploy through the controlled process, then inspect the target status page. Confirm two active targets under the expected job, both with `up` equal to 1. Query a representative application metric and verify that it has two distinct instance values.

When a target is down, inspect the displayed scrape error first. A name-resolution failure points to DNS or discovery output. A timeout points to connectivity, server load, or a target that responds too slowly. An HTTP 401 or 403 points to authorization. A 404 often indicates a path mismatch. A parse error indicates that the response did not follow an accepted exposition format. Correct the specific failure, then wait for the next scheduled scrape and verify recovery.

For dynamic discovery, evaluate the target labels before writing relabeling rules. A discovery record may include metadata such as service name and environment. Keep only the intended production service, map its service metadata to a stable label, and remove temporary labels that are not useful for querying. Do not copy every metadata field onto every sample. This makes the resulting series more predictable and limits cardinality growth.

Record the rollout evidence in the change ticket: configuration revision, number of discovered targets, last scrape result, representative metric query, and any removed target labels. This establishes that the settings were loaded and the intended endpoints were actually scraped.

:::predict A scrape job is configured for 15-second intervals and targets a service on `/metrics`. After a network change, the target page reports connection refused for `10.4.8.21:9100`; the same job has two other healthy targets, and a direct request from the Prometheus host to `10.4.8.21:9100/metrics` also fails. Is the strongest next step to rewrite YAML relabeling, raise the scrape timeout, or verify the service listener and network path?
The evidence points to reachability at the target address and port. Other targets in the job are healthy, and a request from the Prometheus host fails before a metrics response exists. Verify the service listener, bind address, port, and approved network path. Relabeling changes target labels, and a longer timeout cannot fix a refused connection.
:::

```oca-lab
{
  "id": "pca-prom-010-decision",
  "type": "branch",
  "title": "Triage the refused scrape",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Two targets in the job are healthy. The affected target at 10.4.8.21:9100 reports connection refused, and a request from the Prometheus host to `/metrics` also fails. Which first action fits the evidence?",
      "choices": [
        {
          "label": "Verify the exporter listener, bind address, port, and approved network path on the affected host.",
          "next": "resolution",
          "verdict": "best",
          "outcome": "Target path is checked",
          "explain": "A refused connection occurs before exposition parsing. Healthy peers narrow the check to this target path."
        },
        {
          "label": "Increase the scrape timeout and change relabeling for every target in the job.",
          "verdict": "avoid",
          "outcome": "Unrelated job-wide changes avoided",
          "explain": "A timeout cannot make a refused port accept connections, and healthy targets argue against broad relabeling changes."
        }
      ]
    },
    "resolution": {
      "prompt": "The service owner confirms the exporter is listening only on loopback after a restart. The approved scrape design expects Prometheus to connect to the host address on port 9100. What should happen next?",
      "choices": [
        {
          "label": "Restore the approved bind configuration through the service change, then verify the listener and scrape from the Prometheus host.",
          "verdict": "best",
          "outcome": "Approved path is restored and checked",
          "explain": "This addresses the observed mismatch and validates the full path with the same vantage point."
        },
        {
          "label": "Expose the exporter on every interface without checking the host firewall or approved access scope.",
          "verdict": "avoid",
          "outcome": "Broad exposure is avoided",
          "explain": "The listener needs the intended reachable address, but broad exposure bypasses access review."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Scraping only a load balancer when node-level visibility is required.** Discover or list the individual backends.
- **Setting an interval below the target’s ability to respond.** Choose a cadence with the request cost and timeout in view.
- **Testing reachability only from an administrator workstation.** Check DNS, routing, and ACLs from the Prometheus host.
- **Confusing `up` with application correctness.** Add and inspect service metrics for user-facing behavior.
- **Using dynamic metadata as unrestricted labels.** Retain bounded, useful dimensions and drop the rest.
- **Assuming a file edit has reloaded the running server.** Use the deployment’s documented reload method and verify active targets.
:::

:::exam-lens Exam focus
- Identify the global and per-job configuration responsibilities.
- Choose static or dynamic discovery based on target stability and environment.
- Explain scrape intervals, target reachability, and the `up` health series.
- Interpret common endpoint failures without conflating scrape health and service health.
- Describe how labels and relabeling affect target identity and time-series growth.
:::

## Summary

- Prometheus configuration is YAML with global defaults and per-job scrape settings.
- Scrape jobs select targets and request metrics endpoints over HTTP.
- Static configuration suits stable target sets; discovery supports changing infrastructure.
- A successful scrape reports collection health, not complete application health.
- Validate configuration and then verify live targets, labels, and metric samples.
- Use TLS, authentication, and secret handling deliberately for protected endpoints.
