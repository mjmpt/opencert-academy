---
id: sfadmin-l-6.3b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.3]
lang: en
title: Troubleshooting record access and sharing failures
summary: "Diagnose why users can or cannot see records by walking defaults, hierarchy, rules, and field access in order."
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
    expect: ["Sharing Settings", "Organization-Wide Defaults", "Private"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escalation ticket: a sales rep says "I cannot edit this Account or see its Margin field"
Two access tickets hit the admin queue during quarter close. Ticket A: a regional sales rep can open Acme Corp Account but gets an error trying to edit it (and cannot see the custom `Discount_Approval__c` field). Ticket B: a partner manager insists they should see a colleague's Opportunity because they sit in the same `Sales Team` Public Group, yet the deal does not appear in search or reports. You need to diagnose access **layer by layer** using **Sharing Hierarchy**, **Profile/Permission Sets**, and **FLS**.
:::

## A four-step diagnostic sequence for every access ticket

Never randomly grant `Modify All` to close an access ticket. Follow a repeatable four-step sequence from broadest gate to narrowest gate:

1. **Check Object CRUD (Profile + Permission Sets)**: can the user `Read` / `Create` / `Edit` / `Delete` that object at all? If `Edit` is unchecked on the user's Profile and all assigned Permission Sets, **no sharing rule in the world will let them edit the record**.
2. **Check Record-Level Sharing (Sharing Hierarchy)**: open the specific record as an Admin and click **Sharing Hierarchy** (available in Lightning). Salesforce displays every user and group with access to that exact record and explains *why* they have access (`Owner`, `Role Hierarchy`, `Sharing Rule`, `Account Team`, `Manual Share`).
3. **Check Field-Level Security (FLS) & Page Layout / Dynamic Forms**: if the user can open and edit the record itself, yet one specific field is invisible or read-only, check FLS (`Read`/`Edit`) on their Profile and Permission Sets, then check whether the field is marked read-only on the Page Layout or hidden by a Dynamic Forms visibility rule.
4. **Check Session / License / Record Type / Restriction Rules**: confirm the user's **User License** allows the object, their Profile/Permission Set grants the target **Record Type**, and no **Restriction Rule** filters out the record.

| User symptom | Check first | Likely missing grant |
|---|---|---|
| "Object tab is completely missing or Insufficient Privileges" | Object CRUD + Tab Settings | Missing `Read` on Profile/Permission Set or Tab Hidden |
| "I can see other deals, just not *this* specific deal" | **Sharing Hierarchy** on that record | Missing Owner, Role, Sharing Rule, or Team membership |
| "I can read this Account, but the Edit button fails" | Effective Access (Intersection) | Object `Edit` missing **or** Sharing grants `Read Only` |
| "I can edit the record, but one field is missing/locked" | **FLS** + Page Layout + Dynamic Forms | Missing `Read`/`Edit` FLS on that field |
| "I can view the field on screen, why is it blank in my report?" | FLS vs Report Type | Field excluded from Custom Report Type or read-only FLS missing |

## Remember the intersection rule for effective edit access

A crucial Salesforce principle catches many admins off guard: **effective access to a record is the MOST restrictive result between Object Permissions (CRUD) and Record-Level Sharing.**

- If your **Profile/Permission Set** gives `Read` only (no `Edit`) and a **Sharing Rule** gives `Read/Write`, you get **`Read Only`**.
- If your **Profile/Permission Set** gives `Read/Edit` and **OWD** is `Public Read Only` (no higher sharing), you get **`Read Only`** on records you do not own.
- Only when **both** Object CRUD (`Edit`) **and** Record Sharing (`Read/Write`) allow editing can the user actually save changes.

## Audit record access and FLS in a simulated policy lab

Evaluate how CRUD, Record Sharing, and FLS interact together before modifying a user's access in production.

```oca-lab
{
  "id": "sfadmin-l-6-3b-access-audit",
  "type": "policy",
  "title": "Troubleshoot Account Edit and Field-Level Security access",
  "prompt": "Enable only the minimum access rules so the regional rep can read Accounts, edit their assigned Accounts, and read (not edit) Margin_Percent__c, while keeping Delete denied.",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "rules": [
    {
      "id": "crud-account-read",
      "effect": "ALLOW",
      "subject": "regional_rep",
      "action": "account:Read",
      "resource": "Account",
      "enabled": true
    },
    {
      "id": "share-account-rw",
      "effect": "ALLOW",
      "subject": "regional_rep",
      "action": "account:Edit",
      "resource": "Account/Owned",
      "enabled": false
    },
    {
      "id": "fls-margin-read",
      "effect": "ALLOW",
      "subject": "regional_rep",
      "action": "field:Read",
      "resource": "Account.Margin_Percent__c",
      "enabled": false
    },
    {
      "id": "legacy-delete-account",
      "effect": "ALLOW",
      "subject": "regional_rep",
      "action": "account:Delete",
      "resource": "Account",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Rep opens an assigned Account record",
      "subject": "regional_rep",
      "action": "account:Read",
      "resource": "Account",
      "expect": "ALLOW",
      "explain": "Object Read and record access allow opening the Account."
    },
    {
      "label": "Rep edits BillingPhone on their assigned Account",
      "subject": "regional_rep",
      "action": "account:Edit",
      "resource": "Account/Owned",
      "expect": "ALLOW",
      "explain": "Both Object Edit CRUD and Owner Read/Write sharing must be enabled."
    },
    {
      "label": "Rep views Account.Margin_Percent__c",
      "subject": "regional_rep",
      "action": "field:Read",
      "resource": "Account.Margin_Percent__c",
      "expect": "ALLOW",
      "explain": "Enable Read FLS on Margin_Percent__c without granting Edit FLS."
    },
    {
      "label": "Rep attempts to delete an Account record",
      "subject": "regional_rep",
      "action": "account:Delete",
      "resource": "Account",
      "expect": "DENY",
      "explain": "Disable the legacy Delete rule so Accounts cannot be deleted by reps."
    }
  ]
}
```

## Watch out for implicit sharing and View All / Modify All

Two subtle behaviors explain "mystery access" during audits:

- **Implicit sharing**: a user who owns or is shared on a child `Opportunity` or `Case` automatically receives **Read** access to its parent `Account`. Conversely, an Account owner may automatically receive access to child Contacts/Opportunities/Cases depending on Role settings.
- **`View All` / `Modify All` (object-level) and `View All Data` / `Modify All Data` (system-level)**: these permissions **bypass OWD, Role Hierarchy, Sharing Rules, and Teams completely**. Reserve them strictly for System Administrators and vetted integration users.

:::warning Login As hides nothing, but Admin view hides everything
Never verify an access fix using your own System Administrator session. Enable **Administrators Can Log in as Any User** (where permitted by compliance), click **Login** beside the affected user, and confirm both the exact failing action (now succeeding) and a restricted neighbor action (still blocked).
:::

:::predict A rep's Profile grants `Read` and `Edit` on `Opportunity`, and Opportunity OWD is `Private`. The rep belongs to a **Sharing Rule** granting `Read Only` on EMEA Opportunities. Can the rep edit an EMEA Opportunity owned by a colleague?
No. Effective access is the intersection of Object CRUD and Record Sharing. Although their Profile allows `Edit` on the Opportunity object, the Sharing Rule opens that specific record as `Read Only`, blocking edits.
:::

## Close access tickets with exact Sharing Hierarchy proof

Record the `Sharing Hierarchy` reason line, the Permission Set or Group updated, and the Login As verification timestamp inside the ticket. Every clean audit makes the next SOC 2 review painless.

## Inspect Sharing Table anatomy and avoid over-privileged fixes

When an admin is pressed for time during quarter close, the temptation to check `Modify All` on a Profile or bump someone's Role up to `VP of Sales` is real. Resist both shortcuts:

- Granting `Modify All` on Account exposes every customer contract across every region to deletion and mass editing, failing SOC 2 audits immediately.
- Bumping a rep up the **Role Hierarchy** grants them visibility into *every* subordinate's private deals across the entire tree, not just the single Account they needed.

Instead, match the fix precisely to the failing gate:

- Missing object tab/CRUD -> add the scoped **Permission Set**.
- Missing single field -> grant `Read` (or `Edit`) **FLS** on a Permission Set.
- Missing access to one specific Account/Opportunity -> add them to the **Account/Opportunity Team** or grant a **Manual Share**.
- Missing access to all records matching a region or segment -> adjust the **Public Group** membership or **Criteria-based Sharing Rule**.

Also remember a subtle **Record Type** symptom: if a user can edit existing Opportunities but cannot click **New** to create a specific type of Opportunity, check **Record Type assignments** on their Profile and Permission Sets.

## Check External Access and Experience Cloud sharing separately

In orgs hosting customer or partner portals (**Experience Cloud**), access tickets occasionally come from **external users** who cannot see their own Cases or Contracts. Salesforce maintains **External Organization-Wide Defaults** separately from **Internal Organization-Wide Defaults**. From Setup, enter `Sharing Settings` in Quick Find, open **Sharing Settings**, and review **Organization-Wide Defaults** before changing external access. Keep External OWD at `Private` unless an object has an explicit public-sharing requirement.

External users typically gain record access through **Sharing Sets** (matching the external user's `Contact.AccountId` to the Case or Asset `AccountId`), **Share Groups**, or **External Sharing Rules**. When diagnosing a portal user's access ticket, verify their **Community/Experience Profile or Permission Set**, confirm the **External OWD**, check the **Sharing Set** mapping, and test using **Log in to Experience as User** directly from the Contact detail page.

Whenever a ticket involves a user who recently switched departments or territories, verify **three stale carryovers** right away: old **Public Group** memberships, old **Queue** memberships, and old **Permission Set** assignments from their previous role. Removing stale privileges prevents silent access sprawl while keeping the user's new role focused cleanly on least privilege.

:::exam-lens Use Sharing Hierarchy and remember the CRUD + Sharing intersection
On troubleshooting questions, always check **both** Object CRUD (**Profile / Permission Sets**) and Record Sharing (**Sharing Hierarchy**). Remember that `View All`/`Modify All` bypass sharing, **implicit sharing** gives child-record owners Read access to parent Accounts, and **FLS** explains single-field visibility gaps.
:::
