---
id: devops-l-1.1d
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-1.1]
lang: en
title: "Separate automation tools, APIs, and frameworks"
summary: "Map scripts, protocols, APIs, and orchestration frameworks to their roles in a Junos automation design."
scenario: "An engineering team is comparing a Python script, PyEZ, NETCONF, and an orchestration framework for a recurring device task."
origin: ai-draft
sources:
  - url: https://networking-training.hpe.com/content/user_activity_info.aspx?id=14321
    title: "Automation and DevOps, Associate certification overview"
    checked: 2026-12-19
    expect: ["Automation tools", "Automation frameworks", "Automation APIs"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-client-configuring.html
    title: "Set Up Junos PyEZ Managed Nodes"
    checked: 2026-12-19
    expect: ["Junos PyEZ is a Python library", "NETCONF and the Junos XML APIs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A network architect is selecting a method to collect interface state and update descriptions on Junos devices. The team already uses Python and a job platform, but engineers use the words tool, API, and framework as if they mean the same thing. This causes a proposal to replace NETCONF with PyEZ, even though PyEZ uses NETCONF under the hood. You must explain how the pieces fit together and help the team choose a manageable design.
:::

## What you need to know

### A script is an executable workflow

A script is code that performs a sequence of actions. A Python script can parse an inventory, connect to devices, request state, and generate a report. A script can use libraries and APIs, but its existence alone does not provide a shared inventory system, job approval, credential storage, or fleet-wide reporting. Those features must be written or supplied by another component.

Use a script when the workflow is small and the team can maintain the inputs, dependencies, tests, and operational controls. As a workflow grows, repeating logic across scripts creates inconsistent behavior. Shared modules can centralize common tasks such as session setup, error classification, and report generation. Keep the boundaries clear so device logic does not become duplicated in every automation job.

### An API exposes an operation or resource

An API defines how a client requests information or asks another component to perform an operation. The Junos REST API exposes RPC operations through HTTP. Junos XML APIs provide structured operation interfaces. APIs define request and response behavior, but they do not automatically schedule jobs or approve production changes. The client must handle authentication, permissions, errors, and data validation.

An API is not the same as a protocol. NETCONF is a protocol for management operations. A specific API or data model describes the operations and structures exposed through an interface. XML and JSON are serialization formats. XPath selects nodes in XML. Keeping these terms distinct helps isolate a problem: a failed TCP connection is not an XPath error, and a valid HTTP response can still contain an RPC failure.

### A library packages reusable client behavior

Junos PyEZ is a Python library for managing Junos devices. It provides objects and methods for sessions, facts, RPCs, and configuration utilities. It uses NETCONF and Junos XML APIs. The library handles lower-level device interaction, while the script or framework decides which targets to process and what workflow to execute.

Libraries reduce repeated protocol work, but they introduce dependencies that need version management. The exam identifies Junos, Python, and PyEZ versions. A production team should pin supported dependencies, test updates, and know how to roll back a library version if a job changes behavior. Do not copy credentials into the script merely because an example uses a literal username or password.

### A framework organizes repeatable work

An automation framework provides a reusable structure for tasks, inventory, variables, execution, and results. Different frameworks make different tradeoffs. Some emphasize configuration management, some event-driven workflows, and some job orchestration. The important exam distinction is that a framework organizes the workflow; it may call libraries and APIs to perform device operations.

A framework can help apply the same task across a fleet, but it does not guarantee that the input inventory is approved or that the resulting configuration is correct. The framework needs validation, permissions, a reviewed plan, and a verification step. It also needs maintainers who own job definitions, plugins, credentials, and runtime updates.

| Component | Role | Example in the task |
|---|---|---|
| Python script | Implements task logic | Validate interface data and produce a report |
| PyEZ library | Reusable device-management client | Open Junos sessions and retrieve facts |
| NETCONF | Management protocol | Carry structured requests to a device |
| Junos XML API | Structured device operations and data | Represent RPC inputs and results |
| REST API | HTTP access to Junos operations | Submit an RPC through HTTP tooling |
| JSON or YAML | Data representation | Store inventory or exchange values |
| XPath | XML node selection | Select an interface field from a response |
| Orchestration framework | Organizes fleet workflow | Run a reviewed job against selected inventory |

### Select a design based on operational need

Start with the task's interface and constraints. A report-only task may need read-only access and a simple scheduled script. A repeated multi-device change may benefit from framework inventory, job approvals, and per-host status. A service integration may use REST because its existing client expects HTTP. A Python team may prefer PyEZ for Junos-specific device operations. A design should not add components merely to use a fashionable tool.

Also plan how the team will test failures. Test an unreachable device, denied account, missing interface, rejected candidate, and successful verification. Decide whether one failure stops the entire batch or whether independent devices continue. Record that policy so the job's behavior is predictable during an outage or maintenance window.

## How it works in practice

For the task, an orchestration job selects an approved group of devices and passes a validated inventory to a Python role. The role uses PyEZ to open a session and read interface state through a Junos operation. It renders a candidate change from reviewed data, shows the diff, waits for the required approval, and verifies the active description after commit.

The framework handles shared inventory and job status. The Python role contains Junos-specific logic. PyEZ handles device sessions and APIs. NETCONF carries structured management messages. JSON or XML represents data returned from the device. Each device receives a separate result record. This separation makes it clear where to troubleshoot: inventory selection, framework job state, Python logic, protocol connection, device authorization, or returned data.

If the team later adopts REST for an inventory integration, it can replace the API client for that boundary without changing how the job validates its targets or records outcomes. If it changes frameworks, it can reuse the tested Junos operation logic if the new framework still runs the same library. Good boundaries reduce the effect of replacing one component.

:::warning Common pitfalls
- Calling PyEZ a protocol. It is a Python library that uses Junos management interfaces.
- Calling NETCONF a serialization format. It is a management protocol.
- Expecting a framework to provide change approval automatically. Configure the required controls.
- Adding a framework to a one-off task without an owner for its dependencies and operation.
- Mixing inventory, credentials, device logic, and reporting into one unreviewable script.
:::

:::exam-lens Exam focus
- Distinguish tools, frameworks, APIs, protocols, libraries, and data formats.
- Explain how PyEZ fits above NETCONF and Junos XML APIs.
- Identify when an orchestration framework can help structure fleet operations.
- Recognize that frameworks still require validation, permissions, and verification.
:::

## Evidence from the interface collection job

A design review asks why the existing job has four components. A Python script reads a device list and decides which interfaces to inspect. PyEZ opens Junos sessions and exposes device operations to the Python code. NETCONF carries structured management messages. A job framework schedules the run and stores per-device results. The architect proposes replacing NETCONF with PyEZ after seeing a timeout. That proposal confuses layers: PyEZ is a library that uses NETCONF and Junos XML APIs; replacing the library does not automatically repair the underlying transport or service.

The team has two competing explanations for the failure. One is that the XPath used to select interface nodes is wrong. The other is that the management session never reached the stage where an RPC response could be examined. The log records connection refusal before an operation identifier or XML response exists. That evidence supports a transport or service availability investigation, not an XPath rewrite. Check the authorized device address, NETCONF over SSH availability, and connection error details. Once a session succeeds, inspect a representative XML response and validate the selection separately. This sequence keeps each fault in the layer where the evidence places it.

The framework should report connection, operation, parsing, and verification outcomes distinctly. It should not turn a failed session into an empty interface list, because empty data could be misread as a device with no interfaces. The script owns the task logic, PyEZ packages client behavior, NETCONF provides the protocol, and the framework coordinates execution. Each has a separate maintenance and failure boundary. The decision is to retain the current client design while testing service reachability first, then evaluate the XML selection only after a valid response is available.

:::predict The log shows connection refusal before an RPC or XML reply. Which layer should be investigated first?
Investigate the NETCONF connection path and service availability. XPath cannot explain a request that never produced an XML response.
:::

```oca-lab
{
  "id": "jncia-devops-tools-layers-branch",
  "type": "branch",
  "title": "Locate the failing automation layer",
  "start": "refusal",
  "nodes": {
    "refusal": {
      "prompt": "The client log ends with connection refused before an RPC is sent. Which diagnostic step fits the evidence?",
      "choices": [
        {
          "label": "Check the approved device address and NETCONF over SSH service availability",
          "verdict": "best",
          "outcome": "The investigation starts at session establishment.",
          "explain": "No protocol operation or XML response exists yet, so service and connection evidence comes before data selection.",
          "next": "response"
        },
        {
          "label": "Rewrite the XPath expression",
          "verdict": "avoid",
          "outcome": "A later processing layer is changed without evidence it ran.",
          "explain": "XPath selects nodes from received XML. The log shows that no response reached that stage."
        }
      ]
    },
    "response": {
      "prompt": "A later run connects and receives XML, but the expected interface selection is empty. What should the operator inspect?",
      "choices": [
        {
          "label": "Increase framework concurrency to make the interface appear",
          "verdict": "avoid",
          "outcome": "Scheduling behavior is altered without addressing selection evidence.",
          "explain": "Concurrency cannot make a node match an incorrect path or missing target. Preserve the response and inspect its structure."
        },
        {
          "label": "Inspect the response structure, namespace, and exact target name before changing the selector",
          "verdict": "best",
          "outcome": "The data shape is compared with the query assumptions.",
          "explain": "An empty selection after a valid response can reflect namespace, schema shape, or target mismatch. The response provides evidence to distinguish them."
        }
      ]
    }
  }
}
```

## Summary

- Scripts implement task logic, libraries package reusable client behavior, and frameworks organize workflows.
- APIs expose operations, while protocols carry management messages.
- NETCONF, XML, JSON, XPath, PyEZ, and orchestration frameworks serve distinct roles.
- Choose components based on workflow scale, integration needs, and team ownership.
- Validate targets and verify each device regardless of the framework used.
