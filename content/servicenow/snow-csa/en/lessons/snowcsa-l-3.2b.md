---
id: snowcsa-l-3.2b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.2]
lang: en
title: "Form templates and advanced form configuration"
summary: "Use form templates to prefill new records consistently and apply advanced layout choices such as dual column sections and view rules."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/configure-form-layout.html
    title: "Configuring the form layout (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Create sections on forms to help group related fields together"]
  - url: https://www.servicenow.com/docs/r/platform-administration/basic-form-administration.html
    title: "Form configuration (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Form configuration involves changing the form layout"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Service Desk Standardization Request: Consistent Starting Fields Without Locking Urgent Overrides
New network incidents arrive with mismatched categories and missing assignment groups because analysts populate fields from memory. The team lead wants a one-click starting template for routine site network incidents that still allows analysts to override Impact or Urgency during major outages. Knowing what **Form Templates**, **View Rules**, **Form Layout**, **UI Policies**, and **Business Rules** each control keeps every requirement in the exact right layer.
:::

## Comparing Form Templates against enforcement layers

| Platform Tool | Sets Starting Values? | Enforces Rules on Submit? | Affects Existing Records? |
|---|---|---|---|
| **Form Template (`sys_template`)** | **Yes** (one-click prefill via Template Bar) | **No** (user can edit any prefilled field) | **No** |
| **Form Layout / View** | No | No (display order & columns only) | Display only (never mutates data) |
| **UI Policy** | Can clear values / set Mandatory, Read-only, Visible | **Client-side on the form** | Only when opened & saved in UI |
| **Data Policy / Business Rule** | Business Rules can populate values server-side | **Server-side across UI, API, and imports** | When records are inserted/updated |

### What Form Templates do well (and what they never do)

A **Form Template** (applied from the **Template Bar** toggled via the form header `More Options > Toggle Template Bar`) prefills repeatable field combinations (`Category = Network`, `Assignment group = Network Operations`, `Short description` prefix) on new records. Templates remove repetitive typing while preserving human judgment:
- Users can still adjust `Impact`, `Urgency`, or `Caller` before submitting.
- Editing a template **never retroactively modifies existing records**.
- Templates can be scoped by **User**, **Group**, or **Global** visibility, and should be reviewed whenever categories or groups change so stale defaults do not route tickets into retired queues.
- Because `sys_template` records store static field values (`sys_id` references or choice strings), verify that referenced groups and categories exist identically across DEV, TEST, and PROD before enabling a global template.

### Form Templates vs UI Policy vs Data Policy vs Business Rules

CSA scenario questions routinely contrast these four mechanisms when stakeholders ask for "defaults, required fields, and validation":

- **Form Template (`sys_template`)**: user-triggered or click-applied field preset on the form; optional, flexible, and applied only when selected (no enforcement).
- **UI Policy (`sys_ui_policy`)**: client-side browser logic that dynamically makes fields **mandatory**, **read-only**, or **visible/hidden** as users edit a form interactively. UI Policies do **not** run when records arrive via REST API, Import Set, or background script.
- **Data Policy (`sys_data_policy2`)**: server-side rule enforcing **mandatory** or **read-only** constraints everywhere (Interactive UI, Workspace, Import Sets, REST/SOAP APIs, and list edits). Enable **"Use as UI Policy on client"** to give instant visual feedback in the browser *and* guaranteed server enforcement.
- **Business Rule (`sys_script`)**: server-side automation running before, after, async, or on display during database operations (`insert`, `update`, `delete`, `query`), capable of complex cross-table calculations or `current.setAbortAction(true)` validation.

## Advanced layout density, multiple views, and View Rules

- **Single-column vs two-column sections**: Form Design lets administrators organize sections into 1-column (ideal for wide text fields like `Description`, `Work notes`, and guided beginner workflows) or 2-column layouts (reduces vertical scrolling for experienced agents working dense metadata fields). Review density choices with the process owner in TEST.
- **Multiple views over one table**: a single `incident` table serves `Default view` (ITIL agents), `Self Service` (end users), `Major Incident` (incident commanders), and `Workspace` views simultaneously. Always name the exact view in every change ticket so edits for managers never strip fields away from Tier-1 agents.
- **View Rules (`sysrule_view`)**: force a specific Form View automatically whenever defined record conditions match (for example opening every `Major Incident` record in the `Major Incident` view without relying on users to switch views manually). Note that View Rules evaluate before the form renders and override manual view switching when active conditions match.

