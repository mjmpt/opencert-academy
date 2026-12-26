---
id: ghadmin-l-024
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-3.8
lang: en
title: Explain PAT and GitHub App rate limits
summary: Diagnose primary and secondary API limits by authentication type and response evidence.
origin: ai-draft
sources:
- url: https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api
  title: Rate limits for the REST API
  checked: '2026-12-13'
  expect:
  - All of these requests count towards your personal rate limit of 5,000 requests per hour
  - Primary rate limits for GitHub App user access tokens
  - The x-ratelimit-remaining header
- url: https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/rate-limits-for-github-apps
  title: Rate limits for GitHub Apps
  checked: '2026-12-13'
  expect:
  - The rate limit for GitHub Apps depends on whether the app authenticates with a user access token or an installation
    access token
  - GitHub may also apply secondary rate limits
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
A publishing platform uses a personal access token to refresh metadata for 90 repositories. During a release, the job receives intermittent `403` responses even though its dashboard estimates that it is below the hourly allowance. The platform team proposes replacing the token with a GitHub App and expects a single larger request pool. The administrator must explain which limit applies, how to inspect current status, and why changing credentials alone may not fix the incident.
:::

## What you need to know

### Primary limits depend on authentication

GitHub REST API primary limits measure requests over a time window. Unauthenticated public data requests are associated with the source IP and have a smaller budget. Authenticated requests using a PAT count toward the personal rate limit of the user. GitHub's published general authenticated user limit is 5,000 requests per hour. Some organization-owned GitHub Apps on GitHub Enterprise Cloud have a higher limit for requests made on behalf of users. Do not assume every app token receives that higher amount.

GitHub App installation access tokens have a separate installation limit model. The documented minimum is 5,000 requests per hour, and installations on GitHub Enterprise Cloud organizations receive 15,000 per hour. For qualifying non-enterprise installations, the budget can scale based on repository and organization user counts, up to a documented cap. App user access tokens instead follow the authenticated user's limit. They share that user's budget with other GitHub App or OAuth app requests and PAT requests made on the user behalf.

A higher-limit app can still reduce the remaining personal budget. GitHub documents that requests made on behalf of a user through a higher-limit app can consume the lower-limit personal budget as well. Therefore, a migration from PAT to a user access token does not necessarily isolate traffic. For organization automation, an installation access token is often a more appropriate design to assess, but installation permissions and repository scope still need review.

### Secondary limits are a separate control

Primary allowance is not the only restriction. Secondary limits respond to request patterns that can affect service availability. Too many concurrent requests, repeated calls to one endpoint, excessive compute, or too many content-generating operations can trigger a secondary limit. Such limits may apply even when a client believes its primary count is below budget. Some secondary thresholds are subject to change or are not disclosed.

The response should distinguish an exhausted primary budget from secondary throttling. For primary exhaustion, `x-ratelimit-remaining` is zero and `x-ratelimit-reset` identifies when the window resets. For secondary throttling, the response may be `403` or `429` with an explanatory message. If `retry-after` is present, wait for that period. Otherwise wait at least one minute, increase the delay exponentially after repeated failures, and bound retries. Continuing to send requests while limited can lead to integration restrictions.

### Read response headers as operational evidence

Every API response includes rate-limit headers for primary status. Useful values include the limit, remaining count, used count, reset time in UTC epoch seconds, and resource family. These response headers are authoritative for the request. `GET /rate_limit` can provide a periodic overview, but it may disagree with response headers because requests can be handled in different regions. Build pacing from response headers and avoid assuming the count is a perfectly stable global counter.

Collect the response status, headers, endpoint, token type, actor or installation identity, and request time when troubleshooting. Do not log credential values. Group requests by authentication identity because multiple jobs may share one user budget. A dashboard maintained by the client should be treated as an estimate until compared with actual response headers.

### Design a resilient client

Before raising limits, reduce avoidable work. Use conditional requests, pagination thoughtfully, cached data, and webhook events where they fit the use case. Limit concurrency and avoid repeatedly polling unchanged resources. Apply backoff when the API signals throttling. Keep retries idempotent and bounded, especially for writes. A response to a write request may be ambiguous if the connection failed after GitHub processed it, so inspect resulting state before repeating an operation.

