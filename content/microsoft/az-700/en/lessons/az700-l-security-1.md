---
id: az700-l-security-1
exam: az-700
exam_version: "Skills measured as of July 27, 2026"
objective_ids: [az700-security-1]
lang: en
title: "Apply and troubleshoot Azure network security controls"
summary: "Use NSGs and ASGs to filter workload traffic, diagnose decisions with IP flow verification, and select Bastion and VNet Manager security capabilities appropriately."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/network-security-groups-overview
    title: "Azure network security groups overview (Microsoft Learn)"
    checked: 2026-12-13
    expect:
      - "A network security group contains security rules"
      - "lower numbers have higher priority"
      - "Rules are processed in priority order"
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/application-security-groups
    title: "Application security groups (Microsoft Learn)"
    checked: 2026-12-13
    expect:
      - "network interfaces assigned to an application security group"
      - "group virtual machines and define network security policies based on those groups"
  - url: https://learn.microsoft.com/en-us/azure/network-watcher/diagnose-vm-network-traffic-filtering-problem
    title: "Diagnose a virtual machine network traffic filtering problem (Microsoft Learn)"
    checked: 2026-12-13
    expect:
      - "Using the IP flow verify results, you determine the security rule"
      - "effective security rules for a network interface to determine"
  - url: https://learn.microsoft.com/en-us/azure/bastion/bastion-overview
    title: "What is Azure Bastion? (Microsoft Learn)"
    checked: 2026-12-13
    expect:
      - "supports all VMs in the virtual network using private IP addresses"
      - "your virtual machines don't need a public IP address"
  - url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-manage
    title: "Manage Virtual Network Flow Logs (Microsoft Learn)"
    checked: 2026-12-13
    expect:
      - "Create a flow log for your virtual network, subnet, or network interface"
      - "This flow log is saved in an Azure storage account"
  - url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-overview
    title: "Virtual Network Flow Logs overview (Microsoft Learn)"
    checked: 2026-12-13
    expect:
      - "log information about IP traffic flowing through a virtual network"
      - "Virtual network flow logs are a feature of Azure Network Watcher"
  - url: https://learn.microsoft.com/en-us/azure/virtual-network-manager/concept-security-admins
    title: "Security admin rules in Azure Virtual Network Manager (Microsoft Learn)"
    checked: 2026-12-13
    expect:
      - "security admin rules have a higher priority than NSGs"
      - "are evaluated before NSG rules"
      - "traffic evaluation terminates after the security admin rule"
review:
  expert: {by: '', date: ''}
  second: {by: '', date: ''}
status: draft
---

:::brief Scenario
A software company has three application tiers across several Azure virtual networks. A new deployment places web and API virtual machines in different subnets, and the API health check fails after a network security group change. The security team also wants administrators to connect to Linux and Windows machines without leaving public management ports open. You need to locate the blocking rule, correct the traffic policy, and describe which controls apply locally and centrally.
:::

## What you need to know

### Network security groups filter flows

A network security group (NSG) contains inbound and outbound security rules. A rule matches traffic properties such as source, destination, protocol, port range, direction, and access action. Priority determines evaluation order. A lower numerical priority is evaluated before a higher numerical priority. Once a matching rule determines the action, later rules do not override it. Therefore, a narrow allow rule placed after a broader deny rule may never be reached.

Azure supplies default rules in an NSG. Custom rules can take precedence over those defaults when their priorities are evaluated first. Review the effective rule set rather than considering only the custom entries in the resource. NSGs can be associated with a subnet and with a network interface. When both levels apply, traffic must pass the relevant controls at both points. An allow at one level does not cancel a deny at another level.

Stateful behavior matters when reading a flow. If an inbound connection is permitted, response traffic for that connection is handled as part of the established flow. Do not infer that every reverse direction requires a matching broad inbound rule. For new connections initiated in the reverse direction, evaluate the rules for that direction separately.

### Application security groups make rules follow roles

An application security group (ASG) lets you refer to virtual machine network interfaces by application role in NSG rules. Instead of repeating changing private IP addresses in several rules, place interfaces in groups such as `asg-web` and `asg-api`, then use those groups as sources or destinations in supported rules. A rule can express that web workloads may reach API workloads on the application port, while other inbound traffic remains denied.

