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

:::brief Scenario
After a compliance audit, your security team wants weekly reports showing every time a Copilot seat was assigned or revoked, every policy toggle change, and any GitHub.com agentic activity. Meanwhile, IT operations wants an automated onboarding script that checks seat totals and assigns or removes Copilot Business licenses for engineering teams via API instead of clicking through the GitHub UI. You need to combine audit log queries with the GitHub Copilot REST API.
:::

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

### Reconcile the records before a billing action

A weekly report should distinguish what the audit log proves from what the seat endpoint describes. A `copilot` event can establish that a policy or assignment event occurred. A team-based assignment may show an automated actor, so the event is not always enough to attribute a human action. The seats response adds current assignment and activity fields, but an old activity timestamp is a signal for review rather than an automatic reclaim decision.

For an onboarding or cleanup workflow, keep the read phase separate from the write phase. First collect the subscription summary, assigned seats, and relevant membership events. Apply the organization’s documented leave and reclaim rule to a synthetic or approved review set. Only then make an authorized, narrowly scoped assignment change. Preserve the request result and the resulting audit event so the report explains both the decision and the effect. Do not treat a successful API call as proof that the policy decision was appropriate.

:::predict The audit log shows a seat assignment event whose actor is an automated system, while the seat endpoint lists `last_activity_at` from 92 days ago. Can you attribute the assignment to one person or revoke the seat from this evidence alone?

**Answer:** No. Team-based assignment events may identify the system or automated flow rather than the person who changed membership, and inactivity alone does not establish that HR policy permits revocation. Correlate team-membership evidence and the organization’s leave and reclaim rules before acting.
:::

```oca-lab
{
  "id": "ghc-l-2.4b-audit-seat-review",
  "type": "branch",
  "title": "Review seat evidence before changing access",
  "prompt": "Use synthetic audit and seat records to make a reviewable administration decision.",
  "trademark": "Illustrative GitHub Copilot administration and workflow exercise using synthetic evidence.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A team-based assignment event for `backend-platform` has `actor: github-actions[bot]`. The seats endpoint shows one member with an old `last_activity_at`, but no team-membership event or leave status is attached. What is the next defensible step?",
      "choices": [
        {
          "label": "Revoke the seat immediately because the last activity is old.",
          "verdict": "avoid",
          "outcome": "The age of activity alone does not show whether the member is on leave or eligible for reclaim under HR policy.",
          "explain": "Use activity as a review signal and apply the organization’s leave and reclaim rules before revoking."
        },
        {
          "label": "Report `github-actions[bot]` as the individual who assigned the seat.",
          "verdict": "avoid",
          "outcome": "The actor field does not identify a human decision maker for this team-based assignment.",
          "explain": "The audit event can show an automated flow; do not infer a person from that actor."
        },
        {
          "label": "Correlate the assignment with the team-membership audit event and check the approved leave and reclaim policy before any change.",
          "verdict": "best",
          "outcome": "This keeps the system actor from being misreported as a person and establishes whether the seat is eligible for action.",
          "explain": "Team-based assignment events may reflect an automated actor; inspect membership evidence and policy.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The user left the team. A fresh seat review confirms a separate direct assignment, no remaining team access and no pending cancellation. Policy permits reclaiming this seat. What should the administrator do and retain?",
      "choices": [
        {
          "label": "Delete all seats assigned to the team, then check whether anyone complains.",
          "verdict": "avoid",
          "outcome": "A team-wide deletion exceeds the evidence and can remove access from active members.",
          "explain": "Limit the write to the reviewed account and approved action."
        },
        {
          "label": "Use a token with only `repo` access and assume the request succeeded if it returns no text.",
          "verdict": "avoid",
          "outcome": "The documented billing operation requires billing-management permission, and empty output alone is not evidence of success.",
          "explain": "Use the required authorization and inspect the response and audit event."
        },
        {
          "label": "Schedule cancellation for that username with approved write access, then retain the audit record and API result.",
          "verdict": "best",
          "outcome": "The action is scoped to the named seat and leaves evidence connecting the decision to the record.",
          "explain": "Removing a selected user schedules cancellation at the end of the billing cycle. Check the pending status and record the effective date. Team membership can independently preserve access."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Searching the audit log for a developer's local IDE prompts**: Local completions and IDE chat prompts are not stored in the enterprise audit log; only plan, policy, seat, and GitHub.com agent events appear there.
- **Using a token with only `repo` scope for Copilot billing endpoints**: Copilot user-management endpoints require `manage_billing:copilot` (or `read:org` for read-only calls) on classic tokens, or **GitHub Copilot Business** permissions on fine-grained tokens.
- **Assuming seat billing starts on first IDE sign-in**: Billing starts when the seat is assigned, even if the user never opens Copilot.
- **Relying on the 180-day GitHub audit log for multi-year compliance**: Without SIEM streaming configured, events older than 180 days expire from GitHub's audit log.
- **Sending `selected_users` payload instead of `selected_usernames`**: The `selected_users` endpoint expects the JSON key `selected_usernames`, while `selected_teams` expects `selected_teams`.
:::

:::exam-lens Exam focus
- Know the audit log qualifiers (`action:copilot`, `action:copilot.cfb_seat_assignment_created`, `actor:Copilot`), the **180-day** retention period, SIEM streaming recommendation, and the fact that local prompts are not recorded.
- Recall the core Copilot REST API endpoints under `/orgs/{org}/copilot/billing` (`/billing`, `/billing/seats`, `/billing/selected_teams`, `/billing/selected_users`) and their HTTP methods.
- Identify the required token permissions (`manage_billing:copilot`, `read:org`, or fine-grained **GitHub Copilot Business** org permissions).
- Understand that Copilot seat billing begins upon assignment, prorated mid-cycle.
:::

## Summary

- Enterprise and organization audit logs track Copilot policy changes, seat events (`action:copilot`), and GitHub.com agent actions (`actor:Copilot`) for 180 days.
- Local client prompts are excluded from the GitHub audit log; stream audit logs to a SIEM for long-term retention and alerts.
- The Copilot user-management REST API (`/orgs/{org}/copilot/billing*`) lets organization owners inspect seats, track `last_activity_at`, and add or remove teams and users.
- Fine-grained tokens require the `GitHub Copilot Business` organization permission, while classic tokens use `manage_billing:copilot` or `read:org`.
