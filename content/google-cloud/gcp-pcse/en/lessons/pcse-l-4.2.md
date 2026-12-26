---
id: pcse-l-4.2
exam: gcp-pcse
exam_version: "English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)"
objective_ids: [pcse-4.2]
lang: en
title: "Configuring logging, monitoring, and detection"
summary: "Configure Cloud Audit Logs, VPC Flow Logs, Cloud NGFW logs, Packet Mirroring, Cloud IDS, Log Analytics, aggregated log sinks, secure log access, external SIEM exports, and Security Command Center."
origin: ai-draft
sources:
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["cloud audit logs"]
  - url: https://cloud.google.com/logging/docs/routing/overview
    title: "Route log entries (Google Cloud)"
    checked: 2026-12-08
    expect: ["sinks"]
  - url: https://cloud.google.com/logging/docs/log-analytics
    title: "Analyze logs using Logs Explorer and Observability Analytics (Google Cloud)"
    checked: 2026-12-08
    expect: ["logs explorer", "observability analytics"]
  - url: https://cloud.google.com/vpc/docs/using-flow-logs
    title: "Configure VPC Flow Logs (Google Cloud)"
    checked: 2026-12-08
    expect: ["vpc flow logs"]
  - url: https://cloud.google.com/vpc/docs/packet-mirroring
    title: "Packet Mirroring (Google Cloud)"
    checked: 2026-12-08
    expect: ["packet mirroring"]
  - url: https://cloud.google.com/intrusion-detection-system/docs/overview
    title: "Cloud IDS overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["cloud ids"]
  - url: https://cloud.google.com/security-command-center/docs/concepts-security-command-center-overview
    title: "Security Command Center overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["security command center"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An incident response team investigates suspicious outbound connections from a production GKE cluster, but hits four blind spots: Data Access audit logs were never enabled on Cloud Storage and BigQuery so the team cannot tell which objects were read, VPC Flow Logs and Cloud NGFW firewall logging are turned off on the production subnets, an attacker with project Editor access tried to delete logs in the application project, and the SOC's external SIEM (Splunk / Google SecOps) receives zero real-time Google Cloud telemetry. You must design a tamper-resistant logging, network telemetry, and threat detection architecture.
:::

## What you need to know

### Cloud Audit Logs and Data Access logs

**Cloud Audit Logs** records who did what, where, and when across Google Cloud:

- **Admin Activity**: Enabled by default, cannot be disabled, zero ingestion charge, retained for **400 days** in the `_Required` log bucket. Records API calls that create, modify, or configure resources or IAM policies.
- **System Event**: Enabled by default, cannot be disabled, zero charge, retained **400 days** in `_Required`. Records Google-initiated system actions (such as VM live migration).
- **Policy Denied**: Enabled by default (`_Default` bucket, 30 days), records when a Google Cloud service denies access due to a security policy (such as VPC Service Controls or IAM deny policy violations).
- **Data Access (`ADMIN_READ`, `DATA_READ`, `DATA_WRITE`)**: **Disabled by default** for most services (except BigQuery, which logs Data Access by default) because of high log volume and cost. Must be explicitly enabled on sensitive services (Cloud Storage, Cloud KMS, Secret Manager, IAM) when forensics or compliance require knowing who read or wrote data. Note: Data Access logs go to `_Default` (30-day default retention unless extended or routed).

### Network logging and deep packet inspection

Google Cloud offers four complementary network visibility layers:

- **VPC Flow Logs**: Enabled per subnet; samples L3/L4 flow metadata (5-tuple, bytes, packets, VM/GKE annotations, latency). Low overhead; ideal for detecting lateral movement, port scans, or unusual egress volumes. Configure sampling rate (`--logging-flow-sampling`) and aggregation interval (`--logging-aggregation-interval`) to balance visibility and log volume.
- **Cloud NGFW / Firewall Rules Logging**: Enabled per firewall rule or firewall policy rule; records each TCP/UDP connection allowed or denied by that specific rule (`--enable-logging`), optionally omitting metadata (`exclude-all`) to save cost. Ideal for proving firewall rule hits during audits.
- **Packet Mirroring**: Clones full network packets (payload + headers) from mirrored subnet instances or tags to an internal load balancer collector VM inside your VPC. Essential when deep packet capture (`pcap`) forensics or third-party NDR appliances are required.
- **Cloud Intrusion Detection System (Cloud IDS)**: Google-managed, Palo Alto Networks-powered intrusion detection service deployed as managed zonal endpoints using Packet Mirroring under the hood. Detects malware, spyware, command-and-control (C2), and exploit signatures inside VPC traffic and surfaces alerts directly in **Security Command Center**.

