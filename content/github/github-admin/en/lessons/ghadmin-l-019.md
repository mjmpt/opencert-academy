---
id: ghadmin-l-019
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-3.3
lang: en
title: Use audit logs to investigate and report enterprise activity
summary: Search and export enterprise audit events while accounting for retention, event scope, and evidence handling.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/monitoring-activity-in-your-enterprise/reviewing-audit-logs-for-your-enterprise/searching-the-audit-log-for-your-enterprise
  title: Searching the audit log for your enterprise
  checked: '2026-12-13'
  expect:
  - You can search your enterprise audit log directly from the user interface
  - Git events are not included in search results
  - The audit log lists events triggered by activities that affect your enterprise within the last 180 days
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/monitoring-activity-in-your-enterprise/reviewing-audit-logs-for-your-enterprise/exporting-audit-log-activity-for-your-enterprise
  title: Exporting audit log activity for your enterprise
  checked: '2026-12-13'
  expect:
  - You can export audit and Git events data to a file for offline analysis
  - JSON or CSV file
  - The audit log retains Git events for seven days
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional healthcare software company receives a report that a former contractor may have changed repository access shortly before leaving. The security lead asks the GitHub enterprise owner to identify the relevant administrative events, preserve evidence, and provide a concise report to the incident team. The owner must distinguish audit activity from Git activity and avoid drawing conclusions from missing event types.
:::

## What you need to know

### What the enterprise audit log records

The enterprise audit log records events caused by activity that affects the enterprise and its organizations. It is an administrative record, not a complete transcript of everything every developer did in Git. For example, a team membership change or a policy update is the kind of administrative activity investigators may need to examine. A commit, fetch, or push belongs to Git activity, which is treated separately in the enterprise audit interface and exports.

That boundary matters during incident response. If an investigator searches the audit log for a push and finds nothing, the result does not prove that no push occurred. The enterprise search documentation explicitly says Git events are not included in search results. The owner should request Git event data through the separate export path where available, and should state which data set was searched in the incident record.

### Search filters and time range

Enterprise owners can search the enterprise log through filters or a query. Search uses supported qualifiers and audited action names. It is not a general full-text search across every field. Build a query from known facts such as actor, repository or organization, action, and a bounded time range. Start with a narrow time interval around the reported change, then widen it if the timeline is uncertain. Save the exact query and the time zone used so another responder can reproduce the search.

The enterprise audit log covers activity from the previous 180 days. The interface initially displays a shorter recent period, so older events require an explicit date range. A query returning no result outside the displayed default interval should not be treated as evidence that the action did not occur. Confirm the date filter, event category, and actor spelling before recording a negative finding.

### Export and preservation

An enterprise owner can export filtered audit activity as JSON or CSV. JSON is useful when preserving structured fields for analysis; CSV is convenient for a human review or spreadsheet workflow. The export can include fields such as action, actor, organization, repository, timestamp, and event data. Keep the original file unchanged, record who downloaded it and when, and perform analysis on a separate copy. Follow the organization’s evidence handling policy for storage and access.

Git event exports are distinct. The documentation describes a compressed newline-delimited JSON export for Git events and a separate date-range selection. Git events have a shorter retention period than administrative audit events. Escalate promptly when the investigation depends on older Git activity because the available window is limited. Do not promise that exporting the administrative log also captures every clone or push.

### API and reporting

The enterprise audit log API supports programmatic retrieval and filters. An integration can make repeatable reports, but it should use an appropriately scoped credential and respect the documented rate limit. Record the request parameters and retrieval time alongside the output. API collection is a reporting mechanism. It does not expand the underlying retention period or make unsupported event types searchable.

A useful incident report states the question, source, time range, query, result count, and known gaps. Separate confirmed events from interpretation. For example, “the export contains a team membership change by account X at time Y” is a factual observation. “The account intended to exfiltrate data” is an inference that requires other evidence.

## How it works in practice

The responder has a report that a contractor lost access at 16:00 UTC on Tuesday, but a team owner may have restored access later. The enterprise owner opens Enterprise settings, selects Audit log, and filters to the relevant organization and time interval. The owner checks membership-related actions and the contractor’s account as actor or target where the supported filters allow it. The search is repeated for the administrator who made the change because actor and affected user are different fields.

After confirming the relevant results, the owner exports the filtered audit activity as JSON. The owner records the filter expression and export time in the incident ticket, stores the original export in the approved evidence location, and asks the incident lead whether Git event export is also required. If it is, the owner chooses the Git Events export, selects a date range within its retention window, downloads the compressed JSON, and preserves that file separately.

The analyst then compares timestamps, repository and organization fields, and event actions. A spreadsheet can help visualize chronology, but the original JSON remains the source of record. When a report is shared outside the response group, unnecessary personal data should be minimized according to company policy. The report should not silently omit a gap. It should say that Git events were not present in the search results and identify whether a separate Git event export was collected.

For a recurring audit, the enterprise team can define a stable report procedure: which actions matter, who can retrieve them, how exports are retained, and who reviews exceptions. Access to audit data should be limited to staff with a business need. Automated collection should handle API errors and throttling by backing off rather than repeatedly retrying at full speed. Store checkpoints so a failed collection does not create an unrecognized gap.

### Interpret an empty result

