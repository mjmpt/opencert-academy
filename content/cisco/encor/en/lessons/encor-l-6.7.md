---
id: encor-l-6.7
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-6.7]
lang: en
title: "Agent and agentless orchestration tools compared"
summary: "Agent based tools install and maintain software on managed endpoints. Agentless tools connect through SSH, NETCONF, RESTCONF and HTTPS APIs. Network devices generally expose management channels rather than agent runtimes. Credential handling and reachability assumptions differ sharply by pattern. Outcome signatures reveal whether lifecycle or connection faults dominate a rollout."
origin: ai-draft
sources:
  - url: https://docs.ansible.com/ansible/latest/getting_started/get_started_ansible.html
    title: "Getting started with Ansible (Ansible documentation)"
    checked: 2026-12-10
    expect: ["Ansible"]
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python documentation)"
    checked: 2026-12-10
    expect: ["defining functions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An operations group must standardize configuration pushes to four hundred devices. One vendor proposal installs a management agent on every server and device. Another proposal connects from a central controller over SSH and APIs with no endpoint software. The lead asks for a fair comparison of agent and agentless orchestration, including reachability prerequisites, credential handling, failure behavior and suitability for network devices that may not host a general purpose agent.
:::

## What you need to know

### Agent based tools install code at the managed endpoint

An agent based orchestration tool places a small program on each managed system. The central controller communicates with the local agent, which executes tasks, reports state and can cache instructions for periods when the controller is unreachable. Server management platforms, endpoint posture systems and some cloud managers follow that pattern. Advantages include rich local state reporting, scheduled execution during controller partitions and fine grained endpoint integration. Costs include software installation and lifecycle at every endpoint, version drift between agents, resource consumption on small devices and a larger patching surface. Network devices complicate the model because many switches and routers offer APIs and scripting environments but not a general purpose third party agent runtime. Exam stems that mention installed clients, endpoint services or agents phoning home describe the agent pattern. The operational question is always lifecycle: who installs, upgrades, secures and removes the agent on every target

### Agentless tools connect over standard management channels

Agentless orchestration reaches devices through protocols they already expose, such as SSH for CLI access, NETCONF and RESTCONF for model driven operations or HTTPS APIs for controller resources. Ansible is the common teaching example: a control node connects over SSH or API transports, modules execute the requested work and no permanent agent is installed on network devices. Advantages include zero endpoint software lifecycle, use of existing device interfaces and simple reachability reasoning. Costs include credential distribution to connection points, slower execution across many sequential connections and dependence on controller reachability at execution time. A device isolated by the same outage it needs repaired may be unreachable for agentless remediation, while a cached agent could act locally if designed to do so. Exam stems signal agentless patterns with SSH automation, API pushes and no installed software language. The verification habit reads connection success, authentication method and per device outcome records rather than endpoint agent health

### Network devices tilt the comparison toward agentless

Enterprise network devices expose management interfaces designed for automation: SSH CLI, NETCONF, RESTCONF, SNMP and vendor APIs. They generally do not host arbitrary server agents under the same lifecycle model as x86 servers. That platform reality makes agentless orchestration the default pattern for configuration pushes to routers and switches in ENCOR scenarios. Device local scripting and EEM applets provide a hybrid: code lives on the device but executes from the operating system environment rather than a separate agent service. Controllers such as Catalyst Center occupy a related middle ground where devices enroll to a management platform and receive templates through management channels. Exam options that propose installing a conventional server agent on every access switch misunderstand the device class. Options that describe API or SSH pushes from a controller describe the expected pattern. The comparison answer should state device class first, then lifecycle and reachability consequences. That order prevents generic server management answers from being copied into network scenarios

### Credentials, reachability and failure behavior decide designs

Agentless designs concentrate secrets at connection points: SSH keys, API tokens and NETCONF credentials must reach the controller securely, rotate cleanly and scope per device group. Agent designs distribute trust to endpoint software and certificates, which shifts secret handling toward enrollment and agent identity management. Reachability follows the same split. Agentless pushes fail when the management path fails at execution time. Agent based tasks can continue from cached intent during partitions and report afterward. Failure records differ accordingly: connection timeout clusters suggest agentless reachability faults, while version mismatch clusters suggest agent lifecycle faults. Exam troubleshooting stems embed those signatures. A rollout that fails on every device with authentication errors points at agentless credential distribution. A rollout that fails only on old endpoints points at agent version adoption. Naming the signature family selects the corrective action. Professional standards therefore document tool pattern, credential vaulting, reachability assumptions and per device outcome logging for every orchestration integration, whichever pattern a given estate layer uses

## How it works in practice

The estate standard uses an agentless controller over SSH and RESTCONF for network devices, while server teams keep their endpoint agents for host management. The fragments below show the connection pattern and per device outcome evidence pattern.

```text
Inventory group example:
  [branch_routers]
  BR1 ansible_host=10.60.0.1
  BR2 ansible_host=10.61.0.1

Task pattern:
  gather interface state over SSH
  apply modeled change over RESTCONF where supported
  record per device result: changed, ok, failed

BR1 result example: changed
BR2 result example: ok
```

The inventory pattern shows why agentless fits the device class. Branch routers appear as connection targets with addresses and group roles, not as hosts running an installed automation service. Work arrives over SSH state gathering and modeled RESTCONF changes where the platform supports them, with a per device outcome recorded for every target. A credential rotation fault therefore appears as an authentication cluster across the group, while a modeled change fault appears as a device record with a named model path. Those signatures lead to different fixes and the outcome log preserves the distinction.

Server teams retain endpoint agents for host posture and local detection tasks where an installed service is appropriate. The estate standard documents the boundary in one paragraph: network devices use agentless management channels and device local features, servers use endpoint agents under server lifecycle ownership. That scoped comparison prevents a single tool pattern from being forced across device classes it does not fit. The exam expects the same scoped judgment when scenarios mention switches, routers and servers in one stem

### Comparison

| Dimension | Agent based pattern | Agentless pattern |
| --- | --- | --- |
| Endpoint software | Installed program executes tasks locally | No permanent agent installed on the device |
| Connection basis | Controller speaks to the local agent service | SSH, NETCONF, RESTCONF or HTTPS API channels |
| Lifecycle burden | Install, upgrade and secure every endpoint copy | Maintain controller, credentials and reachability |
| Partition behavior | Cached intent can execute while controller is away | Execution waits for a reachable management path |

:::warning Common pitfalls
- Proposing a server style agent install on access switches that expose APIs instead of agent runtimes.
- Distributing agentless SSH keys without rotation and scope per device group.
- Expecting an agentless push to repair a device whose management path is the failed component.
- Ignoring agent version drift clusters during an estate rollout and blaming device configuration.
- Forcing one pattern across servers and network devices instead of scoping by device class.
:::

:::exam-lens Exam focus
- Classify a scenario by installed endpoint software versus standard management channels.
- Match Ansible SSH and API pushes to the agentless pattern for network devices.
- State credential, reachability and lifecycle tradeoffs for each pattern.
- Scope the comparison by device class before recommending a tool pattern.
:::

:::predict A rollout log shows SSH connection timeouts clustered on routers behind one unreachable management segment. Server targets using installed agents report normally. Which orchestration pattern explains each result, and what should be checked first?
The routers use agentless connections and depend on management path reachability, so check that segment and controller path first. The servers use agents, so their normal reports are evidence that their agent channel is functioning.
:::

## Summary

- Agent based tools install and maintain software on managed endpoints.
- Agentless tools connect through SSH, NETCONF, RESTCONF and HTTPS APIs.
- Network devices generally expose management channels rather than agent runtimes.
- Credential handling and reachability assumptions differ sharply by pattern.
- Outcome signatures reveal whether lifecycle or connection faults dominate a rollout.
