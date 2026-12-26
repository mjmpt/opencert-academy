---
id: nca-l-2.2
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-2.2]
lang: en
title: "Plan virtual network placement for AHV workloads"
summary: "Translate application connectivity requirements into a VM network choice and verify the resulting placement through Prism."
scenario: "A payroll application is being moved into an AHV cluster. The VM must reach an existing application network, while a test tier must remain isolated. The administrator needs to confirm network intent before changing each VM's virtual network attachment."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/ahv
    title: "Nutanix AHV"
    checked: 2026-12-18
    expect: ["virtual networking capabilities", "microsegmentation"]
  - url: https://www.nutanix.com/library/datasheets/nci
    title: "Nutanix Cloud Infrastructure (NCI)"
    checked: 2026-12-18
    expect: ["networking resources", "Prism: management UI"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A payroll application is moving to a Nutanix AHV cluster. The production VM must reach an existing application network and approved services. A test VM must use a separate network so that test traffic cannot reach production systems. The administrator needs to map each VM to the intended virtual network and verify the result before the application owner begins testing.
:::

## What you need to know

### A VM network attachment is a connectivity decision

AHV integrates virtual networking with the Nutanix platform. A VM's virtual network interface connects the guest to a selected virtual network. Choosing that network determines the network context in which the guest operates. It does not by itself prove that the application is reachable. The physical network, addressing, routing, security policy, and guest configuration must also support the intended path.

Start with the connectivity requirement. Identify source and destination systems, required protocols, address expectations, and isolation boundaries. Ask the application owner which services the VM must reach and which systems must remain unreachable. A ticket that says only "connect the VM to the app network" leaves important decisions unresolved.

### Understand network scope and ownership

Nutanix Prism provides management capabilities for infrastructure resources, including networking. AHV network configuration may involve a cluster level virtual network and the underlying physical network that carries its traffic. A team must know which group owns each part. The virtualization administrator may assign a VM interface, while the network team owns physical switch ports, VLAN transport, routing, and upstream security devices.

Before changing a VM interface, identify the target cluster and network object in Prism. Confirm the network's intended use, whether it is available to the host running the VM, and whether the VM should receive addressing from an existing service or from a defined network configuration. Do not invent an IP address or VLAN based on a network name.

### Separate network reachability from security policy

Reachability and permission are related but different. A VM can be attached to a network and still fail to reach an application because a route, firewall, address, or service is missing. A VM can also have network reachability that is broader than policy permits. Nutanix describes Flow capabilities for virtual networking and security, including microsegmentation. These capabilities help apply network controls, but the policy must reflect the application's approved communication needs.

Use the least connectivity needed by the workload. For the payroll example, production servers may need access to an identity service, a database, and a monitoring endpoint. The test tier may require access to test services only. Record the expected traffic before implementing network policy. If the task is simply to attach a VM to an existing network, do not change unrelated security policy during the same change window.

### Distinguish shared network and isolated network requirements

An existing shared virtual network may be appropriate when VMs need to use the organization's current network services and addressing model. A virtualized or isolated network may be appropriate when the application requires tenant separation, address independence, or controlled connections to other networks. Nutanix Flow Virtual Networking supports software-defined network virtualization capabilities. The choice depends on the environment's design and enabled features.

Do not assume that a virtual network name establishes isolation. Verify what the network represents, where it is available, how traffic is routed, and what security controls apply. If the design uses separate networks for production and test, verify that the separation exists in the network configuration and not just in a naming convention.

### Verify changes in layers

After selecting or changing a VM's virtual network, verify the VM interface in Prism and confirm that the guest sees the expected connectivity. Check addressing, gateway reachability, and access to required application endpoints. If the guest cannot connect, isolate the fault by layer: VM interface attachment, virtual network configuration, host uplinks, physical switching, IP configuration, route, security policy, and destination service.

Change one layer at a time when possible. If you change the virtual network, guest address, and security policy together, a successful result will not reveal which change fixed the issue. If the change fails, reverting several independent settings is also harder. Keep a record of the original interface and network values so the team can restore the known state.

| Requirement | Network decision | Validation evidence |
|---|---|---|
| VM must use an existing corporate segment | Attach its vNIC to the approved existing virtual network | Interface shows the intended network, guest has valid addressing, required service responds |
| Test tier must not communicate with production | Use the designed separate network and approved policy | Test paths work, production paths are blocked as required |
| Workload needs controlled multi-tenant connectivity | Review the supported Flow Virtual Networking design | Network scope, routes, and policy match the approved design |
| VM has an interface but cannot reach its service | Trace each layer in the network path | Identify whether attachment, addressing, routing, policy, or destination is failing |

## How it works in practice

The payroll production VM is attached to a virtual network, but the service owner cannot connect to its application endpoint. Treat the ticket as a path validation task.

1. Confirm the VM identifier, cluster, and intended production network from the approved change record.
2. In Prism, inspect the VM interface and verify that it is attached to the expected virtual network.
3. Check the guest's assigned address and route. Compare them with the approved application network plan.
4. Test connectivity first to the expected gateway or next hop, then to the required service endpoint.
5. Review the applicable network and security policy with its owner. Confirm that the required source and destination are permitted.
6. If the interface is attached to the wrong network, make the smallest approved correction and repeat the same tests.
7. Record the result and ask the application owner to verify the user-facing workflow.

Do not solve a reachability problem by moving the VM into a broad network without checking the security impact. If the correct network still cannot reach the service, continue tracing routing and policy rather than making an unrelated interface change.

:::predict The production VM is assigned to the approved application network and has the expected address, but the service owner’s test to the API fails while the gateway responds; what is the best next administrative check?
Compare the intended source, destination, and service path with routing, policy, and destination availability, using the existing approved network design. A working gateway proves only local reachability, not end-to-end application access.
:::

```oca-lab
{
  "id": "nca-22-prod-test-network-routing-branch",
  "title": "Separate production and test network decisions",
  "type": "branch",
  "start": "prod-assignment",
  "nodes": {
    "prod-assignment": {
      "prompt": "The production VM needs the approved application service. The test VM must remain isolated. The change sheet lists the production virtual network but omits the test VM assignment. What do you do before the test begins?",
      "choices": [
        {
          "label": "Confirm the test network and isolation requirement with its owner, then compare both VM assignments with the approved change sheet.",
          "verdict": "best",
          "outcome": "Both VM attachments can be checked against named production and test requirements before validation.",
          "explain": "The evidence identifies one approved production network and an explicit test isolation requirement, but no test attachment. Establish the missing intended target before applying a change.",
          "next": "verify-path"
        },
        {
          "label": "Attach the test VM to the production network because the production VM needs service access.",
          "verdict": "avoid",
          "outcome": "The test VM crosses the stated isolation boundary without an approved reason.",
          "explain": "The production connectivity requirement applies to the production VM. It does not authorize placing the test VM on that network."
        }
      ]
    },
    "verify-path": {
      "prompt": "After confirming the intended attachments, the production VM has its expected address and reaches its gateway, but the API check still fails. Which result closes the connectivity investigation responsibly?",
      "choices": [
        {
          "label": "Treat gateway success as proof that the API path works and close the ticket.",
          "verdict": "avoid",
          "outcome": "The required application service remains unverified.",
          "explain": "The recorded test proves reachability to the gateway only. The ticket requires the API service, so the destination path and service response still need review."
        },
        {
          "label": "Compare the approved route and policy for the API path, and ask the service owner to confirm destination health before recording the result.",
          "verdict": "best",
          "outcome": "The remaining checks target the failed segment and preserve the documented isolation boundary.",
          "explain": "Address and gateway evidence narrow the issue beyond basic guest attachment. Route, policy, and destination health are the relevant next boundaries."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a network label as a full network design.** Confirm the actual scope, addressing, routing, and policy.
- **Changing a VM's network without coordinating with the network owner.** The virtual interface and physical path must agree.
- **Confusing connectivity with authorization.** A working route does not mean every communication should be allowed.
- **Using a broad network to bypass a missing route or policy.** Diagnose the path and apply the approved change.
- **Changing several network layers at once.** Make a controlled change and preserve the original values for rollback.
:::

:::exam-lens Exam focus
- Interpret the application requirement before selecting a VM virtual network.
- Distinguish a network attachment from addressing, routing, and security policy.
- Recognize when shared network access and isolation require different designs.
- Verify a network change from the VM interface through the guest and application endpoint.
:::

## Summary

- A VM network attachment determines its connection to a virtual network.
- Successful access also depends on addressing, routing, physical connectivity, and policy.
- Use approved design details rather than guessing from a network name.
- Test each layer and preserve the previous values when changing connectivity.
- Validate the final application path with its owner.
