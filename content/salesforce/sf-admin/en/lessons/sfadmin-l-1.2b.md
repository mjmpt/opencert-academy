---
id: sfadmin-l-1.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-1.2]
lang: en
title: User lifecycle, list view governance, and homepage recovery
summary: "Run user lifecycle changes, govern shared list views, and recover homepages after profile and app changes."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
  - url: https://trailhead.salesforce.com/credentials/administrator
    title: "Salesforce Certified Platform Administrator (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Certified Platform Administrator", "Certified Platform Administrators are Salesforce pros"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Offboarding ticket: emergency departure with owned Cases and scheduled reports
An account executive leaves the company abruptly at 14:00 during an active renewal quarter. The security team demands immediate login revocation within five minutes. At the same time, the VP of Sales warns that the user owns 140 open Opportunities, is the default owner on a Web-to-Case assignment rule, and serves as the running user on two executive dashboards. Deactivating the account immediately could fail or break automation, so you must use the right sequence: **Freeze** first, transfer dependencies deliberately, then **Deactivate**.
:::

## Freeze first, Deactivate second

Salesforce cannot delete a User record because audit trails, historical record ownership, Chatter posts, and `CreatedById`/`LastModifiedById` fields rely on that permanent user ID. Instead, administrators control access using two distinct lifecycle controls: **Freeze** and **Deactivate**.

| Action | Stops login immediately? | Frees up the User License? | Blocked by automation dependencies? | Typical use case |
|---|---|---|---|---|
| **Freeze** | Yes | **No** (license stays consumed) | No | Immediate lockout during departure, HR leave, or security investigation |
| **Deactivate** | Yes | **Yes** (license returns to pool) | **Yes** (if referenced as default owner, approver, or running user) | Permanent offboarding after dependencies are reassigned |

When security says "lock this user out now," click **Freeze** on the User detail page immediately. Freezing blocks all active and future logins within seconds without waiting to untangle automation references. Once the user is frozen, you have calm time to review and transfer every dependency before clicking **Deactivate** to reclaim the paid Salesforce license.

## Clear deactivation blockers systematically

If you try to deactivate a user who is still referenced by platform automation, Salesforce blocks the deactivation and warns you which feature depends on the account. Check these five common blockers before deactivating any senior user or administrator:

1. **Workflow / Assignment / Escalation Rules**: default Case owner, Lead assignment target, or Automated Case User.
2. **Approval Processes**: designated delegated approver or fixed approval step owner.
3. **Custom Hierarchy Fields**: user references stored in hierarchy custom settings or lookup fields used by Flows.
4. **Dashboards and Scheduled Reports**: a Dashboard whose **Running User** is deactivated fails to refresh with an error until reassigned to an active user.
5. **Apex Scheduled Jobs & Email-to-Case / Integrations**: headless or semi-automated jobs running under the departing user's context stop working silently or fail loudly.

Use the **Mass Transfer Records** tool (under Setup > Data > Mass Transfer Records) or Data Loader to transfer ownership of active Accounts, open Opportunities, open Cases, and pending Leads to the replacement owner or manager. Remember a helpful transfer detail when reassigning Accounts: Salesforce lets you decide whether to also transfer closed Opportunities, open Opportunities owned by others, and closed Cases during the same wizard run. Review those checkboxes carefully so you do not inadvertently overwrite ownership of historical records belonging to other active reps.

:::warning Never reuse an offboarded employee's User record for their replacement
Changing the Name, Email, and Username on a departed employee's User record breaks audit history (`CreatedBy` and `LastModifiedBy` appear to show the new hire taking actions from years earlier) and risks leaking old private Chatter messages, personal List Views, and private report folders. Always Freeze, Deactivate, and create a brand-new User record for the replacement.
:::

## Reclaim orphaned personal artifacts and govern List Views

Departing users often leave behind shared **List Views**, personal **Report Folders**, and **Dashboard** subscriptions that teams depend on. Before or right after deactivation, run a quick governance review:

- Transfer shared List Views owned by active teams to a dedicated service/admin owner or recreate them under a documented naming convention (for example, `EMEA_Open_Renewals_50k`).
- Limit the **Manage Public List Views** permission strictly to administrators and power users. Otherwise, every user can clutter the List View selector with abandoned one-off filters like `Dave Test 2025` or `Temp Copy`.
- Review **Public Groups**, **Queues**, and **Account/Opportunity Teams** to remove inactive users so automated round-robin routing or Case alerts never land in an unmonitored inbox.

When a user leaves with an important **My Private** report stored inside their private folder, an administrator with the **Manage All Private Reports and Dashboards** permission can query and retrieve that folder via API or Workbench/Inspector to move critical reports into a shared team folder before closing the ticket.

## Protect and recover Lightning Home Page assignments

One subtle outage during user or Profile reorganization happens when an administrator deactivates a Profile-assigned Lightning Home Page or changes app assignments without setting an org default. Affected users log in and see a blank canvas or lose their utility components.

Follow three guardrails for Home Page governance:

1. Always keep a clean, tested **Org Default** Home Page assigned so no user ever lands on an unconfigured fallback.
2. Assign specialized Home Pages by **App and Profile** only when a team genuinely needs different dashboard charts or quick actions; document each assignment in a simple change matrix.
3. Back up or keep old Lightning Pages in a sandbox or source control before deleting or reassigning them in production so recovery takes two minutes instead of an afternoon of rebuilding components from scratch.

:::predict A sales rep leaves the company Friday afternoon. The admin clicks **Freeze** on Friday at 17:00 and confirms the rep can no longer log in. On Monday, HR asks why **Company Information** still shows zero available Salesforce licenses. What step was missed?
Freezing a user blocks login immediately, but it does **not** release the User License. The admin must transfer the user's automation dependencies and records, then click **Deactivate** on the User record to return the license to the available pool.
:::

## Document the offboarding audit trail

Close every emergency offboarding ticket with four recorded proofs: the timestamp the user was Frozen, the destination owner who received open Opportunities and Cases, confirmation that Scheduled Dashboards and Assignment Rules point to active users, and a screenshot or note from **Company Information** showing the deactivated license returned to the available pool. Pair that with periodic quarterly reviews of **Frozen** users so stalled accounts never quietly consume paid licenses for months.

## Audit Delegated Administration and Password Reset rules

Mid-sized organizations often distribute routine user administration (such as resetting passwords or adding users to local Public Groups) to regional managers using **Delegated Administration** (Setup > Security > Delegated Administration). Review delegated groups alongside your offboarding checklist so a departing manager does not retain user-management privileges over a regional team.

Check **Password Policies** and **Session Settings** quarterly as well. Confirm password expiration windows, complexity requirements, lockout thresholds, and session timeouts match your organization's security standards. When troubleshooting a locked-out user during peak sales hours, check **Login History** on the User detail page first to distinguish a forgotten password (`Invalid Password`), an expired SSO assertion (`SAML Assertion Invalid`), an outside-hours denial (`Restricted Login Hours`), or a `Frozen` account before escalating to security.

:::exam-lens Know when Freeze is required and what blocks Deactivate
Expect exam questions about immediate departure scenarios. Choose **Freeze** to halt login instantly without losing time on blockers; remember that **Deactivate** is required to reclaim the User License; never delete or recycle a User record; and remember that dashboards fail to refresh if their **Running User** is deactivated.
:::