## Separating form layout problems from submit rejections

When a user says "I cannot submit this form," diagnose across layers before editing layouts:
1. **Missing field on screen** -> check **Form View / Form Layout** or **Personalize Form** (user gear icon). Note that a mandatory field hidden by an accidental Personalize Form change or view mismatch still blocks save.
2. **Field turns read-only, hidden, or mandatory dynamically** -> check **UI Policies** and **Client Scripts** (including conflicting UI Policy order numbers where two policies target the same field).
3. **Server rejects save with a red banner or API error** -> check **Data Policies**, **Business Rules (`current.setAbortAction(true)`)**, and **ACLs (`write`/`create`)**. Always impersonate the affected user role in TEST rather than debugging solely as `admin`, because `admin` can bypass ACL write checks that block standard analysts.

### Worked triage example: Why a mandatory field bypass happened via REST API

Suppose an Incident Management lead reports that 18 integrations tickets arrived yesterday with blank `Resolution notes` even though `Resolution notes` is marked mandatory in a **UI Policy** when `State = Resolved`. Why did those tickets save?

Because **UI Policies run only in the user's browser**, REST API payloads, Transform Maps, and background scripts skip client-side UI Policy validation completely. Converting that requirement into a **Data Policy (`sys_data_policy2`)** with **"Use as UI Policy on client"** checked solves both paths at once: agents still see the red mandatory asterisk in Next Experience and Core UI forms, and the platform server enforces the identical rule on every REST insert, Import Set transform, and list edit.

### Exam-option differentiation: View Rules vs Personalize Form vs Templates

- Need every `Major Incident` to open automatically in a specialized layout regardless of which view the user opened previously -> create a **View Rule (`sysrule_view`)**.
- Need to let an individual agent hide optional fields for their own screen only -> use **Personalize Form** (`sys_user_preference`).
- Need one-click reusable default values (`Category`, `Assignment group`, `Impact`) that agents can still edit before saving -> publish a **Form Template (`sys_template`)**.

```text
Template contract recorded in ticket:
- Name: Network Incident (Branch Default)
- Visibility: Group (Service Desk & Network Operations)
- Prefills: Category=Network, Assignment group=Network Operations
- Human-reviewed before submit: Caller, Impact, Urgency, Short description
- Verified: Override Impact=1 succeeds; existing incidents untouched.
```

:::predict Predict before configuring: a stakeholder asks for a template that prevents agents from submitting any P1 incident without an approved Business Service selected. Is a Form Template enough?
**No.** A Form Template only **prefills starting values** and never blocks submission if a field is left blank or cleared. Pair the template with a **UI Policy** (client-side mandatory on the form) or a **Data Policy** (enforced across forms, lists, imports, and APIs) to guarantee `Business service` is populated before save.
:::

:::warning Common form template and advanced layout pitfalls
- **Expecting a Form Template to enforce mandatory fields or read-only rules**: templates only prefill defaults; use UI Policies or Data Policies for enforcement.
- **Hard-coding high-risk fields like `Impact = 1 (High)` inside a routine template**: causes accidental P1 escalations when busy analysts forget to adjust defaults.
- **Forgetting to update Form Templates after renaming or retiring an Assignment Group**: silently routes new incidents into inactive groups.
- **Editing `Default view` when a manager asks for a custom executive form**: create or edit a dedicated view (and optionally attach a View Rule) instead of removing fields agents rely on daily.
- **Trying to fix a server-side save rejection in Form Design**: inspect Data Policies, Business Rules, and ACLs whenever the form blocks submission.
:::

:::exam-lens ServiceNow CSA objective snc-3.2 templates & views checklist
- Create and scope **Form Templates** (Template Bar, User/Group/Global visibility) and explain their boundary: prefill starting values only, zero retroactive edits, zero submit enforcement.
- Configure 1-column vs 2-column sections, manage audience-specific **Views**, and use **View Rules** to apply views automatically by condition.
- Separate visual layout issues from **UI Policies**, **Client Scripts**, **Data Policies**, **Business Rules**, and **ACLs** when troubleshooting submit behavior.
:::