### Designing an effective logging strategy and aggregated sinks

To prevent project owners from disabling or deleting local logs and to centralize analysis:

- **Aggregated sinks at the Organization or Folder level**: Create an aggregated log sink with `--include-children` so every child project's logs route centrally to a dedicated **Security Logging project** (owned by security admins, where application teams have zero write/delete permissions).
- **Sink destinations**:
  - **Cloud Logging Bucket** (with **Log Analytics / Observability Analytics** upgraded on the bucket): Query massive log volumes using SQL directly in Cloud Logging without duplicating data, and apply **Bucket Lock** retention policies for WORM immutability.
  - **BigQuery**: Long-term SQL analytics and joins against threat intel tables.
  - **Cloud Storage**: Low-cost cold archival retention (years) with Object Lifecycle Management and Bucket Lock.
  - **Pub/Sub**: Real-time streaming to external **SIEM** platforms (Splunk, QRadar, Microsoft Sentinel, Google Security Operations) via Dataflow or native Pub/Sub connectors.
- **Secure access to logs**: Use **log views** on centralized Cloud Logging buckets to grant application teams read access only to their own project's logs (`_AllLogs` or filtered views) while security analysts see everything. Prevent anyone from deleting audit trails with Bucket Lock and IAM deny policies.

### Security Command Center (SCC) and incident response

**Security Command Center (SCC)** is Google Cloud's centralized Cloud Security Posture Management (CSPM) and threat detection platform:

- **Security Health Analytics (SHA)**: Built-in posture scanner finding misconfigurations (public buckets, open RDP/SSH, disabled OS Login, unrotated KMS keys, default service accounts).
- **Event Threat Detection (ETD)**: Analyzes Cloud Audit Logs and VPC Flow Logs in near real time to detect active threats such as crypto-mining, credential exfiltration, anomalous IAM grants, and malware C2 traffic.
- **Container Threat Detection (CTD)** and **VM Threat Detection (VMTD)**: Kernel/hypervisor-level runtime monitors detecting reverse shells, modified binaries, crypto-miners, and kernel rootkits in GKE and Compute Engine without installing guest agents.
- **Cloud Infrastructure Entitlement Management (CIEM)** and **Attack Path Simulation** (SCC Enterprise): Maps toxic combinations leading to high-value assets.
- **Automated remediation**: Route SCC findings via Pub/Sub notifications to Cloud Run functions or Security Operations SOAR playbooks (for example, automatically disabling a compromised service account key or attaching a quarantine firewall tag to an infected VM).

### Comparing Google Cloud network and audit telemetry

| Telemetry source | What it captures | Storage / Default retention | Best use case |
|---|---|---|---|
| Admin Activity Audit Logs | Control-plane creates, updates, IAM changes | `_Required` bucket (400 days) | Auditing configuration and IAM changes |
| Data Access Audit Logs | Reads/writes to data objects, secrets, KMS | `_Default` (30 days; off by default except BQ) | Forensics on who read PII or decrypted secrets |
| VPC Flow Logs | L3/L4 5-tuple flow samples per subnet | Cloud Logging / BigQuery | Detecting lateral movement, scans, egress spikes |
| Cloud NGFW Rule Logging | Connections matching a specific firewall rule | Cloud Logging | Auditing denied ingress or rule hit counts |
| Packet Mirroring / Cloud IDS | Full packet payloads / managed IDS signatures | Collector VM / Cloud IDS + SCC | Deep forensic `pcap` and C2/exploit signature alerts |

## How it works in practice

You deploy a centralized, tamper-resistant logging and threat detection architecture for the organization.

