---
id: sfadmin-l-1.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-1.2]
lang: en
title: Users, list views, and homepage layouts that hold up
summary: "Manage user records, shared list views, and homepage layouts so teams land on useful work instead of blank pages."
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

:::brief Provisioning ticket: onboarding twelve new support agents with least privilege
Twelve seasonal support agents start Monday morning. The support manager asks you to "clone Sarah's user record" so they can view Cases, edit Account phone numbers, and run the weekly SLA dashboard. Cloning Sarah's account blindly is dangerous because Sarah is a team lead whose Permission Sets grant `Modify All` on Cases and `Export Reports`. You need to provision all twelve accounts with the correct Salesforce User License, assign a minimal base Profile, grant extra duties through Permission Sets and Permission Set Groups, and verify effective access before handing over logins.
:::

## User Licenses, Profiles, and Permission Sets work in layers

Every Salesforce user record requires exactly **one User License** (for example, `Salesforce`, `Salesforce Platform`, or `Identity`) and exactly **one Profile**. The User License determines which standard apps and objects the user is contractually allowed to access. The Profile defines baseline defaults such as login hours, IP ranges, default apps, page layout assignments, and record type access.

Best practice in modern Salesforce administration follows the **minimal Profile plus Permission Set** model. Keep Profiles small and broad-role focused (for example, `Standard Support Base`), and grant functional capabilities through **Permission Sets** and **Permission Set Groups**. Permission Sets are strictly additive: you can layer multiple Permission Sets onto one user without creating dozens of near-duplicate Profiles ("Profile sprawl"). If a seasonal cohort needs temporary access to edit Account phone numbers for one quarter, assigning a dedicated Permission Set lets you grant and revoke that capability cleanly with zero impact on anyone else.

| Access layer | How many per user | Best used for |
|---|---|---|
| **User License** | Exactly 1 | Determining eligible Salesforce features (Sales, Service, Platform) |
| **Profile** | Exactly 1 | Login hours, IP ranges, default Record Types, Page Layouts, baseline app access |
| **Permission Set** | 0 or many (additive) | Specific object CRUD, FLS, system permissions, and app exceptions |
| **Permission Set Group** | 0 or many | Bundling multiple Permission Sets into one reusable job persona |
| **Muting Permission Set** | Inside a Permission Set Group | Removing a specific permission inherited from one bundled Permission Set |

A common trap in the scenario above is cloning a team lead's account. Copying Sarah's Permission Set assignments would give twelve seasonal agents `Modify All` on Cases and `Export Reports`, exposing customer records far beyond their role.

## Evaluate least-privilege access with Permission Sets

Test how additive Permission Sets interact with object permissions before onboarding the twelve seasonal agents. Enable only the minimum rules required so agents can read Cases and update Account phone numbers without gaining delete rights or broad data export permissions.

```oca-lab
{
  "id": "sfadmin-l-1-2-user-license-access",
  "type": "policy",
  "title": "Seasonal support agent least-privilege policy audit",
  "prompt": "Toggle the rules so the seasonal support agent can read Cases and edit Accounts, while blocking Case deletion and bulk report export.",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "rules": [
    {
      "id": "base-read-cases",
      "effect": "ALLOW",
      "subject": "seasonal_agent",
      "action": "case:Read",
      "resource": "Case",
      "enabled": true
    },
    {
      "id": "ps-edit-account-phone",
      "effect": "ALLOW",
      "subject": "seasonal_agent",
      "action": "account:Edit",
      "resource": "Account.Phone",
      "enabled": false
    },
    {
      "id": "lead-delete-case",
      "effect": "ALLOW",
      "subject": "seasonal_agent",
      "action": "case:Delete",
      "resource": "Case",
      "enabled": true
    },
    {
      "id": "ps-deny-export-reports",
      "effect": "DENY",
      "subject": "seasonal_agent",
      "action": "report:Export",
      "resource": "Reports",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Agent reads an assigned support Case",
      "subject": "seasonal_agent",
      "action": "case:Read",
      "resource": "Case",
      "expect": "ALLOW",
      "explain": "The base support Permission Set grants Read access on Case."
    },
    {
      "label": "Agent updates Account.Phone during verification",
      "subject": "seasonal_agent",
      "action": "account:Edit",
      "resource": "Account.Phone",
      "expect": "ALLOW",
      "explain": "Enable the scoped Account.Phone Edit Permission Set rule."
    },
    {
      "label": "Agent attempts to delete a Case record",
      "subject": "seasonal_agent",
      "action": "case:Delete",
      "resource": "Case",
      "expect": "DENY",
      "explain": "Disable the cloned team lead Delete rule to enforce least privilege."
    },
    {
      "label": "Agent attempts to export report CSV data",
      "subject": "seasonal_agent",
      "action": "report:Export",
      "resource": "Reports",
      "expect": "DENY",
      "explain": "Block Export Reports so seasonal agents cannot bulk-download customer records."
    }
  ]
}
```

