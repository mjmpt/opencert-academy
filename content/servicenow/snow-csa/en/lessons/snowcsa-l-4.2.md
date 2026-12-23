---
id: snowcsa-l-4.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-4.2]
lang: en
title: "Configure the Service Catalog: items, variables, and fulfilment"
summary: "Build catalog items with the right variables, variables sets, and fulfilment tasks so requests arrive complete and routable."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/servicenow-platform/service-catalog/c_ServiceCatalogVariables.html
    title: "Service catalog variables (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Service catalog variables capture and pass on information"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/service-catalog/t_CreateAVariableForACatalogItem.html
    title: "Create a service catalog variable (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["gather information from users ordering a catalog"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Catalog Redesign Ticket: Laptop Request Collects Useless Fields and Routes Approvals to a Deleted Group
Employees ordering a standard laptop must answer an irrelevant "wall network jack" question on wireless builds, type free-text office locations that break routing, and wait days because approvals point to a retired group. Redesigning the Catalog Item with proper **Variable types**, reusable **Variable Sets**, **Catalog UI Policies**, and end-to-end **`REQ -> RITM -> SCTASK`** verification turns requests into clean, automated fulfillment.
:::

## How a Service Catalog order generates `REQ -> RITM -> SCTASK`

Submitting a Service Catalog order creates a three-tier record hierarchy (each table extending `task`) that carries submitted **Catalog Variables** cleanly into approvals and fulfillment tasks:

```oca-walkthrough
{
  "id": "snowcsa-l-4-2-catalog-flow",
  "mode": "flow",
  "title": "Service Catalog Fulfillment Hierarchy: REQ -> RITM -> SCTASK",
  "caption": "Watch how a single checkout cart generates one Request (sc_request), one Requested Item (sc_req_item) per ordered item with attached Variables, and fulfillment Catalog Tasks (sc_task).",
  "trademark": "Original OpenCert Academy instructional diagram based on ServiceNow Service Catalog documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "item", "label": "Catalog Item Form", "sub": "Variables + Variable Sets + UI Policy" },
    { "id": "req", "label": "Request (REQ)", "sub": "sc_request | Shopping Cart Order" },
    { "id": "ritm", "label": "Requested Item (RITM)", "sub": "sc_req_item | Approvals & Flow" },
    { "id": "task", "label": "Catalog Task (SCTASK)", "sub": "sc_task | Assigned Fulfillment Work" }
  ],
  "edges": [
    { "from": "item", "to": "req" },
    { "from": "req", "to": "ritm" },
    { "from": "ritm", "to": "task" }
  ],
  "steps": [
    {
      "active": ["item"],
      "label": "Step 1: Requester completes Catalog Item variables on the Portal",
      "note": "Defined by catalog_admin: Reference (Location, Requested for), Select Box (Laptop model), and shared Variable Sets capture structured inputs while Catalog UI Policies hide inapplicable questions."
    },
    {
      "active": ["item", "req"],
      "label": "Step 2: Checkout creates ONE parent Request (REQ / sc_request)",
      "note": "REQ represents the entire shopping-cart checkout (order number). One REQ can hold multiple distinct ordered items."
    },
    {
      "active": ["req", "ritm"],
      "label": "Step 3: Each ordered item creates a Requested Item (RITM / sc_req_item)",
      "note": "Each RITM launches its associated Workflow Studio Flow (or Execution Plan), evaluates manager/group approvals using submitted Variables, and tracks item stages."
    },
    {
      "active": ["ritm", "task"],
      "label": "Step 4: Approved RITM generates Catalog Tasks (SCTASK / sc_task)",
      "note": "Fulfillment teams work SCTASK records in their group queues (e.g., Procurement, Hardware Imaging, Shipping) with submitted Variables displayed in the Variable Editor. Closing all tasks closes the RITM and REQ."
    }
  ]
}
```

