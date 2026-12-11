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
    checked: 2026-12-11
    expect: ["The Configuration Management Database (CMDB) in ServiceNow creates and maintains logical configurations", "Configuration items (CIs) are entities stored in the CMDB"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/configuration-management-database-cmdb/manage-cmdb.html
    title: "Manage the CMDB (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["configuration items"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

During an outage the bridge cannot agree which database serves the failing payments application. The CMDB shows the application CI, its hosting server CI, and the database relationship in separate places because discovery data and manual entries were never reconciled. The administrator repairs the relationship chain, deduplicates one server CI, and documents which classes the service uses so the next bridge starts from the map instead of from opinions.

## What you need to know

### The CMDB stores configuration items with relationships

The Configuration Management Database creates and maintains logical configurations supporting the network infrastructure required for services. Configuration items are entities stored in the CMDB representing physical, logical, or conceptual elements such as computers, routers, database instances, or services. Each CI has attributes, relationships, and dependencies on other CIs, which provide insight into the impact of outages or changes. The value is the graph, not the inventory list: a flat list of servers answers no impact question during a bridge.

The CMDB value is the relationship graph. A flat CI list answers nothing at 03:00.

### CI classes place items in the hierarchy

Configuration items sit in a class hierarchy extending the base CI table, with classes such as computer, database, application, and service types carrying their own fields. Class choice decides which fields exist, which parent queries find the record, and which relationships are valid. Putting a database instance in a generic server class loses its database fields and breaks service mapping that expects the database class. Administrators choose the most specific class the item truly is, guided by the class model rather than by the discovery tool default.

Most specific true class wins. Generic classes lose fields and break mapping.

### Relationships carry the impact story

CI relationships stored in the CMDB relationship table connect items such as application runs on server, or service depends on database. Impact analysis walks those relationships to answer outage questions: what depends on the failed item, and what else shares it. Broken or missing relationships produce innocent looking bridges where each team defends its own partial map. Relationship audits therefore run before major incidents force the question, with orphans and duplicates cleaned as routine CMDB work.

Audit relationships before bridges need them. Orphans surface during outages otherwise.

### Incidents and changes consume the CMDB daily

The CMDB tracks physical and logical states of service components, associating incidents to these states to aid trend analysis and problem reduction. Change impact assessment walks relationships from the items being changed. That daily consumption is the business case for data quality: a stale CMDB makes every impact assessment a work of fiction. Administrators tie CI quality tasks to incident and change processes, because the bridge team will trust the map exactly as much as the last reconciliation earned.

Impact assessments are only as honest as the relationship data beneath them.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the payments service map repair and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Repair the payments service CI chain and prove impact walking from the database to dependent services.

1. Open the configuration item for the database and list its relationships in test data.
2. Walk relationships to the hosting server and to the payments application.
3. Identify the duplicate server CI and merge or retire it per CMDB practice.
4. Restore the missing application to server relationship and retest the walk.
5. Record classes and relationships fixed in the ticket for the class model owner.

```javascript
var gr = new GlideRecord('cmdb_rel_ci');
gr.addQuery('parent', 'PAYMENTS_APP_SYS_ID');
gr.query();
while (gr.next()) { gs.info('child=' + gr.getValue('child') + ' type=' + gr.getValue('type')); }
```

The relationship query lists children of the application CI with their relationship types, which is the machine readable form of the impact walk the bridge performed by eye. Type values distinguish hosting from dependency links that free text notes cannot.

| CMDB part | Holds | Bridge question it answers |
|---|---|---|
| CI record | One configuration item with attributes | What is this thing and where is it? |
| CI class | Fields for items of that kind | Which record shape should this use? |
| Relationship | Typed link between two CIs | What depends on the failed item? |
| Service CI | Logical service over components | Which services does the outage touch? |

## Common pitfalls

- **Flat inventories passed off as CMDB value.** Impact needs relationships, not lists.
- **Generic classes for specific items.** Specific classes carry the fields mapping expects.
- **Duplicate CIs from multiple discovery sources.** Deduplicate before bridges trust the map.
- **Missing relationships discovered during outages.** Audit orphans routinely, not in bridges.
- **Personal spreadsheets beside the CMDB.** Two maps guarantee arguments. Fix the CMDB.

## Exam focus

- Store CIs as classified entities with attributes.
- Maintain typed relationships for impact walking.
- Deduplicate and reconcile discovery data routinely.
- Use the CMDB graph for incident and change impact.

## Summary

- The payments service map repair comes first: read the current state before changing anything.
- **The CMDB stores configuration items with relationships**: The Configuration Management Database creates and maintains logical configurations supporting the network infrastructure required for services.
- **CI classes place items in the hierarchy**: Configuration items sit in a class hierarchy extending the base CI table, with classes such as computer, database, application, and service types carrying their own fields.
- **Relationships carry the impact story**: CI relationships stored in the CMDB relationship table connect items such as application runs on server, or service depends on database.
- **Incidents and changes consume the CMDB daily**: The CMDB tracks physical and logical states of service components, associating incidents to these states to aid trend analysis and problem reduction.
- Prove the end state with a fresh check as the affected user where access is involved.
