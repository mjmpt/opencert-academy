---
id: snowcsa-l-5.1b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.1]
lang: en
title: "Relationships: extension, references, and many to many"
summary: "Choose between table extension, reference fields, glide lists, and many to many tables, and explain each with the task and CI families."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/table-administration-and-data-management/table-extension-and-classes.html
    title: "Table extension and classes (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Links the new table to the extending table"]
  - url: https://www.servicenow.com/docs/r/platform-administration/table-administration-and-data-management/table-relationships.html
    title: "Table relationships (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create relationships between tables by extending tables"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A new work type needs the standard task fields plus two fields of its own, while a separate request needs to link incidents to many affected configurations. The administrator reviews relationship options: extension for the new work type, a many to many table for the incident to configuration links, and reference fields where a single parent is enough. The design note records why each mechanism was chosen before any table is created.

## What you need to know

### Extension creates child tables with inherited fields

You can create relationships between tables by extending tables, referencing records in another table, creating many-to-many relationships, and joining tables in a database view. The Task table is extended by Incident, Problem, and Change Request, and the Configuration Item table is extended by Application, Computer, and Database classes. Extending links the new table to the parent and creates system fields in the new table. Child records remain visible through parent lists and queries, which is why task queues can mix work types.

Extension is inheritance. Children share parent fields and parent visibility.

### Reference fields point at one related record

Within a table, a field can hold a reference to a record on another table. The Caller field on Incident allows selecting any record on the User table. Reference fields are the one to many workhorse: many incidents point at one caller, so the caller record stays single while incidents multiply. Reference qualifiers can narrow the selectable records by condition. Administrators who store caller names as text instead of references break reporting by person and lose the link that related lists and dot walking depend on.

One link, many pointing records: reference field. Store keys, display names come free.

### Glide lists hold several references in one field

Glide lists allow selecting multiple records on a defined table, for instance the Watch list field on Incident selecting user records. Glide lists suit small ordered sets where a junction table would be heavyweight. Their limits appear in reporting and rules that expect tabular rows: conditions on many to many membership are clumsier through a list field than through a junction table. Choosing a glide list is a deliberate trade of simplicity now for query pain later, and the design note should say so.

Glide lists trade query simplicity for convenience. Many to many tables report cleanly.

### Many to many tables store the links as records

Two tables can have a bi-directional relationship through a many to many table, so related records are visible from both sides in related lists. Each link is a row with references to both parents, which makes counts, reporting, and rule conditions straightforward. The cost is an extra table to own and clean up when parents are deleted. Incident to affected configuration links belong here, because both sides need the relationship and analysts need to count links by either parent.

When both sides must see and count the link, build the junction table.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the work type and configuration link design and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Design the new work type and the incident configuration links, then prove parent list visibility in test.

1. Confirm the new work type needs inherited task fields and list its own fields.
2. Create the child table by extension in the test instance and add its fields.
3. Create the incident to configuration many to many table with both references.
4. Link one test incident to two configurations and view the link from both sides.
5. Record the mechanism choice and rejected alternatives in the design note.

```javascript
var gr = new GlideRecord('incident');
gr.addQuery('number', 'INC0010001');
gr.query();
if (gr.next()) { gs.info('Class: ' + gr.getValue('sys_class_name') + ' Table: incident'); }
```

The class field proves extension mechanics on a live record: the row sits in the incident child table while inheriting task parent fields. Reading sys_class_name is the quickest way to confirm which table actually holds a record during schema disputes.

| Mechanism | Use when | Example |
|---|---|---|
| Extension | Child needs parent fields and shared lists | Incident extends Task |
| Reference | Many records point at one record | Incident caller to User |
| Glide list | Small multi choice set on one record | Incident watch list |
| Many to many | Both sides list and count links | Incident to affected CI |

## Common pitfalls

- **Free text instead of references.** Keys power joins, lists, and rules. Store references.
- **New standalone table for task like work.** Extension gives shared fields and queues for free.
- **Glide lists for counted relationships.** Analysts cannot count membership cleanly. Use junction tables.
- **Forgetting cleanup on parent deletion.** Many to many rows orphan without care. Plan deletion handling.
- **Expecting parent filters to see child fields.** Parent queries return parent fields. Child specifics need child queries or dot walking.

## Exam focus

- Choose extension for inherited task and CI families.
- Use reference fields for single links and glide lists for small sets.
- Use many to many tables when both sides need lists and counts.
- Record rejected alternatives in schema design notes.

## Summary

- The work type and configuration link design comes first: read the current state before changing anything.
- **Extension creates child tables with inherited fields**: You can create relationships between tables by extending tables, referencing records in another table, creating many-to-many relationships, and joining tables in a database view.
- **Reference fields point at one related record**: Within a table, a field can hold a reference to a record on another table.
- **Glide lists hold several references in one field**: Glide lists allow selecting multiple records on a defined table, for instance the Watch list field on Incident selecting user records.
- **Many to many tables store the links as records**: Two tables can have a bi-directional relationship through a many to many table, so related records are visible from both sides in related lists.
- Prove the end state with a fresh check as the affected user where access is involved.