Choose authentication to match the actor. A person acting interactively may use a PAT or GitHub CLI. A durable organization integration should evaluate a GitHub App, with an installation token for its installed repositories when supported. Rate limits are one design factor, not authorization. The app still needs minimal permissions, a controlled private key, and an installation scope. A larger allowance does not justify broader access or uncontrolled traffic.

| Credential path | Primary budget behavior | Operational implication |
|---|---|---|
| PAT | Counts against the user's authenticated budget | Multiple personal automation jobs can compete |
| GitHub App user token | Follows and shares the user's budget | User authorization does not create an isolated pool |
| GitHub App installation token | Uses installation budget model | Scope installation and monitor its actual headers |
| Unauthenticated request | Associated with originating IP | Suitable only for public data and lower-volume needs |

## How it works in practice

The release job records the response headers from a failing request. The `x-ratelimit-remaining` value is 780, so the primary user budget is not exhausted. The response body identifies a secondary limit. The current workflow fans out across 90 repositories with 60 concurrent workers and polls unchanged metadata every few seconds.

1. The administrator pauses retries for the affected job and records the status, endpoint, response headers, and request timestamp without recording the token.
2. The team reduces concurrency, adds a cache keyed by repository and update timestamp, and switches unchanged-state polling to webhook-triggered refreshes where appropriate.
3. The team introduces bounded backoff. It honors `retry-after` when present; otherwise it waits at least one minute and increases delay after each repeated secondary-limit response.
4. In parallel, the administrator reviews whether a GitHub App installation token is suitable for the organization integration. They compare required permissions and installation repository scope before migrating.
5. After migration, the team verifies real response headers from the installation token and tests a release at normal workload. A client-side estimate is not treated as proof of available capacity.

If the headers instead show `x-ratelimit-remaining: 0`, the job should wait until the UTC time in `x-ratelimit-reset` rather than retrying immediately. If the job uses a GitHub App user token, inspect other PAT and app activity made on behalf of that same user. That distinction prevents teams from blaming a GitHub App installation or raising a support request when the requests actually share a personal budget.

:::predict Three workers share one GitHub App installation. During a response burst, they retry immediately after rate limit responses, and the logs show repeated identical requests. What change should the integration owner make first?
A reporting integration begins returning rate limit responses during the morning close. The evidence must be interpreted with the alert, policy, identity, or network context described above. The administrator should choose the narrowest supported correction, preserve the relevant audit evidence, and verify the outcome against the original symptom. The specific resolution in this case follows from the observed record, not from assumptions about what usually fails.
:::

:::warning Common pitfalls
- **Equating a higher app limit with unlimited throughput.** Secondary limits still apply to request patterns.
- **Assuming all GitHub App tokens have installation budgets.** User access tokens follow the user's shared budget.
- **Using dashboard estimates over response headers.** Use the headers from the actual response for current primary status.
- **Retrying every `403` immediately.** Distinguish primary exhaustion from secondary throttling and back off.
- **Adding a GitHub App without reducing waste.** Caching and concurrency controls address the request pattern itself.
:::

:::exam-lens Exam focus
- Compare PAT, GitHub App user token, and installation token budget behavior.
- Interpret rate-limit headers and choose a safe retry time.
- Recognize that primary and secondary limits are different controls.
- Recommend workload controls and authentication changes without increasing permissions unnecessarily.
:::

## Worked case: evidence to decision

A reporting integration begins returning rate limit responses during the morning close. The team initially blames a single user token, but response headers show requests are authenticated as an installed GitHub App. The logs also show bursts from three workers and a retry loop that resends immediately. A separate possibility is a secondary limit caused by request behavior rather than exhaustion of the primary allowance. The administrator correlates timestamps, authentication identity, status, and available rate limit response headers before changing capacity. The records show the workers share an installation identity and retries amplify the burst. The owner adds bounded backoff that respects the response guidance and coordinates polling so workers do not repeat the same request. The team then compares primary and secondary limit evidence on a controlled run. It does not rotate credentials or create extra identities to evade limits. The next business close completes with fewer duplicate requests and no immediate retry storm. The incident record includes before and after request volume and the relevant response evidence. This makes the improvement measurable and gives operators a clear signal if future demand grows enough to justify an architectural change.

## Summary

- A PAT consumes the generating user's authenticated request budget.
- GitHub App user access tokens share a user's budget; installation tokens use an installation model.
- Secondary limits can apply even when primary requests remain.
- Use actual response headers and bounded backoff to guide clients.
- Reduce unnecessary polling and concurrency before treating a larger limit as the fix.
