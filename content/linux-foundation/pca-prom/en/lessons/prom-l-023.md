---
id: prom-l-023
exam: pca-prom
objective_ids:
- pca-prom-instrumentation-exporters
lang: en
title: Exporting metrics from systems you cannot instrument
summary: Select, validate, and operate an exporter when a third-party system cannot expose Prometheus metrics directly.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/instrumenting/exporters/
  title: Exporters and integrations (Prometheus)
  checked: '2026-12-13'
  expect:
  - exporting existing metrics from third-party systems as Prometheus metrics
  - others are externally contributed and maintained
- url: https://prometheus.io/docs/instrumenting/writing_exporters/
  title: Writing exporters (Prometheus)
  checked: '2026-12-13'
  expect:
  - the ability to filter out certain metrics
  - YAML is the standard Prometheus configuration format
- url: https://prometheus.io/docs/instrumenting/exposition_formats/
  title: Exposition formats (Prometheus)
  checked: '2026-12-13'
  expect:
  - all processes that expose metrics to Prometheus must use a text format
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
A regional hospital group runs a legacy database appliance that cannot load a Prometheus client library. During the monthly patch window, the database team reports slow queries, but the monitoring team sees only host CPU and disk use. The change ticket asks for database health metrics without modifying the vendor-managed appliance.
:::

## What you need to know

### The exporter boundary

An exporter is a process or integration that translates metrics from another system into a format Prometheus can scrape. It is useful when direct instrumentation is infeasible, such as a closed appliance, a network device, or operating-system statistics. Prometheus still initiates a scrape against an HTTP endpoint. The exporter is therefore an adapter in the collection path, not a replacement for the Prometheus server or a remote storage system.

The exporter may query the monitored system through its API, read local files, or use a protocol such as SNMP. It exposes the resulting measurements as Prometheus metrics. These are separate connections with separate failure modes: Prometheus might reach the exporter while the exporter cannot authenticate to the database. A target marked up only confirms a successful scrape of the exporter endpoint. It does not automatically prove that every upstream query returned fresh or complete data. The exporter’s own health and collection metrics help distinguish transport health from source-system health.

Choose an exporter that matches the exact product and deployment version. Prometheus maintains a catalog that labels some projects as official; other exporters are externally maintained. A listing is not a blanket security, maintenance, or quality certification. Review the project’s release history, supported source versions, issue response, permissions, network behavior, and configuration before installing it. A small exporter with a narrow read-only database role is usually easier to review than a broad collector that requests administrative access.

### Scrape versus source polling

The scrape interval controls how often Prometheus requests the exporter endpoint. The exporter may separately poll the source system on each scrape, cache results, or update them on a schedule. Those designs affect freshness and load. If every Prometheus replica scrapes an exporter every few seconds and each scrape triggers expensive appliance queries, monitoring itself can burden production. Confirm the exporter’s collection behavior and use its documented filtering or caching controls where available.

A useful metric set starts with operational questions: is the source reachable, are connections available, are requests failing, and is work accumulating? Avoid enabling every metric by default when some require expensive queries or carry unbounded detail. Exporter documentation may provide allowlists, metric filters, or optional collectors. Test candidate metrics in a staging environment and measure both source query cost and time series growth before broad rollout.

### Integrations and trust

The Prometheus exporter catalog contains projects for databases, hardware, messaging, storage, and other systems. Some exporters are maintained in the Prometheus organization; many are community projects. The choice should follow operational fit, not the label alone. Check whether the project supports your source version and whether its issue tracker shows active maintenance. Pin a reviewed release, record its image or package provenance, and define an update process. Treat exporter credentials like application credentials and limit them to read-only access wherever possible.

An exporter adds a network-facing service. Restrict its listener to the Prometheus network, secure credentials to the upstream system, and avoid exposing diagnostic endpoints publicly. Where supported, configure TLS and authentication on the scrape connection. Do not copy secrets into labels or metric values, since these can be retained and queried broadly. Keep the exporter process patched and monitor its own restarts, scrape duration, and collection errors.

### Label and metric contract

An exporter should present stable names and types. A dashboard or alert rule depends on that contract. A new exporter version may rename metrics, change labels, or add expensive collectors, so treat upgrades like schema changes. Compare a sample exposition before and after an upgrade and validate affected PromQL rules. Use a controlled rollout: test one target, inspect the metrics, then expand to the fleet.

## How it works in practice

