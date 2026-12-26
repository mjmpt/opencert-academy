---
id: ccnaauto-l-5.2
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-5.8, ccnaauto-5.9, ccnaauto-5.10, ccnaauto-5.11, ccnaauto-5.12, ccnaauto-5.13, ccnaauto-5.14]
title: "Read automation workflows, diffs, and API sequences"
summary: "A reviewer receives an Ansible playbook, Bash wrapper, YANG payload, unified diff, and sequence diagram for one network change."
scenario: "A reviewer receives an Ansible playbook, Bash wrapper, YANG payload, unified diff, and sequence diagram for one network change. The reviewer must trace what runs, what data changes, and where completion or failure is observed."
sources:
  - url: https://developer.cisco.com/docs/nx-os/ansible/
    title: "Ansible, Open NX-OS"
    checked: 2026-12-19
    expect: ["Playbooks specify a list of tasks", "Inventory is the representation of information about hosts"]
  - url: https://developer.cisco.com/docs/cisco-netconf-and-rest-device-management-api-documentation/
    title: "Cisco NETCONF and REST Device Management API Documentation"
    checked: 2026-12-19
    expect: ["YANG models", "NETCONF: XML"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
A reviewer is asked to approve a network change package. It contains an Ansible playbook, a Bash script that invokes a test, a NETCONF or RESTCONF payload, a unified diff, and a sequence diagram. Each artifact answers a different question. The reviewer traces target selection, data flow, changes, and failure handling before approving the run.
:::

## What you need to know
### Interpret an Ansible playbook from inventory to task result
An Ansible playbook is YAML that describes plays and tasks. A play selects hosts from inventory and can define connection variables, privilege escalation, and other settings. Inventory identifies hosts, groups, and associated variables. A task invokes a module or action with arguments. Tasks run in order unless conditionals, handlers, loops, or failure behavior change the flow.

Read `hosts` first to understand scope. A broad group such as `all` may include production devices that were not intended. Inspect `gather_facts`, connection type, credentials source, `become`, and variables. A variable can be overridden by inventory, command-line input, or group precedence. Trace the effective value rather than looking only at the playbook's local default.

Check whether a task uses a network module with a declared state such as `present`, `absent`, or `merged`, or whether it sends a raw command. State-based modules can be idempotent when their implementation supports it. A command task may repeat a side effect. Review `when`, `loop`, `register`, `changed_when`, `failed_when`, and handlers to understand which later tasks execute. A green run does not prove that the correct device or configuration was targeted.

### Read Bash automation in execution order
Bash evaluates commands in sequence, with control flow from conditionals, loops, functions, pipelines, and exit status. Identify arguments, environment variables, paths, and commands that can change files or call external APIs. Quoted `"$VAR"` usually preserves a variable as one argument; unquoted expansion can split on spaces and expand wildcard characters.

Check whether the script stops after a failed command. `set -e` behavior has exceptions in conditionals and pipelines, so critical commands should still have explicit status handling. A pipeline may report the status of the last command unless `pipefail` is enabled. Review temporary files, cleanup traps, and destructive operations. `rm -rf "$DIR"` still deserves scrutiny because an empty or incorrect `DIR` can be dangerous.

Trace what data the wrapper passes to Python or a CLI. A test script may receive an environment name, device list, or credential variable. Confirm that production values are not defaulted silently. Determine whether the Bash layer changes state itself or only launches another tool. Follow the called file and arguments to understand the full workflow.

### Interpret NETCONF and RESTCONF results with the model
YANG describes the data tree. A container groups child nodes; a list contains keyed entries; a leaf has a typed value; a leaf-list contains repeated values. Modules and namespaces identify the model. Read the parent path and list key to understand which device object a value belongs to. Validate that the model revision and device capability match the payload.

NETCONF messages encode RPC operations and data in XML. A `<get>` response may contain state and configuration data from the selected filter. An `<rpc-reply>` can include `<ok/>` for a successful protocol operation or `<rpc-error>` with error information. Inspect the error type, tag, severity, path, and message. A protocol-level `<ok/>` does not prove that an intended service behavior is operational.

RESTCONF maps YANG nodes to HTTP resources. Interpret the HTTP status, response media type, resource path, and returned JSON or XML tree. A 204 may mean no response body. A 200 can return the requested subtree, not the entire configuration. A 4xx response can identify malformed data, unsupported operation, or authorization. Compare the returned model values with the desired state and inspect device operational state when the task requires it.

### Interpret a basic YANG model
Read the module and namespace, then trace from top-level container to the target node. A `list` may have one or more keys that identify each instance. A `leaf` has a type such as string, boolean, enumeration, or integer with constraints. A `choice` and `case` may restrict which alternatives coexist. `config false` marks data that is operational state rather than writable configuration. Defaults and mandatory statements affect how omitted values are interpreted.

Do not treat every value in an output as editable. A model can describe state that the device derives. A `config true` node may still require privilege, a feature license, or a supported release. Read the model description and operation reference. When a list is keyed by interface name, confirm the key in the payload rather than editing a similarly named list entry.

### Read unified diffs as before and after evidence
A unified diff uses `---` and `+++` headers to identify the old and new files. Hunk headers show line ranges. Lines beginning with `-` are removed from the old version; lines beginning with `+` are added in the new version. Context lines have a leading space and appear in both. The diff shows textual changes, not necessarily every runtime effect.

Review changed values, surrounding context, and all affected files. A one-line variable change can widen a target group. A deleted condition can make a task run for every host. A changed YANG leaf may alter an interface-wide policy. Check generated files and whitespace carefully, but prioritize semantic scope and behavior. If a diff is large, break it into coherent changes and inspect the base revision.

### Use code review to reduce change risk
Code review checks that implementation matches the request, follows project conventions, handles errors, and limits unintended effects. Reviewers should ask what the change affects, how it was tested, how failure is detected, how credentials are handled, and how to recover. Tests support review but do not replace understanding the diff.

Keep changes small enough to reason about. Add clear descriptions and test evidence. Reviewers should not approve solely because CI is green. CI may not test real device scope, controller version, or service health. Conversely, an incomplete test may still provide useful evidence when its limit is documented. Separate style feedback from blocking security or correctness concerns and record the reason for requested changes.

### Read sequence diagrams as message flow
A sequence diagram shows participants as lifelines and messages in time order from top to bottom. An arrow indicates a request or call, and a return arrow can show the response. An activation bar may indicate a participant is processing. Combined fragments such as `alt`, `opt`, or `loop` show conditional, optional, or repeated interactions.

For an API flow, identify the caller, identity provider, controller, device, and callback receiver. Trace token acquisition, API request, task response, status poll, and final result. Check which call is synchronous and which work continues asynchronously. Note where errors, timeouts, retries, or webhooks branch. A diagram that ends after a 202 or task ID omits completion verification.

| Artifact | First question | Next check |
| --- | --- | --- |
| Ansible playbook | Which hosts and groups are targeted? | Trace effective variables, modules, conditions, and changed state |
| Bash wrapper | What executes and in what order? | Check quoting, status handling, side effects, and called scripts |
| YANG payload | Which modeled resource and keys are addressed? | Validate types, model version, and device capability |
| NETCONF/RESTCONF response | Did protocol and intended state both succeed? | Inspect errors, returned subtree, and operational state |
| Unified diff | What changed between revisions? | Follow context to scope, behavior, and secret exposure |
| Sequence diagram | Which participant calls whom and when? | Trace task completion, branches, and failure paths |

## How it works in practice
Before approving a VLAN workflow, the reviewer checks that inventory selects the approved lab devices, the playbook uses the intended network module, and the variable value matches the change record. The YANG path identifies the correct interface list entry. The unified diff shows no unrelated site-wide variable change. The sequence diagram includes authentication, a configuration request, task polling, read-back, and an error branch. The Bash wrapper stops when the test fails and does not fall through to the production command.

:::warning Common pitfalls
- Reading only task names while ignoring Ansible inventory scope and variable precedence.
- Assuming every Ansible task is idempotent.
- Assuming `set -e` handles every Bash failure path.
- Treating `<ok/>` or HTTP 200 as proof of the desired operational outcome.
- Confusing a YANG list key with an ordinary leaf.
- Reviewing diff formatting without checking semantic scope.
- Approving because tests pass without checking their environment and coverage.
- Treating a sequence diagram's task acceptance as final completion.
:::

:::exam-lens Exam focus
- Trace common Ansible playbook and Bash workflow behavior.
- Interpret NETCONF and RESTCONF responses using status, errors, and YANG structure.
- Identify containers, lists, keys, leaves, types, and configuration state in a model.
- Read additions, deletions, and context in a unified diff.
- Explain why code review improves safety and what evidence to inspect.
- Follow API calls, responses, loops, and branches in a sequence diagram.
:::

:::predict A change bundle targets group “branch_routers”, runs a configuration task, then calls a REST endpoint. The unified diff shows a new NTP server, while the sequence diagram labels the REST call as “verify”. Logs show the play succeeded but the REST request returned 401. One reviewer says the network change failed; another says configuration may have applied despite verification failure. What must be inspected to distinguish these outcomes?
The play result and diff indicate the configuration task may have applied, while the 401 establishes that the follow-up API verification was unauthorized. Inspect the task result for the configuration module, then read the device’s operational NTP state through an authorized method. Keep the workflow overall status failed or incomplete until verification succeeds, and fix the verification credential scope separately from the configuration task.
:::

## Summary
- Start workflow review with target scope and effective inputs.
- Trace commands, errors, and side effects through Bash and Ansible.
- Use YANG paths and types to interpret API request and response data.
- A diff shows textual changes; review their operational scope.
- Follow sequence interactions through final state and failure handling.
