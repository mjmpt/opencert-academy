---
id: snowcsa-l-5.4b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.4]
lang: en
title: "Apply the CSDM data model to CMDB design"
summary: "Place CMDB data in the correct CSDM domains and classes, and explain why model conformance makes products work together."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/servicenow-platform/common-service-data-model-csdm/csdm-landing-page.html
    title: "Common Service Data Model (CSDM) (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["standardized data model that ServiceNow administrators should use"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/common-service-data-model-csdm/csdm-conceptual-model.html
    title: "CSDM data domains (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["structure configuration items (CIs) and their relationships"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Reports show business services with no underlying components, while technical services hold servers that no service offering references. The administrator maps the estate against CSDM domains: design data is missing, foundation data is thin, and service instances were never modelled. The remediation plan fixes domain placement class by class instead of renaming tables to look compliant.

## What you need to know

### CSDM is the standard model administrators follow

The Common Service Data Model is the standardized data model that ServiceNow administrators should use when configuring products and applications. It defines how configuration items and their relationships are organised within the CMDB to ensure data resides in the correct tables. Following CSDM is essential for product value because products are designed to be CSDM conforming and share one underlying model. An estate modelled outside CSDM forces every product into workarounds, and the workarounds multiply with each activation.

Correct tables first. Product features assume CSDM placement.

### Domains organise the model by purpose

The CSDM provides a standardized data model for administrators to structure configuration items and their relationships within the CMDB, organised into data domains such as design and planning, build and integration, service delivery, and service consumption, with foundation data underneath. Foundation data such as locations, companies, and people is required before products can use the model well. Domain placement answers what kind of thing the record is in service terms, which class placement alone cannot express.

Domains state service purpose. Classes state record shape. Both decisions are required.

### Service instances connect design to consumption

Application services and service instances bridge designed services and the technical components that run them, so consumption reporting can trace a business service down to servers and back up again. Estates that skip the instance layer produce the ticket symptom: business services with no components and components with no service context. Administrators model the chain deliberately, class by class, and prove traceability with queries that walk from business service to CI and return.

Traceability is the test. Walk business service to component and back before declaring conformance.

### Conformance is proven by queries, not declarations

CSDM dashboards and data foundations assessments evaluate CMDB configuration, validate critical data, and highlight risks in standard tooling. Administrators use those assessments to prioritise remediation: missing foundation data first, then domain gaps, then relationship quality. Declaring conformance in a slide while assessments show gaps teaches leadership to ignore the model until an audit forces the conversation. The roadmap orders fixes by value gained for activated products, starting with the domains the activated products actually read.

Run the foundations assessments. Remediate by value gained for products, in order.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the CSDM traceability repair and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Map the payments estate to CSDM domains and prove one business service traces to its components.

1. List current services and note which CSDM domain each class belongs to.
2. Identify foundation gaps such as missing locations or companies used by CIs.
3. Model the missing service instance layer between business service and components.
4. Walk the chain by query from business service to server CI and back.
5. Record domain gaps and the remediation order in the CMDB roadmap ticket.

```text
Chain proof: Business service -> Service offering -> Service instance -> Application service -> Server CI
Foundation check: locations and companies present for scored CIs
Gaps recorded: design domain empty, instance layer missing
Next: model instances before activating consumption reporting
```

The chain entry is the conformance test in one line. Each arrow is a relationship the model expects, and a break at any arrow names the remediation item precisely instead of a generic model debt label.

| Model layer | Holds examples | Skipped layer symptom |
|---|---|---|
| Foundation | Locations, companies, people | CIs without context fields |
| Design and build domains | Planned and built services | No trace from intent to running parts |
| Service delivery | Technical services and instances | Components belong to no service |
| Service consumption | Business services and offerings | Reports float without components |

## Common pitfalls

- **Renaming tables to look compliant.** Placement is semantics. Model domains and classes honestly.
- **Skipping foundation data.** Products read context fields. Thin foundation breaks downstream features.
- **Business services with no instance chain.** Consumption reporting cannot trace. Model the middle layer.
- **Declaring conformance without assessments.** Run foundations dashboards and publish gaps.
- **Remediating alphabetically by class.** Order by value gained for activated products, foundations first.

## Exam focus

- Place CI data by CSDM domain and class together.
- Build foundation data before product features that read it.
- Model service instances to connect design and consumption.
- Prove conformance with trace queries and foundations assessments.

## Summary

- The csdm traceability repair comes first: read the current state before changing anything.
- **CSDM is the standard model administrators follow**: The Common Service Data Model is the standardized data model that ServiceNow administrators should use when configuring products and applications.
- **Domains organise the model by purpose**: The CSDM provides a standardized data model for administrators to structure configuration items and their relationships within the CMDB, organised into data domains such as design and planning, build and integration, service delivery, and service consumption, with foundation data underneath.
- **Service instances connect design to consumption**: Application services and service instances bridge designed services and the technical components that run them, so consumption reporting can trace a business service down to servers and back up again.
- **Conformance is proven by queries, not declarations**: CSDM dashboards and data foundations assessments evaluate CMDB configuration, validate critical data, and highlight risks in standard tooling.
- Prove the end state with a fresh check as the affected user where access is involved.
