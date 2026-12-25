---
id: snowcsa-l-5.4
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.4]
lang: en
title: "Use the CMDB: configuration items and relationships"
summary: "Model configuration items in the correct CI classes, maintain relationships, and use the CMDB for incident and change impact."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/servicenow-platform/configuration-management-database-cmdb/cnfig-mgmt-and-cmdb.html
    title: "Overview of CMDB (ServiceNow Docs)"
    checked: 2026-12-17
    expect: ["creates and maintains the logical configurations", "entities, called configuration items"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/configuration-management-database-cmdb/manage-cmdb.html
    title: "Manage the CMDB (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["configuration items"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Major incident bridge at 03:00: the Payments checkout page is down, and engineering teams are arguing over which PostgreSQL instance backs it. Discovery created one Linux server CI while a manual spreadsheet import created a duplicate server CI with no relationship to the Payments application. Your task is to repair the CI relationship graph so Incident impact and Change risk assessments read directly from the CMDB.
:::

## Configuration Items (CIs), classes, and the relationship graph

The **Configuration Management Database (CMDB)** stores physical, logical, and conceptual components required to deliver IT services as **Configuration Items (CIs)** across an extended table hierarchy rooted at `cmdb` and `cmdb_ci`, plus typed dependency links stored in **`cmdb_rel_ci`**. Separately from **Asset Management (`alm_asset`)**, which tracks financial procurement, contracts, warranty dates, and depreciation, the CMDB tracks operational configuration, ownership (`support_group`, `managed_by`), lifecycle status (`operational_status`, `install_status`), and service dependencies. While physical hardware often syncs between Asset and CI records, logical constructs such as application services, clusters, and database instances exist purely as CIs.

A flat inventory list of servers cannot answer "what breaks if we patch this database tonight?" The operational power of the CMDB comes from the **relationship graph** connecting underlying infrastructure up through applications to customer-facing services.

```oca-walkthrough
{
  "id": "snowcsa-l-5-4-cmdb-flow",
  "mode": "flow",
  "title": "CMDB Dependency View: Walking Outage Impact",
  "caption": "Tracing an outage from a failing PostgreSQL CI upward through cmdb_rel_ci relationships to the Payments API, hosting server, and Customer Checkout business service.",
  "trademark": "Original OpenCert Academy architectural diagram based on ServiceNow CMDB documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "db", "label": "pay-db-01", "sub": "cmdb_ci_db_postgresql_instance" },
    { "id": "srv", "label": "lnx-pay-04", "sub": "cmdb_ci_linux_server" },
    { "id": "app", "label": "Payments API", "sub": "cmdb_ci_appl" },
    { "id": "svc", "label": "Customer Checkout", "sub": "cmdb_ci_service" }
  ],
  "edges": [
    { "from": "app", "to": "db" },
    { "from": "app", "to": "srv" },
    { "from": "svc", "to": "app" }
  ],
  "steps": [
    {
      "active": ["db"],
      "label": "Start at the failing CI",
      "note": "Monitoring opens an incident attached to pay-db-01 in its specific database class, giving responders database version, port, and owner fields."
    },
    {
      "active": ["db", "app"],
      "label": "Walk upstream Depends on links",
      "note": "Reading cmdb_rel_ci reveals that Payments API depends on pay-db-01, immediately naming the impacted application tier."
    },
    {
      "active": ["app", "srv"],
      "label": "Check hosting infrastructure",
      "note": "The Runs on relationship links Payments API to its deduplicated host lnx-pay-04, separating database failure from OS host failure."
    },
    {
      "active": ["app", "svc"],
      "label": "Surface affected Business Service",
      "note": "Walking one hop further identifies Customer Checkout as impacted, feeding accurate scope directly into Major Incident and Change impact views."
    }
  ]
}
```

Inside **Dependency Views** (opened straight from the CI form icon on an Incident or Change Request), responders interactively traverse upstream ("what consumes this CI") and downstream ("what this CI depends on") relationships along with active Incidents, Problems, and Changes attached to neighboring nodes. When Change Management evaluates risk or checks for **Change Collisions** during a maintenance window, the platform walks those exact `cmdb_rel_ci` edges to flag overlapping changes touching shared infrastructure.

### Populating the CMDB accurately without stale manual entry

Keeping thousands of CIs accurate cannot rely on manual spreadsheet uploads. Organizations populate and continuously refresh CIs through three primary automated mechanisms:

1. **ITOM Discovery**: scans corporate IP ranges via a **MID Server** to identify physical and virtual hosts, installed software, running database processes, and host-to-application dependencies automatically.
2. **Service Mapping**: begins at an entry point (such as a customer-facing checkout URL) and traces top-down connections across load balancers, middleware, and databases to build live **Application Service** dependency maps.
3. **Service Graph Connectors and IntegrationHub ETL**: ingest authoritative inventory from cloud providers (AWS, Azure, GCP), endpoint managers, and third-party monitoring platforms through governed **Identification and Reconciliation Engine (IRE)** mappings rather than raw single-table Transform Maps.

Understanding the two core lifecycle status attributes on every CI prevents misleading incident reporting as well: **`install_status`** tracks physical/deployment lifecycle (such as *Installed*, *In Maintenance*, or *Retired*), while **`operational_status`** tracks current operational availability (such as *Operational*, *Non-Operational*, or *Repair in Progress*). Configuring Reference Qualifiers on Incident and Change `Configuration Item` pickers to exclude *Retired* CIs keeps closed legacy hardware out of active outage queues without deleting historical audit trails.

## Choosing the most specific CI class

Because CMDB tables extend `cmdb_ci` through multi-tier inheritance (such as `cmdb_ci` -> `cmdb_ci_hardware` -> `cmdb_ci_computer` -> `cmdb_ci_server` -> `cmdb_ci_linux_server`), every CI must be classified in the **most specific child class that accurately represents it**:

| CMDB building block | Core table | What it determines | Consequence if misconfigured |
|---|---|---|---|
| **Base CI table** | `cmdb_ci` | Shared attributes (name, operational status, support group, environment) | Parent queries span all classes, but lack class-specific technical columns |
| **Specific CI class** | e.g., `cmdb_ci_linux_server`, `cmdb_ci_db_instance` | Technical attributes (CPU, OS version, instance port) and valid discovery/mapping rules | Putting a database in a generic server class loses DB fields and breaks service mapping |
| **CI Relationship** | `cmdb_rel_ci` | Parent CI, Child CI, and Relationship Type (`Runs on::Runs`, `Depends on::Used by`) | Missing links hide downstream service outages during incident and change reviews |
| **CMDB Class Manager** | Platform UI | Visualizes class hierarchy, identification rules, and reconciliation settings | Central console for keeping classes and identification keys consistent |

### Governing classes and multi-source updates via CI Class Manager and IRE

**CI Class Manager** serves as the central control console for CMDB administrators (`sn_cmdb_admin` / `cmdb_admin` / `admin`) while separating day-to-day ITSM readers (`itil`, `sn_cmdb_user`) from structural schema edits. Three CI Class Manager settings directly prevent data chaos:

1. **Principal Class**: marks which classes (such as Servers, Databases, Applications, and Business Services) should appear in ITSM Incident and Change `Configuration Item` picklists, hiding noisy granular sub-components like individual Network Adapters or Memory Modules from daily ticket drop-downs.
2. **Suggested Relationships**: guides analysts creating manual links in Dependency Views so applications connect with valid relationship types (for example `Depends on::Used by` or `Runs on::Runs`) rather than inverted parent/child directions.
3. **Identification and Reconciliation Rules (IRE)**: defines **Identifier Entries** (such as matching a Linux Server by `serial_number`, then `name` + `host_name`) and **Reconciliation Precedence** across data sources. When Discovery, a cloud Service Graph Connector, and an HR/Asset import all report attributes for `lnx-pay-04`, the **Identification and Reconciliation Engine (IRE)** ensures they update the **single canonical CI** and prevents a spreadsheet import from overwriting authoritative Discovery CPU counts with stale rows.

## Inspecting relationships and keeping CMDB data healthy

Both **Incident Management** (attaching `cmdb_ci` and `task_ci` Affected CIs to reveal recurring component failures for Problem Management) and **Change Management** (populating **Impacted Services/CIs** before CAB review) depend on an accurate, deduplicated CMDB. Whenever multiple ingestion sources bypass IRE, duplicate CIs split relationships in half: Discovery attaches `lnx-pay-04` to monitoring alerts, while the spreadsheet duplicate receives manual Change Requests, leaving the CAB blind to the true blast radius.

The illustrative server script below demonstrates how an administrator inspects outbound `cmdb_rel_ci` relationships for a parent Application CI:

```javascript
// Inspect direct relationships where Payments API is the parent CI
var rel = new GlideRecord('cmdb_rel_ci');
rel.addQuery('parent', 'PAYMENTS_APP_SYS_ID');
rel.query();
while (rel.next()) {
  gs.info('child=' + rel.child.getDisplayValue() +
    ' type=' + rel.type.getDisplayValue());
}
```

Schedule regular reviews using the **CMDB Health Dashboard** (tracking **Completeness** of required and recommended fields, **Compliance** against CMDB audits and desired-state templates, and **Correctness** covering **Duplicate**, **Orphan**, and **Stale** CIs). Keep **Model Categories** (`cmdb_model_category`) accurate as well: Model Categories link Product Models (`cmdb_model`) to both an Asset class (`alm_hardware`) and a CI class (`cmdb_ci_linux_server`), ensuring physical devices synchronize financial state with Asset Management while software services stay purely operational inside the CMDB. When IRE or scheduled health jobs flag duplicate CIs, resolve them through **De-duplication Tasks** using the **Duplicate CI Remediator** wizard so relationships (`cmdb_rel_ci`) and historical tickets merge cleanly onto the surviving CI rather than being deleted blindly.

:::warning Never maintain a parallel spreadsheet CMDB
When operations teams keep "the real server list" in a side spreadsheet because the CMDB had duplicates once, Incident and Change impact calculations stay blind forever. Fix the Identification and Reconciliation rules in CI Class Manager, ingest external feeds through IRE-enabled Transform/ETL pipelines, and run the Duplicate CI Remediator so every ITSM process reads one trusted graph.
:::

:::predict Predict the operational effect: an administrator imports 20 PostgreSQL databases into the generic `cmdb_ci` base class instead of the specific PostgreSQL database class, and omits `cmdb_rel_ci` links to the applications using them. What two capabilities break immediately?
**1. Class-specific database fields and discovery matching are lost** (because the records sit in the generic base class instead of the specific database subclass). **2. Dependency Views and Change/Incident impact analysis cannot trace which applications or business services fail** if one of those databases goes offline.
:::

:::exam-lens CSA CMDB checkpoints
- The CMDB models physical, logical, and conceptual **Configuration Items (CIs)** extending `cmdb_ci` plus typed relationships stored in **`cmdb_rel_ci`**, distinct from financial **Asset (`alm_asset`)** records.
- Always classify each CI in the **most specific true class** and govern **Principal Classes**, **Suggested Relationships**, and **Identification/Reconciliation (IRE)** rules in **CI Class Manager**.
- **Dependency Views** visualize upstream and downstream relationships for **Incident**, **Problem**, and **Change Management** impact and collision assessment.
- Monitor CMDB quality via **Completeness**, **Compliance**, and **Correctness** (orphans, duplicates, staleness) and merge duplicates through **De-duplication Tasks** rather than raw deletion.
:::
