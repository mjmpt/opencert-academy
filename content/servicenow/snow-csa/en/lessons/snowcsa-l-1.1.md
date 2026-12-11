---
id: snowcsa-l-1.1
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-1.1]
lang: en
title: "Platform overview, capabilities, and the instance"
summary: "Explain what the ServiceNow platform provides, how applications and data sit inside an instance, and how an administrator tells instances apart during support work."
origin: ai-draft
sources:
  - url: https://learning.servicenow.com/lxp/en/certified-system-administrator-mainline-exam-blueprint?id=kb_article_view&sysparm_article=KB0011554
    title: "CSA Mainline Exam Blueprint KB0011554 (ServiceNow Learning)"
    checked: 2026-12-11
    expect: ["Certified System Administrator", "Mainline Exam Blueprint"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/capabilities-bundle-landingpage.html
    title: "Extend ServiceNow AI Platform capabilities (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Extend the ServiceNow AI Platform with additional applications and features", "Manage the Configuration Management Database (CMDB)"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A new administrator joins the service desk and opens three browser tabs: the development instance, the test instance, and production. All three show the same menus and the same seeded data at first glance. The team lead asks for a short note that explains what an instance is, what the platform does with tables and applications, and why the same change must never be typed three times by hand. The note has to name the environments correctly so the next person does not test a fix in production.

## What you need to know

### An instance is one configured platform with its own data

An instance is a single ServiceNow deployment with its own database, tables, users, and configuration. Development, test, and production are separate instances that share the same application code base but hold different data and different configuration. A record created in development does not appear in production. That separation is why work moves between instances through update sets and imports instead of shared screens. When a ticket says the problem happens in production only, the administrator proves which instance the browser is connected to before opening any form, because identical screens on different instances are the commonest cause of wasted work.

Name the instance URL in every ticket note. The host name is evidence, not decoration.

### Applications provide capabilities on shared platform services

The platform supplies shared services such as tables, lists, forms, users, roles, notifications, and search. Applications built on those services add capabilities for areas such as incidents, changes, knowledge, and catalog requests. Activating an application installs its tables, menus, and roles, and some applications depend on others being active first. The capabilities page describes extending the platform with additional applications and features, which matches the mental model: the platform is the base, applications are the delivered work modules, and configuration adapts them to one organisation. An administrator who thinks in those layers places each request at the right level instead of building a custom table where a delivered application already exists.

Ask what the delivered application already provides before building anything new. Duplicated tables are costly to support.

### Tables hold records and every record has a system identity

Data lives in tables. Incident work sits in the incident table, user accounts sit in the user table, and each row is a record with fields such as short description, state, and assignment group. Every record carries system fields that the platform maintains, including a globally unique sys_id and timestamps for creation and update. Administrators refer to records by number for humans, such as INC0012345, and by sys_id in links, integrations, and scripts. Confusing the display number with the sys_id breaks URLs and API calls, so precision about which identifier a tool expects is a daily skill.

Display values are for people. sys_id values are for links, APIs, and scripts.

### Environments exist to prove changes before users meet them

The standard pattern uses a development instance for building, a test instance for verification with realistic data, and production for live work. Fixes are built in development, proven in test, and moved to production in a change window. Direct changes in production bypass that proof and leave no clean path to repeat them after an upgrade or clone. Cloning copies a production snapshot into a lower instance and overwrites its data, which is useful before upgrade testing and destructive if the target held work in progress. The exam expects the administrator to choose the environment that matches the task stage, not the environment that happens to be open in the browser.

Build low, prove in test, promote with an update set. Production is for verified changes only.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the instance check and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Prove which instance you are on and read one capability end to end before changing anything.

1. Open each instance tab and record the host name shown in the browser address bar.
2. Open the incident list in the development instance and confirm the table name in the list title.
3. Count active incidents with a short server script and note the result in the ticket.
4. Open one incident record and identify its number, sys_id in the URL, state, and assignment group.
5. State in the ticket which instance holds the change and how it will reach production.

```javascript
var gr = new GlideRecord('incident');
gr.addQuery('active', true);
gr.query();
gs.info('Active incidents: ' + gr.getRowCount());
```

The script runs against the incident table on the instance where it is executed, which is exactly why the host name matters. getRowCount after query reports rows matched by the filter. The same script in production and in development returns different numbers because the data differs, and that difference proves the instances are separate.

| Layer | Example | Where changes belong |
|---|---|---|
| Platform | Tables, lists, forms, roles | Base configuration used by every application |
| Application | Incident Management, Knowledge | Activated capability with its own tables and menus |
| Instance data | Incident records, user accounts | Rows that exist on one instance only |
| Environment | Development, test, production | Build, prove, then promote in order |

## Common pitfalls

- **Assuming the three tabs share data.** Each instance holds its own records. Prove the host name first.
- **Typing the same fix by hand in every instance.** Build once and promote. Hand copies drift apart silently.
- **Using the record number where sys_id is required.** Links and APIs key on sys_id, not the display number.
- **Testing in production because it is open.** Prove changes in test and promote in a change window.
- **Building a custom table for a delivered capability.** Check the application catalogue first.

## Exam focus

- Define an instance and explain why records do not move between instances by themselves.
- Place a feature at platform, application, or data level before configuring it.
- Use sys_id for links and scripts and the record number for human reference.
- Choose development, test, or production according to the stage of the change.

## Summary

- The instance check comes first: read the current state before changing anything.
- **An instance is one configured platform with its own data**: An instance is a single ServiceNow deployment with its own database, tables, users, and configuration.
- **Applications provide capabilities on shared platform services**: The platform supplies shared services such as tables, lists, forms, users, roles, notifications, and search.
- **Tables hold records and every record has a system identity**: Data lives in tables.
- **Environments exist to prove changes before users meet them**: The standard pattern uses a development instance for building, a test instance for verification with realistic data, and production for live work.
- Prove the end state with a fresh check as the affected user where access is involved.
