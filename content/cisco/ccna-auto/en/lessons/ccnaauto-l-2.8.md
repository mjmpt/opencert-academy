---
id: ccnaauto-l-2.8
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-2.8]
title: "Compare REST, RPC, synchronous, and asynchronous APIs"
summary: "An automation team must choose how to integrate a portal with a network controller."
scenario: "An automation team must choose how to integrate a portal with a network controller. Some operations read a resource, some invoke an action, and a configuration task may take longer than one client connection should remain open."
sources:
  - url: https://developer.cisco.com/docs/catalyst-center/api-quick-start/
    title: "API Quick Start, Cisco Catalyst Center"
    checked: 2026-12-19
    expect: ["task-based response architecture", "GET requests are in JSON format"]
  - url: https://developer.cisco.com/docs/webex-meetings/xml-to-rest-migration-guide/
    title: "Webex Meetings XML to REST Migration Guide"
    checked: 2026-12-19
    expect: ["Webex REST APIs", "Webhooks"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
An operations portal needs to show current device inventory, ask a controller to deploy a template, and notify a service desk when a collaboration event occurs. These needs involve different interaction patterns. The portal should not treat every endpoint as a simple read, nor should it hold a browser request open for a long-running task.
:::

## What you need to know
### REST describes resources and their representations
REST is an architectural style for networked applications. In common REST APIs, a client addresses resources with URLs and uses HTTP methods to express operations. A `GET` often retrieves a representation, `POST` often creates or triggers processing, `PUT` commonly replaces or sets a resource, and `DELETE` requests removal. These are conventions, not a guarantee that every vendor implements identical behavior. Always follow the operation's API reference.

A resource representation is data describing a resource at a point in time. JSON is common, but an API can support other media types. The client sends headers such as `Accept` to express what it can process and may send `Content-Type` to describe a request body. A response can contain a resource, an error, a task reference, or no body. A REST path such as `/network-device/{id}` identifies the target resource; query parameters can filter, sort, or paginate a collection.

REST interfaces are often called resource-oriented because clients work with named resources. A client should not assume that a verb in a path makes an operation non-REST or that every operation is safe to retry. Check the method, documented side effects, response codes, and idempotency behavior. `GET` should not be used to cause a configuration change. A repeated `POST` might create duplicate work unless the API provides an idempotency key or a way to check operation state.

### RPC describes an operation or procedure
Remote procedure call, or RPC, exposes operations that a client invokes on a remote system. The request names an action or procedure and supplies arguments. Some RPC interfaces use a binary protocol, some use HTTP, and some encode procedure calls in JSON or XML. gRPC, for example, defines services and methods with protocol buffers. An RPC can run over HTTP while still being action-oriented rather than resource-oriented.

The useful distinction is the interface model, not the transport alone. An HTTP `POST` does not automatically make an interface RPC. A URL such as `/devices/123` with method and representation semantics is resource-oriented. An operation such as `ResetDevice(deviceId)` is procedure-oriented even if the request travels over HTTP. RPC can fit workflows with explicit commands, typed method contracts, or tightly defined service calls. REST can fit interoperable resource access and standard HTTP tooling. Real products may combine styles.

Network automation engineers may encounter RESTCONF and NETCONF alongside vendor APIs. NETCONF is an RPC protocol with operations such as `<get>`, `<get-config>`, `<edit-config>`, and `<commit>` encoded in XML and exchanged over a session. RESTCONF exposes network configuration and state through HTTP resources using YANG data models. These interfaces have different transport, framing, and operation semantics. Do not equate XML with RPC or HTTP with REST; examine the protocol and its defined operations.

### Synchronous calls wait for a result
In a synchronous request, the caller waits for the operation's response before continuing along that call path. The response may provide the requested data or report that the operation completed. This pattern is simple for a bounded lookup or a quick validation. The caller can process the response immediately and return it to a user.

Waiting does not mean the operation is guaranteed to finish within a useful time. A client timeout can occur while the server is still processing. The client may then not know whether a change was applied. Retrying a write without checking state can duplicate or reverse work. Set a realistic timeout and use the API's documented method for determining final state. A synchronous server can also return an error quickly, so a response is not synonymous with success.

### Asynchronous calls separate acceptance from completion
An asynchronous API lets the client submit work and receive an acknowledgement before that work is complete. A common pattern returns a task identifier, URL, or operation resource. The client polls that resource for state, or subscribes to an event when the API supports a callback or webhook. The client must distinguish “accepted” from “completed.” A 202 response usually means accepted for processing, but the operation contract controls the exact meaning.

Catalyst Center documents a task-based response architecture for its PUT, POST, and DELETE requests. A client follows the task URL with a GET to inspect additional response details. The first request therefore starts or schedules work; it does not by itself prove the configuration is active. The client should track task identity, wait using a bounded interval, inspect final state, and surface failure details. It should stop polling after a deadline and report that the outcome is unknown or still running instead of claiming success.

Polling too frequently wastes controller resources and may reach rate limits. Use an interval appropriate to expected task duration and documented service guidance. Apply a maximum elapsed time and a maximum number of polls. If the task endpoint reports a terminal failure, preserve its safe error details and stop. If a timeout occurs, query task status before resubmitting the original write.

### Events and callbacks avoid constant polling
An event-driven integration receives a notification when something happens. A webhook is a common HTTP callback pattern: the receiver registers a reachable endpoint, and the provider sends an HTTP request when a configured event occurs. This is asynchronous because the event may arrive after the initiating action and outside the original request's lifetime. Webex applications can use webhooks to receive events such as new messages or membership changes.

The receiver should verify the event according to the provider's instructions, acknowledge promptly, and process work safely. Notifications can be delayed, repeated, or delivered out of order. Make handlers idempotent where possible, record event identifiers, and fetch current resource state when the event is only a signal. A webhook is not a replacement for authorization or input validation. Protect the endpoint and avoid trusting event fields until the source and schema are verified.

| Pattern | Caller expectation | Typical use | Main concern |
| --- | --- | --- | --- |
| REST resource request | Exchange a resource representation | Read or update inventory | Method semantics and resource schema |
| RPC operation | Invoke a named procedure | Execute a specific command | Procedure contract and side effects |
| Synchronous request | Wait for a response on the call | Bounded lookup or validation | Timeout and uncertain write outcome |
| Asynchronous task | Receive acceptance, then check state | Long-running deployment | Track task through terminal state |
| Webhook event | Receive a later notification | React to an external event | Verify, deduplicate, and process safely |

These categories are not mutually exclusive. A REST API can accept a request synchronously or start asynchronous work. An RPC can also run synchronously or return a job identifier. Choose based on the operation contract, latency, failure model, and event volume, not on a label in a product brochure.

## How it works in practice
For a controller change that returns an asynchronous task, structure the client as two operations. The first submits the change and captures the task location. The second repeatedly reads task status until it reaches a final state or a local deadline. Use the exact paths, headers, and terminal state values in the controller's documentation. If the request times out before a task identifier arrives, inspect controller state before sending a duplicate change.

For a user-facing inventory page, a synchronous `GET` can be appropriate if the controller responds within the page's latency budget. If a full inventory export takes several minutes, submit an export job and let the portal show progress. For a “new message” notification, a webhook avoids repeatedly asking the service whether anything changed. The service still needs a recovery process for missed notifications, such as a periodic reconciliation using a documented list operation.

### Ticket evidence and competing explanations

A campus operations ticket says that a template deployment returned HTTP 202, but the access point still shows its previous profile. The portal team argues that the controller API failed because the visible state did not change. The automation engineer argues that the request succeeded because the response was accepted. Both readings overstate what the evidence proves. The status code and task reference show that the controller accepted work for processing. They do not prove that the task completed or that the intended resource changed.

The first diagnostic step is to preserve the task identifier and query the documented task resource. If the task is still running, the stale profile is consistent with normal asynchronous processing. If the task is terminal and reports a validation failure, the cause is the payload or a policy constraint. If the task reports success but a resource GET still shows the old profile, verify that the GET addresses the same device and profile scope. A cached portal view is another explanation, but it should be checked only after the authoritative API state. These checks resolve the disagreement by separating acceptance, execution, and observed resource state.

A different ticket involves repeated creation of duplicate maintenance records after a client timeout. The team initially blames unreliable REST behavior. The stronger explanation is an uncertain write outcome: the server may have completed the POST while the response was lost. Retrying an operation is not automatically safe merely because the client did not receive a response. An idempotency key, a request correlation identifier, or a follow-up lookup can establish whether the first operation created a record. If the API does not provide such a facility, the workflow should stop for reconciliation rather than silently submit another create request.

An event notification can also be confused with completion. A webhook that reports a configuration event is a separate delivery from the original call. A callback can be delayed, repeated, or arrive after a later event. Record the event identifier, validate the documented signature or source, and read current state when ordering matters. A webhook handler should acknowledge quickly and queue work; it should not hold the provider connection while a long controller task runs.

When choosing a pattern, state what the caller needs to know and when. A synchronous resource read fits a bounded inventory query. An asynchronous task fits work with uncertain duration. RPC is useful when the contract is a named operation with defined arguments, while REST describes resource interaction. These dimensions can overlap: a REST POST can start an asynchronous task. The operation contract, response semantics, and failure recovery decide the design.

:::predict A portal sent a documented REST POST to deploy a template and received HTTP 202 with a task URL. Two minutes later the device still shows its old profile. The portal team says the API failed, while the script owner says deployment is complete. What evidence should settle the ticket, and what does the 202 response establish?
A 202 response establishes acceptance for processing, not successful deployment. Query the returned task URL until it reaches a documented terminal state, then read the exact device and profile resource to verify the resulting configuration. If the task failed, retain its error details. If it succeeded but state is unchanged, check target identity and scope before blaming cache or retrying the write.
:::

:::warning Common pitfalls
- Treating REST and RPC as transport names instead of interface models.
- Assuming every HTTP `POST` creates a resource or is safe to repeat.
- Reporting an asynchronous request as complete when it only returned a task reference.
- Polling a task endpoint continuously without backoff or a deadline.
- Assuming a synchronous timeout means that a write did not happen.
- Trusting webhook payloads without authenticating the sender or validating the schema.
- Treating REST, RPC, synchronous, and asynchronous as mutually exclusive labels.
:::

:::exam-lens Exam focus
- Distinguish resource-oriented REST from procedure-oriented RPC.
- Identify when HTTP method and resource semantics must be checked in the API reference.
- Explain caller waiting in synchronous calls and task tracking in asynchronous calls.
- Interpret a task ID or acceptance response as a cue to check operation status.
- Select polling or event notifications based on the documented interface and workload.
- Recognize duplicate delivery, uncertain timeouts, and safe retry concerns.
:::

## Summary
- REST organizes access around resources and representations; RPC exposes named operations.
- The transport does not alone determine whether an interface is REST or RPC.
- Synchronous calls wait for a response; a timeout can leave write status uncertain.
- Asynchronous work needs a task or event flow that verifies terminal completion.
- Webhooks deliver events later and require verification, deduplication, and safe handling.