## Choosing Variable types, Variable Sets, and Record Producers vs Order Guides

| Catalog Concept | Role & Key CSA Exam Rule |
|---|---|
| **Catalog Item** | Standard requestable good or service that generates **`REQ -> RITM -> SCTASK`** |
| **Record Producer** | Looks like a catalog form on the Service Portal, yet creates a **task-based record directly** (such as an `Incident` or `HR Case`) instead of `REQ`/`RITM` |
| **Order Guide** | Bundles multiple related Catalog Items (e.g., *New Employee Onboarding*: laptop + badge + VPN access) into one guided wizard using **Rule Base** logic |
| **Catalog Variables** | Questions on an item (built by `catalog_admin`). Use **Reference** for users/locations/groups and **Select Box / Choice** for fixed options so downstream Flows and approvals get clean keys rather than free-text typos |
| **Variable Sets** | Reusable collections of variables (Single-Row or Multi-Row) shared across many Catalog Items (e.g., `Requested For + Site Location`). **Warning**: editing a Variable Set immediately alters **every** Catalog Item referencing it; always inspect its dependent items first |
| **Catalog UI Policies** | Dynamically show/hide, make mandatory, or set read-only specific Variables on the catalog form, RITM, and SCTASK without scripting |

### End-to-end validation contract before publishing

```text
Catalog Item: Standard Corporate Laptop
Variables:
  - requested_for (Reference -> sys_user, inside shared Variable Set "Requester Details")
  - delivery_location (Reference -> cmn_location, inside shared Variable Set)
  - laptop_model (Select Box: Standard 14" | Engineering 16")
  - business_justification (Multi-line text; mandatory via Catalog UI Policy when Engineering 16" selected)
Test Order in TEST:
  - Verified REQ -> RITM -> Manager Approval -> SCTASK assigned to Hardware Fulfillment.
  - Confirmed Variable Editor on SCTASK displays all submitted values cleanly.
```

:::predict Distinguish before building: HR wants an employee self-service portal form titled "Report a Broken Desk Monitor" that opens a standard **`incident`** record directly (NOT a `REQ`/`RITM`). Which Service Catalog object should you build?
A **Record Producer**. Whereas a standard **Catalog Item** creates `REQ -> RITM -> SCTASK`, a **Record Producer** presents a friendly catalog variable form to end users and maps their answers directly into a target table such as `incident`.
:::

:::warning Common Service Catalog pitfalls on ServiceNow CSA
- **Using Single-Line Text variables for locations, users, or models that drive Flow routing**: user typos break conditions; use **Reference** and **Select Box** types.
- **Editing a shared Variable Set without checking which Catalog Items use it**: one accidental tweak can break five other ordering forms simultaneously.
- **Renaming a Variable's backend `Name` after Flows or Client Scripts reference it**: breaks `current.variables.<name>` and Data Pill bindings silently.
- **Confusing Catalog Items, Record Producers, and Order Guides**: Catalog Item = `REQ/RITM/SCTASK`; Record Producer = direct target table record (`incident`); Order Guide = bundled multi-item wizard.
- **Publishing a Catalog Item without running a full test checkout in TEST**: always verify approvals, generated SCTASK assignment groups, and Variable visibility inside the SCTASK Variable Editor.
:::

:::exam-lens ServiceNow CSA objective snc-4.2 Service Catalog checklist
- Trace the **`REQ (sc_request)` -> `RITM (sc_req_item)` -> `SCTASK (sc_task)`** hierarchy and contrast **Catalog Items**, **Record Producers**, and **Order Guides**.
- Configure **Catalog Variables** (`catalog_admin` role; Reference, Select Box, Yes/No, Multi-line Text), reusable **Variable Sets** (checking blast radius before edits), and **Catalog UI Policies**.
- Validate every Catalog Item with an end-to-end test checkout in sub-production confirming approvals, routing, and Variable persistence into fulfillment tasks.
:::
