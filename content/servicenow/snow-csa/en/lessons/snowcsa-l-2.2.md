---
id: snowcsa-l-2.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-2.2]
lang: en
title: "Personalize and customize the instance and common interfaces"
summary: "Set property driven behaviour, branding, and landing pages correctly, and tell personal settings apart from instance wide configuration."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/next-experience-landing-page.html
    title: "Next Experience UI (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["personalized experience to drive productivity"]
  - url: https://www.servicenow.com/docs/r/platform-administration/c_ServiceNowPlugins.html
    title: "ServiceNow plugins (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["After a plugin is activated, you cannot disable or deactivate it"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Post-Upgrade Support Ticket: Service Desk Agents Land on a Generic Page and Lost Their Header Tools
Right after a family upgrade, service desk analysts log in to a blank default landing page instead of their live team queue, a header tools row disappeared, and one analyst also lost her personal sidebar shortcut. Resolving this cleanly without breaking other teams requires separating **system properties (`sys_properties`)**, **shared branding/landing configuration**, **personal user preferences**, and **Update Set promotion**.
:::

## Four configuration layers and their exact blast radius

| Configuration Layer | Where It Lives | Blast Radius | Promotion Path |
|---|---|---|---|
| **System Properties** | `sys_properties` table (e.g., `glide.ui.next_experience.instance_tools_disabled`) | **Instance-wide** (every script/UI path reading that property) | Captured in Update Set (build in DEV -> promote) |
| **Branding & Shared Landing Pages** | Basic Configuration UI16 / Next Experience themes, banners, shared landing pages | **All users** (or users in that experience/role) | Captured in Update Set |
| **Personalization (User Preferences)** | `sys_user_preference` (Favorites, list columns, personal theme, personal landing preference) | **One individual user account only** | Stays with user account in that instance (never edit shared config for one user) |
| **Access Control (Roles & ACLs)** | `sys_security_acl` / `sys_user_has_role` | **Security enforcement** (branding & menus NEVER substitute for ACLs) | Captured in Update Set |

## Working safely with `sys_properties`

ServiceNow stores hundreds of runtime feature flags and limits inside **`sys_properties`** (navigate to `sys_properties.list`). For example, setting `glide.ui.next_experience.instance_tools_disabled` to `false` restores the Unified Navigation instance tools row globally.

Because changing one property value alters behavior immediately across the whole instance:
1. Open the property record and **read its description and type** (`true|false`, `integer`, `string`) before editing.
2. **Record the exact previous value** in the change ticket so rollback is deterministic.
3. Make the edit inside a named **Update Set in DEV**, test in TEST, and promote upward rather than hand-typing property values independently in DEV, TEST, and PROD (which guarantees silent environment drift).

## Branding, Next Experience landing pages, and verifying as a real user

- **Company branding** (logo, instance banner caption such as `DEVELOPMENT: DO NOT USE FOR LIVE TICKETS`, accent colors, browser tab title) gives instant visual recognition between DEV, TEST, and PROD so administrators never edit the wrong tab. Remember: branding is purely cosmetic and **never enforces security**.
- **Landing pages**: Next Experience landing pages surface role-relevant queues, metrics, and workspaces in the first 10 seconds after login. After an upgrade, verify landing links do not point at retired classic homepages or deleted dashboards.
- **Verification rule**: **never prove a landing-page fix solely while signed in as `admin`**. Administrators see extra menus and bypass role filters; always test via a **fresh login (or impersonation in TEST) as an ordinary agent** to verify the landing page, header tools row, and personal favorite independently.

### Layered remediation summary for the service desk ticket

```text
1. System Property (instance-wide):
   Table: sys_properties
   Name:  glide.ui.next_experience.instance_tools_disabled
   Old -> New: true -> false  (captured in Update Set)

2. Shared Landing Configuration (team-wide):
   Point the Service Desk Next Experience landing shortcut to the active team queue.

3. Personalization (single agent):
   Guide the individual analyst to re-pin her personal Favorite shortcut (do not change global menus).

4. Validation:
   Fresh login in TEST as a standard ITIL analyst confirms landing queue + header tools + personal favorite.
```

:::predict Predict the blast radius before editing:
One analyst asks you to remove the `Category` column from the Incident list because she never uses it. Should you edit **Configure > List Layout** or instruct her to use **Personalize List (gear icon)**?
Instruct her to use **Personalize List** (personal layer). Editing **Configure > List Layout** changes the shared default columns for **every user on the instance**, whereas Personalize List saves a `sys_user_preference` affecting only her account (and she can click *Reset to column defaults* anytime).
:::

:::warning Common instance personalization & customization pitfalls
- **Editing `Configure > List Layout` or shared menus to satisfy one user's preference**: alters the interface for every teammate instead of using user-level Personalization.
- **Changing a `sys_properties` record without logging the prior value**: makes rollback guesswork if a downstream screen breaks.
- **Retyping branding and property settings manually in DEV, TEST, and PROD**: causes environment drift; package all shared changes inside an Update Set.
- **Treating distinct DEV/PROD banner colors or hidden menu items as access controls**: visual styling never restricts API, list URL, or table access; enforce security with roles and ACLs.
- **Signing off on a landing page change as `admin`**: hides broken role-restricted widgets; always verify as an ordinary non-admin user.
:::

:::exam-lens ServiceNow CSA objective snc-2.2 customization checklist
- Distinguish **Personalization** (single-user preferences: Favorites, Personalize List gear icon) from **Customization / Configuration** (instance-wide `sys_properties`, shared branding, landing pages, Configure List/Form Layout).
- Locate and safely update system properties (`sys_properties.list`), documenting before/after values and promoting via Update Sets.
- Verify shared branding and Next Experience landing-page updates using a fresh non-admin login or sub-production impersonation.
:::
