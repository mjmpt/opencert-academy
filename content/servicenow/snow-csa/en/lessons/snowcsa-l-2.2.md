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

### Instance-wide `sys_properties` vs per-user `sys_user_preference`

CSA questions frequently test whether a setting belongs in **System Properties (`sys_properties`)**, **User Preferences (`sys_user_preference`)**, or **List/Form Layout**:

- **System Properties (`sys_properties`)**: instance-wide rules such as session timeout duration, attachment size limits, email test redirects, Next Experience theme defaults, and global header tool toggles. Changes affect every user on the instance.
- **User Preferences (`sys_user_preference`)**: personal display defaults such as rows per page, time zone override, date format, or pinned Favorites/Workspaces for a specific user (or system-wide defaults when `System = true` and `User` is empty, which users can still override locally).
- **Configure > List Layout / Form Layout**: table metadata defining which columns or fields appear in a specific view (`Default view`, `Self Service`, `Workspace`) for everyone using that view, unless a user applies Personalize List Columns.

## Branding, Next Experience landing pages, and verifying as a real user

- **Company branding** (logo, instance banner caption such as `DEVELOPMENT: DO NOT USE FOR LIVE TICKETS`, accent colors, browser tab title) gives instant visual recognition between DEV, TEST, and PROD so administrators never edit the wrong tab. Remember: branding is purely cosmetic and **never enforces security**.
- **Landing pages**: Next Experience landing pages surface role-relevant queues, metrics, and workspaces in the first 10 seconds after login. After an upgrade, verify landing links do not point at retired classic homepages or deleted dashboards.
- **Verification rule**: **never prove a landing-page fix solely while signed in as `admin`**. Administrators see extra menus and bypass role filters; always test via a **fresh login (or impersonation in TEST) as an ordinary agent** to verify the landing page, header tools row, and personal favorite independently. Do not present a simulated walkthrough as a live tenant authentication test.

### Common failure modes during branding and property updates

Watch out for three recurring rollout mistakes:

1. **Cloning overwrites PROD-only branding clues**: if `glide.product.description` or banner colors are not re-applied cleanly via post-clone scripts or preserved system property exclusions, TEST and DEV briefly look identical to Production right after a clone.
2. **Stale cache after property edits**: if a UI banner or Next Experience theme fails to update immediately, flush instance UI cache or test in a clean incognito browser session before assuming the property failed.
3. **Confusing `Personalize` with global layout**: changing a user preference or clicking the list gear icon fixes only your own session, leaving every other analyst unchanged. Use an Update Set in DEV to fix global properties or list layouts.

### Exam-option differentiation: `sys_properties` vs `sys_user_preference` vs `Configure`

When a CSA scenario describes an administrator requirement, match the scope of the request to the right mechanism before picking an answer:

- **"Show a company-wide banner naming `TEST INSTANCE` and enforce a 30-minute idle timeout for every user"**: edit **System Properties (`sys_properties`)** in a DEV Update Set and promote to TEST and PROD (adjusting environment-specific banner text cleanly post-promotion).
- **"Change default rows per page to 50 for new analysts while allowing senior agents to pick 100 locally"**: create or adjust a **User Preference (`sys_user_preference`)** marked `System = true` with an empty `User` field so it acts as a default without locking personal overrides.
- **"Remove the `Assigned to` column for all agents viewing `Self Service` Incident lists"**: edit **Configure > List Layout** on the exact target view (`Self Service`) inside an Update Set rather than editing `sys_properties`.
- **"Disable the instance tools row only on Next Experience headers"**: verify the exact system property description (`glide.ui.next_experience.instance_tools_disabled`) and test as an impersonated non-admin ITIL user in TEST to prove admin bypasses do not mask a permission problem.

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
   Confirm DEV and TEST banner captions and accent colors remain distinct from Production.
```

One analyst asks you to remove the `Category` column from the Incident list because she never uses it. Should you edit **Configure > List Layout** or instruct her to use **Personalize List (gear icon)**?

:::predict Which change affects only this analyst?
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
