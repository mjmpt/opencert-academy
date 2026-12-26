---
id: ccnaauto-l-3.4
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-3.6, ccnaauto-3.8]
title: "Use IOS XE and NX-OS model-driven interfaces"
summary: "An automation team must collect interface state and update a VLAN on IOS XE and NX-OS devices."
scenario: "An automation team must collect interface state and update a VLAN on IOS XE and NX-OS devices. It needs to decide when to use a controller API, NETCONF, RESTCONF, or a platform-specific dynamic interface."
sources:
  - url: https://www.cisco.com/c/en/us/td/docs/ios-xml/ios/prog/configuration/1717/b_1717_programmability_cg/m_1717_prog_restconf.html
    title: "RESTCONF Protocol, Cisco IOS XE 17.17.x"
    checked: 2026-12-23
    expect: ["restconf protocol", "yang-defined data"]
  - url: https://developer.cisco.com/docs/cisco-netconf-and-rest-device-management-api-documentation/
    title: "Cisco NETCONF and REST Device Management API Documentation"
    checked: 2026-12-19
    expect: ["NETCONF: XML", "RESTCONF: XML/JSON"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
An automation team needs a repeatable interface report and a controlled VLAN change across IOS XE and NX-OS devices. Some devices are already managed by a controller. Others expose native programmable interfaces. The team must check which data models and transports are available on each release, and should not send a model path that the device does not implement.
:::

## What you need to know
### Model-driven programmability uses structured data models
Model-driven programmability describes configuration and operational data with a schema instead of scraping command output. YANG is a data modeling language that describes nodes, types, hierarchy, constraints, and relationships. A model can describe configuration that a client may change and operational state that it may read. Vendor-native and standards-based models can coexist. Check the device release and advertised capabilities to learn which modules and revisions it supports.

A YANG tree helps locate a leaf such as an interface name, description, enabled state, or VLAN association. The path expresses hierarchy, while the type and constraints define valid values. A list can be keyed by an interface name. A leaf-list can contain repeated values. A container groups related data. Do not invent a path from CLI syntax. Find the module and inspect its tree or schema. A similar leaf in a different module can represent a different configuration object.

### NETCONF exchanges RPC operations over a session
NETCONF is a network management protocol with an RPC mechanism. A client establishes a session, commonly over SSH, exchanges XML messages, and invokes defined operations such as `get`, `get-config`, `edit-config`, and `commit`. The device advertises capabilities and supported models. These capabilities help the client determine whether a requested operation or datastore is available.

`get` can retrieve configuration and state, while `get-config` retrieves configuration from a named datastore. `edit-config` applies configuration edits to a selected target. A client must understand the operation's error options, default behavior, and whether a commit is required. Candidate configuration can allow staged edits before activation, but support varies. A successful RPC response confirms protocol-level processing, not necessarily that the resulting service behavior meets the operator's intent. Read back the affected state and validate it.

NETCONF messages use XML, so XML namespaces and element names matter. The client library can frame and encode messages, but the model path and payload still need to match the server. Do not confuse an XML response with a YANG module. YANG defines the data schema; XML or JSON is an encoding used by a protocol.

### RESTCONF maps model data to HTTP resources
RESTCONF exposes YANG-modeled configuration and operational data through an HTTP interface. It uses familiar methods such as GET, POST, PUT, PATCH, and DELETE, with resource paths mapped to model nodes. It can represent data as XML or JSON, according to device support and request headers. RESTCONF uses HTTP semantics, but the data hierarchy and valid fields still come from YANG.

GET reads a resource. PUT generally replaces a target resource, while PATCH modifies selected fields. POST can create list entries or invoke an operation depending on the resource. DELETE removes a modeled resource. Exact behavior, media types, error codes, and supported operations depend on the implementation. For a configuration change, use the method and request format shown by the device documentation or generated API description. Avoid replacing a parent container when the intended change is one leaf.

The REST path may include module names and list keys. URL encode key values when required. For JSON payloads, namespace handling is not expressed like XML prefixes, but the model's module and field names remain important. A response can contain only the selected subtree. An empty response does not imply the device lacks configuration if the query selected the wrong path or datastore.

### IOS XE and NX-OS have platform-specific interfaces
Cisco IOS XE supports model-driven interfaces, including NETCONF and RESTCONF, on releases and platforms documented by Cisco. Enablement, authentication, certificates, and supported YANG modules depend on software version and configuration. Cisco NX-OS provides programmable interfaces such as NX-API and supports other automation methods according to platform and release. NX-API can expose CLI commands through an HTTP interface, while model-driven interfaces exchange structured data when supported.

Dynamic interfaces can be useful for different tasks. A controller API can provide multi-device intent and orchestration. NETCONF or RESTCONF can read and modify model-based configuration on a device. NX-API may help automate command-oriented workflows on NX-OS. SSH CLI automation may remain necessary for a documented function with no supported API, but it requires careful output parsing and error handling. Choose the supported interface that matches the use case and safety requirement.

Before a rollout, verify transport reachability, authentication, privilege, model support, and release compatibility. A capability check can prevent attempts against an unsupported module. Test a read first. For writes, use one approved device, validate the exact diff, apply the change, then read back the state. If the device supports candidate configuration or rollback, follow its documented transaction flow. Do not assume one operating system uses the same default port, datastore, or model revision as another.

### Controller APIs and device APIs solve different scopes
A controller may expose a higher-level resource, such as a site, policy, or workflow, while a device API exposes interface configuration and state. A controller can coordinate changes and maintain inventory. A device API can be more direct and can access model data that a controller does not surface. Using both without a clear ownership plan can create drift: the controller's desired state may later overwrite a direct device change.

Determine which system is the source of truth for the requested property. If a controller manages the device, use its documented workflow for properties it owns. Use direct device APIs only where ownership is clear and the organization's process permits them. After a direct change, reconcile controller state and device state so later automation does not silently undo the work.

| Interface | Data and operation model | Useful selection check |
| --- | --- | --- |
| Controller REST API | Platform resources, policies, and workflows | Does the controller own the requested intent? |
| NETCONF | XML RPC operations over a session | Does the device advertise the required capability and model? |
| RESTCONF | HTTP resources mapped to YANG data | Is the path, method, media type, and model supported? |
| NX-API | NX-OS programmable interface for supported operations | Does the release support this command or structured output? |
| CLI over SSH | Command-oriented device interaction | Is there no supported API, and can output be safely validated? |

## How it works in practice
For interface inventory, check the device's capabilities and available YANG modules, then issue a read against the documented interface list. Validate the response keys and device identity. To change one VLAN assignment, locate the exact leaf and list key in the model. Build the smallest edit, review its before-and-after values, apply it using the supported protocol, and read the state again. If a controller owns that configuration, use the controller workflow instead and verify deployment status.

For a mixed IOS XE and NX-OS fleet, store platform, release, management owner, and supported interface in inventory. Select a handler based on that data rather than guessing from hostname. Each handler should normalize the result for reporting while preserving the original error and device identifier for diagnosis. Do not hide a device that failed capability discovery from the rollout summary.

### Diagnose model and transport mismatches

A maintenance window includes two IOS XE routers and one NX-OS switch. A script can read interface state from both routers but receives an unsupported resource response from the switch. The initial explanation is that the YANG path is wrong on every device. The router evidence argues against that broad conclusion. Compare platform, software release, advertised capabilities, and model revisions per device. A valid path on one release does not establish support on another, and a transport error is different from a missing model node.

For each target, discover supported interfaces and models before sending a write. NETCONF capability exchange can show what operations and modules the server advertises. RESTCONF resource discovery and the platform documentation can establish available paths and media types. If the switch exposes NX-API for the needed operation but not the expected RESTCONF module, select a documented NX-API workflow or use the owning controller. Do not repeatedly vary guessed YANG paths until one returns data. That can conceal a platform mismatch and makes the change hard to review.

A second case shows a successful PATCH response, but the VLAN value remains unchanged in a read. Plausible explanations include a wrong list key, a payload using a field from another model revision, a controller reconciliation, or a write that was accepted but not committed. Inspect the exact target path, response body, transaction behavior, and owner. If a candidate datastore is involved, follow its documented commit sequence. If a controller owns the setting, use its workflow and inspect deployment status. A successful protocol response only establishes what the protocol operation reports.

Use the smallest possible edit. Read the interface object first, preserve unrelated fields, change the targeted VLAN leaf, then read it back. A broad parent replacement can remove configuration that the ticket did not mention. Compare before and after values and verify service behavior with an approved operational check. If a response is empty, confirm that the selected resource and representation are correct; an empty body is not proof of no change or missing configuration.

Store capabilities with the inventory record: platform, release, management owner, enabled transport, supported module revision, and last discovery time. Select the handler from that evidence. When discovery is stale or incomplete, mark the target ineligible for automated writes and ask for an approved manual capability check. Preserve failed targets in the report so a partial fleet does not look complete. This is safer than silently falling back to CLI or another interface with different semantics.

Security and reliability depend on the management boundary too. Use protected credentials, verify TLS where applicable, restrict access to management endpoints, and apply least privilege. Use a test device or approved lab for unfamiliar model behavior. Keep the rollback or recovery procedure specific to the platform's supported transaction model.

:::predict An IOS XE router advertises the required YANG module and accepts a small RESTCONF PATCH, but readback still shows the old VLAN. The same script's NX-OS target does not advertise that module and returns an unsupported resource error. What is the next safe diagnostic decision for each device?
On IOS XE, inspect the exact list key, payload schema, datastore or commit behavior, and controller ownership, then read back the targeted resource before retrying. On NX-OS, stop sending the unsupported model path and select a documented supported interface such as the owning controller or a release-supported NX-API operation. Treat the two outcomes as separate platform evidence.
:::

```oca-lab
{
  "id": "ccnaauto-3-4-model-capability-branch",
  "type": "branch",
  "title": "Resolve mixed model interface evidence",
  "start": "router",
  "nodes": {
    "router": {
      "prompt": "An IOS XE router advertises the expected YANG module. A small RESTCONF PATCH returns success, but readback still shows the old VLAN. What should be checked first?",
      "choices": [
        {
          "label": "Inspect the exact list key and payload schema, datastore or commit behavior, task result, and controller ownership before retrying.",
          "next": "switch",
          "verdict": "best",
          "outcome": "The accepted request is reconciled with authoritative state",
          "explain": "A success response alone does not establish the intended value. These checks distinguish wrong target, payload mismatch, transaction state, and controller reconciliation."
        },
        {
          "label": "Replace the whole parent resource with a guessed payload so the VLAN field is forced into place.",
          "verdict": "avoid",
          "outcome": "Unrelated configuration may be overwritten",
          "explain": "A broad replacement can change fields outside the ticket and still target the wrong modeled object. Determine the precise contract first."
        }
      ]
    },
    "switch": {
      "prompt": "The NX-OS switch does not advertise the required module and returns an unsupported resource error. How should the workflow proceed?",
      "choices": [
        {
          "label": "Keep trying nearby RESTCONF paths until one returns a value, then use that path for the change.",
          "verdict": "avoid",
          "outcome": "Unsupported behavior is hidden by path guessing",
          "explain": "The capability evidence says the expected module is unavailable. Guessing paths does not establish a supported write contract."
        },
        {
          "label": "Select a documented supported interface for that release, such as the owning controller or an applicable NX-API operation, and verify its contract.",
          "verdict": "best",
          "outcome": "The handler follows platform capability evidence",
          "explain": "Platform and release support differ. Choose an interface documented for this target and keep its result separate from the IOS XE operation."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Guessing a YANG path from a CLI command or a different device model.
- Treating XML or JSON as the model instead of the encoding.
- Assuming every IOS XE or NX-OS release enables the same interface and modules.
- Using PUT for one field when it replaces a larger resource.
- Treating a successful NETCONF or RESTCONF response as proof of service health.
- Changing a controller-managed value directly and creating configuration drift.
- Applying a fleet-wide edit before validating one device and reading state back.
:::

:::exam-lens Exam focus
- Explain the roles of YANG, NETCONF, and RESTCONF.
- Interpret model hierarchy, keys, containers, and leaf values.
- Select a controller, NETCONF, RESTCONF, NX-API, or CLI based on platform support and scope.
- Use device capabilities and release documentation to validate an interface.
- Confirm configuration changes by reading back model state.
:::

## Summary
- YANG defines structured configuration and state; protocols carry that data.
- NETCONF uses XML RPC operations in a session; RESTCONF maps YANG data to HTTP resources.
- IOS XE and NX-OS support varies by release, platform, configuration, and model.
- Controller and device APIs manage different scopes and can conflict if ownership is unclear.
- Use the smallest supported change and verify the resulting device state.