First, enable **Data Access audit logs** (`DATA_READ`, `DATA_WRITE`, `ADMIN_READ`) at the organization or production folder level for sensitive services (`storage.googleapis.com`, `secretmanager.googleapis.com`, `cloudkms.googleapis.com`) via IAM policy (`auditConfigs`).

Second, create an **aggregated organization sink** routing all audit, flow, and firewall logs into a locked **Log Analytics-enabled Cloud Logging bucket** inside the `sec-logging-01` project, plus a second aggregated sink streaming high-severity security logs to **Pub/Sub** for the external SIEM:

```bash
# Create a centralized Log Analytics bucket with 365-day retention in the security logging project
gcloud logging buckets create org-security-logs \
  --location=global \
  --retention-days=365 \
  --enable-analytics \
  --project=sec-logging-01

# Lock the bucket retention policy so even admins cannot shorten retention or delete logs
gcloud logging buckets update org-security-logs \
  --location=global \
  --locked \
  --project=sec-logging-01

# Create an aggregated sink at the organization level capturing all child projects
gcloud logging sinks create org-central-security-sink \
  logging.googleapis.com/projects/sec-logging-01/locations/global/buckets/org-security-logs \
  --organization=123456789012 \
  --include-children

# Create a Pub/Sub topic and aggregated sink to stream security alerts to the external SIEM
gcloud pubsub topics create siem-security-events --project=sec-logging-01

gcloud logging sinks create org-siem-stream-sink \
  pubsub.googleapis.com/projects/sec-logging-01/topics/siem-security-events \
  --organization=123456789012 \
  --include-children \
  --log-filter='logName:"cloudaudit.googleapis.com" OR logName:"vpc_flows" OR logName:"ids.googleapis.com"'
```

Remember to grant the sink's `writerIdentity` service account `roles/logging.bucketWriter` on `sec-logging-01` (or `roles/pubsub.publisher` on the Pub/Sub topic) after creating each sink.

Third, turn on **VPC Flow Logs** on the production GKE subnet and enable logging on critical firewall rules:

```bash
# Enable VPC Flow Logs on the production GKE subnet with 50% sampling and 1-minute aggregation
gcloud compute networks subnets update prod-gke-subnet \
  --region=us-central1 \
  --enable-flow-logs \
  --logging-aggregation-interval=interval-1-min \
  --logging-flow-sampling=0.5 \
  --logging-metadata=include-all \
  --project=net-host-01
```

Fourth, deploy **Cloud IDS** in the VPC (`gcloud ids endpoints create`) with a Packet Mirroring policy for critical production subnets, and configure **Security Command Center** Pub/Sub notifications so Event Threat Detection (`ETD`) alerts trigger automated containment (isolating compromised VMs or revoking tokens) within seconds.

```oca-lab
{
  "id": "pcse-4-2-central-telemetry-review",
  "type": "branch",
  "title": "Restore incident evidence coverage",
  "prompt": "Use the incident evidence to choose a central logging fix and a suitable network visibility layer.",
  "start": "audit",
  "nodes": {
    "audit": {
      "prompt": "Investigators cannot establish who read a Cloud Storage object. Admin Activity logs exist, but Data Access logging was not enabled. What should the logging owner do?",
      "choices": [
        {
          "label": "Enable the required Cloud Storage Data Access audit log categories, route them through an aggregated sink to the security project, and verify the sink writer permission.",
          "next": "network",
          "verdict": "best",
          "outcome": "Object access evidence can reach a protected central destination",
          "explain": "Admin Activity records control-plane changes, not the missing object-read event. Data Access configuration and a functioning central route address both evidence generation and delivery."
        },
        {
          "label": "Increase the retention on the existing Admin Activity bucket and search it again for the object read.",
          "verdict": "avoid",
          "outcome": "The absent event category remains absent",
          "explain": "Longer retention preserves records that exist. It does not create Data Access events that were never enabled for the service."
        }
      ]
    },
    "network": {
      "prompt": "The incident timeline needs sampled connection endpoints and byte counts first. No payload evidence is requested. Which visibility layer fits that stated need?",
      "choices": [
        {
          "label": "Deploy Packet Mirroring immediately because every network investigation requires full packet capture.",
          "verdict": "avoid",
          "outcome": "The selected collection is broader than the evidence request",
          "explain": "The stated question concerns flow metadata. Packet Mirroring duplicates packets to a collector and adds operational and capacity requirements without being necessary for this initial evidence need."
        },
        {
          "label": "Enable and tune VPC Flow Logs on the affected subnet, then correlate records with application logs and the incident time window.",
          "verdict": "best",
          "outcome": "The team gets connection metadata suited to timeline analysis",
          "explain": "Flow Logs provide sampled network metadata such as endpoints, ports, and volume. Correlation with application records adds context while keeping the collection aligned to the question."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud logging and network visibility exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google."
}
```

