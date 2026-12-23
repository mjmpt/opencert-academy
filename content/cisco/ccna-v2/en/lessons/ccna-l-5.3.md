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

- **Imperative**: specifies *step-by-step commands* ("enter vlan 40, name PAY, enter Gi1/0/48, add 40").
- **Declarative**: specifies *desired end state* ("VLAN 40 named PAY exists and is allowed on uplink"); the tool calculates the exact delta.
- **Idempotent**: applying the exact same playbook or IaC manifest twice produces the exact same end state without duplicating lines or failing.

### Enabling NETCONF & RESTCONF on Cisco IOS XE

```text
Router(config)# netconf-yang
Router(config)# restconf
Router(config)# ip http secure-server
```

Example RESTCONF structured `GET` request (no fragile CLI text parsing required):

```text
GET https://10.10.1.1/restconf/data/ietf-interfaces:interfaces/interface=GigabitEthernet1
Accept: application/yang-data+json
```

:::predict Distinguish before checking: which API direction and protocol pair match each need?
1. A ticketing application queries Cisco Catalyst Center for switch health scores over HTTPS JSON.
2. Catalyst Center pushes a validated XML interface configuration over SSH directly to a Catalyst 9300 switch.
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
