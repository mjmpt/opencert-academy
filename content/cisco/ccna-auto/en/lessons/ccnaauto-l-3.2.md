---
id: ccnaauto-l-3.2
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-3.2, ccnaauto-3.3]
title: "Choose network and compute management APIs"
summary: "A change request spans campus switches and a UCS server profile."
scenario: "A change request spans campus switches and a UCS server profile. The engineer must identify which Cisco management platform owns each resource and avoid treating device configuration, inventory, and compute lifecycle as one API."
sources:
  - url: https://developer.cisco.com/docs/catalyst-center/quickstart/
    title: "Quickstart, Cisco Catalyst Center SDK"
    checked: 2026-12-19
    expect: ["CatalystCenterAPI", "API operations using simple terms aligned with the API docs"]
  - url: https://developer.cisco.com/docs/intersight/
    title: "Intersight API Overview"
    checked: 2026-12-19
    expect: ["cloud-based RESTful API", "Cisco UCS"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
A data center change request covers three activities: inspect a switch inventory, update a campus policy, and change a server profile. The network controller and compute management service expose different resource models. A script that sends every request to one API will fail or affect the wrong layer. The engineer begins by identifying the platform that owns each desired state.
:::

## What you need to know
### A management platform presents an operational view
A network management platform collects inventory and state, offers workflows, and provides APIs for operations on managed devices. Catalyst Center provides APIs to integrate with its platform and automate network tasks. Cisco Meraki Dashboard provides APIs for organization, network, device, and monitoring resources. Cisco SD-WAN management exposes its own control and configuration operations. Product ownership, license, release, and API version determine which features are available.

An API usually operates on the platform's model rather than sending arbitrary commands to a device. A controller can validate intent, coordinate multiple devices, track tasks, and return a normalized response. That abstraction helps with repeatable workflows, but it also means that a successful API response is not a guarantee that every managed device reached the expected state. Read the operation's completion contract, task status, and device-level result.

Distinguish a read model from a configuration workflow. Inventory APIs may return device identifiers, software, reachability, and site membership. Configuration APIs may require a template, policy object, or workflow. The controller may separate “create a policy” from “deploy the policy.” Record the task ID and verify deployment status when those operations are asynchronous. Avoid assuming that a change to an object automatically attaches it to every intended device.

### Use platform documentation to locate the resource owner
Start from the user outcome and identify its owner. A campus access policy can belong to a campus controller; a Meraki organization setting belongs to Dashboard; an edge device's local configuration may be managed directly or through an orchestrator. Read the platform's API overview, resource hierarchy, and operation reference. Confirm that the target ID is from the same organization, site, tenant, or controller as the credentials.

Use the platform's API reference or OpenAPI description to find required parameters, permissions, pagination, status values, and task behavior. SDKs can make calls easier, but their operation coverage and release support must match the service. When documentation names an object as a network or site resource, do not substitute a similarly named device field without confirming the schema. Identifiers are often globally unique within one service but not portable between products.

### Compute platforms manage server lifecycle objects
Cisco Intersight provides a cloud-based REST API for managing connected infrastructure, including Cisco UCS and other supported targets. Its API exposes an information model for resources and supports both queries and operations that modify resources. It uses JSON over HTTPS and provides OpenAPI descriptions and SDKs. Those properties help clients discover operations, but the client must still use the correct resource type, region, account, and authorization.

Compute management commonly involves server inventory, profiles, policies, firmware, and lifecycle actions. A server profile can express desired settings that are associated with a physical server. A policy can be reused by multiple profiles. A script should inspect relationships before changing a shared policy, because one modification may affect more servers than the change request names. Check whether an action is a preview, a validation, or an apply operation.

Some compute platforms are cloud managed, while some management components run on premises. The API endpoint and identity flow can differ by deployment and region. Do not copy a base URL or API key from a different Intersight account or regional endpoint. Read the service's key creation, signature or token format, request signing, and rotation guidance. Protect private key material as carefully as a password, and never place it in source control.

### Keep network and compute orchestration boundaries clear
A network controller may own switch and router policy. A compute platform may own server identity, profile association, and firmware workflow. A virtualization manager may own virtual machine placement and virtual networks. One business change can span them, but each API remains an independent control boundary with its own permissions and asynchronous status.

Plan cross-platform changes as a sequence with explicit preconditions and checkpoints. For example, verify server identity and interface mapping before changing a network attachment. Apply a change in a lab or to one approved target first. Capture each system's task identifier and final status. If the second platform fails after the first succeeds, the automation needs a recovery or compensation plan. Blindly rerunning the whole workflow may repeat completed actions.

Use stable correlation values in the orchestration record, such as a change ticket ID and resource identifiers from each platform. Do not assume one product's request ID can be used to query another product. Store safe identifiers and timestamps, not credentials or full configuration payloads. An operator should be able to tell which platform accepted which step and whether that step is complete.

| Desired outcome | Likely platform boundary | Confirmation to seek |
| --- | --- | --- |
| Find campus devices and site membership | Network management controller | Inventory result and reachability state |
| Apply a network policy or template | Network configuration workflow | Task completion and device deployment result |
| Read a UCS server profile | Compute lifecycle management | Profile state and associated server identity |
| Change shared firmware or policy | Compute management service | Impacted profiles and final compliance state |
| Connect a server to a network segment | Cross-platform orchestration | Network attachment plus compute-side state |

### Treat APIs as operational interfaces
An API call is not merely a command-line replacement. It can initiate a change with broad effects, and it can be repeated by a scheduler or retried after a network interruption. Use read operations to discover current state. Compare it with the requested state. Use an API's preview, validation, or dry-run facility if available. Confirm scope before a write, and use documented rollback or recovery actions.

For large inventory results, follow the platform's pagination mechanism. For a task-based response, inspect the task until the controller reports a terminal state. For a resource update, read the resource again and verify the specific fields that the change request targets. Keep the requested values separate from the observed values so the report states what was asked and what actually happened.

## How it works in practice
For a request that updates a switch policy and a server profile, first resolve the switch and server IDs from their respective platforms. Check scope, current state, and authorization. Submit the network change using its documented workflow and wait for device deployment. Only then perform the compute profile change if the dependency requires that order. If either call returns an asynchronous task, retain its ID and poll at a reasonable interval. Record a terminal failure and stop dependent steps.

Before scaling beyond one target, test the exact methods in a Cisco sandbox or designated lab. Confirm that IDs, enum values, and API versions match the production platform. A sandbox validates client mechanics, not the production change's authorization or target mapping. Keep a separate approval step for production scope.

### Map ownership before selecting an endpoint

A change ticket requests a campus VLAN update and a UCS server profile adjustment. The network team proposes sending both through Catalyst Center because it already has a device inventory. The compute team proposes sending both through Intersight because it manages UCS. Inventory visibility does not prove configuration ownership, and a platform's broad product scope does not mean it owns every requested object. Split the ticket into resource, desired state, current owner, approved interface, and verification source before composing requests.

For the campus switch, confirm whether Catalyst Center owns the relevant network intent and whether the device is assigned to that controller. If the controller owns the VLAN policy, a direct device edit can create drift that the controller later reverses. For a property outside controller ownership, device-level model interfaces may be appropriate when documented and permitted. The resolution is an ownership decision supported by inventory and platform configuration, not a preference for a familiar endpoint.

For the server profile, verify that the target is represented in the Intersight account and that the requested change maps to a documented resource and permission. A profile name is not always a stable identifier. Resolve it to the documented ID and confirm organization or account scope. If the record is absent, competing explanations include wrong account context, delayed discovery, stale inventory, or a mistaken identifier. Do not interpret absence as permission to create a duplicate profile until those cases are ruled out.

Treat dependencies explicitly. A server profile change may depend on a network resource being available, but a successful network task does not imply the compute operation succeeded. Track each platform task separately, with target IDs and terminal states. If network work completes and the compute call is rejected, report partial completion and pause dependent steps. Retrying the whole workflow can duplicate work or obscure which platform changed.

A read-first workflow reduces uncertainty. Read the current VLAN and profile assignments. Compare them with the approved change. Submit the smallest change through the owning platform. Poll a task only when the contract says the operation is asynchronous. Then read each resource from its authoritative owner. A controller dashboard can lag device state; a device read can disagree with intended controller state. That discrepancy is evidence of ownership or reconciliation trouble and should be recorded rather than hidden by choosing whichever value looks convenient.

Document the platform decision in the ticket. Include the API operation, target identifier, permission basis, expected response, and verification source. This gives the next operator a concrete trail and prevents a later script from sending a similar-looking field to the wrong service. Keep credentials and full sensitive payloads out of routine logs.

:::predict A change ticket covers a Catalyst Center managed campus VLAN and an Intersight managed UCS profile. The switch controller shows the approved VLAN intent, while a direct device read shows the old value. The server profile is visible in a different Intersight account than the automation token uses. Which immediate actions resolve these two discrepancies safely?
Use the Catalyst Center owned workflow for the VLAN, inspect its deployment task, and verify the authoritative controller intent and device state after reconciliation. For the UCS profile, stop and confirm the token's account scope and resolve the documented profile ID there before writing. Do not send a guessed profile name or repeat the VLAN write to force agreement.
:::

```oca-lab
{
  "id": "ccnaauto-3-2-owner-scope-branch",
  "type": "branch",
  "title": "Route a split network and compute change",
  "start": "vlan",
  "nodes": {
    "vlan": {
      "prompt": "Catalyst Center owns the campus VLAN intent, but a direct switch read still shows the old value during deployment. What is the safest next action?",
      "choices": [
        {
          "label": "Inspect the Catalyst Center deployment task and target identity, then read the authoritative intent and device state after completion.",
          "next": "profile",
          "verdict": "best",
          "outcome": "The discrepancy is checked at its owning platform",
          "explain": "A stale device value during deployment can reflect pending work. Task status and post-completion readback distinguish progress from failure."
        },
        {
          "label": "Repeat the direct device write until its read matches the approved value.",
          "verdict": "avoid",
          "outcome": "Controller ownership may be bypassed and drift increased",
          "explain": "The controller is the identified owner. Repeated direct writes can conflict with reconciliation and do not reveal the task state."
        }
      ]
    },
    "profile": {
      "prompt": "The UCS profile exists in a different Intersight account from the one configured for the automation token. Which action should the operator take?",
      "choices": [
        {
          "label": "Stop the write and verify account scope and the documented profile ID with the account owner before resuming.",
          "verdict": "best",
          "outcome": "The target and authorization boundary are reconciled",
          "explain": "A visible profile in another account is not proof that this token can or should change it. Confirm scope and stable ID before any mutation."
        },
        {
          "label": "Create a profile with the same display name in the token's current account and continue.",
          "verdict": "avoid",
          "outcome": "A duplicate resource could be created in the wrong scope",
          "explain": "Display names do not establish identity or ownership. Resolve the intended account and profile ID rather than creating a lookalike."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Sending a server profile request to a network controller because both expose REST APIs.
- Assuming a controller object update deployed configuration to devices.
- Editing a shared policy without checking every attached profile or device.
- Reusing IDs, credentials, or base URLs across products, organizations, or regions.
- Treating one platform's task identifier as valid in another platform.
- Rerunning a multi-platform workflow without checking which steps already completed.
- Reporting API acceptance as operational success without verifying observed state.
:::

:::exam-lens Exam focus
- Match network and compute tasks to the Cisco platform that owns the resource.
- Recognize the role of Catalyst Center and Intersight APIs and their resource models.
- Use API and OpenAPI documentation to identify operations, parameters, versions, and permissions.
- Verify asynchronous workflow completion and device or resource state.
- Plan cross-platform automation with explicit checkpoints and failure handling.
:::

## Summary
- Management platforms expose APIs for their own inventory and lifecycle models.
- Network policy, device deployment, server profiles, and firmware may be distinct workflows.
- Intersight manages connected infrastructure through a documented REST API and information model.
- Multi-platform changes need scoped IDs, checkpoints, and separate completion checks.
- Verify actual resource state before reporting a change as successful.
