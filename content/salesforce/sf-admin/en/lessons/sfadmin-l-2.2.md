---
id: sfadmin-l-2.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-2.2]
lang: en
title: Lightning pages with the Lightning App Builder
summary: "Build app, home, and record pages with templates, regions, and components that assign cleanly per app and profile."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
  - url: https://trailhead.salesforce.com/content/learn/modules/lightning_app_builder/lightning_app_builder_intro
    title: "Get Started with the Lightning App Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Lightning App Builder", "Lightning page"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief UX ticket: sales reps complain the Opportunity page feels cluttered and slow
Sales executives open an Opportunity in Lightning Experience and scroll past 60 fields across one monolithic Details block, including legal compliance checkboxes that only matter when a deal reaches `Closed Won` and partner fields that only apply to Channel deals. Meanwhile, mobile reps want key amount and next-step fields right at the top. You need to redesign the Opportunity **Lightning Record Page** using the **Lightning App Builder**, convert the record details to **Dynamic Forms**, add **component visibility filters**, and activate the page for the right App and Profile combination.
:::

## Three Lightning page types in Lightning App Builder

The **Lightning App Builder** is a drag-and-drop canvas for building custom Lightning Experience interfaces without writing code. It creates three distinct Lightning Page types:

| Page type | Primary use | Typical components |
|---|---|---|
| **App Page** | Standalone one-page app hub (for example, `Sales Ops Hub`) | Report Charts, List Views, Recent Items, custom LWCs |
| **Home Page** | Landing page when users open an App | Performance Chart, Assistant, Today's Tasks, Dashboard |
| **Record Page** | Detail view for a specific object (for example, `Opportunity`) | Highlights Panel, Tabs, Related Lists, **Dynamic Forms** |

Always keep **Page Layout** and **Lightning Record Page** roles distinct in your head. Classic Page Layouts still define the fields inside `Record Detail` (if you are not using Dynamic Forms), the order of Related Lists, Quick Actions, and Mobile & Lightning Actions. A Lightning Record Page controls the outer container layout (header, columns, tabs, accordion, report charts) and lets you place individual fields and sections directly using **Dynamic Forms**.

## Use Dynamic Forms and Dynamic Actions to cut clutter

**Dynamic Forms** upgrades a monolithic `Record Detail` block into individual **Field Section** and **Field** components that you can drag anywhere on the Lightning Record Page (including inside separate tabs or sidebars). Its biggest advantage is **conditional visibility**:

- Display the `Legal_Review_Completed__c` section **only** when `Amount >= 100000`.
- Show the `Loss_Reason__c` field **only** when `StageName = Closed Lost`.
- Hide internal discount approval notes from standard reps using a filter tied to `$User` or `$Permission` (Custom Permissions).

**Dynamic Actions** applies that same conditional logic to buttons in the **Highlights Panel**. Instead of showing every rep a wall of 14 buttons, display `Request Discount Approval` only when `Discount__c > 15` and hide `Clone` on locked historical records.

Remember one critical security caveat: **component visibility rules are UX conveniences, not security controls**. A user who lacks visibility of a field on the Lightning page can still read or edit that field via Reports, List Views, or API if their Profile or Permission Set grants Field-Level Security (FLS). Pair Dynamic Forms with proper FLS for truly sensitive data.

## Decide page activation and Dynamic Forms structure

Use this decision tree to choose the right Lightning App Builder activation scope and layout configuration for the sales team's Opportunity redesign.

```oca-lab
{
  "id": "sfadmin-l-2-2-page-assignment",
  "type": "branch",
  "title": "Choose Lightning Record Page activation scope",
  "prompt": "Select the activation option that matches each team's requirement without overwriting other apps.",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce and Lightning App Builder are trademarks of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Only the Enterprise Sales team using the Sales Console app should see the new Dynamic Forms Opportunity page; Service and SMB users must keep the existing layout. Which activation level fits best?",
      "choices": [
        {
          "label": "App, Record Type, and Profile assignment",
          "next": "visibility",
          "verdict": "best",
          "outcome": "Precise targeted rollout",
          "explain": "App, Record Type, and Profile is the most specific activation level, letting you target Enterprise Sales in Sales Console without altering Org Default."
        },
        {
          "label": "Assign as Org Default for Desktop and Phone",
          "verdict": "avoid",
          "outcome": "Impacts unintended teams",
          "explain": "Org Default changes the Opportunity page for every user across every app who lacks a more specific override."
        }
      ]
    },
    "visibility": {
      "prompt": "On the new Opportunity page, Legal asks to prevent standard reps from ever reading the Margin_Floor__c field, even in reports or API exports. What must you configure?",
      "choices": [
        {
          "label": "Remove Read access via Field-Level Security (and optionally hide on page)",
          "verdict": "best",
          "outcome": "True data security enforced",
          "explain": "FLS blocks reading Margin_Floor__c across Lightning pages, reports, list views, and APIs."
        },
        {
          "label": "Add a Dynamic Forms visibility filter for Admin Profile only",
          "verdict": "avoid",
          "outcome": "Security gap remains",
          "explain": "Visibility filters hide components on the screen only; users can still query the field in reports or via API."
        }
      ]
    }
  }
}
```

