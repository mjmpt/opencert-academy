---
id: ccnaauto-l-2.2
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-2.2]
title: "Use webhooks for event-driven workflows"
summary: "A network team wants its ticket service to learn about device reachability events without polling the controller every minute."
scenario: "A network team wants its ticket service to learn about device reachability events without polling the controller every minute. The controller can send an HTTP notification to a registered endpoint, but the team must build a receiver that acknowledges quickly and handles repeated or delayed events safely."
sources:
  - url: https://www.cisco.com/c/en/us/td/docs/cloud-systems-management/network-automation-and-management/Catalyst-Center-Platform-Documentation/3-3-x/user-guide/cisco-catalyst-center-platform-ug-3-3-x/b-dnac-platform-ug-3-3-x-chapter-0111/t_work_with_event_notifications.html
    title: "Configure event notifications, Cisco Catalyst Center Platform 3.3.x"
    checked: 2026-12-23
    expect: ["rest api endpoint", "webhook"]
  - url: https://developer.cisco.com/meraki/webhooks/introduction/
    title: "Meraki webhooks and sample webhook schemas"
    checked: 2026-12-19
    expect: ["Webhook receivers must respond in under 2 seconds", "maximum of three attempts total"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
A network team wants its ticket service to learn about device reachability events without polling the controller every minute. The controller can send an HTTP notification to a registered endpoint, but the team must build a receiver that acknowledges quickly and handles repeated or delayed events safely. A webhook can reduce polling work, but it transfers responsibility for endpoint availability and event handling to the receiving system.
:::

:::predict The receiver log shows three deliveries with the same event identifier after a slow ticket database write. The sender expects a response in under two seconds and retries on failure. What should the receiver do?
Validate and durably enqueue the event, return the required success response promptly, and make downstream ticket processing idempotent by recording the event identifier.
:::

```oca-lab
{
  "id": "ccnaauto-2-2-webhook-triage",
  "type": "branch",
  "title": "Webhook receiver triage",
  "start": "ccnaauto-2-2-webhook-triage-start",
  "nodes": {
    "ccnaauto-2-2-webhook-triage-start": {
      "prompt": "A reachability webhook arrives twice. The receiver took 2.4 seconds to respond, and the ticket store is intermittently slow. Choose the first operational response.",
      "choices": [
        {
          "label": "Persist the event identifier to a durable queue and acknowledge promptly.",
          "verdict": "best",
          "outcome": "Best next step",
          "explain": "A durable handoff protects the event while the receiver responds quickly. Continue processing asynchronously with duplicate detection.",
          "next": "ccnaauto-2-2-webhook-triage-followup"
        },
        {
          "label": "Increase the sender retry count and let the request wait for the ticket write.",
          "verdict": "avoid",
          "outcome": "Avoid this response",
          "explain": "Longer synchronous work increases timeout risk and duplicates. Keep the receiver responsive and move durable processing behind the acknowledgement."
        }
      ]
    },
    "ccnaauto-2-2-webhook-triage-followup": {
      "prompt": "Record the event identifier and compare delivery timestamps with the receiver acknowledgement log. Which processing safeguard is required before creating a ticket?",
      "choices": [
        {
          "label": "Create a ticket for every delivery because retries prove distinct events.",
          "verdict": "avoid",
          "outcome": "Avoid this response",
          "explain": "A retry can carry the same event. Creating a ticket for every delivery duplicates work."
        },
        {
          "label": "Make ticket creation idempotent using the stored event identifier.",
          "verdict": "best",
          "outcome": "Best next step",
          "explain": "A stable event identifier lets the worker recognize a redelivery and avoid a second ticket."
        }
      ]
    }
  }
}
```

## What you need to know
### A webhook is a callback request triggered by an event
A webhook lets a service notify another service when a selected event occurs. The publisher sends an HTTP request to a configured receiver endpoint. In Cisco Catalyst Center, a selected event can trigger a REST API POST or PUT call with a JSON payload. The receiver can use the notification to create an alert, update a ticket, or start a workflow.

This is different from polling. A polling client repeatedly asks for changes, including when nothing has changed. A webhook publisher sends a notification after a subscribed event, so the receiver does not need to ask continuously. Polling can still be useful when the publisher has no event delivery feature, when periodic reconciliation is required, or when the consumer needs a complete current snapshot rather than event notifications.

Webhooks are asynchronous from the perspective of the original event source. The sender does not wait for an operator to finish reviewing a ticket. It makes a request to the receiver and expects an HTTP result. The receiver should validate the payload, record a durable event or enqueue work, and return a response within the product's documented requirements. Long-running actions should happen after acknowledgement in a worker or workflow engine.

### The sender and receiver have separate responsibilities
The sender needs an event subscription, a reachable callback URL, and a documented payload. The receiver needs a network route from the sender, an accepted HTTP method, request parsing, authentication or signature validation where provided, and a response that meets the sender's contract. Cisco Catalyst Center recommends confirming HTTP or HTTPS connectivity from the controller to the callback endpoint before subscribing.

Design the receiver for the actual network boundary. A URL may work from an engineer's laptop and fail from the controller because of routing, DNS, a proxy, or firewall policy. TLS certificate validity and hostname matching matter. If the endpoint is private, confirm the sender can reach it. If the endpoint is exposed beyond a trusted network, require an authentication mechanism supported by the publisher and reject requests that fail validation.

### Acknowledgement, retries, and duplicates matter
Webhook senders often use a success response to decide whether delivery worked. Meraki's documented receiver guidance requires a response in under two seconds and describes up to two retries after a failed delivery, for a maximum of three attempts. Those limits belong to that product's current documentation. Do not assume another publisher uses the same timeout or retry schedule.

Retries mean the same logical event may arrive more than once. A receiver should identify events using a stable event identifier when one is supplied and make processing idempotent. Idempotent handling means processing a duplicate does not create a second ticket, repeat a dangerous action, or corrupt state. Store the event identifier and outcome, or use a downstream operation with an idempotency key.

Return the required acknowledgement only after the receiver has safely accepted responsibility for the event. If the receiver returns success before storing or queuing the event, a crash can lose it. If it performs a long task before replying, the sender may time out and retry while the original work continues. Persist the payload or an essential validated representation, enqueue work, then reply within the documented window.

### Event notification is not a full state guarantee
An event describes something the publisher observed at a time. Delivery may be delayed, repeated, or unavailable during an outage. A later event may supersede an earlier one. Before an automated action changes network configuration, query current device state and check the event's timestamp and identifier. Reconcile against an authoritative source rather than treating an old notification as current truth.

Use a periodic reconciliation process when missing one notification would leave the system in an incorrect state. The webhook gives prompt awareness; reconciliation compares current state with the expected state. Store enough information to investigate event processing without logging credentials or unnecessary personal data. Monitor receiver health, queue depth, processing failures, and disabled subscriptions.

| Pattern | How it starts | Strength | Operational concern |
| --- | --- | --- | --- |
| Polling | Client asks for updates on a schedule | Consumer controls query timing and can request current state | Repeated requests create load and can add detection delay |
| Webhook | Publisher calls a receiver after a subscribed event | Prompt event notification without constant queries | Receiver must be reachable and handle retries, duplicates, and delay |
| Reconciliation | Consumer compares actual and expected state periodically or on demand | Detects missed events and drift | Requires an authoritative state source and a defined repair process |

### Separate notification from change authorization
A webhook should not automatically authorize a network change. Treat the payload as untrusted input even when it comes from a known platform. Validate the event type, source, timestamp, target identifier, and payload schema. Apply allowlists to actions. A callback can create a ticket or enqueue an approved workflow, while a separate process checks permissions and change policy before touching devices.

## How it works in practice
For a reachability alert, configure the publisher to send a callback to an HTTPS endpoint reachable from the controller. The receiver should validate the request, store an event identifier, enqueue processing, and acknowledge according to the product's requirements. A simplified handler might look like this:

```python
from flask import Flask, request, abort

app = Flask(__name__)

@app.post("/events/network")
def receive_event():
    event = request.get_json(silent=True)
    if not isinstance(event, dict):
        abort(400)
    if not isinstance(event.get("eventId"), str):
        abort(400)
    if not isinstance(event.get("deviceId"), str):
        abort(400)
    save_if_new(event["eventId"], event)
    enqueue_event(event["eventId"])
    return "", 200
```

`save_if_new` must use durable storage with a uniqueness check on the event identifier. If the event is already present, the handler can acknowledge it without creating duplicate work. The asynchronous worker can retrieve current device state and create or update a ticket. It should not execute a configuration change until separate authorization and approval checks pass.

Test the receiver from the controller's network path. Send a documented test event, verify the expected acknowledgement, confirm the payload was stored once, and check that a duplicate does not duplicate downstream work. Test an invalid payload, unavailable storage, expired TLS certificate, and a slow receiver. Monitor the configured subscription after deployment because sustained delivery failures can cause some products to disable a receiver.

:::warning Common pitfalls
- Replacing polling with a webhook and assuming every event will be delivered exactly once. Handle retries, duplicates, and gaps.
- Performing a long workflow before replying. Store or enqueue the event and acknowledge within the documented limit.
- Trusting the event payload as current state. Confirm live device state before taking action.
- Testing endpoint reachability only from a laptop. Verify routing, DNS, TLS, and firewall access from the publisher.
- Returning success before persisting the event. A receiver crash can lose acknowledged work.
- Letting a callback directly change production configuration. Validate input and apply separate authorization and change controls.
:::

:::exam-lens Exam focus
- Distinguish event-driven webhook callbacks from client polling.
- Identify publisher, subscription, callback endpoint, payload, and acknowledgement roles.
- Explain why retries require idempotent handling and why delayed events need state checks.
- Select receiver checks for connectivity, TLS, payload validation, response timing, and health monitoring.
:::

## Summary
- A webhook is an HTTP callback sent after a subscribed event.
- The receiver validates and durably accepts an event, then acknowledges within the documented requirements.
- Retries can produce duplicates, so use event identifiers and idempotent processing.
- Event delivery does not guarantee current state or complete delivery; reconcile when needed.
- Keep notification separate from authorization to change network devices.
