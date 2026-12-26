---
id: devops-l-4.1g
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-4.1]
lang: en
title: "Call Junos RPCs and handle structured results in PyEZ"
summary: "Choose a device operation, inspect structured results, and distinguish command output from RPC status."
scenario: "An operations report needs interface state and must identify RPC failures separately from interfaces that are down."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/rest-api/topics/concept/rest-api-overview.html
    title: "Understanding the REST API"
    checked: 2026-12-19
    expect: ["execute remote procedure calls", "Junos OS devices"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-tables-op-defining.html
    title: "Define Junos PyEZ Operational Tables for Structured Output"
    checked: 2026-12-19
    expect: ["operational Tables", "structured output"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-rpcs-executing.html
    title: "Use Junos PyEZ to Execute RPCs on Junos Devices"
    checked: 2026-12-19
    expect: ["get_interface_information"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A monitoring service checks physical interface status on a fleet of Junos devices. The first implementation runs a text command and searches for `up`. It reports a device as unhealthy when output spacing changes and marks a failed RPC as an interface outage. The team needs a structured request and a result model that distinguishes device state from data collection errors.
:::

## What you need to know

### RPCs request Junos operations

Junos exposes remote procedure calls for management operations. A client requests an operation such as interface information and receives a structured result. Junos REST API uses RPCs through HTTP, and Junos PyEZ can also execute RPCs through its management interfaces. The RPC identifies the device operation. The transport and client determine how the request reaches the device.

An RPC is preferable to scraping human-readable output when the client needs stable fields and values. The client can select an interface name and status element from returned XML, or use an operational Table to map data into named fields. The method should match the task and supported Junos release. Do not invent an RPC name from a CLI command; confirm the operation in Juniper documentation or use a client method that maps to the documented RPC.

### Operational Tables structure command output

Junos PyEZ operational Tables can parse structured output into fields. A Table definition specifies the command or RPC and the output elements to extract. A View maps selected data to meaningful field names. This is useful when several tasks need the same response shape, because the parsing logic can be reused rather than repeated in each script.

A Table does not make the output correct automatically. Validate that the selected fields match the response from the device and that each value remains associated with the right parent element. If a response contains repeated physical interface nodes, read name and status within each node. Avoid extracting two independent lists and pairing them by position.

### Separate device state from request status

The job should model at least three outcomes: the RPC succeeded and the interface is up; the RPC succeeded and the interface reports a non-up state; and the RPC failed or returned data that could not be parsed. A non-up state is a device finding. A failed RPC leaves state unknown. These statuses need different response actions.

For example, `down` may trigger a network investigation. `unknown` may trigger a management path or service investigation. Treating both as `down` can create false outage alarms. Treating both as `up` hides failures. The report should include collection time and device identity so consumers can tell how current the observation is.

| Result | What it means | Appropriate response |
|---|---|---|
| RPC success, interface up | Device returned the expected state | Record healthy at collection time |
| RPC success, interface down | Device reports a non-up operational state | Investigate link, configuration, or maintenance context |
| RPC success, interface absent | The requested interface was not in the returned data | Check inventory, platform, and response scope |
| RPC error | Junos returned an unsuccessful operation | Inspect RPC error and account permission |
| Session failure | Client did not obtain a device response | Check service, network path, and authentication |
| Parse error | Response did not match expected structure | Inspect XML shape, version, or Table mapping |

### Keep queries narrow and deliberate

An RPC can return more data than a report needs. Select the relevant command and fields to reduce runtime and avoid retaining unrelated configuration. If a specific interface is in scope, request the needed details and validate the exact interface name. If the task needs the whole device inventory, use a query designed for that purpose rather than repeating many per-interface requests.

Do not assume the same RPC output is identical across all Junos releases or platforms. The exam names specific software versions, but fleet automation may run on other devices. Check capabilities, test representative platforms, and handle absent fields explicitly. A missing field should not be converted to an empty string that could be mistaken for a valid result.

## How it works in practice

With an open PyEZ Device named `dev`, request a single physical interface. This example assumes a reply with unqualified element names. Inspect the XML before adapting the selector to another device family.

```python
port = "ge-0/0/8"
reply = dev.rpc.get_interface_information(interface_name=port)
rows = [row for row in reply.findall(".//physical-interface")
        if row.findtext("name") == port]
if len(rows) != 1:
    raise ValueError(f"{port}: expected one record, found {len(rows)}")
state = (rows[0].findtext("oper-status") or "").strip()
if not state:
    raise ValueError(f"{port}: missing operational status")
print(port, state)
```

A returned state of `down` records a successful observation of a down link. Either exception signals a problem with the evidence. Keep these outcomes separate when calculating availability.

The monitoring job opens a PyEZ session using a read-only account, requests interface operational data, and parses the structured response. It validates that the expected interface element exists and reads its name and status together. The record includes device, interface, observed state, request status, and timestamp.

For development, save representative XML responses from a lab device. Include an up interface, a down interface, a missing interface, and an RPC error. Unit tests can confirm the parser behavior without a live device. Then run the query against a lab device and compare the selected fields with Junos operational output. This catches a bad XPath or Table mapping before a production monitor sends alerts.

If the RPC fails because the account lacks access, do not broaden the account automatically. Confirm the required permission and change the role through the approved access process. If the response is malformed, stop and inspect the underlying data before changing the parser. If the session is refused, check NETCONF availability and session limits. Record each error category separately.

A monitor should not send an alert for every parsing failure as though the link itself failed. Use separate alert categories and thresholds. A repeated interface-down result is a network condition. A parse error after a software update may be a collector compatibility issue. A single timeout may be transient, but several consecutive timeouts across a site may indicate a management path problem. Preserve the underlying category so the on-call engineer can decide what to investigate.

If the job uses a Table definition, version that definition with the parser code. A code revision without its corresponding Table can produce a different set of fields. Add a saved response fixture when the Table or XPath changes, and compare the old and new selected values. This makes changes to parser logic reviewable and helps detect when a response field disappeared or moved.

:::warning Common pitfalls
- Treating an RPC as a text command or protocol. It is a named device operation.
- Treating an RPC failure as proof that an interface is down. The device state is unknown.
- Pairing names and statuses from independent lists. Keep values grouped by their interface element.
- Reusing one Table mapping without testing the response on each platform family.
- Collecting and storing full configuration for a report that needs only operational status.
:::

:::exam-lens Exam focus
- Identify RPCs as Junos operations callable by automation clients.
- Explain how PyEZ operational Tables and Views map structured output.
- Distinguish an operational finding from an RPC, session, or parsing error.
- Recognize the value of narrow queries and explicit missing-data handling.
:::

:::predict The report shows a successful RPC response for `ge-0/0/4`, while the structured result records `oper-status` as `down` and the peer device returns the expected interface fields. Which conclusion should the report record?
The RPC completed successfully, and the interface is down. Keep operation status separate from device state: a down interface is a valid result, while an RPC exception or missing response would indicate a failed request. Compare the interface name and returned fields with the intended query before escalating a service outage.
:::

## Summary

- RPCs request Junos operations and return structured results.
- PyEZ Tables and Views can turn operational responses into reusable fields.
- A device state and a failed collection are different outcomes.
- Keep related values within their parent response element and validate expected fields.
- Use narrow queries and test parsing against representative device responses.