For the appliance ticket, first confirm the supported database version and identify a maintained exporter. Ask the database owner for a dedicated read-only account, restrict that account to the required status views, and store its credential in the deployment’s secret mechanism. Deploy one exporter instance beside a non-production appliance. Permit inbound scrape traffic only from Prometheus and outbound database traffic only to the appliance address and port approved by the database team.

Add a narrowly scoped scrape job. The exact exporter address and labels depend on the deployment, but the Prometheus configuration shape is:

```yaml
scrape_configs:
  - job_name: legacy_db_exporter
    static_configs:
      - targets: ['db-exporter.ops.example:port']
        labels:
          environment: staging
```

Replace the example hostname and port with values from the chosen exporter’s official documentation and your local network plan. Do not assume a universal exporter port. Validate configuration with the installed Prometheus tooling before reload. In the Targets view, check whether Prometheus can scrape the exporter. Then query a metric listed by that exporter and compare its value with the database’s own administrative view. A green scrape alone is insufficient if the exporter reports stale collection data.

Inspect the HTTP response directly from an authorized host. Prometheus text exposition is human-readable and line-oriented. Check that the exporter returns valid samples, appropriate types, and useful help text. The exposition format specifies that the final line ends with a line feed. Use a parser or `promtool` validation in the exporter’s test process rather than relying only on a browser view. Check for duplicate or unstable labels and confirm that the collection duration fits within the scrape timeout.

After validation, review time series count and query cost. If the exporter exposes per-query text or user identifiers, disable those metrics or map them to bounded categories. Run a dashboard panel for connection saturation and failed operations, then compare it with the source system during a controlled test. Document which measurements are collected, how old cached values may be, and who owns exporter upgrades.

| Collection choice | Fits when | Main review concern |
|---|---|---|
| Direct client library | You own the application code | Instrumentation changes belong to the application release |
| Exporter | The system already exists and is not practical to instrument | Adapter quality, upstream credentials, and translation semantics |
| Host agent metrics | The question concerns the host operating system | Host health does not establish application health |
| Vendor dashboard only | Metrics cannot be safely or reliably exported | Data remains outside Prometheus queries and alerts |

## Worked incident: evidence before action

During a patch window, database collection time becomes stale and the exporter logs authentication failures after a credential rotation. Prometheus still shows the target as up. Host CPU is 38 percent, disk latency is stable, and the database status page responds. One explanation is database overload; another is a broken exporter credential; a third is network failure. Target up proves the scrape endpoint responded, not that it collected fresh source data. The timestamp and logs support an authentication problem, while host metrics do not establish database health. The safe action is to restore the exporter service account through the approved secret process and verify fresh collection time and expected metric families. The team does not install software on the vendor-managed appliance or grant broad administrator access. It monitors scrape availability separately from data freshness and keeps dimensions bounded. Only after freshness is confirmed should the queue metric guide an incident decision.

:::predict The Prometheus target is up, exporter logs show authentication failures after a credential rotation, and the exposed database collection timestamp is stale. Host CPU is 38 percent with stable disk latency. Does target up status establish that the database metrics are fresh?
No. Prometheus can scrape the exporter while the exporter cannot authenticate to the database. Verify its configured credential reference after the rotation and confirm that the collection timestamp advances on the next successful read.
:::

:::warning Common pitfalls
- **Treating a listed exporter as approved.** Check maintenance, supported versions, source code, and permissions before deployment.
- **Using a privileged source account.** Create a dedicated read-only identity and grant only the views needed for selected metrics.
- **Assuming `up` means the appliance is healthy.** It only shows whether Prometheus scraped the exporter successfully. Inspect source collection status too.
- **Scraping too frequently without checking query cost.** Confirm whether each scrape triggers upstream work, and reduce or cache expensive collectors.
- **Enabling every metric.** Select measurements that support operational questions and remove high-cardinality or costly collectors.
- **Upgrading without checking metric changes.** Compare exposition and run dependent rules against the new release before fleet rollout.
:::

:::exam-lens Exam focus
- Recognize when an exporter is appropriate because direct instrumentation is not feasible.
- Distinguish the exporter scrape endpoint from the monitored system’s own interface.
- Evaluate exporter provenance, support, configuration, and upstream permissions.
- Explain why scrape success alone may not prove source-system health.
- Identify metric filtering and staged validation as controls for cost and reliability.
:::

## Summary

- Exporters adapt existing systems to Prometheus scraping when direct instrumentation is impractical.
- The exporter and its upstream system have separate availability and freshness concerns.
- A catalog entry does not replace maintenance, security, and compatibility review.
- Use narrow credentials, network restrictions, and only the metrics needed for operations.
- Inspect exposition and dependent queries before upgrading an exporter across the fleet.
