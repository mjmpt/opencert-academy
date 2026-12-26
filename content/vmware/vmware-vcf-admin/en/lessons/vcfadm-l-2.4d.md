---
id: vcfadm-l-2.4d
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.4]
title: "Configure VPC network and security services"
summary: "Match DHCP, NAT, firewalls, and load balancing to the VPC connectivity mode."
scenario: "A release team needs automatic addressing, outbound access to package repositories, inbound access to one published service, and separation between application tiers. The VPC can use centralized external connectivity, but the service mode is not selected. The administrator must map each requirement to a supported function and verify the service path."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/02/vmware-virtual-private-cloud/
    title: "VMware Virtual Private Cloud in VMware Cloud Foundation 9.0: A New Era of Private Cloud Networking"
    checked: 2026-12-18
    expect: ["dhcp and dhcp relay", "source nat (snat)", "gateway firewall", "vdefend distributed firewall"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/25/vpc-centralized-network-connectivity-with-guided-edge-deployment/
    title: "VCF 9.0 Networking: VPC Centralized Network Connectivity with Guided Edge Deployment"
    checked: 2026-12-18
    expect: ["centralized active/standby", "vcf automation all apps and vcenter supervisor require centralized active/standby", "nsx lb l4-vip for supervisor/vks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A release team needs automatic addressing, outbound access to package repositories, inbound access to one published service, and separation between application tiers. The VPC can use centralized external connectivity, but the service mode is not selected. The administrator must map each requirement to a supported function and verify the service path.

VCF VPC networking combines subnet connectivity with network and security services. The services are not interchangeable. DHCP provides addresses, NAT translates addresses, a Gateway Firewall filters gateway traffic, and a Distributed Firewall applies workload-level segmentation. Load balancing publishes and distributes application traffic. The chosen Transit Gateway mode affects which services can be used.
:::

## What you need to know

### DHCP and relay

VPCs provide DHCP server capability for workload address assignment. This is suitable when the platform should assign IP configuration from the subnet design. A DHCP relay is an option when the organization must use an existing external DHCP service. Before changing the workload network, establish which server owns the lease and options. Two DHCP servers serving the same broadcast scope can create inconsistent addresses and gateway settings.

Test a new workload by checking the assigned address, subnet mask, default gateway, and resolver settings against the approved plan. If the VM receives no lease, verify that it is attached to the intended subnet and that the subnet has the expected DHCP behavior. If a VM gets a lease but cannot reach another subnet, investigate routing and firewall policy rather than repeatedly changing DHCP settings.

### NAT and external addresses

Source NAT (SNAT) translates outbound source addresses for private workloads. VPC default outbound NAT may provide outbound access without assigning each workload a public address. One-to-one NAT or an external IP assigned to a service provides a controlled inbound mapping. These functions are distinct from public subnet access, where workload addresses are advertised to the external network without NAT.

Write down the original and translated address for each required flow. For outbound access, check whether the remote service sees the expected translated source. For inbound publication, verify the external IP allocation, NAT mapping, route advertisement, and security rules. NAT does not by itself authorize a connection. A firewall policy may still block it.

### Gateway Firewall and Distributed Firewall

The Gateway Firewall runs on gateways and provides perimeter filtering for north-south traffic entering or leaving a VPC. It fits policy at the network boundary, such as allowing an application subnet to reach approved external repositories. The VPC source describes the core Gateway Firewall as stateless. Build rules with the expected traffic direction and account for how return traffic is handled.

The vDefend Distributed Firewall (DFW) applies micro-segmentation at a workload's virtual network interface. It can control east-west traffic between application tiers and policies can follow a VM as its network attachment changes. Use it when the application requires a rule such as web tier to application tier on a specific port, while blocking direct access from the web tier to the database tier.

These controls have different positions in the path. A gateway rule can permit a subnet to reach an external address while a DFW rule blocks one workload from another. Troubleshoot from the packet path and inspect both controls. Do not duplicate broad allow rules at both layers because this makes the effective policy harder to review.

### Load balancing and connectivity mode

Load balancing directs client requests among application endpoints. The VCF VPC article describes Avi Load Balancer as an advanced add-on. The centralized connectivity article lists an NSX Layer 4 virtual IP for Supervisor and VKS among the centralized service options. Confirm the product integration and version requirements for the actual workload before planning a load-balancer service.

Centralized Active/Standby and Centralized Active/Active do not have identical service matrices. The published service table distinguishes NAT, DHCP, firewall, and load-balancer options by mode. The same article explicitly says VCF Automation All Apps and vCenter Supervisor require Centralized Active/Standby. Do not infer that a service supported in one mode is supported in the other. Check the service row and the deployment requirement before selecting the mode.

| Requirement | Service to assess | Validation evidence |
|---|---|---|
| Automatic workload addresses | DHCP or DHCP relay | Lease, gateway, and resolver match the plan |
| Outbound from private subnet | SNAT or default outbound NAT | Remote endpoint sees expected translated source |
| Inbound access to one private service | External IP and 1:1 NAT, plus firewall rules | Route, translation, and allowed port are confirmed |
| Perimeter filtering | Gateway Firewall | North-south rule matches source, destination, and direction |
| Application-tier isolation | vDefend DFW | Workload-level east-west allow and deny tests pass |
| Distribute client traffic | Supported load-balancer integration | Virtual IP, pool health, and backend response verified |

## How it works in practice

The release VPC uses a private subnet for web and application VMs. The web tier needs package repository access, users need HTTPS access to the release service, and the database must accept connections only from the application tier.

1. Select the subnet access mode and allocate the VPC addresses. Confirm whether the release service receives a public subnet address or a private address with an external mapping.
2. Configure DHCP or relay according to the existing address ownership model. Deploy a test VM and compare its lease options to the subnet plan.
3. Configure outbound SNAT for package repository traffic. Record the expected translated address and verify it at the remote endpoint or firewall log.
4. For inbound HTTPS, reserve an external IP, configure the required mapping or supported load balancer, and add narrow firewall rules for the service port.
5. Apply DFW rules that permit the web tier to the application tier and the application tier to the database port. Add explicit deny validation for web-to-database direct access.
6. Confirm the chosen centralized service mode supports every required function. If vCenter Supervisor is in scope, use Centralized Active/Standby as required by the service guidance.
7. Test a successful flow and a prohibited flow from representative VMs. Save address, route, NAT, and rule evidence in the change record.

If the package repository request fails, check in order: guest route, VPC gateway, Transit Gateway attachment, external route, NAT mapping, and firewall policy. This sequence distinguishes a missing route from a translation or policy problem. For inbound access, also verify that the return path is symmetric enough for the selected stateful services and that the external address is allocated from the intended block.

:::predict A VPC needs DHCP, outbound package access, an inbound application endpoint, and tier separation. Which evidence shows these are separate service requirements rather than one firewall change?
The request names address assignment, outbound translation, inbound publication, and east-west segmentation. Map them respectively to DHCP, the applicable NAT function, load balancing or published connectivity, and workload firewall policy. Confirm which functions the selected centralized mode supports before implementing; a Gateway Firewall rule does not assign addresses or publish an application.
:::

:::warning Common pitfalls
- Treating NAT as a firewall allow rule. Translation and authorization are separate decisions.
- Configuring both platform DHCP and relay assumptions without checking which server owns the lease.
- Using a Gateway Firewall for every east-west segmentation requirement instead of a workload-level DFW policy.
- Publishing a private service without confirming external IP allocation and route advertisement.
- Assuming an NSX or Avi load-balancer feature is available in every connectivity mode.
- Selecting active/active for a Supervisor deployment despite the documented Centralized Active/Standby requirement.
- Testing only successful connections and failing to verify prohibited flows.
:::

:::exam-lens Exam focus
- Distinguish DHCP, relay, SNAT, 1:1 NAT, Gateway Firewall, DFW, and load balancing.
- Match Gateway Firewall to gateway traffic and DFW to workload-level segmentation.
- Check the service matrix before choosing centralized service mode.
- Validate address assignment, translations, routes, and both allowed and denied flows.
:::

## Summary

- Each VPC service has a distinct role in addressing, translation, filtering, or traffic distribution.
- NAT does not replace firewall policy.
- Gateway Firewall protects north-south traffic. DFW provides workload-level micro-segmentation.
- Service support depends on centralized connectivity mode.
- vCenter Supervisor requires Centralized Active/Standby per the cited VCF networking guidance.
