---
id: ccna-l-5.3
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-5.3]
lang: en
title: "Network management approaches: device-based, cloud-based, controller-based, automation and infrastructure as code"
summary: "How networks are managed, from box-by-box CLI to cloud dashboards, controllers, automation and declarative infrastructure as code, with northbound and southbound APIs, NETCONF, RESTCONF and YANG."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc6241
    title: "RFC 6241, Network Configuration Protocol (NETCONF) (IETF)"
    checked: 2026-11-25
    expect: ["NETCONF"]
  - url: https://www.rfc-editor.org/rfc/rfc8040
    title: "RFC 8040, RESTCONF Protocol (IETF)"
    checked: 2026-11-25
    expect: ["RESTCONF"]
  - url: https://www.rfc-editor.org/rfc/rfc8199
    title: "RFC 8199, YANG Module Classification (IETF)"
    checked: 2026-11-25
    expect: ["YANG"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Architecture Review: Scaling VLAN Rollouts Across 300 Retail Stores Without Manual CLI Drift
Rolling out a new payment VLAN across 300 stores (1,800 devices) by SSHing into each box took two weeks, missed two stores, and suffered a manual typo that took a store offline. The IT director needs an objective comparison of **device-based CLI**, **cloud-based dashboards**, **on-premises controllers**, **automation scripts**, and **declarative Infrastructure as Code (IaC)** using model-driven **NETCONF/RESTCONF/YANG** APIs.
:::

## Comparing the five network management models

| Management Approach | Mechanism & Example | Primary Strengths | Primary Trade-offs |
|---|---|---|---|
| **Device-based** | Individual SSH CLI or local Web UI per box | Zero extra infrastructure; full low-level debug access | Slow at scale; high human error & **configuration drift** |
| **Cloud-based** | Vendor cloud dashboard (e.g., Cisco Meraki) | Rapid zero-touch provisioning (ZTP), global single pane | Depends on Internet/cloud reachability & subscriptions; less granular CLI knobs |
| **Controller-based** | On-premises / private SDN controller (e.g., Cisco Catalyst Center) | Central intent-based policy, assurance, analytics, inventory | Critical infrastructure to operate, patch, and secure |
| **Automation-based** | Playbooks/scripts (Ansible, Python) pushing via SSH/APIs | Fast, repeatable, eliminates repetitive typing errors | Requires automation skills, testing, and version discipline |
| **Infrastructure as Code (IaC)** | Version-controlled Git desired-state files applied via CI/CD pipeline | Peer pull-request review, audit history, automated drift detection, clean Git revert | Unreviewed pipeline bug can propagate to 300 stores instantly |

## Controller APIs and model-driven programmability (NETCONF, RESTCONF, YANG)

```oca-walkthrough
{
  "id": "ccna-l-5-3-controller-flow",
  "mode": "flow",
  "title": "Controller Architecture: Northbound REST APIs, Southbound NETCONF/RESTCONF, and YANG",
  "caption": "How Git IaC pipelines and apps push declarative intent into a controller over Northbound HTTPS APIs, and how the controller configures IOS XE devices over Southbound YANG-modeled protocols.",
  "trademark": "Original OpenCert Academy instructional diagram based on IETF RFC 6241 (NETCONF), RFC 8040 (RESTCONF), and RFC 8199 (YANG). Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "nodes": [
    { "id": "iac", "label": "Git IaC / Apps", "sub": "Declarative YAML + PR Review" },
    { "id": "nbi", "label": "Northbound API", "sub": "REST / JSON over HTTPS" },
    { "id": "ctrl", "label": "SDN Controller", "sub": "Policy, Inventory & Assurance" },
    { "id": "sbi", "label": "Southbound API", "sub": "NETCONF (SSH) / RESTCONF (HTTPS)" },
    { "id": "dev", "label": "IOS XE Fleet", "sub": "YANG-Modeled Structured Config" }
  ],
  "edges": [
    { "from": "iac", "to": "nbi" },
    { "from": "nbi", "to": "ctrl" },
    { "from": "ctrl", "to": "sbi" },
    { "from": "sbi", "to": "dev" }
  ],
  "steps": [
    {
      "active": ["iac", "nbi"],
      "label": "Step 1: Apps & IaC pipelines talk to the controller via Northbound APIs",
      "note": "After peer pull-request review in Git, the CI/CD pipeline posts declarative intent (e.g., 'Payment VLAN 40 present in all 300 stores') to the controller's Northbound REST/HTTPS API."
    },
    {
      "active": ["ctrl"],
      "label": "Step 2: Controller translates intent and checks configuration drift",
      "note": "The controller compares desired state against live inventory, detecting any store switches where manual edits caused configuration drift."
    },
    {
      "active": ["ctrl", "sbi"],
      "label": "Step 3: Controller pushes structured data over Southbound protocols",
      "note": "Southbound APIs face the network devices: NETCONF (RFC 6241, SSH TCP 830, XML) or RESTCONF (RFC 8040, HTTPS TCP 443, JSON or XML) replace brittle CLI screen-scraping."
    },
    {
      "active": ["dev"],
      "label": "Step 4: IOS XE validates against YANG models and applies idempotently",
      "note": "YANG (RFC 8199) defines the exact structured schema for interfaces, VLANs, and routes. Running the same declarative push twice changes nothing once desired state is already met."
    }
  ]
}
```

### Model-driven protocol summary (high-frequency exam table)

| Standard | RFC | Role | Transport & Port | Data Encoding |
|---|---|---|---|---|
| **YANG** | RFC 8199 | **Data modeling language** (schema defining valid config/state fields) | n/a (schema) | Modeled into XML or JSON |
| **NETCONF** | RFC 6241 | Programmatic config protocol (`get-config`, `edit-config`, candidate datastore) | **SSH (TCP 830)** | **XML** |
| **RESTCONF** | RFC 8040 | RESTful HTTP interface (`GET`, `POST`, `PUT`, `PATCH`, `DELETE`) | **HTTPS (TCP 443)** | **JSON or XML** |

### Imperative vs Declarative & Idempotency

- **Imperative**: specifies *step-by-step commands* ("enter vlan 40, name PAY, enter Gi1/0/48, add 40"). If a step is interrupted mid-script, the device may end in a half-configured state.
- **Declarative**: specifies *desired end state* ("VLAN 40 named PAY exists and is allowed on uplink"); the controller or IaC tool computes the exact configuration delta against live state.
- **Idempotent**: applying the exact same playbook or IaC manifest twice produces the exact same end state without duplicating lines or failing on "already exists" errors.

### Datastores, RESTCONF HTTP verbs, and YANG model types

Exam questions often test how **NETCONF**, **RESTCONF**, and **YANG** separate configuration state from operational telemetry:
- **NETCONF datastores (`running`, `candidate`, `startup`)**: NETCONF lets an automation tool `<lock>` the `candidate` datastore, send multiple `<edit-config>` RPCs over SSH TCP 830, validate the complete transaction, and run `<commit>` atomically (or `<discard-changes>` on error), avoiding partial outages across multi-line WAN changes.
- **RESTCONF HTTP methods and status codes**: **`GET`** reads configuration or operational state (`200 OK`), **`POST`** creates a new resource (`201 Created`), **`PUT`** creates or replaces an entire resource (`200`/`201`/`204`), **`PATCH`** partially updates specified fields (`204 No Content`), and **`DELETE`** removes a resource (`204 No Content`). Errors return standard `400 Bad Request`, `401/403` auth failures, or `404 Not Found`.
- **YANG `config true` vs `config false` and model origins**: YANG schemas tag writable fields (`ip address`, `vlan` name) as **`config true`** and read-only operational counters (interface RX/TX packets, OSPF neighbor state) as **`config false`**. Models come in vendor-neutral standards (**IETF** like `ietf-interfaces`, **OpenConfig** like `openconfig-interfaces`) and vendor-native models (**Cisco IOS XE native** `Cisco-IOS-XE-native` covering platform-specific features).

### Enabling and verifying NETCONF & RESTCONF on Cisco IOS XE

```text
Router(config)# netconf-yang
Router(config)# restconf
Router(config)# ip http secure-server
```

Verify that IOS XE's YANG management daemons (`nesd`, `syncfd`, `restconfd`) are running and inspect active client sessions via **`show platform software yang-management process`** and **`show netconf-yang sessions`**. During change windows under IaC or controller management, never leave ad-hoc manual SSH edits on a switch without updating Git or controller templates; otherwise, **configuration drift** triggers and the next scheduled pipeline run automatically overwrites your emergency fix.

Example RESTCONF structured `GET` request (no fragile CLI text parsing required):

```text
GET https://10.10.1.1/restconf/data/ietf-interfaces:interfaces/interface=GigabitEthernet1
Accept: application/yang-data+json
```

### Exam-option differentiation: management architectures and APIs

- **Zero-touch provisioning (ZTP) via vendor-hosted multi-site SaaS dashboard**: **Cloud-based management** (e.g., Meraki).
- **On-premises SDN intent policy, Plug and Play (PnP), and network assurance**: **Controller-based management** (e.g., Catalyst Center).
- **Git repository + pull-request peer review + CI/CD applying desired state automatically**: **Infrastructure as Code (IaC)**.
- **App-to-controller REST/JSON vs Controller-to-switch YANG config push**: **Northbound API** (app <-> controller) vs **Southbound API** (**NETCONF** `TCP 830` SSH/XML or **RESTCONF** `TCP 443` HTTPS/JSON|XML).

## Structured data formats (JSON, YAML, XML) and model-driven telemetry

Every Northbound, Southbound, and IaC workflow relies on structured data encodings rather than unstructured CLI screen-scraping:

| Data Format | Syntax & Visual Markers | Comments Supported? | Typical CCNA v2.0 Role |
|---|---|---|---|
| **JSON** | Curly braces `{}` for objects, square brackets `[]` for arrays, double-quoted `"key": "value"` pairs | **No** (strict RFC 8259 forbids comments) | Northbound REST APIs, **RESTCONF** payloads, Ansible/Python `ios_facts` output |
| **YAML** | **Indentation** (spaces, never tabs!), `key: value`, `- item` lists | **Yes** (`# comment`) | **Ansible playbooks**, GitOps IaC manifests, human-authored intent files |
| **XML** | Opening/closing angle-bracket tags `<interface><name>Gi1</name></interface>` | **Yes** (`<!-- comment -->`) | **NETCONF** (`RFC 6241`) RPC envelopes and `<edit-config>` payloads |

Controller-based platforms such as Cisco Catalyst Center also replace periodic 5-minute SNMP polling with **model-driven streaming telemetry** (switches push YANG-modeled metrics continuously over gRPC/RESTCONF subscriptions when thresholds cross) and **Software Image Management (SWIM)**, which stages golden IOS XE releases, validates MD5/SHA hashes, checks flash space, and flags switches with non-compliant images or configuration drift across all 300 stores from one screen. When an unscheduled outage requires an emergency manual SSH edit during business hours, record the exception in the incident ticket and immediately backport that change into the Git IaC repository via pull request; otherwise, the next automated CI/CD run will treat the emergency fix as drift and revert it silently.

1. A ticketing application queries Cisco Catalyst Center for switch health scores over HTTPS JSON.
2. Catalyst Center pushes a validated XML interface configuration over SSH directly to a Catalyst 9300 switch.

:::predict Distinguish before checking: which API direction and protocol pair match each need?
Requirement 1 uses a **Northbound API** (app <-> controller, REST/HTTPS/JSON). Requirement 2 uses a **Southbound API** (controller <-> device) running **NETCONF** over SSH (XML, structured by a YANG model).
:::

:::warning Common network management & programmability pitfalls
- **Reversing Northbound and Southbound APIs**: **Northbound** points *upward* to applications, dashboards, and IaC pipelines; **Southbound** points *downward* to routers, switches, and APs.
- **Swapping NETCONF and RESTCONF transports/encodings**: **NETCONF** uses **SSH + XML**; **RESTCONF** uses **HTTPS + JSON or XML**.
- **Confusing YANG with a transport protocol**: YANG is strictly the **data modeling language** (schema), carried over NETCONF or RESTCONF.
- **Equating IaC with ad-hoc Python scripts**: true IaC stores declarative desired state in **Git version control** with peer pull-request review, automated validation, and clean rollback.
- **Skipping code review in an automated pipeline**: automation amplifies mistakes just as fast as fixes across 300 stores.
:::

:::exam-lens CCNA 200-301 v2.0 objective 5.3 management & programmability checklist
- Compare device-based, cloud-based, controller-based, automation-based, and IaC approaches (including configuration drift and zero-touch provisioning).
- Distinguish Northbound vs Southbound controller APIs, **Imperative vs Declarative** models, and **Idempotency**.
- Contrast **NETCONF** (SSH, XML, `netconf-yang`), **RESTCONF** (HTTPS, JSON/XML, HTTP verbs, `restconf` + `ip http secure-server`), and **YANG** data models.
:::
