---
id: encor-l-4.6
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-4.6]
lang: en
title: "NETCONF and RESTCONF configuration and verification"
summary: "NETCONF uses RPC operations over SSH against named datastores. RESTCONF uses HTTPS verbs and URI paths over the same YANG models. Candidate validation and locks protect concurrent configuration writers. Error replies and status codes name the failing model element. Running datastore reads prove that intent became live state."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc6241.txt
    title: "RFC 6241, Network Configuration Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Network Configuration Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc8040.txt
    title: "RFC 8040, RESTCONF Protocol (IETF)"
    checked: 2026-12-10
    expect: ["RESTCONF"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A service provider style automation team must push interface descriptions to forty routers without screen scraping CLI output. The team chooses NETCONF over SSH with YANG models for configuration transactions and RESTCONF over HTTPS for readable API testing. The engineer must explain the difference between candidate and running datastores, validate a change before commit and prove that a RESTCONF request altered only the intended interface.
:::

## What you need to know

### NETCONF brings transactions to device configuration

The Network Configuration Protocol, NETCONF, transports structured configuration operations over a secure channel, commonly SSH. Clients use RPC operations such as get, get-config, edit-config, copy-config, validate and commit against named datastores. The candidate datastore holds a proposed configuration that can be edited and validated before it becomes running configuration. Locking prevents competing managers from interleaving edits. Delete, replace and merge operations let a client describe intended state modifications without depending on terminal prompts. That transactional model is the exam contrast with CLI scripting. A CLI script depends on prompts, paging and exact text echoes. A NETCONF client receives structured XML replies and errors with defined elements. Verification reads RPC replies, error tags and datastore contents. A validate operation can reject an invalid candidate before any forwarding state changes, which is a safety property CLI editing does not offer in the same form. Rollback on failure concepts appear in richer implementations, although the objective level expectation is candidate, validate, commit and verify discipline

### RESTCONF carries the same models over HTTPS

RESTCONF applies Representational State Transfer principles to YANG-modeled data over HTTPS. Resources are addressed by URI paths that reflect the data model tree. HTTP methods map naturally to operations: GET retrieves data, POST creates or invokes actions on the addressed collection, PUT replaces a resource and PATCH applies a partial modification, DELETE removes a resource. Media types carry YANG instance data in XML or JSON encodings depending on negotiation. Authentication typically uses HTTPS client mechanisms, basic authentication in lab patterns or token based patterns in platform designs. The exam expects students to recognize RESTCONF as the RESTful sibling of NETCONF, sharing YANG models while using HTTP verbs and status codes. A RESTCONF GET to a datastore URI should return the modeled resource representation. A PUT to an interface URI replaces that resource state. Confusing RESTCONF with a generic vendor REST API matters because controller APIs such as Catalyst Center APIs have their own resources, while RESTCONF resources follow YANG structure on the device. Naming the model and datastore in the URI prevents that confusion

### Datastores, locks and validation protect change

NETCONF capable devices expose datastores that include running configuration and often candidate configuration and startup configuration. The global configuration datastore in RESTCONF terminology can be written directly by a PUT or PATCH request, while candidate workflows are more distinctive in NETCONF operations. Locks serialize writers so two automation systems do not merge conflicting edits silently. Validation checks model conformance and platform constraints before commit. Error replies identify the failing element so the client can correct one leaf rather than replay a whole terminal script. Those properties are why automation engineers prefer model driven APIs for repeatable changes across an estate. The exam reading skill is datastore awareness. A get-config against candidate answers what is proposed. A get-config against running answers what is live. A RESTCONF retrieve against the operational subtree answers current state values. Mixing those answers in a scenario produces the classic fault where an engineer validates a candidate that was never committed and declares production changed. The discipline is to state datastore in every verification sentence

### Verification closes the transaction loop

Verification after a NETCONF edit reads the running datastore for the changed subtree and checks operational state on the interface. Verification after a RESTCONF PUT or PATCH reads the resource URI and confirms the returned representation matches intent, then checks interface status through normal device output. Status codes matter in RESTCONF: success responses indicate acceptance for that verb, while client error responses point at malformed paths, unauthorized requests or invalid model data. NETCONF error tags perform the same diagnostic role in XML form. Both protocols still depend on ordinary device fundamentals after commit. An interface description change needs no routing reconvergence, but an IP address edit through either API needs the same route and neighbor checks as a CLI edit. Exam stems often place a successful API response beside an unchanged running state to test datastore discipline. The correct conclusion trusts the running datastore read, not the intention expressed during the transaction. That evidence habit transfers directly to controller template work in the next domain

## How it works in practice

The team changes one router interface description through NETCONF candidate validation and tests a RESTCONF read of the same interface. The fragments below show the transaction elements and the running state proof.

```text
<rpc message-id="101" xmlns="urn:ietf:params:xml:ns:netconf:base:1.0">
  <edit-config>
    <target><candidate/></target>
    <config>
      <interfaces xmlns="urn:ietf:params:xml:ns:yang:ietf-interfaces">
        <interface><name>GigabitEthernet0/0/1</name>
        <description>Uplink to Plant B peer</description></interface>
      </interfaces>
    </config>
  </edit-config>
</rpc>
<rpc-reply message-id="101"><ok/></rpc-reply>
RTR1# show running-config interface GigabitEthernet0/0/1
interface GigabitEthernet0/0/1
 description Uplink to Plant B peer
 ip address 10.255.1.1 255.255.255.252
```

The reply and the device proof are read as separate facts. The ok reply means the candidate edit was accepted by the device for validation and commit processing. The running configuration read then proves that the intended description is live on GigabitEthernet0/0/1 with its addressing intact. A RESTCONF GET request for the same interface resource returns the modeled interface data in JSON form on platforms that negotiate that encoding, and the team compares name, type and operational status fields against the CLI read. Agreement between model read and device read closes the test.

The negative test is recorded with equal care. A malformed edit targeting a nonexistent interface definition returns an error reply naming the invalid element, and the running configuration remains unchanged. That result demonstrates the transactional value in one minute better than a success screenshot. The change record for the estate rollout therefore mandates candidate validation before commit, locks during multi writer windows and a running datastore read after every commit. Those three habits are the operational signature of model driven management.

### Comparison

| Element | NETCONF expression | RESTCONF expression |
| --- | --- | --- |
| Read configuration | get-config against a named datastore | GET on the resource URI |
| Modify configuration | edit-config with merge, replace or delete | PUT, PATCH or DELETE verb on a resource |
| Validate intent | validate operation on candidate data | Error response after an invalid write attempt |
| Success signal | ok element in rpc-reply | 2xx HTTP status for the verb used |

:::warning Common pitfalls
- Declaring production changed after editing candidate data that was never committed.
- Treating a RESTCONF success status as proof without reading the running resource afterward.
- Ignoring NETCONF error tags that name the exact invalid model element.
- Running two writers against one device without lock discipline during an estate push.
- Confusing a device RESTCONF resource with a Catalyst Center controller API resource.
:::

:::exam-lens Exam focus
- Separate candidate, running and operational datastore reads in every verification step.
- Map NETCONF operations and RESTCONF verbs to read, create, replace and delete intents.
- Use validate and error replies to reject invalid model data before commit completes.
- Confirm API changes with a device state read after the transaction succeeds.
:::

:::predict NETCONF returns an RPC error and running configuration retains the old description. What should be inspected before retrying the change?
Read the complete RPC error and inspect candidate state, model namespace, leaf type, and device capabilities.
:::

## Case review and decision evidence

A NETCONF edit-config request returns an RPC error after an engineer changes a description and a routing policy leaf. The running configuration still shows the old description. One possibility is a malformed namespace or data type; another is that validation rejected the policy leaf and the transaction did not apply. Read the full RPC error and inspect the candidate datastore before retrying. Confirm the YANG module revision, namespace, leaf type, and parent path against the device capabilities. Do not infer success from a TCP connection or HTTP status alone. If the device supports candidate configuration, use a lock when required, stage the intended changes, validate, commit, and verify running state. If RESTCONF is used instead, check the resource URI and response code and understand whether the operation targets a single resource or a broader configuration. Concurrent edits can invalidate assumptions even when syntax is sound. A lock conflict points to another session, not necessarily bad configuration. Capture before and after state, the transaction result, and a service-level check. If rollback is needed, restore the recorded intended state through the same controlled mechanism.

A successful transport exchange does not guarantee that the modeled change was accepted or committed. Separate transport, model validation, transaction state, and operational verification.

## Summary

- NETCONF uses RPC operations over SSH against named datastores.
- RESTCONF uses HTTPS verbs and URI paths over the same YANG models.
- Candidate validation and locks protect concurrent configuration writers.
- Error replies and status codes name the failing model element.
- Running datastore reads prove that intent became live state.
