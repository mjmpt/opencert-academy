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
Employees ordering a standard laptop must answer an irrelevant "wall network jack" question on wireless builds, type free-text office locations that break routing, and wait days because approvals point to a retired group. Redesigning the Catalog Item with proper **Variable types**, reusable **Variable Sets**, **Catalog UI Policies**, **User Criteria**, and end-to-end **`REQ -> RITM -> SCTASK`** verification turns requests into clean, automated fulfillment.
:::

## How a Service Catalog order generates `REQ -> RITM -> SCTASK`

Submitting a Service Catalog order creates a three-tier record hierarchy (each table extending `task`) that carries submitted **Catalog Variables** cleanly into approvals and fulfillment tasks. Understanding how those three tables relate helps you troubleshoot stuck requests, design cleaner fulfillment flows, and separate shopping-cart totals from individual task queues.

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

At checkout, ServiceNow keeps the cart container distinct from each ordered deliverable. The **`sc_request` (REQ)** record stores the overall order number, the requester (`requested_for`), and aggregate price or delivery status. Underneath that REQ, ServiceNow creates one **`sc_req_item` (RITM)** record for each item and quantity unit ordered, attaching the user's submitted Variable answers to that specific RITM. Because the RITM owns the associated **Flow** (or legacy workflow / execution plan), one cart containing a laptop and a software license can route the laptop through Hardware Provisioning while routing the license through Software Asset Management independently.

Each RITM tracks its visible progress through **Stages** (such as *Waiting for Approval*, *Fulfillment*, *Delivery*, and *Completed*), giving employees accurate tracking on Service Portal without exposing internal group names. Once approvals succeed, the Flow generates one or more **`sc_task` (SCTASK)** records assigned to fulfillment teams. Note that Variables are stored in question-answer tables (`sc_item_option` and `sc_item_option_mtom`) rather than as physical columns on `sc_req_item`. To let fulfillers see and edit those answers inside a task, the **Variable Editor** formatter must be present on the RITM and SCTASK form layouts, and each Variable's **Global** checkbox (or Flow task-variable selection) determines whether the answer appears on downstream Catalog Tasks.

### Delegating catalog ownership safely

Catalog administration follows clear permission boundaries so business owners can maintain items without gaining platform-wide `admin` power:

- **`catalog_admin`**: full control over Service Catalog configuration, categories, Catalog Items, Variables, Variable Sets, Catalog UI Policies, and User Criteria across catalogs.
- **`catalog_manager`**: manages specific catalogs and their categories as assigned on the catalog record, plus approves item publication within those catalogs.
- **`catalog_editor`**: maintains items and categories inside assigned catalogs or categories without changing global catalog properties.

Granting `catalog_admin` or `catalog_editor` rather than full `admin` keeps HR or Facilities item owners away from core security tables, ACL definitions, and system scripts while still letting them maintain forms and fulfillment descriptions.

## Choosing Variable types, Variable Sets, and Record Producers vs Order Guides

Choosing the right catalog artifact and Variable type prevents brittle workarounds in Flows, approvals, and reports. Free-text boxes encourage spelling errors that break condition checks, whereas structured references carry reliable `sys_id` keys straight into automation.

| Catalog Concept | Role & Key CSA Exam Rule |
|---|---|
| **Catalog Item** | Standard requestable good or service that generates **`REQ -> RITM -> SCTASK`** |
| **Record Producer** | Looks like a catalog form on the Service Portal, yet creates a **task-based record directly** (such as an `Incident` or `HR Case`) instead of `REQ`/`RITM` |
| **Order Guide** | Bundles multiple related Catalog Items (e.g., *New Employee Onboarding*: laptop + badge + VPN access) into one guided wizard using **Rule Base** logic and **Cascade Variables** |
| **Catalog Variables** | Questions on an item (built by `catalog_admin`). Use **Reference** for users/locations/groups and **Select Box / Choice** for fixed options so downstream Flows and approvals get clean keys rather than free-text typos |
| **Variable Sets** | Reusable collections of variables (Single-Row or Multi-Row) shared across many Catalog Items (e.g., `Requested For + Site Location`). **Warning**: editing a Variable Set immediately alters **every** Catalog Item referencing it; always inspect its dependent items first |
| **Catalog UI Policies** | Dynamically show/hide, make mandatory, or set read-only specific Variables on the catalog form, RITM, and SCTASK without scripting |

### Matching Variable types to downstream automation

When designing Variables for an item, evaluate how approvals, Flows, and fulfillment teams will read the answer:

