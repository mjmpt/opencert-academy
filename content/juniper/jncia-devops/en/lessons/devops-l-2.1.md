---
id: devops-l-2.1
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-2.1]
lang: en
title: "Read and shape Junos XML with XPath and NETCONF"
summary: "Follow a Junos management request from NETCONF transport through XML structure and XPath selection."
scenario: "A monitoring script must retrieve only interface operational status from a Junos device and avoid brittle terminal scraping."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-client-configuring.html
    title: "Set Up Junos PyEZ Managed Nodes"
    checked: 2026-12-19
    expect: ["NETCONF and the Junos XML APIs", "XML"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-connection-errors-troubleshooting.html
    title: "Troubleshoot Junos PyEZ Connection Errors"
    checked: 2026-12-19
    expect: ["NETCONF over SSH is not enabled", "connection was refused"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A monitoring team needs the state of physical interfaces from Junos devices. Their first script logs in over SSH, runs a display command, and searches the terminal output for the word `up`. A software update changes spacing and the script reports false failures. You need to explain how XML, XPath, and NETCONF support a more stable management workflow.
:::

## What you need to know

### XML describes structure

XML stores data as nested elements. A tag names an element, attributes add properties, and child elements represent related values. The same information is easier to process when the client reads element names and values than when it infers meaning from whitespace in a terminal transcript. Junos uses XML for management operations and provides XML representations of operational and configuration data.

Consider a simplified response shape:

```xml
<interface-information>
  <physical-interface>
    <name>ge-0/0/0</name>
    <oper-status>up</oper-status>
  </physical-interface>
</interface-information>
```

The root is `interface-information`; each physical interface is a repeated child. The interface name and operational status are separate values. A parser can compare the specific interface's status without depending on the order or spacing used for human display.

### XPath selects nodes

XPath is an expression language for selecting elements or attributes from an XML tree. A path such as `/interface-information/physical-interface/name` describes a path from the root to the interface name. Predicates can narrow a selection to an element with a particular child value. XPath is useful when an API returns more data than a task needs, because the client can select the relevant nodes deliberately.

Do not confuse an XPath expression with a CLI command. The CLI asks Junos to perform an operation. XPath describes which part of an XML document the client wants to inspect. A query returning no nodes may mean the requested interface is absent, the response namespace or shape differs, or the path is wrong. Treat an empty result as a condition to report, not as proof that every interface is healthy.

An XML document can contain repeated elements, so the client must preserve the relationship between a selected value and its parent. If a response contains ten `name` elements and ten `oper-status` elements, collecting the two lists separately and zipping them assumes their order will always match. Instead, select each `physical-interface` node, then read the name and status from that node. This prevents a status from being associated with the wrong interface when the device returns a different order.

XML namespaces can also affect selection. A document may declare a namespace that qualifies element names. A path written for unqualified names may therefore return nothing even though the response visibly contains the expected element. Inspect the response root and namespace declarations before changing a query. When the library supports namespace-aware XPath, bind a readable prefix and use it consistently. Do not remove namespaces from data blindly because they can distinguish one schema vocabulary from another.

### NETCONF carries management operations

NETCONF is a network configuration protocol used to install, manipulate, and delete device configuration. Junos automation clients can use NETCONF together with Junos XML APIs. PyEZ uses these management interfaces; Python does not need to be installed on a managed Junos device for remote PyEZ management. A network service and an authorized account must still be available. The remote account's Junos class controls the operations it may perform.

NETCONF is not simply a way to wrap arbitrary terminal text. Its structured messages express operations and return structured results. The client must still handle session failures, operation errors, empty responses, and authorization failures. A script that receives a syntactically valid XML response has not necessarily completed the requested operation successfully. Inspect the protocol result and the content relevant to the task.

Treat request and response as separate diagnostic points. If a session cannot be established, the RPC never ran. If the device rejects an RPC, the request reached the management service but the operation did not succeed. If the RPC succeeds and the expected value is absent, the query or the device state needs review. Logging these cases separately shortens incident triage. Include the operation name and device identifier in a diagnostic record, but avoid dumping sensitive configuration or authentication material.

NETCONF and an XML API are useful for machines because the client can identify data by schema element rather than by a human-facing label. That does not make every response format immune to change. Software versions can add fields or change supported capabilities. A client should tolerate fields it does not use, validate the fields it depends on, and test against the software versions named by the exam objectives. Do not assume that a document built for one release exactly describes every platform or release.

### XML API and operational RPCs

Junos exposes operations through remote procedure calls (RPCs). A client requests a named operation and receives an XML response. PyEZ can provide methods that map to these RPCs. The same operation may also be invoked through REST when that interface is configured. An RPC name describes a device operation; XML is the representation used in the protocol exchange; XPath can select values in the response. Keeping these roles separate makes troubleshooting clearer.

| Term | Role | Example use |
|---|---|---|
| XML | Structured data format | Represent the returned interface information |
| XPath | Selector for XML nodes | Select an interface's `oper-status` value |
| NETCONF | Management protocol | Request structured data or configuration operations |
| RPC | Named device operation | Ask Junos for interface information |
| PyEZ | Python client library | Manage sessions and call Junos operations |

## How it works in practice

For the monitoring case, use a maintained client library to establish a session and request interface information. Parse the structured response and select the target interface by its exact name. Validate that one matching element exists. Then read its operational status and compare it with the expected state. Store a timestamp, device identity, interface name, status, and request outcome.

A practical verification routine should use explicit outcomes rather than a single Boolean. For instance, `up` means the RPC succeeded and the expected interface reports operational status up. `down` means the RPC succeeded and the interface exists but reports another state. `not-found` means the response contains no element for the requested name. `unknown` means the session or RPC failed, or the response could not be parsed. This vocabulary avoids alerting as though an unreachable router had confirmed that every link is down.

During development, save representative responses from lab devices as test fixtures. Include a normal interface, an administratively disabled interface, a missing interface, and a response with an RPC error. Unit tests can confirm the XPath and parsing logic against these fixtures without making a live connection. Before deployment, run an integration check against a supported Junos device and confirm the same fields are present. Keep the fixture data free of real credentials and sensitive configuration.

When a selection is empty, the script should report `interface not found` or `response did not match expected shape`. It should not silently convert an empty selection to `up`. When the session is rejected, distinguish authentication, authorization, transport, and RPC errors where the client exposes them. Those failures point to different owners and remedies.

Before scaling the monitor, test the query against a device with an administratively disabled interface, a device with the interface absent, and a device that cannot be reached. These cases prove that `down`, `missing`, and `unknown` remain distinct. A robust monitor does not treat every non-`up` result as the same diagnosis.

:::warning Common pitfalls
- Parsing terminal spacing when Junos can provide structured XML. Use the data structure the management interface returns.
- Treating XPath as a command that changes device configuration. It selects data from an XML document.
- Assuming an empty query means healthy state. Check whether the target node was present.
- Assuming Python must run on the router for remote PyEZ use. The client runs on the management host.
- Assuming a successful session grants configuration rights. Junos permissions remain in effect.
:::

:::exam-lens Exam focus
- Explain the distinct purposes of XML, XPath, NETCONF, RPCs, and PyEZ.
- Recognize why structured management data is more suitable for automation than screen scraping.
- Identify remote device privileges and service availability as operational prerequisites.
- Diagnose a missing or malformed response separately from a negative operational state.
:::

## Evidence from the interface status monitor

At 09:14, a monitor reports `unknown` for `ge-0/0/7` on one router. The session log shows NETCONF connected and the RPC returned XML. The parsed response contains three physical-interface elements, but none has the requested name. A separate CLI check by an operator finds `ge-0/0/7` in a different routing context. These facts suggest several explanations: the XPath path may omit a relevant subtree, the RPC may return only the default context, or the monitor may have received data from the wrong device. A terminal display that happens to include the name is not enough to decide which.

First verify device identity from the established session and record the RPC used. Then inspect the complete response root, relevant hierarchy, and any namespaces. Compare the name exactly, including punctuation and unit suffixes. If the requested element is absent from the returned document, report `not-found` only when the query's scope is known to include that interface. If the query scope is limited, report that the response did not contain the target and adjust the operation or selection based on documented behavior. Never convert an empty XPath result to `up` or `down`; neither state was observed.

The final resolution for this case is to correct the request scope after confirming the router identity and response shape, then rerun the query and preserve the matching node as evidence. XML gives the response structure, XPath selects nodes in that structure, NETCONF carries the management operation, and the RPC names the operation requested. Keeping these roles separate makes the diagnosis testable. It also lets the monitor distinguish a session failure from an operation error, a valid response with no match, and a confirmed interface status.

:::predict NETCONF returned valid XML with three interface nodes, but none matches the requested name and query scope is unconfirmed. What should the monitor report?
Report that the target was absent from the returned data or that the result is unknown. Do not infer an operational state from an empty selection.
:::

```oca-lab
{
  "id": "jncia-devops-xml-xpath-branch",
  "type": "branch",
  "title": "Classify an empty interface selection",
  "start": "empty",
  "nodes": {
    "empty": {
      "prompt": "NETCONF succeeded, but XPath returns no node for the requested interface. What should be checked first?",
      "choices": [
        {
          "label": "Confirm device identity and inspect response hierarchy and namespace",
          "verdict": "best",
          "outcome": "The query assumptions are tested against the actual structured response.",
          "explain": "A valid response can still come from an unexpected target or use a structure the selector does not account for.",
          "next": "scope"
        },
        {
          "label": "Convert an empty result to operational up",
          "verdict": "avoid",
          "outcome": "The monitor invents a healthy state without evidence.",
          "explain": "No matching node supplies no status value. Keep the result unknown until the target data is identified."
        }
      ]
    },
    "scope": {
      "prompt": "The response is from the correct router and its documented query scope excludes the interface context. What is the next step?",
      "choices": [
        {
          "label": "Treat the interface as down because it was not returned",
          "verdict": "avoid",
          "outcome": "A data scope limitation is mistaken for device state.",
          "explain": "Absence from a limited response does not establish operational down. The query must include the target before status can be classified."
        },
        {
          "label": "Adjust the requested operation or selection to include the required context, then verify the returned node",
          "verdict": "best",
          "outcome": "The query is aligned with the needed data and checked against a concrete result.",
          "explain": "The evidence identifies scope as the gap. A revised request should be validated by matching the exact interface and reading its status."
        }
      ]
    }
  }
}
```

## Summary

- XML represents Junos management data as named, nested elements.
- XPath selects the elements a client needs to inspect.
- NETCONF carries structured management operations and works with Junos XML APIs.
- PyEZ is a Python client library. It does not require Python on the managed Junos device.
- Validate both protocol results and the data returned before reporting device health.
