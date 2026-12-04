---
id: ace-l-3.4
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.4]
lang: en
title: "Cloud Monitoring: metrics, dashboards and the Ops Agent"
summary: "Collect metrics from Google Cloud and VMs, use metrics scopes, build dashboards and understand what the Ops Agent adds."
origin: ai-draft
sources:
  - url: https://cloud.google.com/monitoring/agent/ops-agent
    title: "Ops Agent overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["ops agent"]
  - url: https://cloud.google.com/monitoring/alerts
    title: "Alerting overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["alerting polic"]
  - url: https://cloud.google.com/monitoring/uptime-checks
    title: "Uptime checks (Google Cloud)"
    checked: 2026-11-23
    expect: ["uptime check"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The operations lead cannot answer whether the shop was slow on Friday. CPU graphs exist in the console, but nobody sees memory or disk use on the VMs, the application's request counts are missing and each team's dashboards live in a different project. You set up a monitoring structure that shows all projects in one place and collects the missing data.

## What you need to know

### What Cloud Monitoring collects

**Cloud Monitoring** collects **metrics** (numeric time series) from Google Cloud services automatically, with no setup. Compute Engine reports CPU utilization, disk throughput and network bytes. Cloud Run reports request count and latency. Cloud SQL reports connections and storage. Metrics have a **type** (such as `compute.googleapis.com/instance/cpu/utilization`), labels and a monitored resource. Many system metrics are free, and custom and some external metrics are billed by volume.

Metrics visible from the hypervisor have a limit: Compute Engine cannot see **memory** or **disk space** inside the guest OS. For those you install the **Ops Agent**.

### Ops Agent

The **Ops Agent** is Google's agent for Compute Engine VMs. It combines a logging agent (based on Fluent Bit) and a metrics agent (OpenTelemetry). It collects guest metrics such as memory, disk usage and processes, plus system logs and logs from third-party applications such as Nginx, MySQL and PostgreSQL through configurable receivers. It replaces the older Monitoring and Logging agents. The VM's service account needs the Logs Writer and Monitoring Metric Writer roles.

### Metrics scopes

A **metrics scope** defines which projects a monitoring project can see. A **scoping project** hosts the dashboards and alert policies, and other projects are added as **monitored projects**. This gives one pane of glass across many projects, while data stays in each monitored project. Use a dedicated project as the scoping project for each environment (for example `monitoring-prod`).

### Dashboards and Metrics Explorer

A **dashboard** holds charts of metrics. **Metrics Explorer** is the ad hoc tool for building a chart with filters, grouping and aggregation. Metrics can be queried with the console builder, **PromQL**, or the older Monitoring Query Language. You choose an **aligner** (how points within an interval combine, such as mean or rate) and a **reducer** (how series combine, such as sum by zone). Google provides predefined dashboards for services, and you can export a dashboard as JSON to keep it in version control.

### Custom and application metrics

You can emit application metrics through the Cloud Monitoring API, through OpenTelemetry, or by exposing Prometheus metrics that **Managed Service for Prometheus** collects. **Log-based metrics** count log entries that match a filter, which is useful when a signal exists only in logs, such as a particular error message.

### Uptime checks

An **uptime check** probes a public URL, TCP port or Cloud resource from locations around the world on an interval, and records success, latency and certificate expiry. Alert policies can fire on failed checks.

## How it works in practice

Install the Ops Agent on a VM and confirm it runs:

```bash
curl -sSO https://dl.google.com/cloudagents/add-google-cloud-ops-agent-repo.sh
sudo bash add-google-cloud-ops-agent-repo.sh --also-install
sudo systemctl status "google-cloud-ops-agent*"
```

For fleets, use the policy that installs and maintains agents automatically across VMs with a label:

```bash
gcloud compute instances ops-agents policies create ops-agents-prod \
  --agent-rules="type=ops-agent,version=current-major,package-state=installed,enable-autoupgrade=true" \
  --os-types=short-name=debian,version=12 \
  --group-labels=env=prod \
  --zones=europe-west4-a,europe-west4-b
```

Collect logs and metrics from an Nginx server by extending the agent configuration in `/etc/google-cloud-ops-agent/config.yaml`:

```yaml
logging:
  receivers:
    nginx_access:
      type: nginx_access
  service:
    pipelines:
      nginx:
        receivers: [nginx_access]
metrics:
  receivers:
    nginx:
      type: nginx
      stub_status_url: http://localhost/status
  service:
    pipelines:
      nginx:
        receivers: [nginx]
```

Restart with `sudo systemctl restart google-cloud-ops-agent`. Add the production projects to the central scoping project using the console (Monitoring, Settings, Metrics Scope) or the API. Then create a dashboard from a JSON file:

```bash
gcloud monitoring dashboards create --config-from-file=shop-dashboard.json
gcloud monitoring dashboards list --format="table(displayName,name)"
```

Read a metric from the command line with the Monitoring API through `curl` for a quick check, or with a PromQL query in Metrics Explorer, such as a rate of requests grouped by revision:

```
sum by (revision_name) (rate(run_googleapis_com:request_count[5m]))
```

Create a log-based metric for failed payments, so a number exists for dashboards and alerts:

```bash
gcloud logging metrics create payment_failures \
  --description="Payment failures from checkout" \
  --log-filter='resource.type="cloud_run_revision" AND jsonPayload.event="payment_failed"'
```

### What the agent adds

| Question | Needs Ops Agent? |
|---|---|
| CPU utilization of a VM | No, hypervisor metric |
| Memory used inside the VM | Yes |
| Disk space used | Yes |
| Nginx request rate | Yes, with a receiver |
| Cloud Run request count | No, built in |
| Application error counter | Custom or log-based metric |

### Metrics, logs and alerts as one system

The three tools answer different questions. Metrics are cheap numbers over time, good for graphs and alerts. Logs are detailed events, good for finding why. Traces connect events across services. A strong operations setup uses metrics to detect a problem, logs to explain it, and traces to locate it. When the checkout latency alert fires, the dashboard shows which revision and region are slow, the logs show the error text, and a trace shows that the slow step is a database call.

Retention differs too. Metrics are kept for 24 months at various resolutions, with finer resolution for recent data. If you must hold performance history for years or join metrics with business data, export them or use Managed Service for Prometheus with long-term storage, and send key aggregates to BigQuery. Keep dashboards in code with JSON files in a repository and apply them with `gcloud monitoring dashboards create`, so that a project rebuilt from Terraform gets its charts back.

## Common pitfalls

- **Expecting memory graphs without the agent.** They do not exist until it is installed.
- **Agent without permission.** The VM service account needs writer roles, or data does not arrive.
- **Dashboards in each team's project.** Use a central scoping project.
- **Alerting on averages only.** They hide tail latency. Use percentiles.
- **Custom metrics with unbounded labels.** User IDs as labels explode cost.
- **Forgetting the retention limits of metrics.** Long-term analysis may need export to BigQuery.

## Exam focus

- Know what is collected automatically and what needs the Ops Agent.
- Use a metrics scope to monitor several projects together.
- Build charts with filters, aligners and reducers.
- Choose log-based metrics for signals only found in logs.
- Use uptime checks for external availability.

## Summary

- Google services report metrics automatically; guest memory and disk need the Ops Agent.
- A scoping project aggregates monitored projects into one view.
- Dashboards use filtered, aggregated time series and can be stored as JSON.
- Log-based and custom metrics fill gaps.
- Uptime checks measure what users experience from outside.
- Give agents the right service account roles.
