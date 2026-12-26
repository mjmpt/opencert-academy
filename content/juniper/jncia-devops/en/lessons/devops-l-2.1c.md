---
id: devops-l-2.1c
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-2.1]
lang: en
title: "Understand XML API requests and Junos RPC structure"
summary: "Read XML elements, distinguish request data from response data, and troubleshoot a malformed management request."
scenario: "A device automation client sends a Junos RPC but the device rejects its XML input."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/rest-api/topics/example/rest-api-explorer-example.html
    title: "Example: Using the REST API Explorer"
    checked: 2026-12-19
    expect: ["input data type", "XML or plain text"]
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
A network automation developer is testing a Junos RPC to retrieve interface statistics. The REST API Explorer sends the request, but the device returns an error because the XML body does not match the operation's expected structure. An operator has edited the XML by hand and removed a closing tag. You need to inspect the data shape, distinguish request XML from response XML, and diagnose the failure without guessing at the device state.
:::

## What you need to know

### XML represents nested data

XML uses named elements arranged in a tree. An element can contain text, attributes, and child elements. The opening and closing tags must match. A parent element groups related child values, and repeated children represent collections. A client should preserve this structure instead of flattening all values into separate lists.

For example, a simplified request might express an operation and its input:

```xml
<get-interface-information>
  <interface-name>ge-0/0/1</interface-name>
  <statistics/>
</get-interface-information>
```

The RPC element identifies the requested operation. The child elements supply operation parameters. The exact RPC name and supported fields must come from the Junos documentation for the desired operation. Do not copy a made-up request structure into production because the XML is well-formed.

### Well-formed XML and valid RPC input differ

Well-formed XML obeys the syntax of XML: tags are balanced, nesting is valid, and attribute values are quoted. A well-formed document can still be invalid for a particular RPC. The operation may expect a different element name, a value in a specific location, or a supported input type. These are separate checks. First confirm that the XML parses. Then confirm that its structure matches the RPC's documented input.

Junos REST API Explorer lets an operator choose the input data type for POST requests, including XML or plain text. The Explorer can display the request and response, which helps compare the payload with the operation. For programmatic clients, serialize XML with an XML library or use a maintained Juniper client abstraction rather than constructing complex XML by string concatenation.

### Request XML and response XML have different roles

Request XML tells the device which operation to perform and may contain input values. Response XML contains the results. A program should not assume that the response mirrors the request exactly. It should inspect the response root, operation result, and returned data elements. An RPC response may indicate an error even when the XML document is syntactically valid.

The client should also distinguish an XML parse error from an RPC error. A parse error means the response could not be read as XML. An RPC error means Junos understood the request sufficiently to return an operation result, but the operation did not succeed. An empty selection after successful parsing can mean the data is absent or the XPath is wrong. Each case leads to a different investigation.

| Failure | Meaning | First check |
|---|---|---|
| XML parse error in request | Payload syntax is malformed | Match tags, quotes, and element nesting |
| RPC input error | XML is readable but operation input is invalid | Confirm RPC name and documented input structure |
| HTTP transport error | Request did not reach or complete through the API | Check client path, service reachability, and authentication |
| RPC error in response | Junos returned an unsuccessful operation result | Inspect RPC error details and account permissions |
| XPath returns no nodes | Response parsed but selection found no match | Check response shape, namespace, and requested data |

### Select a data representation for the client

Junos REST API can return information as XML, ASCII plain text, or JSON where supported. XML is useful when the client needs structured element relationships or when the RPC interface uses XML data. JSON may fit an application that already uses JSON. Plain text may be useful for human inspection, but it can be less suitable for stable programmatic parsing if formatting changes.

The response representation does not change the operation itself. If the operation returns JSON, the client still needs to validate fields and handle RPC errors. If it returns XML, XPath can select the nodes needed for the report. Choose a format the client can parse reliably and check the actual response from the target platform.

When comparing results from two devices, retain each response's device identity and request parameters. A useful inventory row should not combine an XML result from one hostname with an XPath value from another. This sounds obvious, but parallel collection can misassociate results when code stores them in shared mutable variables. Keep the request context next to the returned data until parsing and reporting are complete.

## How it works in practice

For the rejected interface-statistics request, first copy the exact RPC name from the Junos documentation or Explorer. Verify the input data type selected in the Explorer and compare its expected XML structure with the client payload. Parse the XML locally before opening a device session. If the parser reports a missing closing tag, correct the syntax and rerun the local validation.

Then send the request to a lab device through the REST API Explorer. Inspect the request body to confirm the client sent the same structure. Inspect the response headers and body separately. If the body contains an RPC error, diagnose its operation message rather than altering the XPath. If the RPC succeeds but the client finds no statistic nodes, inspect the response tree and namespace before changing the selector.

For the production client, construct XML through a serializer or use PyEZ methods that generate RPC calls. Validate the returned data shape and only retain the fields required by the task. Test with a valid interface, an absent interface, malformed input, and a denied account. Keep the samples free of credentials and sensitive configuration.

:::warning Common pitfalls
- Treating well-formed XML as proof that an RPC accepts the request. Validate the operation-specific structure.
- Confusing request elements with response elements. Inspect both directions.
- Concatenating XML strings without escaping values or balancing tags.
- Treating an RPC error as a transport failure. Inspect the response body and layer.
- Changing XPath when the underlying request body is malformed.
:::

## Case evidence and diagnosis

A useful incident record separates four observations that are often collapsed into one vague label. The client received an HTTP response, the body parsed as XML, the device returned an RPC error naming an unsupported element, and the expected interface node was absent. Those facts point away from a broken network path and away from malformed XML. They support a request-shape or platform-support problem. A competing explanation is that the operator queried the wrong device, especially if a load balancer or inventory alias is involved. Resolve that by recording the connected hostname and software facts alongside the request. Then compare the operation name and required input elements with the device documentation for that release. Do not retry the same payload at higher frequency. A repeat can create noise without changing the device's interpretation. After correcting the request, use a read-only operation and retain both request and response with credentials removed. A successful transport exchange is evidence only that the service handled the HTTP transaction. It does not prove that the requested Junos operation succeeded.

:::predict The team receives HTTP 200, but an XML response contains an RPC error saying a required interface name is missing; the submitted XML is well formed and the device hostname matches the ticket. Should the team treat this as transport success and mark the interface query complete?
The operation is not complete. HTTP 200 and well-formed XML establish that a response arrived and can be parsed, while the RPC error establishes that Junos did not complete the requested operation. Add the required interface input, rerun the read-only request, and verify that the returned interface node matches the ticket.
:::

:::exam-lens Exam focus
- Identify XML elements and nested relationships in a Junos API payload.
- Distinguish XML syntax errors from invalid RPC input and returned RPC errors.
- Explain how the REST API Explorer helps inspect input types and request or response data.
- Recognize XML, plain text, and JSON as possible REST response representations.
:::

## Summary

- XML represents operation input and returned data as nested elements.
- A well-formed XML document can still be invalid for a specific RPC.
- The REST API Explorer helps inspect the request body, response body, and input data type.
- Parse and classify transport, syntax, RPC, and selection errors separately.
- Choose a response representation the client can validate and parse reliably.