- **Reference**: binds directly to a platform table such as `sys_user`, `cmn_location`, or `sys_user_group`. Always pair Reference Variables with a **Reference Qualifier** (for example, `active=true`) so requesters cannot pick deactivated accounts, retired locations, or empty assignment groups.
- **Select Box / Lookup Select Box**: constrains inputs to predefined choices or table lookups with stable backend values. When a Flow branches on *Standard 14"* versus *Engineering 16"*, a Select Box prevents case mismatches or typos.
- **Yes / No and CheckBox**: captures clean Boolean conditions. Use **Yes / No** when the user must explicitly choose one option (or set a default), and group related **CheckBox** fields under a **Label** variable when multiple independent add-ons apply.
- **Multi-Row Variable Set (MRVS)**: replaces duplicate numbered questions (such as `port_1`, `port_2`, `port_3`) with an inline mini-table where requesters can add one or more structured rows (for example, firewall source, destination, and TCP port). Single-Row Variable Sets fit flat metadata like `Requested For` and `Cost Center`, while MRVS fits repeating line items.
- **Masked**: obscures sensitive inputs such as temporary PINs or confidential tokens on screen instead of storing plain visible text on the form.

### Controlling visibility and dynamic form behavior

Two separate mechanisms govern what requesters see before checkout versus during form completion:

1. **User Criteria (`Available For` / `Not Available For`)**: controls **who can view and order** a Catalog Item or Category based on department, location, company, group, role, or script. Keeping an executive-only hardware item restricted via User Criteria removes it cleanly from unauthorized employees' search results without custom ACL hacks.
2. **Catalog UI Policies and Catalog Client Scripts**: control **field behavior inside the open form**. Prefer declarative **Catalog UI Policies** (configured with `Applies on a Catalog Item view`, `Applies on Requested Items`, and `Applies on Catalog Tasks` checkboxes plus `Reverse if false`) for hiding, requiring, or locking Variables. Reserve **Catalog Client Scripts** (`onLoad`, `onChange`, `onSubmit`) for tasks UI Policies cannot perform cleanly, such as validating that a requested start date is at least five business days in the future or auto-populating a manager's email via `GlideAjax`.

Notice a common execution trap: if a Catalog UI Policy makes a hidden Variable mandatory while leaving it hidden, or if two Catalog UI Policies share the same `Order` and toggle the same Variable in opposite directions, the browser blocks submission with an invisible required-field error. Keep UI Policy `Order` values distinct and verify visibility together with mandatory flags.

### End-to-end validation contract before publishing

Before promoting any Catalog Item via an Update Set, run an illustrative verification checklist in a sub-production test instance (`TEST`) using a non-admin impersonated requester so ACLs, User Criteria, and Flow permissions behave realistically:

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

Inspect **both** paths: submit one Standard 14" request (confirming `business_justification` stays hidden and optional) and one Engineering 16" request (confirming `business_justification` becomes mandatory and appears inside the SCTASK Variable Editor). Also verify that cancelling or closing all SCTASKs updates the parent RITM stage and closes the REQ as intended rather than leaving an orphaned open Request.

:::predict Distinguish before building: HR wants an employee self-service portal form titled "Report a Broken Desk Monitor" that opens a standard **`incident`** record directly (NOT a `REQ`/`RITM`). Which Service Catalog object should you build?
A **Record Producer**. Whereas a standard **Catalog Item** creates `REQ -> RITM -> SCTASK`, a **Record Producer** presents a friendly catalog variable form to end users and maps their answers directly into a target table such as `incident`.
:::

:::warning Common Service Catalog pitfalls on ServiceNow CSA
- **Using Single-Line Text variables for locations, users, or models that drive Flow routing**: user typos break conditions; use **Reference** and **Select Box** types with Reference Qualifiers.
- **Editing a shared Variable Set without checking which Catalog Items use it**: one accidental tweak can alter five other ordering forms simultaneously; inspect the **Catalog Items** related list on the Variable Set first.
- **Renaming a Variable's backend `Name` after Flows or Client Scripts reference it**: breaks `current.variables.<name>`, Record Producer `producer.<name>` mappings, and Flow Data Pill bindings silently.
- **Confusing Catalog Items, Record Producers, and Order Guides**: Catalog Item = `REQ/RITM/SCTASK`; Record Producer = direct target table record (`incident`); Order Guide = bundled multi-item wizard using Rule Base and Cascade Variables.
- **Leaving `Applies on Catalog Tasks` unchecked or omitting the Variable Editor on the task form**: fulfillers receive an SCTASK with zero visibility into what the requester ordered.
- **Publishing a Catalog Item without running a full test checkout as an ordinary user in TEST**: always impersonate a standard employee to test User Criteria, approvals, generated SCTASK assignment groups, and Variable persistence.
:::

:::exam-lens ServiceNow CSA objective snc-4.2 Service Catalog checklist
- Trace the **`REQ (sc_request)` -> `RITM (sc_req_item)` -> `SCTASK (sc_task)`** hierarchy and contrast **Catalog Items**, **Record Producers**, and **Order Guides**.
- Configure **Catalog Variables** (`catalog_admin` role; Reference with Reference Qualifiers, Select Box, Yes/No, Multi-line Text), reusable **Variable Sets** (Single-Row vs Multi-Row, checking dependent items before edits), **User Criteria**, and **Catalog UI Policies**.
- Validate every Catalog Item with an end-to-end test checkout in sub-production confirming approvals, routing, and Variable persistence into fulfillment tasks.
:::
