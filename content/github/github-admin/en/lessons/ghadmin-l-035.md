---
id: ghadmin-l-035
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-5.1
lang: en
title: Investigate audit events and API usage
summary: Investigate enterprise audit events and API usage with bounded searches, exports, and appropriate interpretation.
origin: ai-draft
status: draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/monitoring-activity-in-your-enterprise/reviewing-audit-logs-for-your-enterprise
  title: Reviewing audit logs for your enterprise
  checked: 2026-12-13
  expect:
  - You can search an extensive list of audited actions in your enterprise.
  - You can export audit and Git events data to a file for offline analysis.
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/monitoring-activity-in-your-enterprise/reviewing-audit-logs-for-your-enterprise/using-the-audit-log-api-for-your-enterprise
  title: Using the audit log API for your enterprise
  checked: 2026-12-13
  expect:
  - You can search for Git events in an enterprise, such as cloning, fetching, and pushing
  - API endpoints for enterprise audit logs
---

:::brief Scenario
A software company receives a report that a team was removed from a sensitive repository shortly before a release branch changed. The security administrator must establish what happened, who initiated it, and whether the same actor changed other access. A separate service owner asks why an integration began receiving API rate-limit responses. The administrator needs to use the audit trail and usage data as evidence without treating either as a complete record of every system action.
:::

## What you need to know

### Audit events answer who changed what and when

The enterprise audit log records supported administrative and user activity. It is useful for investigating changes to organizations, repositories, teams, access controls, and security settings. An event commonly includes an actor, action, target, time, and context. Field availability depends on the event type. Begin with the reported time window, target repository or team, and likely event family. Then widen the search only when evidence calls for it.

The web interface supports filtering and searching. Use the event documentation to identify the relevant action names, because a human-readable description may not exactly match the audit event key. Exported data can be examined offline and compared with incident timelines. Enterprise Cloud also provides audit-log REST API endpoints for automated collection. API access requires suitable authorization, and collection jobs should record the query, retrieval time, pagination state, and any failures.

Audit logs are not a universal packet capture or a full record of every content read. They cover documented event types and may not prove why an actor performed an action. Absence of a matching event is not proof that no activity occurred. Check the event coverage, product edition, time range, and retention or availability behavior before drawing a conclusion. Correlate with repository history, workflow runs, identity-provider events, and external system logs when the question extends beyond the audit event fields.

### Web search, export, and API collection

For a focused investigation, search the enterprise log with the narrowest useful actor, action, repository, or date range. Save the original query and preserve the exported result as evidence. Avoid relying on a screenshot alone when a structured export is available. If several administrators are investigating, agree on a timezone and include it in notes so that events from different systems can be aligned correctly.

The audit log API is appropriate for repeatable collection and analysis. Automations should use a dedicated identity with the minimum permissions that allow the required audit-log access. Protect its credential, rotate it according to policy, and avoid using a personal administrator token as a permanent collector. Handle pagination, rate limits, transient errors, and schema evolution. Store raw responses in a restricted location and keep normalized analysis separate so that later reviewers can trace a conclusion to source records.

Git event data can help answer questions about cloning, fetching, and pushing when included through the documented API query. Treat that feed as a different evidence type from administrative events. A push event may establish that a push occurred, but it does not explain the motivation or guarantee that all local activity is represented. Ensure the query explicitly requests the relevant data rather than assuming it is included by default.

### API usage is a different signal

API usage investigations start with the client, authentication method, endpoint, and time period. A sudden increase in requests may come from a polling loop, an integration rollout, retries after errors, or a legitimate bulk operation. Compare observed usage with application logs and deployment records. Determine whether the client uses a personal access token, GitHub App installation token, or another supported credential, because limits and identity context can differ.

Do not infer malicious activity solely from a high request count. Identify the specific rate-limit response and the applicable limit. Use response headers and documented API guidance rather than guessing a fixed universal threshold. App and token limits can vary by endpoint and context. Administrators should recommend caching, conditional requests, backoff, and webhooks where they fit the integration, then test the change against expected workload. Never increase permissions simply to silence a rate-limit error.

| Evidence source | Strongest use | Key limitation |
| --- | --- | --- |
| Enterprise audit log UI | Focused interactive search of supported enterprise events | Covers documented event types, not every possible action |
| Audit log REST API | Scheduled collection, filtering, and structured analysis | Requires authorization, pagination handling, and rate-limit care |
| Git events data | Investigating documented clone, fetch, or push activity | Does not establish intent or all local actions |
| Client and application logs | Explaining request patterns and retry behavior | May omit server-side context or be under the client's control |

## How it works in practice

For the access incident, record the reported change time in UTC and identify the enterprise and repository. Search the audit log around that interval for the team or repository permission event. Record the actor, action, target, timestamp, and any relevant source context. Export the matching records. Search the same actor and adjacent time range for changes to branch rules or repository settings. Confirm the result against the repository's current access state and, where needed, the identity provider's sign-in or provisioning record.

