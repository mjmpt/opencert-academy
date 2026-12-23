---
id: sfadmin-l-6.3
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.3]
lang: en
title: Sharing settings and the organisation wide defaults model
summary: "Set organisation wide defaults, role hierarchy, and sharing rules so record access matches the business structure."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management/review-data-management
    title: "Practice Data and Analytics Management (Trailhead)"
    checked: 2026-12-11
    expect: ["Practice Data and Analytics Management", "Data Import Wizard"]
  - url: https://trailhead.salesforce.com/content/learn/modules/reports-dashboards-quick-look/learn-about-reports-and-dashboards
    title: "Learn About Reports and Dashboards (Trailhead)"
    checked: 2026-12-11
    expect: ["Learn About Reports and Dashboards", "running user"]
  - url: https://help.salesforce.com/s/articleView?id=sf.admin_sharing.htm&language=en_US&type=5
    title: "Set Your Internal Organization-Wide Sharing Defaults (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Sharing Settings", "Organization-Wide Defaults", "Grant Access Using Hierarchies"]
  - url: https://help.salesforce.com/s/articleView?id=sf.security_controlling_access_using_hierarchies.htm&language=en_US&type=5
    title: "Controlling Access Using the Role Hierarchy (Salesforce Help)"
    checked: 2026-12-23
    expect: ["role hierarchy", "Sharing Settings", "custom objects"]
  - url: https://help.salesforce.com/s/articleView?id=platform.creating_and_editing_groups.htm&language=en_US&type=5
    title: "Create and Edit Public Groups (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Public Groups", "Quick Find", "Grant Access Using Hierarchies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Security design ticket: locking down customer Accounts without blocking collaboration
An organization defaults to `Public Read/Write` on Accounts and Opportunities, meaning every employee across sales, support, and contracting can view and edit every customer deal. Ahead of a SOC 2 audit, the security lead mandates locking down records to **least privilege**: reps should edit only their own Opportunities, sales managers must see their entire team's pipeline automatically, Solutions Engineers need Read access on deals in their assigned region, and one-off deal specialists need temporary access without modifying Profiles. You need to architect **OWD**, **Role Hierarchy**, **Sharing Rules**, and **Manual/Team Sharing**.
:::

## The Salesforce sharing model only opens access upward

Salesforce record-level access starts with the **most restrictive** baseline (**Organization-Wide Defaults**) and progressively **opens** access through additive layers. **No sharing rule or role can ever take access away from what OWD already grants.**

```oca-walkthrough
{
  "id": "sfadmin-l-6-3-sharing-hierarchy",
  "mode": "flow",
  "platform": "Salesforce Sharing Model",
  "title": "Layered record-access opening sequence",
  "caption": "How Salesforce starts from restrictive Organization-Wide Defaults and widens record access through Role Hierarchy, Sharing Rules, and Manual/Team Sharing.",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "owd", "label": "OWD Baseline", "sub": "Private / Public Read Only"},
    {"id": "role", "label": "Role Hierarchy", "sub": "Vertical (managers above)"},
    {"id": "rules", "label": "Sharing Rules", "sub": "Lateral (groups & roles)"},
    {"id": "manual", "label": "Manual & Teams", "sub": "Ad-hoc record exceptions"}
  ],
  "steps": [
    {"label": "1. Set OWD Baseline", "note": "Organization-Wide Defaults establish the strictest starting point: e.g., Private on Opportunity so reps see only deals they own.", "activeNodes": ["owd"]},
    {"label": "2. Grant via Role Hierarchy", "note": "Role Hierarchy opens vertical access automatically so Sales Managers inherit visibility and edit rights to records owned by subordinates.", "activeNodes": ["role"]},
    {"label": "3. Open via Sharing Rules", "note": "Owner-based or Criteria-based Sharing Rules open lateral access across sibling Roles or Public Groups (e.g., EMEA Sales to EMEA SEs).", "activeNodes": ["rules"]},
    {"label": "4. Handle Exceptions", "note": "Account/Opportunity Teams, Case Teams, and Manual Sharing grant ad-hoc record-by-record access without weakening OWD.", "activeNodes": ["manual"]}
  ]
}
```

## Choose Organization-Wide Defaults (OWD) carefully

From Setup, enter `Sharing Settings` in Quick Find and select **Sharing Settings**. In the **Organization-Wide Defaults** section, click **Edit** to configure **Internal Access** and **External Access** separately (for Experience Cloud portals):

| OWD setting | What users (other than Owner) can do | When to choose it |
|---|---|---|
| **Private** | No access (unless opened by Hierarchy, Rules, Teams, or Manual Sharing) | Confidential Opportunities, HR records, competitive Accounts |
| **Public Read Only** | View all records; edit only owned (or shared) records | Shared Account directory where reps collaborate without overwriting |
| **Public Read/Write** | View and edit all records (rarely recommended for sensitive objects) | Truly open internal reference catalogs |
| **Controlled by Parent** | Inherits access strictly from the Master-Detail parent record | Detail objects like `Invoice_Line__c` or `Contact` under Account |

Remember the golden rule for OWD: **set OWD to the most restrictive access level that any single user in the org should have.** If even one contractor or junior rep must be blocked from reading other people's Opportunities, Opportunity OWD **must** be `Private`.

## Extend access vertically with Role Hierarchy

The **Role Hierarchy** mirrors **data access needs**, not necessarily the HR org chart. Anyone sitting above another role automatically inherits Read/Edit access to standard object records owned by users below them (and on custom objects, you control whether **Grant Access Using Hierarchies** is enabled or unchecked).

