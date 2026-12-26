---
id: devops-l-2.1f
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-2.1]
lang: en
title: "Separate XML, Junos XML APIs, and NETCONF"
summary: "Distinguish data representation, Juniper device operations, and the protocol that carries management requests."
scenario: "An automation engineer must explain why a valid XML document does not establish a valid Junos management request."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-client-configuring.html
    title: "Set Up Junos PyEZ Managed Nodes"
    checked: 2026-12-19
    expect: ["NETCONF and the Junos XML APIs", "Junos PyEZ utilizes NETCONF"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/rest-api/topics/concept/rest-api-overview.html
    title: "Understanding the REST API"
    checked: 2026-12-19
    expect: ["execute remote procedure calls", "XML, ASCII (plain text), or JSON"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An automation engineer sends a well-formed XML document to a Junos device and receives an operation error. The engineer says the request must be valid because an XML parser accepts it. A reviewer points out that the payload may not match the RPC structure, or the client may be using the wrong management protocol. You need to explain the difference between XML syntax, Junos XML APIs, and NETCONF.
:::

## What you need to know

### XML is a data representation

XML is a markup format that represents data as nested elements and values. It describes the shape of the data. A parser can determine whether tags are balanced and the document is well formed. XML alone does not specify which Junos operation to run or whether a particular element is supported by an RPC.

For example, `<interface-name>ge-0/0/1</interface-name>` is a value inside an XML element. The element name and its parent determine how the receiving API interprets it. If the operation expects a different name or a different location, the XML can be well formed but still invalid for that operation.

### Junos XML APIs describe device operations and data

Junos XML APIs provide Juniper-specific representations for device operations, inputs, and outputs. A client can request an RPC and receive XML that describes the result. The RPC name identifies an operation; its XML input supplies parameters; the response XML contains the result or error details.

The XML API is not the same thing as an arbitrary XML file. The API has supported operations and data structures. Use Juniper documentation or client libraries such as PyEZ to identify the relevant RPC and expected response fields. Do not invent XML element names based only on what seems readable.

### NETCONF carries structured management messages

NETCONF is a protocol for management operations. It establishes a management session and carries requests and replies between the client and device. Junos PyEZ uses NETCONF and Junos XML APIs to manage devices remotely. The protocol is the communication path; the XML API supplies Junos operation semantics; XML represents structured data exchanged through those interfaces.

These are separate layers. A TCP or SSH connection failure occurs before the RPC is processed. A NETCONF session may open successfully, but the device can reject an unsupported RPC. A response can be a valid XML document that contains an `<rpc-error>`. An XPath expression can then fail to select data from an otherwise successful response. Troubleshoot the layer that failed.

| Term | What it is | Example question |
|---|---|---|
| XML | Data representation | Is the document well formed and correctly nested? |
| Junos XML API | Juniper operations and data structures | Is this RPC and its input supported? |
| RPC | Named device operation | Which Junos task should the device perform? |
| NETCONF | Management protocol | Can the client establish and exchange requests with the device? |
| XPath | XML node selector | Which returned element should the client inspect? |
| PyEZ | Python client library | How does the script manage the device session and operations? |

### REST uses HTTP but still exposes RPCs

The Junos REST API offers an HTTP interface to RPC operations. It can return XML, ASCII plain text, or JSON where supported. REST does not change the underlying Junos operation. It changes how a client submits it. The HTTP request and the RPC result are distinct layers: HTTP can succeed while the Junos RPC reports an error in the body.

This distinction helps when two clients use different access methods. A PyEZ job can use NETCONF while an HTTP service uses REST. Both may invoke Junos operations and handle structured results, but their connection and error reporting differ. The device permissions and requested operation remain relevant in either case.

### Validate each layer independently

When a request fails, begin with the transport and service. Confirm the client can reach the intended device and that the required management service is available. Next confirm that authentication succeeds and the Junos account can run the operation. Then validate the RPC name, input format, and response. Finally confirm that parsing logic selects the expected data.

This sequence avoids changing unrelated pieces. If the NETCONF session is refused, editing XPath will not help. If the response contains an RPC error, changing from XML to JSON may not help. If the RPC succeeds but a query returns no nodes, inspect the response structure and namespace.

## How it works in practice

For a PyEZ query, the Python client opens a device session, calls the supported operation, and receives structured data. It checks the response status before parsing the relevant XML fields. The code records the device and RPC name, then distinguishes connection, authorization, RPC, and selection errors.

For a REST request, the HTTP client selects the documented method and endpoint, sends the RPC request, checks HTTP status, inspects the body for a Junos error, and parses the requested output format. Both clients use the same semantic checks for the returned device state, even though their transport setup differs.

If the XML parser rejects the payload, repair syntax first. If it parses but Junos reports an operation error, check the RPC schema and device permissions. If the RPC succeeds but XPath returns no values, inspect the response root, namespaces, and element paths. Record the observed failure layer so another operator does not repeat the same diagnostic work.

When documenting an operation, name the client interface and the RPC separately. “The NETCONF query failed” is less useful than “the PyEZ session opened, but the get-interface-information RPC returned an operation error.” The second statement shows that transport and authentication worked, then points the reader to the operation input or permissions. This vocabulary also prevents engineers from treating an XML parse error as a protocol outage.

Keep the response format and the protocol version or device software context with test fixtures. An XML fixture from one RPC can be useful for parser tests, but it does not prove that a different operation returns the same tree. Label fixtures by operation and purpose. If a library transforms XML into Python objects, test both the raw response and the mapped object when a regression could occur in either layer.

:::warning Common pitfalls
- Treating XML validity as proof that the Junos RPC request is valid.
- Calling NETCONF a data format. It is the management protocol.
- Calling XML the protocol. It represents structured request or response data.
- Changing the response parser when the RPC itself returned an error.
- Treating REST HTTP success as proof that the Junos operation succeeded.
:::

## Case evidence and diagnosis

A practical troubleshooting record names the layer where evidence stops. If an SSH connection cannot be established, the client has not yet tested the RPC. If the NETCONF session opens but authentication is denied, transport is working while access is not. If the session accepts a request and returns an RPC error, the issue is in the operation or its input. If the RPC succeeds but the application reports an empty result, selection logic or response interpretation is a stronger candidate. A competing theory may be that all failures are caused by a device software defect. That explanation should remain open only when evidence spans the earlier layers and the same supported request fails on a controlled device. Record the client library version, device release, operation, sanitized input, and error category. Avoid placing secrets in logs. PyEZ is a client library, NETCONF is a protocol, Junos XML APIs describe device operations and data, and XML is a representation. REST is a separate HTTP access method that can expose RPC operations. These terms describe different parts of a transaction, so replacing one does not automatically repair a fault in another. A safe response is to make the smallest correction at the layer indicated by evidence and retest with a read-only operation before any configuration workflow.

```oca-lab
{
  "id": "devops-l-2.1f-branch",
  "type": "branch",
  "title": "Classify the PyEZ failure",
  "prompt": "Use the case evidence to select a safe administrative decision at each step.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The NETCONF session opens and the device returns an unknown-operation error for an inventory RPC. Which layer should the operator investigate first?",
      "choices": [
        {
          "label": "Change the management firewall because the client report says the operation failed.",
          "verdict": "avoid",
          "outcome": "The proposed fix targets the wrong layer",
          "explain": "An established session and device RPC error show the request reached Junos."
        },
        {
          "label": "Record the session evidence and inspect the RPC name against the device release.",
          "next": "second",
          "verdict": "best",
          "outcome": "Diagnosis follows the last successful layer",
          "explain": "Session success narrows the failure to operation naming or support; a read-only retest can confirm it."
        }
      ]
    },
    "second": {
      "prompt": "The device documentation lists a different RPC name for this release. How should the operator confirm the correction?",
      "choices": [
        {
          "label": "Retry the same unknown operation repeatedly until the device accepts it.",
          "verdict": "avoid",
          "outcome": "Retries do not correct the operation contract",
          "explain": "Repeated requests add noise and cannot make an unsupported name valid."
        },
        {
          "label": "Use the documented supported operation and verify its structured response before proceeding.",
          "verdict": "best",
          "outcome": "The corrected request can be checked safely",
          "explain": "Confirm the device release and inspect the returned data before any later configuration workflow."
        }
      ]
    }
  }
}
```

:::predict A PyEZ process opens SSH and NETCONF successfully, then receives a Junos RPC error for an unknown operation name; an engineer proposes changing the management firewall because the report says the request failed. Is the firewall the leading cause?
No. The established session and device-generated RPC error show that the request reached Junos. Check the operation name and its support on the device release. Preserve the firewall evidence in the ticket, but do not change network policy to address an application-level operation error.
:::

:::exam-lens Exam focus
- Distinguish XML, Junos XML APIs, RPCs, NETCONF, XPath, and PyEZ.
- Explain how PyEZ uses NETCONF and Junos XML APIs.
- Recognize REST as an HTTP interface that can submit Junos RPCs.
- Classify failures by transport, session, operation, and response-selection layer.
:::

## Summary

- XML represents nested data but does not define the Junos operation on its own.
- Junos XML APIs define device operations and their input or output structures.
- NETCONF carries structured management requests and replies.
- PyEZ is a Python client library; REST provides HTTP access to RPCs.
- Validate transport, permissions, RPC behavior, and response selection separately.