ASGs are not firewalls on their own. They are grouping references used by NSG rules. They simplify policies for changing or scaled-out workloads, but the network interfaces and rules still need correct configuration. Confirm that the interfaces are associated with the intended ASGs and that the rule uses the correct direction and destination port.

For deployment, create the NSG, add the approved inbound or outbound rules, then associate the NSG with the intended subnet or network interface. Add network interfaces to an ASG only when they belong to the same virtual network as the group's existing interfaces. Then reference the group in an NSG rule. Check both the rule association and the interface membership. A correctly written rule has no effect on a VM that is outside its scope or not in the referenced ASG.

### Diagnose before changing rules

IP flow verify in Network Watcher evaluates a specific five-tuple style flow against the effective network security configuration for a virtual machine. You supply direction, protocol, local and remote addresses, and ports. The result indicates whether the tested traffic is allowed or denied and identifies the rule responsible. It is a point-in-time diagnostic for the supplied VM and flow. It does not prove application health, successful name resolution, or that a listening process exists.

Effective security rules show the rules applied to a network interface after Azure combines relevant NSG associations and defaults. Use this when you need to inspect the full rule set. Network Watcher connection troubleshooting can help with broader reachability diagnosis. For ongoing traffic records, use Virtual Network flow logs. You can target a virtual network, subnet, or network interface, and choose a Storage account for the records. The Microsoft.Insights resource provider must be registered for logging. A flow record provides network traffic facts and evaluation information that help locate unexpected or denied flows. Interpret the time, source and destination addresses, ports, protocol, direction, and decision context together. Use the record to investigate trends or confirm observed traffic, not as a substitute for testing the current NSG decision with IP flow verify.

The portal workflow is Network Watcher, Logs, Flow logs, Create. Select Virtual network as the log type, choose the target, select the Storage account, configure retention where available, review, and create. NSG flow logs are scheduled for retirement on September 30, 2027. Microsoft documents migration to Virtual Network flow logs, so new designs should use the current VNet flow logging capability when it meets the monitoring requirement.

### Bastion changes the administrative access path

Azure Bastion provides browser or native-client access to virtual machines over their private IP addresses. The administrator connects to the Bastion service, which reaches the target VM within the virtual network. This avoids assigning a public IP to each VM and avoids exposing SSH or RDP directly to the Internet. The VM's NSG and routing still need to permit the intended Bastion-to-VM management flow. Bastion does not eliminate the need for least-privilege identity, appropriate authorization, or secure workload configuration.

Keep the roles clear: Bastion is an administrative connectivity service, not a general application load balancer and not an NSG replacement. It provides a controlled access path for administrators. Use NSGs to govern network flows and use identity controls to decide who may initiate a Bastion session.

### VNet Manager security admin rules provide central policy

Azure Virtual Network Manager can apply security admin rules across selected network groups. These rules are evaluated before NSG rules and support Allow, Always Allow, and Deny actions. A Deny stops the flow before NSG evaluation. Always Allow permits the flow and stops further NSG evaluation. Allow passes the traffic to NSG evaluation, where an NSG can still deny it. Their role is central enforcement across managed network scopes. NSGs remain useful for workload-specific filtering. If a central rule denies a flow, a local NSG allow cannot make that flow succeed.

| Need | Primary control | What it evaluates or provides | Diagnostic clue |
| --- | --- | --- | --- |
| Permit a port between workload tiers | NSG, optionally with ASGs | Flow properties and application-role groups | IP flow verify identifies a matching rule |
| Avoid maintaining VM IP lists in tier rules | ASGs referenced by NSG rules | Membership of network interfaces in application groups | Inspect ASG membership and effective rules |
| Central deny across managed virtual networks | VNet Manager security admin rule | Central policy before NSG evaluation | Review admin rule scope and action |
| Secure administrator access to a VM | Azure Bastion plus VM network controls | Session path to the VM private address | Check Bastion configuration and VM-side rules |
| Inspect applied rules on a VM interface | Effective security rules | Combined rules from applicable NSGs | Compare effective list with expected associations |

## How it works in practice

Suppose `vm-web-01` at `10.20.1.4` must call `vm-api-01` at `10.20.2.5` on TCP 8443. The NSG policy should allow this specific flow and deny unrelated inbound traffic. Before editing, identify whether the NSG is on the API subnet, the API NIC, or both. Inspect effective rules for the API NIC and record any VNet Manager security admin rules that cover its network group.