An empty result can mean that the action did not happen, that the query omitted the relevant actor or action, that the selected interval was wrong, or that the event belongs to Git activity rather than the searchable audit log. Test the query with a known recent event when setting up a report process. In an investigation, ask a second authorized operator to review the filters before treating an empty result as conclusive.

## Comparison

| Data source | Typical use | Important boundary |
| --- | --- | --- |
| Enterprise audit log search | Find administrative actions using supported filters | Git events are not included in search results |
| Audit log export | Preserve structured administrative records for analysis | Available audit activity is limited by its retention window |
| Git events export | Review Git activity such as pushes or fetches | Separate export flow and shorter retention period |
| Audit log API | Repeatable reporting and integration | API limits and event coverage still apply |

### Evidence review: distinguish access changes from Git activity

An incident ticket says that a contractor’s access was removed on Tuesday afternoon and that a repository push may have occurred later that day. The enterprise owner searches the audit log for the contractor and finds an administrative membership event, but no push result. The search covered the reported interval and the relevant organization. A colleague concludes that no push occurred because the search is empty for that action. The conclusion exceeds what this source can show.

The observed membership event supports a statement about an administrative change. It does not show whether repository content was pushed. Enterprise audit search excludes Git events, so the missing push result is expected evidence from an incomplete source for that question. A separate explanation is that the push did not happen, but this requires reviewing the separate Git event data within its documented retention. The report also needs to check whether the alleged time falls inside the available Git event window. The seven day Git event retention makes prompt preservation material.

The owner exports the filtered administrative result as JSON and preserves the original with its query, time range, retrieval time, and collector recorded in the incident ticket. Then the owner asks the incident lead whether Git event export is required and, if so, collects the relevant available date range through its separate flow. The export is stored under the approved evidence controls. Analysis uses a copy, and a second responder checks the date and source labels before a finding is shared.

The report says the audit search found the membership event and did not include Git events. If a separate Git event export is collected, its actual contents and time range are reported independently. If the event is outside the available period or the export cannot answer the question, the gap is stated plainly. The team does not turn absence from one dataset into proof about another. This supports a fair investigation without claiming intent from a timestamp or access event alone.

:::predict ghadmin-l-019-predict What does the empty audit search establish about the reported push, and what source should the owner check next?
It establishes only that the enterprise audit search returned no matching administrative record; that search excludes Git events. The owner should promptly check the separate Git Events export for the relevant available date range and report its source and retention limit independently.
:::

```oca-lab
{
  "id": "github-admin-019-audit-git-evidence",
  "type": "branch",
  "title": "Separate administrative and Git event evidence",
  "prompt": "Use the incident timeline and documented event source boundaries to select the next evidence action.",
  "start": "search",
  "nodes": {
    "search": {
      "prompt": "The audit search shows an access removal but no push. The reported push was Tuesday, and the Git event retention window is seven days. What is the best conclusion and next action?",
      "choices": [
        {
          "label": "Conclude that no push occurred because the enterprise audit search returned no push record.",
          "verdict": "avoid",
          "outcome": "An unsupported negative finding is recorded",
          "explain": "The search source does not include Git events. Its empty result cannot establish that a push did not occur."
        },
        {
          "label": "Report the access event as administrative evidence and promptly check the separate Git Events export for the reported date.",
          "next": "preserve",
          "verdict": "best",
          "outcome": "The correct source is queried while it is available",
          "explain": "Git events are excluded from audit search, and the separate Git event data has a shorter documented retention window. The empty audit result cannot answer whether a push occurred."
        }
      ]
    },
    "preserve": {
      "prompt": "The separate Git Events export is available. What should the owner preserve with the files?",
      "choices": [
        {
          "label": "Keep the original exports unchanged and record each source, query or date range, retrieval time, and collector in the incident record.",
          "verdict": "best",
          "outcome": "The evidence can be reproduced and interpreted",
          "explain": "Administrative and Git exports have different scopes. Their collection details and originals should remain identifiable so analysis and conclusions can be reviewed."
        },
        {
          "label": "Combine both exports into one edited file and discard the originals after sharing a summary.",
          "verdict": "avoid",
          "outcome": "Source boundaries and original evidence are lost",
          "explain": "Combining and editing the only copies obscures which records came from each source and weakens preservation. Analyze copies and retain originals under approved controls."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating a missing search result as proof that no activity occurred. Confirm the action type, query qualifiers, date range, and whether the event is a Git event.
- Searching only the default recent interval. Specify the relevant dates when investigating older events within retention.
- Using a broad query and exporting a large, noisy result set. Narrow by time and supported filters, then preserve the query used.
- Editing the sole copy of an export during analysis. Preserve the original and work on a duplicate.
- Combining audit and Git exports without recording their different sources and time windows. Label each file and explain the difference in the report.
- Treating an audit event as proof of intent. Report the event as observed and keep interpretation separate.
:::

:::exam-lens Exam focus
- Identify the enterprise owner role required to search or export enterprise records.
- Select supported filters instead of assuming audit search is free-text.
- Explain why Git activity may require its own export.
- Account for the 180-day audit activity window and the seven-day Git event window documented for this enterprise view.
- Present a defensible report with query, dates, source, results, and limitations.
:::

## Summary

- The enterprise audit log is an administrative activity record, not a complete Git history.
- Search relies on supported filters, and Git events are excluded from search results.
- Export administrative activity as JSON or CSV for offline review.
- Git events use a separate export and a shorter documented retention window.
- Preserve originals, record collection details, and distinguish evidence from conclusions.
