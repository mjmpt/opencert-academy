---
id: ghadmin-l-008
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-1.8
lang: en
title: Reconstructing effective access during a quarterly review
summary: Combine repository access views and enterprise audit evidence to identify stale or excessive permissions.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/monitoring-activity-in-your-enterprise/reviewing-audit-logs-for-your-enterprise
  title: Reviewing audit logs for your enterprise
  checked: '2026-12-13'
  expect:
  - You can view aggregated actions from all of the organizations
- url: https://docs.github.com/en/enterprise-cloud@latest/organizations/managing-user-access-to-your-organizations-repositories/managing-repository-roles/repository-roles-for-an-organization
  title: Repository roles for an organization
  checked: '2026-12-13'
  expect:
  - You can customize access to each repository
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario
A software supplier is preparing evidence for a customer audit after two engineers changed teams and a contractor finished a migration. The audit asks who can administer the release repository, when a collaborator was added, and whether access was removed. The administrator must build a defensible picture from current access assignments and recorded events, without treating either source as a complete substitute for the other.

## What you need to know

### Current authorization and historical activity answer different questions
A repository access view shows current people, teams, and roles that can reach a repository. It answers “who appears to have access now?” It does not by itself establish when that access was granted or what actions a person performed. An audit log records supported user and system activity. It can help answer “what recorded event occurred, and when?” It does not necessarily provide a ready-made snapshot of every effective permission at an earlier time.

A reliable review joins these evidence types. Start with current access, then inspect relevant audit events for invitations, team membership changes, repository permission changes, and collaborator activity. The exact event vocabulary depends on the action and available log filters. Preserve the query, time range, organization or enterprise scope, and export file so another reviewer can reproduce the analysis. Avoid claiming absence of activity unless the event type, time range, scope, and retention coverage are understood.

An enterprise audit log can aggregate actions from organizations owned by the enterprise account. Enterprise administrators can search audited actions, display source IP addresses for events, export audit and Git events, stream events to an external system, or retrieve enterprise events through the REST API. Choose the mechanism based on the question. Interactive search is useful for focused triage. Export supports offline review and joins. Streaming supports continuous central retention and alerting. API retrieval supports scripted evidence collection, subject to API permissions and pagination behavior documented for the endpoint.

### Effective access is a graph, not a single row
A person can gain repository access from direct assignment, team membership, nested team inheritance, organization base permissions, or other supported grants. Review the paths separately. A direct grant may remain even after a team change. A team grant may persist for a whole nested branch. Organization owners have administrative authority across organization repositories. A deploy key is another access path: the repository role documentation warns that a holder of the private key may retain repository read or write ability even if removed from the organization. A people-only export therefore may miss important credentials or automation principals.

Repository roles are ordered by capability. Read supports viewing and discussion. Triage adds proactive issue and pull request management without write access. Moderate adds additional moderation and editing tasks without write access. Write supports active contributions. Maintain allows repository management while withholding sensitive or destructive actions. Admin includes full access, including sensitive or destructive actions. Use the role that matches the person’s work. A title such as “release lead” does not automatically justify admin.

Organization base permissions apply to members across repositories unless specific assignments and organization configuration change the effective result. Organization owners can also constrain organization settings. When reviewing an unexpectedly broad grant, identify whether the permission comes from a team, a direct assignment, a base permission, or owner status. Removing the wrong path can fail to remove access or unnecessarily disrupt a whole group.

### Evidence quality and scope
Use a defined review period and a stable repository list. State whether the review covers one organization or the whole enterprise. Search by actor, repository, event category, and time where supported. When investigating a token, use the audit log’s capability to identify actions performed by a specific token if the event data supports it. A source IP can add context, but it does not prove a person’s identity on its own. Shared egress, VPNs, and NAT can make multiple users appear behind one address.

| Evidence source | Strongest answer | Limitation to record |
|---|---|---|
| Repository access view | Current assigned people, teams, roles | Does not reconstruct all historical changes |
| Enterprise audit log | Recorded administrative and user events | Only supported events and retained period |
| Exported audit data | Offline analysis and evidence preservation | Query scope and export time must be captured |
| Central event stream | Ongoing monitoring and retention | Destination controls and delivery health matter |
| REST API retrieval | Repeatable collection | Requires correct permissions and pagination |

## How it works in practice

The auditor asks for all current administrators of `release-service` and any additions or removals during the last quarter. First record the organization, repository, review interval, and UTC boundaries. Open the repository’s access management view and capture the current list of direct users, teams, and roles. Note organization owners separately because their authority is broader than a repository-level row.

Next open the enterprise audit log and search the relevant organization and repository for supported access-management events during that period. Record the filter terms, result count, and export time. If the results are too large for manual review, export the activity to a controlled analysis workspace. Filter by repository and event family, then correlate actor, target, timestamp, and action. Preserve original records. Add analyst notes in a separate file rather than altering the export.

A review worksheet might look like this:

```text
Repository: release-service
Scope: enterprise account Northwind Engineering
Period: 2026-10-01T00:00:00Z to 2026-12-31T23:59:59Z
Current admin paths: owner status, team release-ops, direct assignment
Historical evidence: audit search plus exported event rows
Follow-up: verify deploy keys and automation credentials separately
```

Suppose a former release engineer no longer appears in the team but remains listed directly as an admin. Removing the person from the team does not address the direct grant. Confirm the employment or contract status through the approved identity process, get the repository owner’s approval, remove the direct assignment, and verify current access again. Search the audit log for the removal event and preserve its timestamp. If the user still appears to have access through another route, trace that route before closing the finding.

For an unexplained action, avoid jumping from an IP address to an attribution. Check whether the event is associated with a token, actor, or automation identity. Compare surrounding events and the organization’s network context. Escalate a suspected compromise through the incident process. Audit data supports investigation, but it does not replace identity verification, endpoint investigation, or evidence handling procedures.

For recurring reviews, schedule a consistent export or stream to an access-controlled log platform. Assign an owner to verify that delivery remains healthy and that the destination retains data for the required period. Limit analysts to the access they need because logs can contain sensitive operational details. Document any API collection’s credential scope, request time, pagination handling, and error state. A partial fetch must not be presented as a complete enterprise review.

## Common pitfalls

- **Using only current access rows to answer historical questions.** Pair current state with scoped audit events.
- **Treating an audit export as a complete permission snapshot.** Trace base permissions, nested teams, owners, and credential paths.
- **Assuming a missing event proves an action never happened.** Check event coverage, scope, retention, and query filters.
- **Attributing an account from a source IP alone.** Treat IP as context and corroborate with identity and token evidence.
- **Removing team membership but overlooking direct access.** Recheck all permission paths after each remediation.

## Exam focus

- Distinguish current authorization evidence from historical audit evidence.
- Choose search, export, streaming, or API retrieval for the review need.
- Trace direct, team, inherited, base, and owner access paths.
- Explain what an audit log can establish and what it cannot prove alone.

## Summary

- Access views describe present grants; audit logs describe recorded events.
- Enterprise audit logs aggregate activity across owned organizations and support several collection methods.
- Repository permissions may arrive through multiple paths, including credentials.
- Capture scope, filters, time range, and export details for reproducible evidence.
- Verify access again after remediation and investigate remaining paths.
