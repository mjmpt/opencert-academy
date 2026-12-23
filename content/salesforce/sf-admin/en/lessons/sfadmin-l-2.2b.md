---
id: sfadmin-l-2.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-2.2]
lang: en
title: Flexipages, assignments, and page governance
summary: "Govern Flexipage assignments, troubleshoot blank pages, and keep app and profile assignments auditable after releases."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/lightning_app_builder/lightning_app_builder_intro
    title: "Get Started with the Lightning App Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Lightning App Builder", "Lightning page"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Governance ticket: broken flexipages after a sandbox-to-production deployment
After a busy quarter where three admins edited Account and Case Lightning pages directly in production, one sales team reports their Activity Timeline disappeared and a regional team sees an outdated Home page instead of the new Q4 dashboard. A quick look in Setup reveals eleven near-duplicate Account FlexiPages named `Account_Record_Page_v2`, `Account_Record_Page_NEW`, and `Account_Final`. You need to understand how Lightning Pages are stored as `FlexiPage` metadata, audit active assignments, clean up dead versions safely, and establish a repeatable sandbox-to-production governance flow.
:::

## FlexiPages are the metadata behind Lightning Pages

Under the hood, every Lightning Page created in Lightning App Builder is stored as **`FlexiPage`** metadata. You can inspect, search, deploy, and version-control FlexiPages inside Change Sets, Salesforce CLI (SFDX), and Git repositories just like custom objects or Flows.

When you add a FlexiPage to an Outbound Change Set (under the **Lightning Page** component type), check what dependencies it references. A FlexiPage often depends on custom fields, **Custom Actions**, **Quick Actions**, **Lightning Web Components**, **Report Charts**, and **Permission Sets** referenced inside visibility filters. If you forget to include a referenced custom field or Custom Permission in the Change Set, the production deployment fails during validation with a clear missing-component error.

| Component inside FlexiPage | Must be in target org or Change Set? | Typical failure if missed |
|---|---|---|
| Custom Field (Dynamic Forms) | Yes | Deployment fails: invalid field reference |
| Custom Permission (visibility filter) | Yes | Visibility rule breaks or deployment fails |
| Lightning Web Component / Aura | Yes | Missing component error during validation |
| Report (used in Report Chart) | Yes (and shared folder) | Chart renders empty or fails to load |
| App Assignment / Activation | Re-verified post-deploy | Page deploys inactive or misses expected App/Profile |

Always validate Change Sets in production using **Validate Only** (or a Full Copy Sandbox dry run) before the scheduled deployment window.

## Audit assignments before retiring old FlexiPages

Never delete a FlexiPage blindly just because its label says `OLD` or `Copy`. An overlooked regional Profile or niche Record Type may still point directly to it.

Follow this safe retirement checklist in Setup > User Interface > Lightning App Builder:

1. Open the candidate FlexiPage and click **Activation** (without clicking Save on changes) to inspect its exact **Org Default**, **App Default**, and **App, Record Type, and Profile** assignments.
2. Check **Lightning Apps** in App Manager to confirm no App Page is still referenced inside an active app's navigation items.
3. Click **Where is this used?** if available, or inspect metadata references in VS Code/Salesforce CLI to verify no Flow, tab, or utility bar points to the FlexiPage.
4. Rename or clone the current production backup label before deleting or overwriting, and record the previous active FlexiPage API name in your change ticket so rollback takes under two minutes.

## Prevent page sprawl with naming standards and App Defaults

The eleven duplicate Account pages in the brief happened because admins cloned the page for every minor tweak instead of using **Dynamic Forms** visibility rules or managing versions in a sandbox + Git.

Adopt four lightweight governance rules for every org:

