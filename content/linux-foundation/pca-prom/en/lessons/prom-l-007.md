---
id: prom-l-007
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-observability-discovery
lang: en
title: Discovering scrape targets as services change
summary: Use discovery mechanisms and relabeling to keep Prometheus targets aligned with a changing service fleet.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/prometheus/latest/configuration/configuration/
  title: Prometheus configuration
  checked: '2026-12-13'
  expect:
  - service discovery configuration
  - relabeling
- url: https://prometheus.io/docs/guides/file-sd/
  title: File-based service discovery
  checked: '2026-12-13'
  expect:
  - file-based service discovery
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

A regional payment company adds and removes API instances several times each day during deployments. The monitoring team currently edits a static target list by hand, so a newly started instance can run without being scraped and a terminated instance can remain as a failed target. The on-call engineer needs a discovery method that tracks the service inventory and preserves useful labels for dashboards.

## What you need to know

### Targets are the endpoints Prometheus scrapes

A Prometheus scrape target is an endpoint from which the server requests metrics. A target normally has an address and labels that describe the scrape job and instance. The service discovery mechanism supplies candidate targets. Prometheus then applies target relabeling rules, which can keep or discard candidates, alter labels, or construct the final scrape address. The resulting target set is visible through Prometheus, where an operator can inspect whether a target is active and whether its latest scrape succeeded.

This is different from discovering metric names inside an endpoint. Discovery finds scrape endpoints. Instrumentation and exposition determine which samples are returned after a scrape. A service can therefore be discovered and still have a failing scrape, an incorrect metrics path, or no useful application metrics. Treat discovery state and scrape health as related but separate checks.

### Choose discovery from the inventory owner

Prometheus supports static configuration and service discovery integrations. Static targets are useful for a small, stable set of endpoints, such as a single appliance with a known address. For a changing fleet, a discovery integration can obtain candidate endpoints from an inventory system such as a cloud provider or an orchestrator. File-based service discovery is useful when an external process already has the authoritative inventory and can publish it in a structured file. The right method depends on where trustworthy membership information already exists and which permissions the Prometheus server can safely receive.

A discovery integration does not make access control disappear. Prometheus may need credentials or network access to query an inventory API. Give it only the access needed to enumerate the intended resources. Do not copy secret values into labels, because labels can be exposed in queries, dashboards, and remote systems. Keep environment and ownership labels bounded and deliberate so operators can filter targets without creating a separate series for every deployment detail.

### Relabeling is a controlled transformation stage

Discovery mechanisms commonly attach metadata to candidates. Target relabeling can use that metadata to filter candidates and shape labels before scraping. This is where an operator can restrict discovery to the production namespace, convert a discovered port into a scrape address, or retain an environment label needed by alert rules. A keep action makes the selection boundary explicit. A drop action can exclude known non-targets. If a label is removed or renamed, later rules cannot match it under its earlier name.

Prometheus also has metric relabeling, which runs on samples near ingestion. That is not interchangeable with target relabeling. Target relabeling decides which endpoints to scrape and what target labels to attach. Metric relabeling acts on scraped samples. Filtering a target early avoids the scrape entirely. Dropping selected samples still incurs the discovery and scrape request, so use the stage that matches the actual goal.

### Discovery lifecycle and failure boundaries

A target can appear, disappear, or change metadata as the inventory changes. Discovery refreshes that target set; scrape scheduling then attempts requests according to the job configuration. During a rollout, temporary overlap can mean both old and new endpoints are present. That is often acceptable, but duplicate membership can create duplicate series if the targets share labels that are supposed to distinguish instances. Conversely, an overly broad relabel rule may discard every candidate. Review changes against the expected target count, not just whether the configuration parses.

