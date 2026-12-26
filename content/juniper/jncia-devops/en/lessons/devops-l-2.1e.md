---
id: devops-l-2.1e
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-2.1]
lang: en
title: "Debug XPath selections in Junos XML responses"
summary: "Check XML structure, namespaces, predicates, and parent context when a query returns the wrong nodes."
scenario: "An interface report selects the wrong status because its XPath ignores repeated XML parent elements."
origin: ai-draft
sources:
  - url: https://networking-training.hpe.com/content/user_activity_info.aspx?id=14321
    title: "Automation and DevOps, Associate certification overview"
    checked: 2026-12-19
    expect: ["XPath concepts and syntax", "XML concepts and syntax"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-tables-config-data-retrieving-manipulating.html
    title: "Use Junos PyEZ Configuration Tables to Retrieve Configuration Data"
    checked: 2026-12-19
    expect: ["selected configuration database", "retrieve configuration data"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A monitoring engineer writes an XPath query to read interface statuses from Junos XML. The report shows a down state for `ge-0/0/8`, but a direct device check shows that the interface is up. The response includes several repeated `physical-interface` elements, and the script selects the first status node in the document. You need to make the selection specific and verify that each value remains associated with the right interface.
:::

## What you need to know

### XPath evaluates paths through an XML tree

XPath is used to select nodes in an XML document. A path identifies elements by their position and names in the document tree. For example, a path from the document root through `interface-information` and `physical-interface` to `name` describes the nested elements to inspect. A query that selects every `oper-status` node returns a collection, not one interface's state.

An XML response is a tree, not a flat list of fields. Repeated interface elements each contain their own name and status. Select the parent `physical-interface` element first, then read the name and status from within that parent. This preserves the relationship between sibling values. Do not fetch all names and all statuses into separate arrays and assume their positions will always match.

### Use predicates to narrow selection

A predicate applies a condition to elements in a path. It can select a `physical-interface` whose `name` child equals a requested value. Once the parent is selected, a relative path can read that parent's status. This approach makes the query match the intent of the task: the state for one named interface.

Build the query in stages. First select the expected root and confirm that it exists. Then select all interface parents and inspect their names. Next add the name predicate and confirm that exactly one parent matches. Finally retrieve the child status. If the result is empty, do not treat it as healthy. It could mean the interface is absent, the path is wrong, or the document's element names differ.

### Account for namespaces and document shape

An XML document can qualify element names with a namespace. A path that uses unqualified names may return no nodes when the response uses a namespace. Inspect the root element and namespace declarations. Use a namespace-aware query if the client supports it. Do not strip namespace declarations without understanding their purpose.

The document shape can also vary by operation or platform. A configuration retrieval and an operational RPC may wrap values under different root elements. A response could include repeated nodes, optional fields, or data attributes. Before changing the XPath, inspect a saved response from the relevant operation. Confirm that the query matches a documented output shape and the target device's actual result.

| Symptom | Possible cause | Check |
|---|---|---|
| No nodes match | Wrong root or namespace | Inspect document root and namespace declarations |
| Several status nodes return | Query is too broad | Select the parent interface using a name predicate |
| Correct value appears under wrong interface | Parent-child relationship was flattened | Read fields within each parent node |
| Query works on one device only | Response shape or capability differs | Compare fixtures and platform documentation |
| Empty result treated as up | Missing data collapsed into default | Report missing and unknown states separately |

### Use structured tables when the query repeats

Junos PyEZ Tables and Views can retrieve and map specific data into fields. A reusable Table can hide repeated XPath traversal from application code. It can also provide a defined scope for configuration retrieval. Use a Table when multiple tasks need the same selection logic or when a clear field mapping improves maintainability.

A Table still depends on a correct definition. It should be tested against representative response data. If a View maps `oper-status` incorrectly or the Table scope omits an element, downstream code will receive wrong or missing values. Version the Table with the code that consumes its fields and retain sample responses for regression checks.

## How it works in practice

Use this simplified, namespace-free reply to test the selector. Both ports exist, but only one carries the circuit in the ticket.

```xml
<interface-information>
  <physical-interface><name>ge-0/0/7</name><oper-status>down</oper-status></physical-interface>
  <physical-interface><name>ge-0/0/8</name><oper-status>up</oper-status></physical-interface>
</interface-information>
```

```xpath
/interface-information/physical-interface[name='ge-0/0/8']/oper-status/text()
```

The expression returns `up`. Selecting the first status in the document would report `down` for the wrong port. Change the name in the predicate to `ge-0/0/9` and check for an empty result. That result tells you the reply lacks the port. It cannot tell you whether the port is up or down.

The engineer saves the XML returned by the interface-information operation from a lab device. The response is checked to confirm the root, repeated physical-interface elements, exact names, and status values. The engineer then writes a selector that locates the parent interface whose `name` child matches `ge-0/0/8`, and reads the `oper-status` child from that parent.

The parser returns a structured record such as `name=ge-0/0/8, oper-status=up`. It validates that the query returns one parent. Zero matches becomes `not-found`; more than one match becomes `ambiguous`; exactly one match with a status becomes an observed device state. A parse error or failed RPC remains `unknown` and does not become an interface status.

The engineer tests the selector against several fixtures: target interface up, target down, target absent, and a response with an added namespace. These tests confirm selection behavior without repeatedly connecting to production devices. An integration run on a lab target confirms that the live Junos operation returns the expected structure. The final report stores the device and timestamp with each selected value.

When using a Table and View, keep the query definition and its consuming code in the same versioned change. A field rename in the View can break a report even if the underlying XPath still works. Add a parser test that checks both the field name and the observed value. If the device response changes after a software upgrade, compare the saved response with the new one before changing the query. A small fixture difference can explain why a selector stopped matching.

For troubleshooting, log the requested interface and number of matched parent elements. Avoid logging an entire configuration document if only one operational value is needed. A count of zero points toward missing data or selector mismatch; a count above one points toward a predicate that is too broad. This diagnostic is often enough to focus the investigation without exposing unrelated device information.

:::warning Common pitfalls
- Selecting all `oper-status` nodes and assuming the first belongs to the target.
- Flattening XML into independent lists and pairing values by position.
- Ignoring namespaces when an XPath suddenly returns no nodes.
- Treating an empty selection as a healthy state.
- Changing the query based on a single response without checking the operation and platform.
:::

## Case evidence and diagnosis

For a repeatable diagnosis, save a small response sample with the interface name, parent element, namespace declarations, and the query result count. A result count of zero is not enough to conclude that the interface is absent. First verify that the RPC returned the expected response family. Then inspect whether the interface name is an attribute, child element, or value in the particular response. Next check whether the query is evaluated against the document root or a subtree. A relative path can work in a test harness that starts at an interface node and fail in production code that starts at the document root. Namespace handling is another plausible cause: a path that matches unqualified names will not necessarily match elements in a default namespace. A competing explanation is stale or differently shaped device data. Resolve these possibilities by comparing the raw response from the same host and operation with a known-good fixture. Do not alter several predicates at once, because that removes the ability to identify which assumption was wrong. Once the selection is correct, test two interfaces with similar names so a prefix match cannot silently select both. Report the selected name together with status to preserve their relationship.

:::predict A query for `ge-0/0/7` returns zero nodes, while the raw response from the same router visibly contains that interface under a namespaced `interface-information` element. Is the interface missing from the device?
The evidence does not support that conclusion. The response contains the interface, so inspect the XPath namespace binding and its starting context. Bind the namespace used by the response or use the documented local-name approach where appropriate, then verify the result count and exact interface name against the raw response.
:::

:::exam-lens Exam focus
- Describe XPath as a method for selecting XML nodes.
- Use parent context and predicates to select one interface's data.
- Recognize namespaces and response shape as causes of empty selections.
- Explain when a reusable PyEZ Table or View can package data selection.
:::

## Summary

- XPath paths follow the nested XML structure.
- Select a parent interface and then read its child values to preserve relationships.
- Predicates narrow results to a specific interface name.
- Check namespaces, operation, and platform when selection results differ.
- Distinguish missing, ambiguous, parsed, and failed data results.
