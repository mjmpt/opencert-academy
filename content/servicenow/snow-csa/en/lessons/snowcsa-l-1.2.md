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

## Separating roles, personal preferences, and Workspaces during triage

When one user claims a menu or field is "missing" while peers see it cleanly:

1. **Check the user's roles & groups first**: an application module only renders in the All menu if the user holds the module's required role (for example `itil`).
2. **Check personal settings**: favorites, pinned menus, default landing page, and notification channels belong strictly to the individual user account (`sys_user_preference`) and never affect colleagues.
3. **Check which Workspace or View they opened**: **Agent Workspace / Configurable Workspaces** display the **exact same underlying tables** (`incident`, `problem`, `change_request`) using different layouts, tabs, and views. A field hidden in a Workspace view still holds its stored value in the database and may remain visible in the classic Core UI form.
4. **Prove with Impersonation (in Test first)**: rather than trading cropped screenshots, use **User Menu > Impersonate User** (permitted for admins with a documented ticket reason; logged automatically in the system log) in a sub-production instance to see the exact header, menus, and workspace rendered for that user.

### Reproducing the ticket cleanly

```text
1. Confirm exact instance URL (test vs prod) and whether user is in Core UI or a Workspace.
2. In Test, click User Menu > Impersonate User > select the reporting analyst.
3. Open All menu -> filter for "Incident" -> inspect visible modules vs Favorites list.
4. Test Global Search with a known Incident number (INC0012345) to separate table ACL read access from menu visibility.
5. End Impersonation and fix ONLY the responsible layer (personal favorite/preference vs group role).
```

:::predict Diagnose before editing menus: why does Global Search return `INC0012345` for an analyst who cannot find `Incident > Open` in Favorites?
The analyst still holds **`itil`** read access on the `incident` table (proven because Global Search returned the record). The missing shortcut is simply a **personal Favorites or pinned-menu setting**, not a deleted application menu or broken table ACL. Re-adding the favorite under their account fixes it without touching shared configuration.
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