## Manage login security, Username uniqueness, and Password Policies

Every Salesforce **Username** must be globally unique across **all** Salesforce production orgs (not just your own company's org) and must follow an email format, though it does not have to match the user's real email address in sandboxes. A user's **Email** field receives password resets, verification codes, and notifications.

Control access security through **Login IP Ranges** and **Login Hours** on the Profile. Login IP Ranges restrict where a user can authenticate without a verification challenge (and block logins outside the range entirely when set at the Profile level). Contrast Profile IP Ranges with **Network Access (Trusted IP Ranges)** in Setup: Trusted IP Ranges apply org-wide and only bypass two-factor/verification challenges; they never block logins from outside IPs.

## Design clean List Views and Homepage Layouts

New agents spend most of their shift working from **List Views** and the **Home page**. Create team-specific List Views (for example, `My Open Priority Cases`) using targeted filters and share them deliberately: choose **Only I can see this list view** while drafting, **All users can see this list view** only for truly global views, or **Share list view with groups of users** to restrict visibility to specific Roles or Public Groups. Granting the **Manage Public List Views** permission carefully keeps the List View dropdown uncluttered.

Remember a subtle usability detail: List Views show records only if the user already has record access under the sharing model. Sharing a List View shares the **filter definition and column layout**, never the underlying record data.

For **Home pages**, assign tailored Lightning Home page layouts by App and Profile in Lightning App Builder so support agents see their Open Cases chart, recent items, and SLA alerts on login instead of a sales pipeline component they cannot access.

:::warning Profile login hours terminate active sessions immediately
Unlike casual scheduling reminders, Profile Login Hours are strictly enforced. If a user's shift crosses midnight or runs late during a peak support event and they fall outside their Profile's Login Hours window, Salesforce prevents new logins and blocks actions on the next page refresh.
:::

:::predict A newly onboarded support agent tries to log in from a coffee shop outside the office. The company configured **Trusted IP Ranges** in Setup to cover only the office VPN. What happens?
The login is not blocked. Trusted IP Ranges merely skip identity verification challenges for known IPs; from an untrusted IP, Salesforce prompts the user for identity verification (MFA or verification code) and allows login after verification.
:::

## Confirm readiness before Monday morning

Before notifying the support manager that provisioning is complete, verify your license count in **Company Information** (confirming 12 active licenses are available without dropping below your buffer), inspect one newly created user using **Login As** (if enabled in Setup) to confirm the exact Home page, tabs, and List Views render cleanly, and verify the user cannot see Delete buttons or Export Reports actions. Document the exact Permission Set Group assigned and the role selected so future seasonal cohorts follow the exact same blueprint.

## Use Permission Set Groups and Muting Permission Sets for scale

As teams grow beyond a single seasonal cohort, assigning five or six individual Permission Sets to every new hire becomes error-prone. **Permission Set Groups** bundle related Permission Sets into a single reusable job persona (for example, `Support_Agent_PSG` containing `Case_Base`, `Account_Phone_Edit`, and `SLA_Dashboard_Viewer`). Assigning one group grants every included permission automatically.

When one specific role needs 95% of a Permission Set Group except one sensitive action (such as `Delete` on a custom object or `Export Reports`), attach a **Muting Permission Set** inside that group instead of breaking the group apart and rebuilding near-duplicate Permission Sets. Muting suppresses only the muted permission for users assigned that group, keeping your underlying Permission Sets clean and reusable for other teams.

Always document each Permission Set Group's owning business team, quarterly review date, and underlying Permission Sets inside your org governance matrix so auditors can trace why any user holds a specific privilege without clicking through twenty separate Setup pages.

When preparing a sandbox rehearsal before onboarding the next cohort, create one test User record using the exact target License, Profile, and Permission Set Group. Log in as that test user and confirm that List Views, the Lightning Home Page, Report Folders, and Case editing all work cleanly without exposing delete actions, bulk report exports, or Setup screens.

:::exam-lens Know License vs Profile vs Permission Set vs Trusted IPs
Remember: one License and one Profile per user; Permission Sets are additive and preferred over cloning Profiles; **Muting Permission Sets** inside a Permission Set Group remove unwanted inherited permissions; **Trusted IP Ranges** only bypass verification challenges, whereas **Profile Login IP Ranges** strictly deny logins outside the range.
:::