Discovery has failure modes of its own. A credentials expiration or API outage can prevent fresh membership data from arriving. Existing targets may not disappear at the exact moment an inventory query fails, depending on the mechanism and timing. Monitor discovery errors and scrape outcomes, and maintain an operational fallback for critical monitoring. A dashboard that only shows application metrics cannot prove that the target inventory is complete. Compare observed targets with an independent inventory or expected deployment count when completeness matters.

### Compare common approaches

| Approach | Best fit | Operator responsibility |
|---|---|---|
| Static targets | Small, stable endpoint set | Update addresses during changes and remove retired endpoints |
| File-based discovery | External inventory can publish target groups | Securely generate valid files and watch update behavior |
| Orchestrator or cloud discovery | Dynamic services already registered in a control plane | Scope API permissions and filter candidates to intended workloads |

## How it works in practice

Suppose the company runs production API instances in a Kubernetes namespace named `payments`. The Prometheus deployment already has permission to discover the intended pods. The administrator first confirms that the discovery configuration selects the right object type and namespace. They then inspect discovered labels and apply a narrow keep rule for the production namespace. The exact metadata labels vary by discovery mechanism, so the operator checks the labels exposed by the configured integration before writing relabel rules.

For a simpler file-based setup, an inventory controller can write a JSON target group such as this into a watched directory:

```json
[
  {
    "targets": ["api-01.example.net:9090", "api-02.example.net:9090"],
    "labels": {"service": "payments-api", "environment": "production"}
  }
]
```

A scrape job can consume that file and preserve the group labels:

```yaml
scrape_configs:
  - job_name: payments-api
    file_sd_configs:
      - files:
          - /etc/prometheus/targets/payments.json
    relabel_configs:
      - source_labels: [environment]
        regex: production
        action: keep
```

The file’s target addresses and group labels are inputs, not proof that the endpoints are healthy. The administrator validates the configuration with the installed Prometheus tooling before deploying it, then checks the target page for the expected job, target count, labels, and scrape status. They also query the `up` series by job to see which recent scrapes succeeded. A value of zero indicates a scrape failure for a known series; a missing series can have different causes, including the target no longer being discovered or series becoming stale. The troubleshooting path should therefore begin with target discovery and then inspect scrape details.

During a rollout, compare target membership before and after the inventory update. If two instances are expected, confirm that exactly those addresses are present. If an instance is missing, inspect the discovery source, its permissions, and each keep or drop rule in order. If an unwanted endpoint appears, identify which source supplied it before adding a filter. Avoid a broad rule that hides the symptom without correcting the inventory boundary.

For a configuration change, review the complete resulting target set in a staging environment or a controlled window. Keep a rollback copy of the prior configuration and retain the independent service inventory. This approach supports defensive administration: it reduces stale targets while making unexpected removals visible before they affect incident response.

## Common pitfalls

- **Treating a discovered target as a healthy endpoint.** Check scrape status and endpoint response separately.
- **Using static targets for an ephemeral fleet.** Choose an inventory-backed mechanism when addresses change often.
- **Confusing target relabeling with metric relabeling.** Filter candidates before scraping when the endpoint itself is out of scope.
- **Dropping metadata too early.** Keep labels required by dashboards and alert rules, and verify final labels after relabeling.
- **Granting broad inventory permissions.** Limit credentials and network access to the resources Prometheus must discover.
- **Assuming the visible list is the complete inventory.** Compare it with an independent source when missing targets would create risk.

## Exam focus

- Explain how a discovery mechanism supplies candidate scrape targets.
- Distinguish discovering endpoints from collecting the metrics they expose.
- Identify when static, file-based, or control-plane discovery fits an environment.
- Describe how target relabeling filters candidates and modifies target labels.
- Trace failures through inventory access, relabeling, target presence, and scrape status.

## Summary

- Discovery determines which endpoints Prometheus considers for scraping.
- The inventory owner and fleet change rate help determine the discovery method.
- Target relabeling shapes or filters endpoints before scrape requests.
- Metric relabeling acts later on samples and does not avoid the scrape.
- Validate expected membership and health through separate checks.
