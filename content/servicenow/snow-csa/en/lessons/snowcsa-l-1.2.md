---
id: snowcsa-l-1.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-1.2]
lang: en
title: "Unified navigation and personalization with Next Experience"
summary: "Navigate with the Next Experience unified navigation, use search and history, and set personal preferences without changing configuration for everyone."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/using-the-next-experience-global-header.html
    title: "Unified Navigation (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["provides controls for navigating your instance", "appears at the top of every page"]
  - url: https://www.servicenow.com/docs/r/platform-user-interface/next-experience-landing-page.html
    title: "Next Experience UI (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["personalized experience to drive productivity"]
  - url: https://www.servicenow.com/docs/r/platform-user-interface/managing-your-favorites.html
    title: "Managing your favorites (ServiceNow Docs)"
    checked: 2026-12-26
    expect: ["Favorites menu", "star icon"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Service Desk Escalation: "My Incident Menu Disappeared After the Upgrade"
A service desk analyst reports that the Incident application menu vanished after an upgrade, even though a teammate sitting next to her on the exact same instance sees it normally. Before editing any shared application menu or role, you must separate the four Next Experience layers: **global Unified Navigation**, **Application Menu vs Global Search**, **personal account preferences**, and **Workspace views**.
:::

## Anatomy of the Next Experience Unified Navigation header

The **Next Experience Unified Navigation** header sits permanently at the top of every page and consolidates every primary navigation control into one banner:

| Header Control | Purpose & What It Accesses | Scope |
|---|---|---|
| **All menu (Application Navigator)** | Opens applications and modules permitted by the signed-in user's roles; filter box searches **module/menu names** (plus shortcuts like `incident.list` or `incident.do`) | Role-filtered navigation |
| **Favorites** | User's bookmarked modules, lists, filtered views, and specific records (can be reordered, renamed, or pinned) | Signed-in user only |
| **History** | Chronological list of recently visited lists, forms, and workspaces | Signed-in user only |
| **Workspaces** | Switches into task-focused surfaces (such as Service Operations Workspace or Agent Workspace) | Role-filtered workspaces |
| **Global Search** | Searches **actual records** across every table the user has read permission for (`INC0012345`, CIs, KB articles) | Data accessible to user |
| **Notifications & User Menu** | System alerts, **Preferences** (landing page, date/time format, accessibility, theme), and admin **Impersonate User** | Signed-in user only |

### Application Menu filter vs Global Search (classic CSA distinction)

- **All menu filter**: finds **applications and modules** (navigation paths, e.g., typing `Incidents` locates `Incident > Open`). Typing `INC0012345` into the All menu filter finds nothing.
- **Global Search**: finds **data records** (e.g., typing `INC0012345` opens that incident record directly). Typing a module name into Global Search will not tell you why a menu is hidden.

### Next Experience Unified Navigation vs Core UI left navigator

Many legacy runbooks and exam distractors still reference the older **Core UI (UI16)** layout, where an always-pinned Application Navigator sidebar sat on the left beside a Favorites tab and a History tab. In **Next Experience Unified Navigation**, those fixed sidebars move into top-bar dropdown menus (`All`, `Favorites`, `History`, `Workspaces`) that can be pinned open by the user or kept collapsed to maximize form space. Knowing both layouts prevents confusion when a caller reports "my left sidebar disappeared" after a UI upgrade: they can click the pin icon inside the `All` menu instead of requesting a role change.

### Role-dependent landing pages and Workspace routing

Landing behavior also changes by role and user preference:

- A **self-service requester** with no fulfillment roles normally lands on the **Employee Center** or Service Portal rather than the internal platform UI.
- A **Tier-1 ITIL agent** (`itil` role) typically lands on **Service Operations Workspace** or a configured ITIL dashboard, depending on instance properties and `sys_user_preference` records (`my_home_navigation_page`).
- An **administrator** sees every configuration application (`System Security`, `System Properties`, `Update Sets`) and may land on an admin overview dashboard.

Because landing pages and `All` menu modules depend directly on granted roles, an analyst missing `sn_incident_read` or `itil` can see a blank Workspace or an empty `All` menu even though their account is active. Always test menu visibility and landing redirects by impersonating the affected user's exact role profile in a sub-production instance rather than assuming your admin view matches theirs.

## Separating roles, personal preferences, and Workspaces during triage

When one user claims a menu or field is "missing" while peers see it cleanly:

1. **Check the user's roles & groups first**: an application module only renders in the All menu if the user holds the module's required role (for example `itil`).
2. **Check personal settings**: favorites, pinned menus, default landing page, and notification channels belong strictly to the individual user account (`sys_user_preference`) and never affect colleagues.
3. **Check which Workspace or View they opened**: **Agent Workspace / Configurable Workspaces** display the **exact same underlying tables** (`incident`, `problem`, `change_request`) using different layouts, tabs, and views. A field hidden in a Workspace view still holds its stored value in the database and may remain visible in the classic Core UI form.
4. **Prove with Impersonation (in Test first)**: rather than trading cropped screenshots, use **User Menu > Impersonate User** (permitted for admins with a documented ticket reason; logged automatically in the system log) in a sub-production instance to see the exact header, menus, and workspace rendered for that user. Never treat a simulated example or an admin session as proof of a live non-admin user view.

### Failure modes and exam-option differentiation

Keep these three navigation traps separated on scenario questions:

- **Typing a record number into `All`**: returns zero results because `All` filters navigation modules (`sys_app_module`), not table records. Use **Global Search** for `INC0012345` or `CHG0004012`.
- **Confusing `History` with `Favorites`**: `History` tracks the user's recently visited records and lists automatically in reverse chronological order, while `Favorites` stores explicitly starred lists, records, and modules across sessions.
- **Fixing a user-specific layout globally**: if one analyst accidentally clears a personal favorite or hides their contextual side panel, guide them through their **User Menu > Preferences** or pin toggle rather than modifying global `sys_properties`.

### Worked verification flow for a missing menu report

When a Service Desk team lead files a ticket saying "our new tier-1 analyst cannot see `Incident > Open` or the Service Operations Workspace icon," walk through four quick checks before touching role grants:

1. **Confirm UI shell and pinned menus**: ask whether they are using **Next Experience** (`All` dropdown in the header) or a legacy Core UI preference, and have them click the pin icon if they expected a persistent sidebar.
2. **Search `All` for the module label, not a ticket ID**: confirm they typed `Open` or `Incident` in `All`, not `INC0012345` (which belongs in Global Search).
3. **Inspect group membership and roles (`sys_user_has_role`)**: verify the analyst inherits `itil` or `sn_incident_read` cleanly from an assignment group rather than waiting on an unapproved access request.
4. **Verify via impersonation in TEST**: impersonate the analyst's exact profile in TEST, open `All` and `Workspaces`, confirm their landing page routes properly, and capture the verified role fix in the ticket.

### Reproducing the ticket cleanly

```text
1. Confirm exact instance URL (test vs prod) and whether user is in Core UI or a Workspace.
2. In Test, click User Menu > Impersonate User > select the reporting analyst.
3. Open All menu -> filter for "Incident" -> inspect visible modules vs Favorites list.
4. Test Global Search with a known Incident number (INC0012345) to separate table ACL read access from menu visibility.
5. End Impersonation and fix ONLY the responsible layer (personal favorite/preference vs group role).
```

### Verify the shortcut with a test account

Use an authorized analyst account in a training instance. Open **All**, find **Incident > Open** and run the list. Record its filter breadcrumbs and one incident number. Select the star in the contextual app pill for this page, name it **Open incidents** and select **Done**. Open a different module, then use **Favorites > Open incidents**. Compare the table and filters with the original list. A newly resolved ticket can change the rows without changing the filter.

Use **History** to find the recently visited list. History records a visit. The favorite is the shortcut you chose to keep. If the filters differ, check which page you bookmarked before asking for a role change.

:::predict Diagnose before editing menus: why does Global Search return `INC0012345` for an analyst who cannot find `Incident > Open` in Favorites?
Finding one record does not identify the role that allowed access. Test **All > Incident > Open** as the analyst. If the module opens, restore the personal favorite. If it is absent from All, check the instance and module roles before changing permissions.
:::

:::warning Common Next Experience navigation & support pitfalls
- **Editing a shared application menu to solve one user's complaint**: breaks navigation for everyone when the true cause was a personal favorite or missing group membership.
- **Confusing Application Navigator filter with Global Search**: menu filter locates **modules**; Global Search locates **records**.
- **Concluding data was deleted because a field is missing in Agent Workspace**: Workspaces change the UI surface/view, not the underlying table schema or stored values.
- **Impersonating directly in Production without a ticket justification**: every impersonation start/stop event is audited in system logs; reproduce in Test first whenever possible.
- **Assuming personal preferences automatically sync between DEV, TEST, and PROD**: user preferences live inside each instance's own database.
:::

:::exam-lens ServiceNow CSA objective snc-1.2 navigation checklist
- Identify every control in the Next Experience Unified Navigation header (`All`, `Favorites`, `History`, `Workspaces`, `Global Search`, `Notifications`, `User Menu`).
- Distinguish Application Navigator search (modules) from Global Search (records) and explain how table shortcuts like `incident.list` work.
- Separate role-based menu visibility, personal account preferences, and Workspace views, and use **Impersonate User** safely to reproduce user-specific issues.
:::
