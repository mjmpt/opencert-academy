---
id: oci-l-2.1b
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-2.1]
lang: en
title: "Private IPs, Ephemeral and Reserved Public IPs, and VNICs"
summary: "Manage primary and secondary private IPs, choose between ephemeral and reserved public IP addresses, attach secondary VNICs, and configure source/destination checks."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/managingIPaddresses.htm
    title: "Private IP Addresses (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Private IP Addresses"]
  - url: https://docs.oracle.com/en-us/iaas/Content/Network/Tasks/managingpublicIPs.htm
    title: "Public IP Addresses (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Public IP Addresses"]
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/managingVNICs.htm
    title: "Virtual Network Interface Cards (VNICs) (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Virtual Network Interface Cards (VNICs)"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Payments API Failover and Appliance Routing
A fintech operations team runs two active-passive billing instances in a public subnet and an inline virtual firewall appliance in a hub VCN. Partners whitelist a single static public IP for the billing API, so rebuilding the primary instance must never change that IP address. Meanwhile, the virtual firewall drops forwarded packets between spoke VCNs because OCI discards traffic whose IP addresses do not match the firewall VNIC. Solving both tickets requires mastering OCI private IPs, public IP lifetimes, secondary VNICs, and the source/destination check flag.
:::

## Primary and secondary private IP addresses

Every **Virtual Network Interface Card (VNIC)** attached to an OCI Compute instance receives one **primary private IPv4 address** from its subnet at creation time. That primary private IP remains bound to the VNIC for the entire lifetime of the VNIC and cannot be removed or moved to another VNIC.

You can also assign up to 31 **secondary private IP addresses** (32 private IPs total per VNIC, subject to shape limits) from the same subnet CIDR. Unlike primary private IPs, a secondary private IP is independent of a single VNIC's lifecycle and can be **unassigned and reassigned** to another VNIC inside the same subnet.

This reassignment capability powers high-availability patterns such as virtual IP (VIP) failover:

- **Active-passive database or API nodes**: configure the application VIP as a secondary private IP on Node A.
- **Health monitor trigger**: if Node A fails, a cluster script or OCI CLI call reassigns the secondary private IP to Node B's VNIC in the same subnet without changing DNS or client configurations.
- **OS-level binding**: after adding a secondary private IP in OCI, you must also configure the operating system inside the guest VM to recognize the secondary IP on its network interface.

## Ephemeral vs reserved public IP addresses

A public IP address is an IPv4 address reachable from the internet and mapped via 1:1 NAT to a private IP address inside a public subnet. OCI never assigns a public IP directly inside the guest operating system; the VCN networking fabric performs the translation between the public IP and the VNIC's private IP. OCI provides two public IP types with distinct lifecycles.

| Attribute | Ephemeral public IP | Reserved public IP |
|---|---|---|
| Lifetime | Tied to the instance/VNIC lifetime; deleted when unassigned or instance terminates | Persistent across instance termination; stays in your tenancy until you delete it |
| Eligible private IP | Primary private IP only | Primary or secondary private IP |
| Reassignment | Cannot be moved to another VNIC or private IP | Can be moved between private IPs, VNICs, or instances in the same region |
| Typical use cases | Short-lived bastion hosts, temporary dev instances, non-whitelisted outbound clients | Partner-whitelisted APIs, active-passive VIP failover, NAT Gateways, Load Balancers |
| Creation pool | Oracle-owned public IP pool | Oracle pool or Bring Your Own IP (BYOIP) pool |

Notice the crucial rule linking private and public IPs: **an ephemeral public IP can only be assigned to a primary private IP**, whereas **a reserved public IP can be assigned to either a primary or a secondary private IP**. When partners whitelist a static endpoint for your billing API, create a **reserved public IP** and associate it with a secondary private IP (or primary private IP) so you can migrate it cleanly during instance upgrades or failover without changing the external IP address.

:::warning Terminating an instance with an ephemeral public IP loses the address
If an instance uses an ephemeral public IP and you terminate the instance or unassign the IP, OCI immediately releases the address back to the public pool and you cannot recover that exact IP. Convert critical endpoints to reserved public IPs before external clients depend on them.
:::

## Primary and secondary VNICs