:::warning Common pitfalls
- **Forgetting to grant the log sink's `writerIdentity` permission on the destination.** Creating a sink returns a unique `writerIdentity` service account; until you grant it `roles/pubsub.publisher`, `roles/bigquery.dataEditor`, or `roles/logging.bucketWriter` on the destination, exported logs silently drop.
- **Creating a project-level sink instead of an organization aggregated sink (`--include-children`).** Project-level sinks miss newly created projects and can be modified by project owners. Always use organization or folder aggregated sinks for security telemetry.
- **Assuming Data Access audit logs are on by default for Cloud Storage or Secret Manager.** Except for BigQuery, Data Access audit logs (`DATA_READ`, `DATA_WRITE`) are off by default and must be explicitly enabled in `auditConfigs`.
- **Enabling Packet Mirroring instead of VPC Flow Logs for basic traffic volume checks.** Packet Mirroring duplicates full packet payloads across the network, incurring bandwidth and collector VM costs. Use **VPC Flow Logs** for connection metadata and reserve Packet Mirroring / **Cloud IDS** for deep payload inspection and signature IDS.
- **Locking a Cloud Logging bucket before verifying the retention days.** Once `--locked` is set on a Cloud Logging bucket, you cannot shorten retention or delete the bucket until every log ages out. Double-check compliance retention requirements first.
:::

:::predict The SOC sees an outbound connection from a production subnet in VPC Flow Logs, but the record contains no application payload. The incident lead requests proof of the exact HTTP request body. Does increasing flow sampling provide that evidence?
No. Flow Logs describe sampled connection metadata and can improve confidence about endpoints, ports, bytes, and timing, but they do not capture request payloads. First preserve the flow record and correlate it with application and proxy logs. If a future investigation requires packet-level evidence, assess Packet Mirroring or Cloud IDS coverage for the relevant subnet and deploy it under an approved change with a suitable collector or managed detection path.
:::

:::exam-lens Exam focus
- Know **Cloud Audit Logs** defaults: **Admin Activity** and **System Event** are always on (400 days in `_Required`, free), **Policy Denied** is on by default (`_Default`), and **Data Access** logs are **off by default** (except BigQuery) and incur storage costs.
- Choose **aggregated sinks (`--include-children`)** routing to a separate **security project** with **Bucket Lock** for tamper-proof centralized retention, **Log Analytics** for SQL queries in Cloud Logging, and **Pub/Sub** for real-time streaming to external SIEMs.
- Distinguish **VPC Flow Logs** (L3/L4 metadata), **Cloud NGFW Firewall Rules Logging** (rule hit audit), **Packet Mirroring** (full L3-L7 payload clone to collector), and **Cloud IDS** (managed signature-based threat detection).
- Know **Security Command Center** capabilities: **Security Health Analytics** (misconfigurations), **Event Threat Detection** (log-based runtime threats), **Container/VM Threat Detection** (agentless runtime kernel/hypervisor detection), and automated remediation via Pub/Sub.
:::

## Summary

- Enable Data Access audit logs explicitly on sensitive services like Cloud Storage, Cloud KMS, and Secret Manager so data reads and writes appear in forensic trails.
- Route logs centrally from the Organization or Folder using aggregated sinks (`--include-children`) into locked Cloud Logging buckets (with Log Analytics / Observability Analytics), BigQuery, Cloud Storage, or Pub/Sub for external SIEMs.
- Layer network visibility with VPC Flow Logs, Firewall Rules Logging, Packet Mirroring, and managed Cloud IDS.
- Use Security Command Center (SHA, ETD, CTD, VMTD) with automated Pub/Sub notifications to detect and respond to cloud threats rapidly.