For API usage, ask the integration owner for the application identifier, endpoint family, deployment time, and sample response headers. Compare request counts before and after the rollout. Look for repeated identical requests, short retry intervals, and requests that could use conditional caching. Use a staged configuration change to add exponential backoff and cache stable data. Monitor the rate-limit responses after deployment. Keep the audit investigation and the API investigation linked by a case identifier, but do not assume one explains the other.

A minimal collection record might contain these fields:

```text
case: SEC-2026-184
enterprise: example-enterprise
query_window_utc: 2026-12-13T08:00:00Z..2026-12-13T10:00:00Z
query_actor: automation-owner
source: enterprise audit log export
retrieved_at_utc: 2026-12-13T10:22:00Z
integrity_note: original export retained in restricted incident evidence store
```

This is case documentation, not a GitHub command or prescribed schema. Keep sensitive exports access-controlled and document each transformation. If you normalize event fields for a report, retain the original export and code or query used. When an API request fails midway, mark the collection incomplete and retry from a safe checkpoint. A partial response must not be presented as a complete time interval.

After the immediate review, define a recurring collection schedule based on the organization's response needs and API limits. Alert on collection gaps and permission failures. Review access to the collector credential and evidence store. Revisit the list of monitored event types when GitHub adds or changes documented audit coverage. A reliable report states both what the records establish and what they do not establish.

:::predict An access review ticket reports that team `release-maintainers` disappeared from repository `mobile-app` at 14:12 UTC. The enterprise audit search shows a team removal event at 14:12 UTC by an organization owner. A branch update occurred at 14:18 UTC, but no audit event links the same actor to that update. An API integration reports rate-limit responses during the same hour. What can the administrator conclude now?
The evidence supports that an organization owner removed the team at 14:12 UTC. It does not establish that this actor made the 14:18 branch update or caused the API rate-limit responses. Keep those as separate leads. Export or retain the bounded audit search and its UTC range, then search the branch event with its own actor and repository context. For the API issue, inspect the documented API usage information for the relevant integration and period. An absence of a matching event in one filtered view is not proof that no related action occurred; the query may not cover the event class or time boundary. The next step is to expand each search only enough to answer its own question, preserve the actor and timestamps, and report confirmed facts separately from unresolved correlation.
:::

```oca-lab
{
  "id": "github-admin-035-case-branch",
  "type": "branch",
  "start": "event",
  "nodes": {
    "event": {
      "prompt": "Evidence: audit search shows an organization owner removed `release-maintainers` at 14:12 UTC. A branch update occurred at 14:18 UTC, with no evidence yet linking the actor. What is established?",
      "choices": [
        {
          "label": "Attribute both actions to the owner because they occurred six minutes apart.",
          "outcome": "The conclusion relies on timing alone and assigns unsupported attribution.",
          "verdict": "avoid",
          "explain": "Temporal proximity is not evidence that the same actor performed both actions."
        },
        {
          "label": "Record the team removal and actor as confirmed, then search the branch update as a separate event.",
          "next": "api",
          "outcome": "Confirmed facts are separated from an unresolved correlation.",
          "verdict": "best",
          "explain": "The audit event supports the removal, but the available evidence does not link that actor to the later update."
        }
      ]
    },
    "api": {
      "prompt": "Evidence: the integration reports rate-limit responses during that hour. The audit event search concerns repository access changes and contains no API usage measurement. What is the right next evidence source?",
      "choices": [
        {
          "label": "Review the documented API usage information for the integration and matching period.",
          "outcome": "The rate-limit question is investigated with evidence relevant to API use.",
          "verdict": "best",
          "explain": "An access-change audit search cannot by itself establish API consumption or rate-limit cause."
        },
        {
          "label": "Use the team-removal event as proof that the integration exceeded its API allowance.",
          "outcome": "The evidence types do not support that inference.",
          "verdict": "avoid",
          "explain": "The audit event records an access change, not the integration's API usage."
        }
      ]
    }
  },
  "title": "Verify a team removal against the audit log"
}
```

:::warning Common pitfalls
- Searching only by a display name when the event records a different actor identifier. Check the event fields and use multiple identifiers.
- Treating no results as proof of no change. Recheck the time zone, filters, event coverage, and time range.
- Forgetting to paginate API results. Track pages and flag incomplete retrievals.
- Treating Git events as equivalent to repository audit events. Request and label the correct evidence stream.
- Interpreting API request volume without checking client retries, endpoint, and authentication type.
- Increasing token permissions to address throttling. Reduce needless requests and use caching or backoff first.
:::

:::exam-lens Exam focus
- Choose the audit log UI for targeted investigation and API collection for repeatable structured retrieval.
- Identify actor, action, target, and time as core fields while checking event-specific details.
- Distinguish administrative audit records from Git activity and client API telemetry.
- Explain why missing results or high request counts do not prove a complete causal story.
- Preserve query parameters, time zones, pagination status, and original exports as evidence.
:::

## Summary

- Enterprise audit events support investigation of documented actions and their actors.
- Search narrowly first, then export or automate collection when the case requires it.
- API collectors need least privilege, pagination, rate-limit handling, and gap monitoring.
- Git events and API usage answer different questions from administrative audit records.
- Correlate GitHub evidence with repository, identity, workflow, and client records.
- State collection limits and uncertainty clearly in the incident report.