## Understand the Lightning Page activation precedence

Salesforce resolves which Lightning Record Page a user sees from **most specific to least specific**:

1. **App, Record Type, and Profile** (highest specificity).
2. **App Default** (overrides Org Default inside a specific Lightning App such as `Service Console`).
3. **Org Default** (fallback for any user without an App or Profile assignment).

During activation, you can also assign form factors independently (**Desktop**, **Phone**, or both). If a field rep complains that they see the brand-new layout on their laptop but the old layout on the Salesforce Mobile App, check whether the activation included **Phone** form factor.

:::warning Run Analyze on heavy Lightning Record Pages
Every extra component, Related List, and Report Chart on the visible landing tab adds browser load time. In Lightning App Builder, click **Analyze** to view the Page Performance score and move secondary components (such as historical notes or rarely used charts) behind inactive tabs so they load only when clicked.
:::

:::predict You create an App Page in Lightning App Builder showing a sales KPI dashboard and click **Save**. When a sales manager opens the Sales App navigation bar, the page is missing. What step was skipped?
Clicking **Save** does not publish the page to users. You must click **Activate**, select the target Lightning App(s) (and optionally Mobile navigation), and save the activation before the page appears in the app menu.
:::

## Test across desktop, mobile, and profiles

After activating the new Opportunity page in a sandbox, preview it using **View as** (Desktop and Phone previews inside Lightning App Builder) and log in as both an Enterprise Sales rep and a Service user. Confirm conditional sections appear and disappear cleanly as `StageName` and `Amount` change, verify required fields still enforce saves, and confirm Service users still see their untouched layout. Document the activation matrix in the change ticket so future page updates never accidentally overwrite an App Default.

## Optimize Lightning App Navigation and Utility Bars

Beyond individual Record Pages, the **App Manager** lets admins shape the entire **Lightning App** shell surrounding those pages: navigation style (**Standard** vs **Console**), custom brand color and logo, ordered **Navigation Items** (objects, App Pages, Dashboards, Reports), **User Profiles** allowed to access the app, and the **Utility Bar**.

Keep navigation bars focused to six to nine high-frequency tabs so users find their daily objects on one row without opening the `More` overflow menu. Place persistent helper tools (such as **Notes**, **Recent Items**, **To Do List**, **History**, or **Omni-Channel**) inside the **Utility Bar** along the bottom edge so reps can reference records or jot call summaries without losing their place on the active Opportunity.

When troubleshooting a ticket that reads "I cannot see the new App Page tab in my Sales App," verify three items in sequence: the App Page was **Activated** and added to the Sales App Navigation Items, the user's Profile has access to that Lightning App in App Manager, and any underlying custom object tabs are set to `Default On` or `Default Off` rather than `Tab Hidden` on their Profile or Permission Set.

## Plan ongoing Lightning Record Page adoption with users

After launching a redesigned Dynamic Forms Record Page, schedule a brief 15-minute walkthrough with one team champion from each department. Collect concrete feedback during the first week: which fields reps still scroll down to find, whether conditional visibility rules hide any field needed during early discovery, and whether the **Phone** form factor displays the top three decision fields clearly without excessive tapping. Track every adjustment inside a sandbox ticket and roll updates out together at the end of the sprint instead of scattering ad-hoc tweaks directly in production. Confirm that **Related List (Single)** components show the exact sort order and column set users expect before retiring any legacy Classic Page Layout assignments.

Verify mobile tab order and tablet breakpoints once more before notifying stakeholders that activation is complete.

:::exam-lens Activation hierarchy and Dynamic Forms limitations
Exam questions regularly test the three activation levels (**Org Default**, **App Default**, **App/Record Type/Profile**), the difference between **Save** and **Activate**, and the rule that **component visibility filters are UI only** (use FLS for security). Also remember **Related List (Single)** and **Dynamic Related List (Single)** let you place filtered, standalone related lists anywhere on a page.
:::