A Compute instance always launches with one **primary VNIC** attached to a subnet in the instance's Availability Domain. The primary VNIC cannot be detached. Depending on the Compute shape (with shape-dependent maximum VNIC and bandwidth limits), you can attach **secondary VNICs** to a running or stopped instance.

Key architectural constraints for secondary VNICs include:

- **Same Availability Domain**: every secondary VNIC attached to an instance must be in the same Availability Domain as the instance (though the subnet itself is usually regional, any VCN/subnet used must be reachable in that AD).
- **Different subnets or VCNs**: a secondary VNIC can reside in a different subnet of the same VCN or even in a **different VCN** within the same region, allowing a management plane interface in one VCN and a data plane interface in another.
- **Independent security and routing**: each VNIC has its own private IPs, optional public IP (if in a public subnet), and its own Network Security Group (NSG) memberships.
- **Guest OS configuration**: attaching a secondary VNIC creates a new virtual NIC inside the instance, so you must configure the guest OS routing policy (for example, secondary network interface scripts or source-based policy routing) to avoid asymmetric routing across two interfaces on the same host.

:::predict An admin attaches a secondary VNIC from `vcn-mgmt` (`10.30.1.0/24`) to an instance whose primary VNIC is in `vcn-app` (`10.20.1.0/24`). Can the admin move the primary VNIC to `vcn-mgmt` instead?
No. The primary VNIC is permanently bound to the instance and its original subnet for the lifetime of the instance. Only secondary VNICs can be detached or attached to different subnets or VCNs after launch.
:::

## Source/destination check on VNICs

By default, every OCI VNIC has **source/destination check enabled** (`skipSourceDestCheck: false`). When enabled, OCI validates that the source IP of every outbound packet leaving the VNIC and the destination IP of every inbound packet arriving at the VNIC match one of the private IPs assigned to that VNIC.

This default protects against IP spoofing, but it breaks instances acting as network appliances:

- **Virtual firewalls and IDS/IPS appliances** inspecting or forwarding traffic between subnets or VCNs.
- **Custom NAT instances or software routers** forwarding packets whose source or destination IP belongs to remote subnets rather than the appliance VNIC itself.

To allow an instance to forward packets for other IP addresses, set **Skip Source/Destination Check** to `true` on the relevant VNICs. Without this setting, the firewall receives or forwards packets whose headers reference external subnets, and the OCI hypervisor drops them silently.

## Managing IPs and VNICs with OCI CLI

Use the `oci network` and `oci compute` commands to create reserved public IPs, reassign secondary private IPs during failover, and disable source/destination checks on virtual appliances.

```bash
# Create a persistent reserved public IP in the compartment
oci network public-ip create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --lifetime RESERVED \
  --display-name billing-api-reserved-ip

# Add a reassignable secondary private IP to an existing VNIC
oci network private-ip create \
  --vnic-id ocid1.vnic.oc1.iad.examplevnicA \
  --display-name billing-vip \
  --ip-address 10.20.4.25

# Reassign that secondary private IP to standby VNIC B during failover
oci network private-ip update \
  --private-ip-id ocid1.privateip.oc1.iad.exampleprivip \
  --vnic-id ocid1.vnic.oc1.iad.examplevnicB

# Associate the reserved public IP with the VIP private IP
oci network public-ip update \
  --public-ip-id ocid1.publicip.oc1.iad.examplepubip \
  --private-ip-id ocid1.privateip.oc1.iad.exampleprivip

# Disable source/destination check on a firewall appliance VNIC
oci network vnic update \
  --vnic-id ocid1.vnic.oc1.iad.examplefwvnic \
  --skip-source-dest-check true
```

When you reassign a secondary private IP that already carries a reserved public IP from VNIC A to VNIC B in the same subnet, the reserved public IP moves automatically with that secondary private IP. Verify the attachment state afterward with `oci network vnic get --vnic-id <ocid>`.

:::exam-lens What 1Z0-1072-26 tests on IPs and VNICs
Distinguish **ephemeral** (primary private IP only, lost on termination) from **reserved** public IPs (persistent, movable across VNICs, assignable to secondary private IPs). Know that **secondary private IPs** enable fast VIP failover within the same subnet, **secondary VNICs** allow multi-homing across subnets or VCNs in the same AD, and **`skipSourceDestCheck: true`** is mandatory whenever an instance routes or forwards traffic on behalf of other hosts.
:::
