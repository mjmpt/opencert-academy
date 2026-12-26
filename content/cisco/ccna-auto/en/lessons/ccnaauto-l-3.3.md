---
id: ccnaauto-l-3.3
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-3.4, ccnaauto-3.5]
title: "Automate collaboration and security platforms"
summary: "A service workflow creates a Webex space for a change and checks security events before implementation."
scenario: "A service workflow creates a Webex space for a change and checks security events before implementation. The engineer must use the right platform API, separate user-facing collaboration actions from security policy, and handle asynchronous event delivery safely."
sources:
  - url: https://developer.cisco.com/docs/webex-meetings/xml-to-rest-migration-guide/
    title: "Webex Meetings XML to REST Migration Guide"
    checked: 2026-12-19
    expect: ["Webex REST APIs", "access token"]
  - url: https://developer.cisco.com/docs/security-cloud-control/
    title: "Cisco Security Cloud Control API"
    checked: 2026-12-19
    expect: ["single integrated interface", "standard HTTP methods"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
Before a planned network change, an automation job creates a collaboration space, posts the approved change summary, and checks monitoring results. A separate security workflow may query policy or incident state. These actions touch different Cisco platforms and data types. The integration must request only the required permissions and avoid mixing collaboration content, telemetry, and security decisions.
:::

## What you need to know
### Collaboration APIs support people and conversation workflows
Cisco Webex APIs let applications work with collaboration resources such as people, spaces, memberships, messages, meetings, and devices. A change coordination script might create a space, add participants, post a message, or retrieve a meeting. Read the API reference to identify the resource path, method, required fields, authorization scopes, and rate constraints. “Room” remains in some API resource paths even when the user interface calls the space a Space. Use the documented path rather than renaming it based on the interface label.

Choose an authentication model that fits the caller. A user integration may act with an authorized user's delegated access. A bot can operate as an application identity with its own membership and content restrictions. An administrator integration can have broader reach and therefore needs careful scope control. Do not use a personal developer token in a production job. Select the least privilege scopes needed for the action and understand which user or bot appears as the actor.

Collaboration APIs often separate creating a resource from adding members or posting content. A space creation response may provide an ID that later operations require. Save only necessary identifiers and avoid copying access tokens into message text or logs. Before posting, confirm the destination space, intended recipients, and content classification. An automation error can expose internal change details to the wrong audience even when the HTTP request is technically valid.

### Security platforms expose policy, event, and investigation data
Cisco security products provide APIs for different control and visibility functions. Security Cloud Control can manage supported security products and policies. Secure Firewall APIs can manage firewall resources. Cisco XDR and related security services expose event or incident workflows. ThousandEyes provides network and application monitoring data that can help assess reachability and service health. These platforms do not share one universal schema or permission model.

Identify whether the task is reading telemetry, changing policy, managing an asset, or responding to an incident. An event record is evidence for investigation, not necessarily a complete root-cause analysis. A monitoring test reports measurements according to its configured agents, target, interval, and test type. A security policy update can change access across many flows. Use the product's exact API operation and validate scope before a write.

Read the platform's API index and authentication guide. Check required roles, tokens, organization context, supported operations, pagination, rate limits, and error formats. A credential that can read monitoring data might not authorize a firewall change. Do not broaden an integration's role to make an unrelated API call succeed. Request the narrow permission required by the specific operation and record the approval.

### Use event notifications as a signal, then verify state
Collaboration and security services may deliver notifications through webhooks or event subscriptions. The receiver should validate the provider's signature or secret mechanism, check the event type, and reject malformed input. Acknowledge quickly when the API expects a prompt response, then queue more expensive processing. Avoid holding a callback open while running network checks or calling several other APIs.

Events can be duplicated, delayed, or delivered out of order. Use event identifiers or stable resource and timestamp combinations to deduplicate when the product defines them. A webhook can indicate that a message, membership, alert, or incident changed, but the client may need to retrieve the current object to get its full state. Do not let an old event overwrite a newer observation. Keep a reconciliation process to recover from missed callbacks.

Rate limits can be shared across applications using the same account. A burst of messages or security queries can affect other integrations. Follow the platform's response headers and documented pacing. For 429 responses, respect retry guidance and add bounded backoff. Separate work across accounts only when product guidance recommends it and governance permits it. Do not evade a limit by creating unauthorized identities.

### Correlate cross-platform information carefully
A change record can link a ticket ID, Webex space ID, monitoring test ID, and security incident ID. These values belong to different systems. Preserve their platform context and do not assume one numeric ID is globally unique. A correlation record should state which platform produced each identifier, when it was observed, and whether it is a current state or a historical event.

Before a change, monitoring may provide a baseline. During the change, a collaboration message can report progress. Afterward, the automation can query the same tests and compare measurements. A security event can trigger a human review, but the script should not automatically relax policy to silence an alert unless that behavior has been explicitly approved. Define which results block a rollout, which create a warning, and which are informational.

Use only the data needed for the workflow. Messages can contain personal or confidential information. Monitoring and security events may include addresses, usernames, or topology details. Apply the organization's retention and access rules. Redact secrets and minimize copied payloads. A log line with a message body or incident evidence may be more sensitive than a status code.

| Task | Platform data | Safe automation pattern |
| --- | --- | --- |
| Coordinate a change | Webex spaces, memberships, messages | Confirm audience, use scoped token, record resource ID |
| Check service health | ThousandEyes tests and results | Read configured measurements and respect limits |
| Review security posture | Product policy or incident resources | Use least privilege and preserve incident context |
| React to an event | Webhook or event subscription | Verify source, deduplicate, then fetch current state |
| Correlate outcomes | IDs and timestamps from several services | Preserve platform namespace and minimize copied data |

## How it works in practice
For a change notification, first retrieve the approved change summary from the system of record. Resolve the intended Webex space and verify membership. Post only the sanitized summary with a link to the controlled ticket. Then query the documented monitoring test and retain its timestamp and result. If a security incident arrives during the window, record its ID and route it for review according to policy. Do not infer that the change caused the event solely because timestamps overlap.

Use sandbox or test tenant credentials for development. Test the denied-permission path, duplicate webhook, malformed payload, and rate-limit response. Verify that logs omit tokens and sensitive message or security content. In production, have an operator approve any policy change that the automation proposes unless the change workflow expressly permits automatic action.

### Separate collaboration workflow from security state

A change coordinator asks an automation job to create a Webex space, post an implementation notice, and confirm that a security event has been reviewed. The first draft uses one token and one generic “success” flag for all three actions. That design hides meaningful differences. A Webex API response can confirm a collaboration resource operation, while a security platform API has its own identity, resource model, and authorization. A message being posted does not establish that a security event was reviewed or that a policy decision was made.

Build the workflow as explicit steps. Resolve the approved change ID and participant list. Create or locate the collaboration space using the documented Webex operation. Save its returned identifier, then post a message that contains only the operational details participants need. Separately query the security platform for the relevant event using its documented filters and permissions. If the platform returns an event identifier and status, preserve both. Do not copy sensitive event details into a broad collaboration space merely because the API returned them.

The first competing explanation for a missing notification is that space creation failed. Check the response status and returned space ID before drawing that conclusion. If creation succeeded but posting returned an error, the failure is at the message operation. A 403 points toward permission or scope; a 429 points toward rate limiting; a timeout leaves the outcome uncertain. Before retrying a post after timeout, inspect the space or message history when the API supports a safe lookup. Otherwise use an approved correlation identifier or surface the uncertain state for an operator.

Event delivery creates a separate evidence problem. A webhook may be delayed or repeated, so receiving the same event twice should not trigger duplicate remediation or duplicate announcements. Validate the event source using the documented mechanism, record its identifier, and make processing idempotent. If the event body is only a notification, fetch the current event state from the security platform before acting. The event may have changed since delivery, and event order may not match the order in which the system processes messages.

Keep audit records scoped. Store service, operation, target ID, request ID, response status, and timestamp. Redact access tokens and avoid retaining personal or security details without a defined need. If the security lookup fails, the workflow can still create a collaboration space only if the change procedure allows that partial state. It must label the security check unresolved and prevent a message from claiming clearance. This is a workflow policy decision, not a transport success decision.

:::predict A Webex space was created and the implementation notice posted. The security event lookup then timed out. The workflow currently marks the entire ticket “ready” because the collaboration calls returned success. What should the operator record and what must remain unresolved?
Record the Webex operations as completed with their resource and request identifiers, and record the security lookup as unknown after timeout. Do not mark the ticket ready or claim the event was reviewed. Check the security platform's authoritative event state using the documented lookup before deciding whether the workflow may proceed.
:::

:::warning Common pitfalls
- Using a personal developer token for a production Webex integration.
- Assuming Webex, ThousandEyes, and security products share one permission model.
- Posting sensitive change details into an unverified collaboration space.
- Treating a webhook notification as the complete current resource state.
- Acting on a security event without checking its source and context.
- Ignoring rate limits shared by other applications using the same account.
- Assuming correlated timestamps prove causation between a change and an alert.
:::

:::exam-lens Exam focus
- Match collaboration and security workflows to the relevant Cisco platform API.
- Identify resource IDs, authorization, scope, and response validation requirements.
- Distinguish event notification from retrieving current state.
- Apply safe webhook processing, deduplication, and rate-limit handling.
- Correlate observations across platforms without treating IDs or permissions as interchangeable.
:::

## Summary
- Webex APIs manage collaboration resources; security and monitoring services expose distinct data and operations.
- Use each platform's documentation, identity model, and least privilege scopes.
- Verify event notifications and fetch current state where needed.
- Protect collaboration content and security evidence in logs and messages.
- Cross-platform correlation requires platform context and careful interpretation.
