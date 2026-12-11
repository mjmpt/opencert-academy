---
id: snowcsa-l-6.3
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-6.3]
lang: en
title: "Apply scripting fundamentals on the client and server"
summary: "Read and write safe client and server JavaScript, use Glide APIs correctly, and choose the right execution context for each task."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/api-reference/scripts/scripting-landing.html
    title: "Scripting (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["scripting"]
  - url: https://www.servicenow.com/docs/r/api-reference/c_GlideFormAPI.html
    title: "GlideForm g_form client API (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["GlideForm"]
  - url: https://www.servicenow.com/docs/r/api-reference/scripts/client-scripts.html
    title: "Client scripts (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["run JavaScript on the client"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A form script tries to query the database from the browser and fails, while a server rule tries to hide a field and also fails. The administrator sorts the two scripts into their contexts: browser code uses the form API for display behaviour, server code uses record APIs for data work. Both scripts are rewritten in their proper homes, and the ticket becomes the team reference for context choice.

## What you need to know

### Client scripts run in the browser for user experience

Client scripts allow the system to run JavaScript on the client when client based events occur, such as when a form loads, after form submission, or when a field changes value. Client scripts are intended to optimise the user experience on a form. The GlideForm API, g_form, manipulates fields, messages, and visibility in the browser. Client code cannot query tables directly and must never be trusted for protection, because the server receives whatever the browser sends.

Browser code guides users. It cannot reach tables and cannot enforce anything.

### Server scripts run on the platform with record access

Server side scripts execute on the ServiceNow instance with access to GlideRecord and related APIs for reading and updating records. Business rules, script includes, scheduled jobs, and flow script actions live here. Server code runs under the current user rights and session context, so access rules still apply to its queries. Administrators choose server execution whenever data work, enforcement, or integration calls are involved, and keep browser code for instant feedback only.

Data work happens on the server under user rights. Access rules still apply there.

### GlideRecord reads and writes records declaratively

A GlideRecord is created for a table name, filtered with addQuery conditions, executed with query, and iterated with next while field values are read and set through getValue and setValue style access. update and insert persist changes, each carrying business rule consequences the author must anticipate. The syllabus level pattern is small, named, and tested in a lower instance first, because server scripts run with real write power. Field names in scripts are schema names, so dictionary reading precedes coding.

Query, iterate, set, persist. Anticipate the rules your update will fire.

### Context choice is the first script design decision

The failing ticket scripts each chose the wrong home: the browser script wanted tables, the server script wanted pixels. Sorting by need fixes both: if the task touches display behaviour only, client code with g_form is right; if it touches stored data, server code is required, however inconvenient. Hybrid needs split deliberately, with the client collecting and displaying while the server validates and persists. Exam options probe exactly this sorting, and production reviews should too.

Display needs go client. Data needs go server. Split hybrids on purpose.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the two misplaced scripts and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Rewrite the two failed scripts in their correct contexts and prove each behaviour in the test instance.

1. Classify each failing script need as display behaviour or data work in the ticket.
2. Move the table query logic into a server script include with the same purpose.
3. Rewrite the field hiding logic as a client script using g_form in the browser context.
4. Test the form path and the server path separately on test records.
5. Record context choices and APIs used for the team script standard.

```javascript
var gr = new GlideRecord('incident');
gr.addQuery('number', current.getValue('parent_incident'));
gr.query();
if (gr.next()) {
  g_form.setValue('caller_id', gr.getValue('caller_id'));
}
```

The mixed example is deliberately split in discussion: the GlideRecord query is server side thinking, while g_form.setValue is client side. In real code the query half runs in a business rule or script include and passes the result into form behaviour through field values, which is the hybrid pattern the lesson teaches.

| Need | Context | Typical API |
|---|---|---|
| Hide or require a field instantly | Client | g_form setMandatory, showFieldMsg patterns |
| Read or update other records | Server | GlideRecord query, getValue, setValue |
| Validate before save | Server | Before business rule checks |
| Show guidance message | Client | g_form field messages |

## Common pitfalls

- **Querying tables from browser scripts.** The browser reaches form APIs, not tables. Move data work server side.
- **Hiding fields from server rules expecting pixels.** Server code changes data. Display belongs to client code.
- **Trusting client validation as enforcement.** Submissions can bypass forms. Validate on the server.
- **Coding against guessed field names.** Read the dictionary. Script field names are schema names.
- **Ignoring rule side effects of updates.** Every update fires rules. Test in a lower instance first.

## Exam focus

- Sort every script need into client display or server data context.
- Use g_form APIs for browser form behaviour.
- Use GlideRecord patterns for server record work.
- Enforce on the server and guide on the client.

## Summary

- The two misplaced scripts comes first: read the current state before changing anything.
- **Client scripts run in the browser for user experience**: Client scripts allow the system to run JavaScript on the client when client based events occur, such as when a form loads, after form submission, or when a field changes value.
- **Server scripts run on the platform with record access**: Server side scripts execute on the ServiceNow instance with access to GlideRecord and related APIs for reading and updating records.
- **GlideRecord reads and writes records declaratively**: A GlideRecord is created for a table name, filtered with addQuery conditions, executed with query, and iterated with next while field values are read and set through getValue and setValue style access.
- **Context choice is the first script design decision**: The failing ticket scripts each chose the wrong home: the browser script wanted tables, the server script wanted pixels.
- Prove the end state with a fresh check as the affected user where access is involved.
