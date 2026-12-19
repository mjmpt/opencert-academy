---
id: devops-l-4.1e
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-4.1]
lang: en
title: "Choose PyEZ facts, RPCs, and operational tables"
summary: "Use the right PyEZ query for common device properties, specific operations, and structured result parsing."
scenario: "An inventory job needs model and software version for all devices, plus detailed interface state for a smaller subset."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-client-configuring.html
    title: "Set Up Junos PyEZ Managed Nodes"
    checked: 2026-12-19
    expect: ["Junos PyEZ is a Python library", "Junos XML APIs"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-tables-config-data-retrieving-manipulating.html
    title: "Use Junos PyEZ Configuration Tables to Retrieve Configuration Data"
    checked: 2026-12-19
    expect: ["Tables and Views", "retrieve configuration data"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A network inventory team runs a weekly report that needs the model and Junos version for every device. During a maintenance review, another team asks for interface details from only the routers in one region. The first script runs several broad commands on every device and stores complete responses. This creates slow jobs and retains data the report does not need. You need to choose an appropriate PyEZ query method for each requirement and explain how structured tables and RPCs help shape results.

## What you need to know

### PyEZ provides device facts for common properties

Junos PyEZ is a Python library for remote management. A `Device` object represents a target device, and common device properties are available through its facts. Facts are useful for inventory fields such as model and software version. Read only the fields needed by the report. If a fact is missing or unavailable, report that explicitly rather than substituting a guessed value.

Facts are convenient but should not be treated as a complete representation of device state. A task may need an operational detail that is not part of the standard facts collection. In that case, identify the appropriate Junos operational RPC and request that data. Keep the query scope narrow. Retrieving the complete configuration for a report that needs interface status increases data handling and makes it harder to find relevant results.

### RPCs request specific Junos operations

Junos exposes device operations as remote procedure calls. PyEZ can execute RPCs and return structured results. An RPC is appropriate when the job needs the output of a particular operational command or configuration query. The operation name and response structure should be verified in the Junos documentation for the relevant platform and release.

The caller should inspect the structured response and validate the elements used by the job. A successful RPC can return an empty result because a requested entity is absent, because the query selection is wrong, or because the device does not support the expected field. Do not treat all empty results as healthy state. Record whether the operation completed and whether the expected nodes were present.

### Tables and Views map data into a reusable shape

Junos PyEZ Tables and Views provide a way to extract selected information from device data. Operational Tables can parse structured output into named fields. Configuration Tables can retrieve or configure objects in a specified configuration scope. A Table definition determines which data is selected, while a View defines how the returned fields are represented. This can simplify code that would otherwise traverse raw XML in several places.

Configuration Tables have a defined scope. A Table using `get` retrieves configuration data. A Table using `set` can retrieve and configure resources. A `set` Table includes the functionality of `get`, while a retrieval-only Table cannot be used to configure. This distinction matters when selecting a reusable abstraction. If an application should only read data, keep its model retrieval-focused where possible.

| Data need | PyEZ approach | Reason to select it |
|---|---|---|
| Model and software version | Device facts | Common device properties are convenient to retrieve |
| One operational command result | RPC | Requests a specific Junos operation |
| Repeated structured output fields | Operational Table and View | Maps selected data to reusable fields |
| Specific configuration subtree | Configuration Table with `get` | Retrieves a defined configuration scope |
| Read and manage a bounded configuration resource | Configuration Table with `set` | Supports both retrieval and configuration for defined resources |
| One-off broad configuration load | Config utility | Loads a chosen configuration representation for review |

### Minimize returned and retained data

Every query should have a purpose. A report that needs version and model does not need security policy, user account configuration, or full routing tables. Minimize queries and retained results to reduce runtime, storage, and exposure. If a troubleshooting task needs larger output, collect it deliberately and protect the artifact.

Test each selected field against representative devices and releases. Some platforms support different commands or return different data shapes. The exam names specific Junos, Python, and PyEZ versions; scripts for production should still handle capability differences explicitly. Do not assume the same field exists across every Junos family or device role unless the documentation confirms it.

## How it works in practice

The weekly report first opens each approved device session and reads model and version facts. It writes one row with the device name, observed values, collection time, and result. If collection fails, the row carries an error category rather than an empty model field that may be mistaken for valid data.

A basic facts collection can be kept narrow:

```python
from jnpr.junos import Device

with Device(host="edge-01.example.net", user="inventory-reader") as dev:
    model = dev.facts.get("model")
    version = dev.facts.get("version")
    report.add_device("edge-01", model=model, version=version)
```

Use the approved credential source and confirm the exact fact names available in the installed PyEZ release. Avoid saving the full facts dictionary when the report only needs two fields. If a fact is missing, record that condition instead of substituting a default that looks like a real version.

For interface state, the job filters inventory to the region that requested the details. It executes the documented operational RPC or uses an appropriate operational Table. The parser selects interface name and status under each interface element so the values stay associated. It validates that the expected interface appears and records a missing interface separately from a failed RPC.

Develop with one device first. Save a representative structured response as a fixture and test the parser without a live connection. Then run the query against a lab device and compare the selected fields with the device's operational output. Expand to the regional group only after both methods agree. Keep the output limited to the required fields and apply the report's retention policy.

If the report later needs a new property, add a focused query and test rather than expanding every collection call to retrieve all configuration. This keeps the data contract clear. Document why the query is needed, how to interpret an absent value, and which device families support it.

## Common pitfalls

- Treating facts as a complete snapshot of device state. Use an RPC or Table for data not included in the required facts.
- Calling a broad RPC for every device when only a subset needs detail. Filter targets and query narrowly.
- Assuming an empty response means success. Validate expected data elements.
- Using a configuration Table with `set` for a report-only task without considering its write capability.
- Storing complete device responses when the report only needs a few fields.

## Exam focus

- Distinguish device facts from RPC results and Table-based data.
- Explain how Junos PyEZ Tables and Views structure selected information.
- Identify `get` as retrieval scope and `set` as retrieval plus configuration scope.
- Recognize the value of querying and retaining only needed data.

## Summary

- PyEZ facts are convenient for common properties such as model and software version.
- RPCs request specific Junos operations and return structured results.
- Tables and Views map selected operational or configuration data into reusable structures.
- A configuration Table with `set` can retrieve and configure; a `get` Table retrieves.
- Validate missing results and limit collected data to the task's needs.
