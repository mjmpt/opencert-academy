---
id: mist-l-7.1
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-7.1]
lang: en
title: "Mist APIs: RESTful API, WebSockets, and Webhooks"
summary: "Mist API-first architecture, RESTful CRUD verbs and token types with rate limits, WebSocket streaming, and pub-sub Webhooks."
origin: ai-draft
sources:
  - url: https://www.mist.com/documentation/mist-api-introduction/
    title: "Mist API Introduction (Mist Documentation)"
    checked: 2026-12-08
    expect: ["RESTful API", "5000 API calls per hour"]
  - url: https://www.mist.com/documentation/org-api-token/
    title: "Org API Token (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Org Token", "User Token"]
  - url: https://www.mist.com/documentation/ports-enable-firewall/
    title: "Ports to Enable on Your Firewall (Mist Documentation)"
    checked: 2026-12-08
    expect: ["api-ws.mist.com", "websocket API"]
  - url: https://www.mist.com/documentation/webhooks/
    title: "Setting up Webhooks in Mist (Mist Documentation)"
    checked: 2026-12-08
    expect: ["pub-sub", "device-events", "audits"]
  - url: https://www.mist.com/documentation/november-7th-2024-updates/
    title: "November 7th 2024 Updates (Mist Documentation)"
    checked: 2026-12-08
    expect: ["BLE Asset RSSI", "Standard"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Your platform automation team is building three integrations around Juniper Mist: a CI/CD pipeline that provisions new branch sites and templates from Git, a live NOC wallboard showing client and AP state transitions in real time, and an automated Slack/ServiceNow pipeline that opens an incident whenever an AP goes offline or an admin deletes a WLAN. A developer asks whether all three integrations should simply poll `GET` endpoints every 10 seconds using their personal login token. You need to explain Mist's API-first design, why polling hits rate limits, and when to use the **RESTful API**, **WebSockets**, or **Webhooks** with proper **Org Tokens**.

## What you need to know

### Mist API-first architecture and RESTful API

Juniper Mist was built from the ground up as a **100% API platform**: every click in the Mist dashboard calls the exact same public **RESTful API** over **HTTPS** (`TCP 443`) using **JSON** payloads. Interactive documentation for your logged-in account is hosted at `https://api.mist.com/api/v1/docs/Home` (or your regional `api.*` host).

The RESTful API uses standard HTTP verbs organized around `/api/v1/orgs/:org_id/...` and `/api/v1/sites/:site_id/...`:

- **`GET`**: Retrieves a single resource (`/api/v1/sites/:site_id`) or a list of resources (`/api/v1/orgs/:org_id/sites`).
- **`POST`**: Creates a resource or overwrites an existing resource's fields with the submitted payload (omitted fields revert to defaults).
- **`PUT`**: Modifies only the specified fields in the JSON payload while leaving omitted fields intact.
- **`DELETE`**: Removes a resource.

### API authentication tokens and rate limits

Mist enforces a default rate limit of **5,000 API calls per hour**, resetting at the hourly boundary (`/api/v1/login` is rate-limited far more strictly after 3 failed logins to prevent brute-force attacks).

Mist supports two distinct API token types, and picking the wrong one breaks automation:

- **Org API Token** (`Organization > Settings`): Persists under the organization and is **not bound to any specific user** (it keeps working even if an engineer leaves the company). Each Org Token works only for that one organization, supports fine-grained per-token privileges, and has its **own independent 5,000 calls/hour rate limit**, so `OrgToken1` hitting its limit does not affect `OrgToken2`.
- **User API Token**: Persists under an individual user account, inherits that user's exact permissions across every MSP/Org the user can access, and **shares the 5,000 calls/hour limit with the user account and GUI login**. If `UserToken1` exhausts the rate limit, `UserToken2` and the admin's browser GUI login are also blocked until the hourly reset.

### WebSocket API

While REST follows request/response over `api.mist.com` (`TCP 443`), Mist's **WebSocket API** runs over persistent bidirectional TLS connections on `api-ws.mist.com` (`TCP 443`, or regional equivalents such as `api-ws.gc1.mist.com`, `api-ws.eu.mist.com`, `api-ws.ac5.mist.com`).

Both the Mist Admin UI (for live streaming views) and custom automation clients subscribe to WebSocket channels when they need low-latency, real-time telemetry streams without repeatedly polling REST `GET` endpoints.

### Webhooks (push pub-sub model)

**Webhooks** reverse the direction of communication: instead of your script polling Mist, the Mist Cloud acts as a **pub-sub** publisher and **pushes** real-time events via **HTTP POST** JSON payloads to a listener URL you host.

Key Webhook concepts and scopes:

- **Static source IPs**: Mist sends webhook HTTP POSTs from documented static source IP addresses per cloud instance so you can allowlist them safely on your perimeter firewall.
- **Configuration scopes**:
  - **Site-level Webhooks** (`Organization > Site Configuration > Webhooks` or API): Support all webhook topics. Site-level topics are organized into **Standard** (`Location`, `Network Services`, `Infrastructure` topics such as `alarms`, `device-events`, `audits`) and **Advanced** (`BLE Asset RSSI`, replacing legacy `Asset Raw` to isolate BLE devices without Wi-Fi noise). Note that only one section (Standard or Advanced) is selected per webhook.
  - **Organization-level Webhooks** (configured via API `/api/v1/orgs/:org_id/webhooks`): Focused on `audits` (mirroring `Organization > Audit Logs`) and `device-events` (such as `AP_CLAIMED`, `AP_CONFIGURED`, `AP_DISCONNECTED`, `AP_UPGRADE_FAILED`).
- **Aggregation and verification**: Mist batches events briefly and delivers them inside an `events` JSON array under the `topic` field. Adding an optional `secret` and custom HTTP headers lets your receiver verify payload authenticity before acting.

## How it works in practice

Implement all three Mist API interfaces cleanly for the automation team:

Step 1: Generate an **Org API Token** (`Organization > Settings`) with scoped permissions for the CI/CD pipeline so employee departures or heavy API bursts never lock out GUI logins. Use `PUT` when updating a site setting safely without resetting omitted fields:

```bash
# Update a site's timezone cleanly with PUT without wiping other site fields
curl -sS -X PUT \
  -H "Authorization: Token ${MIST_ORG_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"timezone": "America/New_York"}' \
  "https://api.mist.com/api/v1/sites/${MIST_SITE_ID}"
```

Step 2: Configure the NOC wallboard to open a persistent WebSocket stream to `wss://api-ws.mist.com/api-ws/v1/stream` (ensuring firewall outbound `TCP 443` to `api-ws.*` is allowed) rather than polling REST every 10 seconds.

Step 3: Create an Organization-level Webhook via REST API so Mist pushes `audits` and `device-events` to your incident webhook listener (and verify `secret` HMAC signatures on arrival):

```json
{
  "name": "NOC-Incident-Webhook",
  "url": "https://hooks.example.com/mist-events",
  "topics": ["audits", "device-events"],
  "enabled": true,
  "org_id": "9777c1a0-6ef6-11e6-8bbf-02e208b2d34f",
  "secret": "replace-with-shared-hmac-secret"
}
```

Sample `audits` payload pushed by Mist to the listener:

```json
{
  "topic": "audits",
  "events": [
    {
      "admin_name": "Alex Rivera alex.rivera@example.com",
      "id": "e90612bd-d3f4-456c-90c4-759907631ecc",
      "message": "Delete WLAN \"Guest-Temp\"",
      "org_id": "9777c1a0-6ef6-11e6-8bbf-02e208b2d34f",
      "site_id": "49ff76e0-a283-4e7d-b38d-041f1e9aff3c",
      "src_ip": "198.51.100.44",
      "timestamp": 1733688481.79,
      "wlan_id": "None"
    }
  ]
}
```

### Mist RESTful API vs WebSocket vs Webhooks

| Characteristic | RESTful API | WebSocket API | Webhooks |
|---|---|---|---|
| Communication model | Request / response (pull) | Persistent bidirectional stream | Event-driven HTTP POST (push pub-sub) |
| Primary host (Global 01) | `api.mist.com` (`TCP 443`) | `api-ws.mist.com` (`TCP 443`) | Mist static source IPs -> your HTTPS server |
| Payload / verbs | JSON over `GET`, `POST`, `PUT`, `DELETE` | Streaming JSON messages over TLS WebSocket | JSON `{ "topic": ..., "events": [...] }` |
| Rate / scale behavior | 5,000 calls/hour per Org Token or per User | Real-time push without repeated HTTP polling | Batched `events` array per trigger window |
| Best use case | Provisioning, templates, inventory, SLE queries | Live dashboards, interactive telemetry streams | Incident alerts, SIEM/Audit forwarding, BLE asset tracking |

## Common pitfalls

- **Using a User API Token for production automation scripts.** If the engineer leaves or their script exhausts the 5,000 calls/hour quota, both automation and the admin's Mist GUI login stop working; use an **Org API Token** instead.
- **Using `POST` instead of `PUT` to update an existing resource.** `POST` overwrites existing settings and reverts omitted fields, whereas `PUT` modifies only the fields supplied.
- **Polling REST endpoints every few seconds to detect AP disconnects or audit changes.** Continuous polling wastes the 5,000/hour call budget; use **Webhooks** (`device-events`, `audits`, `alarms`) or **WebSockets** (`api-ws.*`).
- **Trying to create an Organization-level `audits` webhook solely in the site-level GUI.** Org-level webhooks (`audits`, `device-events`) are configured via the Org Webhooks API (`/api/v1/orgs/:org_id/webhooks`).
- **Forgetting to allow Mist's static Webhook source IPs on your inbound firewall.** Inbound HTTPS POSTs from the regional Mist Cloud will time out unless those published IPs are permitted.

## Exam focus

- Know that Mist is a **100% API platform** using RESTful HTTPS/JSON (`GET`, `POST` overwrite vs `PUT` partial update, `DELETE`), **5,000 calls/hour** rate limit, and stricter `/api/v1/login` brute-force limits.
- Contrast **Org API Tokens** (org-scoped, user-independent, per-token rate limit) vs **User API Tokens** (user-bound across orgs, shared rate limit affecting GUI login).
- Understand when to use **RESTful** (provisioning/queries), **WebSocket** (`api-ws.*` streaming), and **Webhooks** (HTTP POST pub-sub push for `audits`, `device-events`, `alarms`, `location` / `BLE Asset RSSI`).
- Know how to secure and parse Webhooks (`secret`, custom headers, static source IPs, `events` array).

## Summary

- Every Mist dashboard operation is backed by the RESTful JSON API (`api.*`) with a 5,000 calls/hour limit.
- Prefer Org API Tokens over User API Tokens for automation because Org Tokens are independent of user accounts and isolate rate-limit consumption.
- WebSockets (`api-ws.*`, TCP 443) deliver persistent bidirectional real-time streams for live telemetry and UI updates.
- Webhooks push batched JSON event arrays (`audits`, `device-events`, `alarms`, location/BLE topics) over HTTPS POST from published Mist static source IPs.
