---
id: ghc-l-2.4b
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-2.4]
lang: en
title: "Auditing Copilot activity and managing subscriptions with the REST API"
summary: Track policy and seat changes via enterprise and organization audit logs and automate Copilot seat management using the GitHub REST API.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-enterprise/review-audit-logs
    title: "Reviewing audit logs for GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["action:copilot", "actor:copilot", "180 days"]
  - url: https://docs.github.com/en/rest/copilot/copilot-user-management
    title: "REST API endpoints for Copilot user management (GitHub Docs)"
    checked: 2026-12-18
    expect: ["get copilot seat information and settings for an organization", "manage_billing:copilot", "github copilot business"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

After a compliance audit, your security team wants weekly reports showing every time a Copilot seat was assigned or revoked, every policy toggle change, and any GitHub.com agentic activity. Meanwhile, IT operations wants an automated onboarding script that checks seat totals and assigns or removes Copilot Business licenses for engineering teams via API instead of clicking through the GitHub UI. You need to combine audit log queries with the GitHub Copilot REST API.

## What you need to know

### Utilizing Copilot audit log events

Enterprise and organization administrators inspect Copilot governance events in **Settings > Audit log** on GitHub.com. The audit log records two main categories of Copilot activity:

- **Plan, policy, and license changes (`action:copilot`)**: Records events such as seat assignments (`copilot.cfb_seat_assignment_created`), seat removals, and changes to Copilot policies or settings. Note that for team-based seat assignments, the `copilot.cfb_seat_added` event actor may reflect the system or automated flow rather than the individual who changed team membership.
- **Agent activity on GitHub.com (`actor:Copilot`)**: Records repository actions performed by Copilot agents on the GitHub website (such as creating branches or pull requests).

Crucial operational boundaries for the audit log:

1. **Retention**: GitHub retains audit log history for **180 days**. Organizations with longer compliance windows should stream audit logs continuously to an external SIEM platform.
2. **Local client prompts are excluded**: The GitHub audit log **does not** capture local client session data, such as prompts typed inside an IDE or local Copilot CLI. Teams needing local CLI telemetry must configure custom hooks or OpenTelemetry/monitoring integrations separately.

### Managing Copilot subscriptions with the REST API

GitHub provides dedicated REST API endpoints under `/orgs/{org}/copilot/billing` so organization owners and automation pipelines can inspect subscriptions and manage seat assignments programmatically:

- **`GET /orgs/{org}/copilot/billing`**: Returns the organization's Copilot subscription summary, including seat breakdown (total, added this cycle, pending cancellation) and active feature policies.
- **`GET /orgs/{org}/copilot/billing/seats`**: Lists all current Copilot seat assignments, including the assignee, assigning team, `last_activity_at`, and `last_activity_editor` so admins can reclaim inactive licenses.
- **`POST /orgs/{org}/copilot/billing/selected_teams`** and **`DELETE /orgs/{org}/copilot/billing/selected_teams`**: Grants or revokes Copilot seats for specified team slugs (`selected_teams` JSON array).
- **`POST /orgs/{org}/copilot/billing/selected_users`** and **`DELETE /orgs/{org}/copilot/billing/selected_users`**: Grants or revokes Copilot seats for individual usernames (`selected_usernames` JSON array).

Seat billing starts immediately when an organization owner grants a member access, regardless of when that user first opens Copilot, and mid-cycle additions are prorated for the remainder of the billing cycle.

### Authentication and required API permissions

Only organization owners (or authorized tokens acting on their behalf) can manage Copilot Business or Copilot Enterprise subscriptions via the REST API:

- **Classic PAT or OAuth token**: Requires `manage_billing:copilot` or `read:org` for read endpoints (`manage_billing:copilot` for write endpoints).
- **Fine-grained PAT or GitHub App token**: Requires the **GitHub Copilot Business** organization permission (`read` for `GET` endpoints, `write` for `POST`/`DELETE` endpoints) or **Administration** organization permission where applicable.

| Endpoint / query | Purpose | Required permission / filter | Key output or effect |
| --- | --- | --- | --- |
| `action:copilot` | Audit policy and license events | Enterprise or Org Audit log | Shows `copilot.*` events across last `180` days |
| `actor:Copilot` | Audit GitHub.com agent actions | Enterprise or Org Audit log | Lists branches, PRs, and actions by Copilot |
| `GET /orgs/{org}/copilot/billing` | View seat counts and org policies | `manage_billing:copilot` / `read:org` | Seat breakdown and policy summary |
| `GET /orgs/{org}/copilot/billing/seats` | Audit active vs idle seats | `manage_billing:copilot` / `read:org` | Assignee, `last_activity_at`, `last_activity_editor` |
| `POST .../selected_teams` | Assign seats to teams | `manage_billing:copilot` (write) | Grants access and starts prorated seat billing |
| `DELETE .../selected_users` | Revoke individual seats | `manage_billing:copilot` (write) | Schedules seat cancellation at cycle end |

## How it works in practice

First, inspect recent license and agent events in the GitHub Enterprise audit log UI or via the audit log API using GitHub search qualifiers:

```text
# View all Copilot policy and seat assignment changes
action:copilot

# Narrow to newly created seat assignments
action:copilot.cfb_seat_assignment_created

# Review GitHub.com agentic activity
actor:Copilot
```

Second, query the organization's subscription status and list assigned seats with `curl` to identify inactive seats:

```sh
# 1. Fetch Copilot subscription summary and policy settings
curl -L \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing

# 2. List all assigned seats to inspect last_activity_at
curl -L \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  "https://api.github.com/orgs/acme-eng/copilot/billing/seats?per_page=100"
```

Third, onboard a new engineering team or offboard a departing contractor automatically:

```sh
# Assign Copilot seats to the backend-platform team
curl -L -X POST \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing/selected_teams \
  -d '{"selected_teams":["backend-platform"]}'

# Revoke a single user's Copilot seat
curl -L -X DELETE \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing/selected_users \
  -d '{"selected_usernames":["contractor-alex"]}'
```

When automating license cleanup, cross-reference `last_activity_at` from `/billing/seats` before revoking seats so developers on temporary leave are handled according to HR policy, and retain audit events in your SIEM beyond 180 days.

## Common pitfalls

- **Searching the audit log for a developer's local IDE prompts**: Local completions and IDE chat prompts are not stored in the enterprise audit log; only plan, policy, seat, and GitHub.com agent events appear there.
- **Using a token with only `repo` scope for Copilot billing endpoints**: Copilot user-management endpoints require `manage_billing:copilot` (or `read:org` for read-only calls) on classic tokens, or **GitHub Copilot Business** permissions on fine-grained tokens.
- **Assuming seat billing starts on first IDE sign-in**: Billing starts when the seat is assigned, even if the user never opens Copilot.
- **Relying on the 180-day GitHub audit log for multi-year compliance**: Without SIEM streaming configured, events older than 180 days expire from GitHub's audit log.
- **Sending `selected_users` payload instead of `selected_usernames`**: The `selected_users` endpoint expects the JSON key `selected_usernames`, while `selected_teams` expects `selected_teams`.

## Exam focus

- Know the audit log qualifiers (`action:copilot`, `action:copilot.cfb_seat_assignment_created`, `actor:Copilot`), the **180-day** retention period, SIEM streaming recommendation, and the fact that local prompts are not recorded.
- Recall the core Copilot REST API endpoints under `/orgs/{org}/copilot/billing` (`/billing`, `/billing/seats`, `/billing/selected_teams`, `/billing/selected_users`) and their HTTP methods.
- Identify the required token permissions (`manage_billing:copilot`, `read:org`, or fine-grained **GitHub Copilot Business** org permissions).
- Understand that Copilot seat billing begins upon assignment, prorated mid-cycle.

## Summary

- Enterprise and organization audit logs track Copilot policy changes, seat events (`action:copilot`), and GitHub.com agent actions (`actor:Copilot`) for 180 days.
- Local client prompts are excluded from the GitHub audit log; stream audit logs to a SIEM for long-term retention and alerts.
- The Copilot user-management REST API (`/orgs/{org}/copilot/billing*`) lets organization owners inspect seats, track `last_activity_at`, and add or remove teams and users.
- Fine-grained tokens require the `GitHub Copilot Business` organization permission, while classic tokens use `manage_billing:copilot` or `read:org`.