- **One naming convention**: use `<Object>_<Audience>_<Purpose>` (for example, `Account_Sales_RecordPage`, `Case_SupportConsole_RecordPage`). Ban suffixes like `v2`, `new`, `final`, or initials.
- **Prefer conditional visibility over cloned pages**: use one unified Record Page with Dynamic Forms filters when two teams share 80% of the same layout. Clone a separate FlexiPage only when the overall column layout, tabs, and components differ fundamentally.
- **Always maintain a clean Org Default**: ensure every major object and Home Page has a working fallback page so new Profiles or newly created Apps never land on an empty or broken layout.
- **Edit in sandbox, deploy forward**: ban casual direct edits on active production FlexiPages outside approved emergency hotfix tickets.

## Recover quickly when a page assignment breaks

When a team opens a ticket saying "my Activity Timeline vanished" or "I see the wrong Home page," resist the urge to rebuild components from scratch immediately. Diagnose in three fast steps:

1. Confirm the **exact App**, **Record Type**, and **Profile** of the affected user (remember an App Default overrides Org Default, and App + Record Type + Profile overrides both).
2. Open the assigned FlexiPage in Lightning App Builder and check whether the missing component is actually still on the canvas but hidden by a **Component Visibility** filter (for example, a changed Profile name or Custom Permission) or removed only for the **Phone** form factor.
3. If someone accidentally overwrote the active assignment, restore the previous FlexiPage via **Activation** and verify the affected user sees the change after a browser refresh.

:::warning Moving a component to an inactive tab changes load behavior and visibility
If a support team says their `SLA Clock` disappeared from the right sidebar, check whether it was dragged inside an inactive tab or accordion section during a cleanup pass. Also confirm any **Dynamic Related List** filters do not exclude all records for that team's region.
:::

:::predict An admin deploys an updated `Case_Support_RecordPage` FlexiPage from a sandbox to production using a Change Set, and the deployment succeeds. Yet support agents still see the previous layout when opening Cases. What is the first thing to check?
Verify the **Lightning Page Activation** assignments in production. The deployed FlexiPage may be inactive, or an existing **App, Record Type, and Profile** assignment may still point to the older FlexiPage with higher specificity than the updated Org Default or App Default.
:::

## Document a release-ready FlexiPage matrix

Keep a single living table in your admin wiki listing each core object (`Account`, `Contact`, `Opportunity`, `Case`, `Home`), its **Org Default** FlexiPage API name, any **App Defaults**, and any **App/Record Type/Profile** overrides alongside the business owner and last change ticket. When a Salesforce release or team reorganization arrives, that matrix turns a chaotic afternoon of guessing into a five-minute impact review.

## Coordinate release updates and Sandbox-to-Production promotion

Major Salesforce releases (Spring, Summer, Winter) regularly introduce new Lightning App Builder features such as dynamic related list filters, responsive columns, and conditional formatting rules. Test upcoming updates inside a **Preview Sandbox** during the sandbox preview window before they land in production.

When promoting a modified `FlexiPage` through **Outbound Change Sets**:

1. Click **Add** under **Lightning Page** and select the updated FlexiPage.
2. Click **View/Add Dependencies** to pull in newly created custom fields, Custom Permissions, Quick Actions, and Lightning Web Components referenced inside the page.
3. Exclude unrelated objects or draft Flows that are not ready for release.
4. Run **Validate Only** in production (or a staging Full Copy Sandbox) to confirm zero missing references before deploying during the approved change window.

Keeping your production FlexiPage backups and naming conventions clean means any future rollback takes minutes rather than hours.

Keep a simple release log noting the API name, deployment date, Change Set or pull-request reference, and owning business lead for every production FlexiPage update. That lightweight log gives new administrators instant history whenever a layout question arises months later.

:::exam-lens FlexiPage dependencies and activation checks
Remember that Lightning Pages are **FlexiPage** metadata components in Change Sets; always verify dependent fields, Custom Permissions, and components deploy alongside them. After deploying or changing assignments, check the **Activation** hierarchy (**Org Default < App Default < App/Record Type/Profile**) and confirm the affected user's exact App, Profile, and Record Type.
:::
