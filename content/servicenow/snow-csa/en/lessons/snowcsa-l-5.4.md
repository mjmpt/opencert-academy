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

The **Configuration Management Database (CMDB)** stores logical and physical components required to deliver IT services as **Configuration Items (CIs)** across an extended table hierarchy rooted at `cmdb_ci`, plus typed dependency links stored in **`cmdb_rel_ci`**.

A flat inventory list of servers cannot answer "what breaks if we patch this database tonight?" The value of the CMDB comes from the **relationship graph** connecting infrastructure up to business services.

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

## Choosing the most specific CI class

Because CMDB tables extend `cmdb_ci` (and intermediate classes like `cmdb_ci_hardware` -> `cmdb_ci_computer` -> `cmdb_ci_server` -> `cmdb_ci_linux_server`), every CI must live in the **most specific class that accurately describes it**:

| CMDB building block | Core table | What it determines | Consequence if misconfigured |
|---|---|---|---|
| **Base CI table** | `cmdb_ci` | Shared attributes (name, operational status, support group, environment) | Parent queries span all classes, but lack class-specific technical columns |
| **Specific CI class** | e.g., `cmdb_ci_linux_server`, `cmdb_ci_db_instance` | Technical attributes (CPU, OS version, instance port) and valid discovery/mapping rules | Putting a database in a generic server class loses DB fields and breaks service mapping |
| **CI Relationship** | `cmdb_rel_ci` | Parent CI, Child CI, and Relationship Type (`Runs on::Runs`, `Depends on::Used by`) | Missing links hide downstream service outages during incident and change reviews |
| **CMDB Class Manager** | Platform UI | Visualizes class hierarchy, identification rules, and reconciliation settings | Central console for keeping classes and identification keys consistent |

## Inspecting relationships and keeping CMDB data healthy

Both **Incident Management** (linking affected CIs for trend and problem analysis) and **Change Management** (calculating impacted services before approving a maintenance window) consume the CMDB daily. When multiple data sources (Discovery, cloud connectors, manual imports) write to the CMDB without identification and reconciliation rules, duplicate CIs split relationships in half.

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

Use **CMDB Health Dashboard** metrics (**Completeness**, **Compliance**, and **Correctness**: duplicate, orphan, and stale CIs) on a routine schedule so orphan CIs and duplicate servers are remediated before a 03:00 outage bridge exposes them.

:::warning Never maintain a parallel spreadsheet CMDB
When operations teams keep "the real server list" in a side spreadsheet because the CMDB had duplicates once, Incident and Change impact calculations stay blind forever. Fix the identification/reconciliation rules and deduplicate the CIs inside ServiceNow so every process reads one trusted graph.
:::

:::predict Predict the operational effect: an administrator imports 20 PostgreSQL databases into the generic `cmdb_ci` base class instead of the specific PostgreSQL database class, and omits `cmdb_rel_ci` links to the applications using them. What two capabilities break immediately?
**1. Class-specific database fields and discovery matching are lost** (because the records sit in the generic base class instead of the specific database subclass). **2. Dependency Views and Change/Incident impact analysis cannot trace which applications or business services fail** if one of those databases goes offline.
:::

:::exam-lens CSA CMDB checkpoints
- The CMDB models physical, logical, and conceptual **Configuration Items (CIs)** extending `cmdb_ci` plus typed relationships stored in **`cmdb_rel_ci`**.
- Always classify each CI in the **most specific true class** using **CI Class Manager**.
- **Dependency Views** visualize upstream and downstream relationships for Incident and Change impact assessment.
- Monitor CMDB quality via **Completeness**, **Compliance**, and **Correctness** (orphans, duplicates, staleness) and reconcile multiple ingestion sources through Identification and Reconciliation rules.
:::