In the portal, open Network Watcher, choose IP flow verify, select the API virtual machine and its network interface, then enter inbound direction, TCP, local IP `10.20.2.5`, local port `8443`, remote IP `10.20.1.4`, and the client source port used for the test. The result names the rule that allowed or denied the flow. If it reports a deny rule, compare that rule's priority and scope with the approved web-to-API requirement. Do not add a broad allow from `VirtualNetwork` or `Internet` just to make the probe green.

An NSG rule can use ASGs to represent the tier relationship. For example, an inbound rule on the API side can set the source to `asg-web` and the destination to `asg-api`, with TCP and destination port 8443. The interfaces must be members of those groups. If the rule uses explicit addresses instead, document how address changes will be maintained. Keep a separate deny posture for all other sources according to the organization's policy.

After the approved rule change, rerun IP flow verify for the same tuple. Then test the real application path. Confirm that DNS resolves the API name to the intended address, that the API process listens on 8443, and that host firewalls and application authorization permit the request. IP flow verify only answers the Azure network security evaluation for its input. It does not establish that the service is healthy.

For a management session, deploy or use Azure Bastion in the target virtual network design. A user selects the VM and connects through Bastion using the VM's private address. Remove unnecessary public IPs and direct Internet management rules only after confirming the Bastion path and operational access requirements. If VNet Manager applies an always-deny rule to the management flow, inspect that central policy before adjusting the VM's NSG. A local NSG change cannot override a central deny that is evaluated first.

### A disciplined troubleshooting order

1. Confirm the source and destination addresses, protocol, ports, and direction from the failing application flow.
2. Run IP flow verify against the target VM and record the named rule and action.
3. Inspect effective security rules and both subnet and NIC NSG associations.
4. Check whether a VNet Manager security admin rule applies before the NSG rules.
5. Change only the rule that conflicts with the approved communication requirement.
6. Re-test the exact flow and then validate DNS, routing, host firewall, listener, and application authorization.

This order keeps the diagnosis tied to the actual connection. It also avoids adding rules for unrelated traffic or confusing a network allow decision with a healthy application.

:::predict IP flow verify reports that the API flow is allowed by its NSG, but the packet still does not reach the service. The VNet belongs to a network group with centrally managed security rules. What should the engineer inspect before editing the NSG?
Review the applicable VNet Manager security admin rule scope and action, then compare effective security rules on the API interface with the intended flow. A central deny is evaluated before NSG rules, so a local allow cannot override it. If the security evaluation permits the flow, continue to route, host firewall, listener, and application checks. Preserve the exact tuple and result rather than adding a broad NSG rule.
:::

:::warning Common pitfalls
- **Reading priority backward.** Lower numerical NSG priorities are evaluated first. Check the effective rule ordering before inserting a new rule.
- **Looking at only one NSG.** Subnet and NIC associations can both affect a flow. Review effective rules on the target interface.
- **Using ASGs as if they were standalone firewalls.** ASGs only provide application group references for rules. Create or update NSG rules that use them.
- **Assuming IP flow verify tests the application.** It checks the Azure security decision for the supplied flow. Verify DNS, routing, host firewall, and service health separately.
- **Opening SSH or RDP to the Internet for convenience.** Prefer Bastion or an approved private management path, and retain only required flows.
- **Trying to override central policy with an NSG allow.** VNet Manager security admin rules are evaluated before NSGs. Review their scope and action.
- **Designing new telemetry around retiring NSG flow logs.** Check the announced September 30, 2027 retirement and evaluate VNet flow logs for new designs.
:::

:::exam-lens Exam focus
- Determine which NSG rule matches a flow by direction, addresses, protocol, port, and priority.
- Use ASGs to express workload relationships without hard-coding every VM address.
- Interpret IP flow verify and effective security rules without treating them as application health tests.
- Select Bastion to provide administrative access without direct public VM management exposure.
- Recognize that VNet Manager security admin rules are evaluated before NSG rules.
- Account for the NSG flow log retirement when selecting monitoring capabilities.
:::

## Summary

- NSGs filter inbound and outbound network flows using prioritized rules.
- ASGs let NSG rules refer to network interfaces by application role.
- IP flow verify identifies the matching allow or deny rule for a tested flow.
- Effective rules reveal the applied NSG policy at a network interface.
- Bastion provides administrative connectivity to VM private addresses.
- VNet Manager security admin rules apply centrally before NSGs.
- NSG flow logs have a documented retirement date of September 30, 2027.