Note that **Roles do not grant object CRUD permissions**. A VP sitting at the top of the Role Hierarchy still needs `Read` on Opportunity via their Profile or Permission Set to view Opportunities. Role Hierarchy controls *which rows* they can reach; Profile/Permission Sets control *which objects and fields* they can touch.

## Extend access laterally with Sharing Rules, Teams, and Manual Sharing

When peer teams on the same level of the hierarchy (for example, `EMEA Account Executives` and `EMEA Solutions Engineers`) need to collaborate, use **Sharing Rules**:

- **Owner-based Sharing Rules**: share records *owned by* Role A / Group A with Role B / Group B (for example, share Opportunities owned by `EMEA Sales` with Public Group `EMEA SEs` as Read Only).
- **Criteria-based Sharing Rules**: share records matching *field values* (for example, share Cases where `Region__c = EMEA` and `Priority = Critical` with Public Group `EMEA Incident Response`).

For one-off collaborations on a single deal, enable **Opportunity Teams**, **Account Teams**, **Case Teams**, or **Manual Sharing** (the **Share** button on a record). Remember **Restriction Rules** if an edge case genuinely requires *filtering out* a narrow subset of records even after broader sharing applies (available on supported objects like Contracts, Tasks, Events, and custom objects).

:::warning Remember sharing recalculations on large orgs
Tightening OWD from `Public Read/Write` to `Private` on an object with millions of records triggers an org-wide **sharing recalculation** that can run asynchronously for minutes or hours. Always schedule major OWD tightening inside a planned maintenance window.
:::

:::predict A company's org chart puts the CFO above the Sales VP, so the CFO can read all Opportunities. Now the company adds a confidential custom `Executive_Bonus__c` object owned by HR and wants **no managers above HR** to inherit visibility via the Role Hierarchy. What single checkbox solves this on `Executive_Bonus__c`?
In Setup Quick Find, enter `Sharing Settings`, select **Sharing Settings**, and click **Edit** in **Organization-Wide Defaults**. Uncheck **Grant Access Using Hierarchies** for `Executive_Bonus__c`. That stops vertical Role Hierarchy inheritance on that custom object (note: standard objects always keep Grant Access Using Hierarchies enabled).
:::

## Document the sharing blueprint clearly

Maintain a concise one-page table listing every major object's Internal OWD, External OWD, active Sharing Rules, and any Public Groups used. Whenever an auditor asks "who can read `Opportunity` records?", you can trace the exact path from OWD upward in seconds.

## Understand Public Groups, Queues, and Territory Management

Building maintainable **Sharing Rules** starts with **Public Groups**. From Setup, enter `Public Groups` in Quick Find and select **Public Groups**. Instead of creating ten separate Sharing Rules naming individual users who change teams every quarter, group users once into a Public Group (nesting **Roles**, **Roles and Subordinates**, other **Public Groups**, or individual **Users**) and point Sharing Rules, Report Folders, List Views, and Calendar sharing at that single group.

Keep **Public Groups** and **Queues** conceptually distinct:

- **Public Groups** are used strictly for **sharing and visibility** (Sharing Rules, Folders, List Views, Manual Sharing). A Public Group can **never** own a record.
- **Queues** are used for **record ownership and work routing** (Leads, Cases, Tasks, custom objects). Records sit owned by a Queue until a Queue member clicks **Change Owner** or accepts the work.

For complex B2B sales organizations with matrixed accounts (for example, Enterprise Healthcare Northeast vs Federal Mid-Market), **Enterprise Territory Management** extends the sharing model further by grouping Accounts and Opportunities into geographic or industry territories independently of the Role Hierarchy.

## Plan major OWD changes safely in a sandbox

Tightening **Organization-Wide Defaults** (for example, moving `Account` and `Opportunity` from `Public Read/Write` to `Private`) is one of the highest-impact administrative changes in Salesforce. Before touching production Sharing Settings:

1. **Inventory every integration and reporting dependency**: confirm headless API users, Middleware accounts, and Executive Dashboard **Running Users** keep access to the records they need after OWD tightens.
2. **Build and test Sharing Rules in a Full Copy Sandbox**: create the required **Public Groups**, **Owner-based Sharing Rules**, and **Criteria-based Sharing Rules** in the sandbox first, then log in as every major persona (Sales Rep, Sales Manager, SE, Support Agent, Partner Manager) to verify both expected access and blocked access.
3. **Communicate the maintenance window**: notify business leaders of expected **sharing recalculation** duration and verify key **Reports and Dashboards** after recalculation finishes.
4. **Document the exact rollback path**: capture screenshots or metadata exports of prior OWD settings and Sharing Rules before executing the change ticket.

Keep a simple annual **Access & Sharing Review** on the admin calendar where department heads sign off on every Public Group, Sharing Rule, and `View All` / `Modify All` Permission Set. Combining least-privilege OWD baselines with scheduled reviews keeps the org audit-ready across SOC 2, ISO, and customer security questionnaires.

When onboarding a new regional subsidiary, reuse existing **Public Group** and **Sharing Rule** templates rather than inventing ad-hoc one-off grants for every role.

:::exam-lens Separate CRUD/FLS from Record Sharing
Always split access problems in two: **Profile / Permission Sets** govern *object CRUD and Field-Level Security* (what you can do to the object); **OWD / Role Hierarchy / Sharing Rules / Teams / Manual Sharing** govern *record-level visibility* (which specific rows you can see). Remember **OWD is additive-only** and **Grant Access Using Hierarchies** can be unchecked on custom objects only.
:::
