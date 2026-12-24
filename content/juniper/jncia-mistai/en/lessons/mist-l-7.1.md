---
id: mist-l-7.1
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-7.1]
lang: en
title: "Mist APIs, WebSocket streams, and webhooks"
summary: "Choose a read-only REST check, a documented regional WebSocket subscription, or a delivered webhook according to the evidence needed."
origin: ai-draft
sources:
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/automation-integration/topics/concept/restful-api-overview.html
    title: "Mist RESTful API overview"
    checked: 2026-12-23
    expect: ["GET", "POST", "PUT", "DELETE"]
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/automation-integration/topics/topic-map/api-endpoint-url-global-regions.html
    title: "API endpoint URL global regions"
    checked: 2026-12-23
    expect: ["api.eu.mist.com", "api.mist.com"]
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/automation-integration/topics/topic-map/use-postman-for-websocket.html
    title: "Use Postman for WebSocket"
    checked: 2026-12-23
    expect: ["WebSocket"]
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/automation-integration/topics/concept/addition-webhooks-documentation.html
    title: "Webhooks documentation"
    checked: 2026-12-23
    expect: ["webhook"]
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/automation-integration/topics/concept/webhook-message-flow.html
    title: "Webhook message flow"
    checked: 2026-12-23
    expect: ["message"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A campus operations team has three requests. A technician needs to inspect current client statistics for one site. The NOC wants a continuously updating client view. The service desk wants to know whether a Mist webhook reached its receiver. These are related integration tasks, but each produces different evidence. You will choose a regional API host, make the first check read-only, establish a WebSocket subscription before expecting stream data, and distinguish a simulated receiver log from a verified cloud configuration.

## What you need to know

### REST reads and change methods

Mist REST APIs use HTTPS and JSON. `GET` reads a resource. Other methods can create, update, or remove resources according to the endpoint's documented behavior. Never infer the precise effect of a method solely from its name or from a generic claim about every endpoint. Check the current endpoint reference before any operation that can change configuration. For an investigation, prefer a documented GET and keep the path scoped to the needed organization, site, device, or client.

Mist API hostnames vary by cloud region. Derive the API endpoint from the actual portal hostname and the current regional endpoint reference. For example, the global and EMEA examples differ. A global URL pasted into an EMEA tenant can fail or reach the wrong environment. Confirm tenant and region with the ticket owner. Use a protected token with only the access needed for the read. Keep credentials out of command transcripts, lesson examples, shell history, and ticket attachments.

A safe request pattern is below. It deliberately leaves host and IDs as environment variables because values depend on the tenant:

```bash
curl --fail-with-body -sS -H "Authorization: Token ${MIST_READ_TOKEN}" \
  "https://${MIST_API_HOST}/api/v1/sites/${SITE_ID}/stats/clients"
```

The [Juniper Mist wireless client statistics reference](https://www.postman.com/juniper-mist/mist-systems-s-public-workspace/http-request/224925-41ba340c-5dea-43b1-b5f6-f0278a50a8b8) documents the site path and response fields. The following simulated excerpt shows the three fields the operator needs for the ticket. Check `last_seen` against the incident time before drawing conclusions. A successful response is a snapshot and creates no subscription.

```json
[
  {
    "hostname": "sim-clinic-laptop-07",
    "ssid": "Clinic-Staff",
    "last_seen": 1798016280
  }
]
```

### WebSocket means connection plus subscription

Mist documents a WebSocket stream at `wss://{{host-ws}}/api-ws/v1/stream`. The WebSocket hostname must match the portal's region. A connection alone does not mean that a client data channel is subscribed. The documented workflow connects and then sends a subscription for a channel such as:

```text
/sites/{{site_id}}/stats/clients
```

The site ID must identify the approved scope. In the documented Postman flow, a successful subscription receives a confirmation before stream messages are expected. Until that confirmation appears, report “connected” rather than “streaming.” Keep the test read-only and disconnect when the observation window ends. Do not copy a live credential or a real customer identifier into a saved collection or a training artifact.

### Webhooks are receiver-side evidence

A webhook lets Mist send event notifications to a configured receiver. The cloud delivery is an HTTP request to the receiver URL. A receiver log can demonstrate that a particular request arrived, with its time and available topic context. It does not by itself prove that the configured URL, topic selection, secret verification, or all future deliveries are correct. Conversely, seeing a webhook configuration in a portal or API response does not prove that the receiver accepted a delivery.

Treat three checks separately: REST response for a resource, WebSocket subscription confirmation and stream event, and webhook receiver receipt. Keep the event scope and timestamps. Do not invent a universal webhook payload shape or claim that all events use the same fields. Consult the current topic documentation for the event type in question.

## How it works in practice

The campus NOC is asked to verify an affected site's current client statistics, keep a live view for the next ten minutes, and review a simulated alert receipt:

1. Confirm the tenant and portal region. Set `MIST_API_HOST` to the matching regional hostname and `SITE_ID` to the affected site. Use an authorized read token. Run only the documented GET needed for the snapshot.
2. Save the time and selected site with the response. A success response means the REST read completed; it does not mean the data will keep updating.
3. For live monitoring, connect to the documented regional WebSocket URL and subscribe to `/sites/{{site_id}}/stats/clients`. Wait for the subscription confirmation. Only then record that the stream is active. Stop after the approved window.
4. Review the receiver's simulated log below as evidence of one received notification. Confirm the receiver timestamp, source configuration, and relevant topic through the normal controls before saying the integration is healthy.

**Simulated training observations:**

```text
REST GET: HTTP 200, site=sim-clinic-01, response_time=2026-12-23T09:02:11Z
WebSocket: connected to regional host
Subscription confirmation: /sites/sim-clinic-01/stats/clients
Stream observation: one simulated client-stat update at 2026-12-23T09:03:04Z
Webhook receiver: simulated request observed at 2026-12-23T09:04:20Z, topic context recorded as device-events
```

These lines are invented examples. They show three different observations and cannot be used as evidence for any actual tenant. In a real incident, preserve sanitized output and the exact tenant, region, site scope, time, and source of each observation. Avoid storing token values or user-identifying payload data unnecessarily.

Compare time evidence before deciding that an event is current or missing. Preserve the receiver's reported timestamp and the time the receiver actually logged the request, with the time zone or UTC offset used by each system. If the event includes a documented event timestamp, compare it with the receiver time and the incident window. A gap can mean the event describes an earlier condition, clocks differ, or delivery arrived later than the event occurred. It does not by itself identify why. For the REST client snapshot, compare the documented `last_seen` value with the ticket time. A record returned now can still describe a client last observed earlier; HTTP 200 confirms the read completed, not that every field reflects the current instant.

When a webhook expected during the incident is absent from the receiver log, first verify the selected site or organization scope, configured topic, destination, and receiver time range. Check the receiver's own ingress and processing logs for an accepted request, rejection, or parse error. Then compare those records with any relevant documented Mist event and the webhook configuration evidence available to the administrator. Record the search interval and what was checked. Do not claim a delivery retry interval, eventual delivery, or guaranteed ordering unless the current topic documentation states it. If matching records show duplicate or late arrivals, retain their timestamps and event identifiers when present, and ask the receiver owner whether duplicate handling is idempotent. A duplicate observation is not automatically proof of a Mist defect, and a missing log entry is not proof that Mist never sent a request. State the boundary of the evidence and escalate with the sanitized records.

```oca-lab
{
  "id": "mist-l-7-1-integration-evidence",
  "type": "branch",
  "title": "Choose the correct integration evidence",
  "prompt": "The site owner asks whether the live client view and event receiver are healthy. Choose the next verification step.",
  "trademark": "HPE and Juniper are trademarks of Hewlett Packard Enterprise and Juniper Networks. OpenCert Academy is independent and is not affiliated with or endorsed by HPE or Juniper Networks.",
  "start": "d1",
  "nodes": {
    "d1": {
      "prompt": "You need a live client view for one confirmed site. What establishes an active Mist WebSocket stream?",
      "choices": [
        {"label": "Connect to the regional stream endpoint, subscribe to /sites/{{site_id}}/stats/clients, and observe confirmation", "next": "d2", "verdict": "best", "outcome": "Subscription evidence collected", "explain": "A connection is not the subscription. The documented workflow confirms the requested channel before stream data is expected."},
        {"label": "Open a REST GET once and call the response a continuous stream", "verdict": "avoid", "outcome": "Point-in-time read confused with stream", "explain": "A REST response is a snapshot. It does not establish a WebSocket subscription or ongoing messages."},
        {"label": "Connect to the global WebSocket hostname for every tenant and skip the channel subscription", "verdict": "avoid", "outcome": "Region and channel omitted", "explain": "Use the tenant's regional host and explicitly subscribe to the documented site channel."}
      ]
    },
    "d2": {
      "prompt": "A simulated receiver log shows one webhook request. What is the correct report?",
      "choices": [
        {"label": "One request was observed at that time; verify configured topic and future delivery separately", "verdict": "best", "outcome": "Claim limited to evidence", "explain": "Receiver evidence confirms one observed arrival. It does not prove every future event or all configuration details."},
        {"label": "Every Mist webhook topic is now proven healthy", "verdict": "avoid", "outcome": "Overgeneralized receipt", "explain": "One request is not proof of all topics, delivery periods, or downstream processing."}
      ]
    }
  }
}
```

## Evidence comparison

| Observation | Evidence it gives | Evidence still needed |
|---|---|---|
| REST GET response | One endpoint response at a time | Freshness, correct scope, and any later state |
| WebSocket connection | Transport connection was established | Channel subscription confirmation and stream messages |
| Subscription confirmation | Requested channel accepted for the session | Actual messages during the observation period |
| Receiver log entry | One notification reached the receiver | Topic configuration, signature handling, and future delivery |

## Common pitfalls

- **Treating a GET as a continuous feed.** It is a point-in-time response.
- **Treating a WebSocket connection as subscribed.** Wait for the documented channel confirmation.
- **Using the global hostname for a regional tenant.** Resolve the tenant's region first.
- **Assuming POST or PUT has one universal overwrite or partial-update rule.** Consult the exact current endpoint documentation before any write.
- **Claiming one webhook receipt proves the entire integration.** Report exactly what arrived and when.
- **Putting credentials or customer payloads in examples.** Use protected variables and sanitized records.

## Exam focus

Contrast REST request/response, WebSocket session and subscription, and webhook delivery. Identify the documented stream URL path `/api-ws/v1/stream` and the site client channel. Explain why tenant region, site scope, subscription confirmation, and receiver evidence matter. Keep operational examples read-only and avoid applying general method semantics where an endpoint-specific reference is required.

## Summary

A REST GET yields a scoped snapshot. A WebSocket connection must be followed by a documented channel subscription and confirmation before it is called a stream. A webhook receiver log records a delivered request, not the health of every topic or future delivery. Use the tenant's regional host, protect credentials, and state only what the observed evidence proves.
