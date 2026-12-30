---
id: oci-l-2.1d
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-2.1]
lang: en
title: "Security Lists, Network Security Groups, and Stateful Rules"
summary: "Contrast subnet-level Security Lists with VNIC-level Network Security Groups, manage stateful versus stateless security rules, and trace union evaluation order."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Network/Concepts/securitylists.htm
    title: "Security Lists (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Security Lists"]
  - url: https://docs.oracle.com/iaas/Content/Network/Concepts/networksecuritygroups.htm
    title: "Network Security Groups (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Network Security Groups"]
  - url: https://docs.oracle.com/en-us/iaas/Content/Network/Concepts/securityrules.htm
    title: "Security Rules (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Security Rules"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Over-Permissive Subnet Rules During Microsegmentation Audit
A security audit flagged an e-commerce VCN because every instance in a shared regional application subnet inherits a legacy Security List rule allowing SSH from `0.0.0.0/0`. Meanwhile, the operations team needs database nodes to accept TCP port 1521 connections strictly from the application servers, without opening that port to web proxies that share the same private subnet. Removing the overly broad Security List entry and enforcing VNIC-level Network Security Groups restores least-privilege isolation.
:::

## Security Lists vs Network Security Groups (NSGs)

OCI provides two virtual firewall mechanisms to filter packet ingress and egress inside a VCN: **Security Lists** and **Network Security Groups (NSGs)**. Both enforce **allow-only** rules (there are no explicit deny rules; any packet not matched by an active allow rule is dropped by implicit deny). However, they differ in where they attach and how they identify peers.

| Feature | Security List | Network Security Group (NSG) |
|---|---|---|
| Attachment level | Subnet level (applies to all VNICs in the subnet) | VNIC level (applies only to VNICs assigned to the NSG) |
| Source / destination target | CIDR block or Service CIDR label only | CIDR block, Service CIDR label, or **another NSG** |
| Microsegmentation inside one subnet | Cannot differentiate between VNICs in the same subnet | Isolates roles within the same subnet cleanly |
| Oracle recommendation | Legacy or shared subnet baseline only | Preferred mechanism for new architectures |
| Evaluation with other controls | Union of all Security Lists on the subnet and all NSGs on the VNIC | Union of all NSGs on the VNIC and all Security Lists on the subnet |

Because an NSG can specify **another NSG** as its source or destination, your database NSG can allow TCP 1521 from `app-tier-nsg` regardless of which subnet or IP addresses the application instances occupy. When auto scaling adds new application instances into `app-tier-nsg`, database access works automatically without editing CIDR lists.

## How OCI evaluates Security Lists and NSGs

Every VNIC can belong to up to five NSGs, and its subnet can associate with up to five Security Lists. When a packet enters or leaves a VNIC, OCI evaluates the **union** of all rules in:

1. All Security Lists attached to the VNIC's subnet.
2. All Network Security Groups assigned directly to that VNIC.

If **any single rule** across those Security Lists or NSGs permits the packet, OCI allows it. Because OCI rules are allow-only and combined by union, you **cannot** use an NSG to block traffic that an overly broad Security List already allows on the subnet. To enforce least privilege, strip broad rules from the subnet's Security List (or attach an empty Security List) and place role-specific allow rules inside NSGs.

## Stateful vs stateless security rules

Each ingress or egress rule in a Security List or NSG is marked either **stateful** (the default) or **stateless**. Understanding connection tracking prevents subtle timeouts on high-throughput services and load balancers.

- **Stateful rules**: OCI tracks active connections in a state table. When an inbound request matches a stateful ingress rule (for example, TCP 443 to a web server), return traffic for that connection is automatically allowed outbound even without a matching egress rule. Likewise, return traffic for an outbound stateful flow is automatically allowed inbound.
- **Stateless rules**: OCI performs zero connection tracking (`isStateless: true`). You must explicitly define **both** the inbound request rule and the outbound response rule (and vice versa), including the client's ephemeral source port range (`1024-65535`).

Administrators use stateless rules when high connection counts (such as millions of short-lived UDP or high-volume web sessions) would approach stateful connection-tracking limits, or when asymmetric routing requires packets to enter one path and leave another.

:::warning Never mix stateful and stateless rules for the same traffic flow
If an ingress rule is stateless and the matching egress return rule is stateful (or vice versa), OCI cannot match connection state consistently and drops return packets. Keep both directions of any given flow either all stateful or all stateless.
:::

## Stateless rule design and ephemeral port ranges

When an engineer switches a rule to stateless (`isStateless: true`), OCI stops tracking TCP state or UDP sessions for that rule. Consider a high-throughput stateless web server listening on TCP port 443 serving external clients from `0.0.0.0/0`:

1. **Ingress rule**: allow protocol `6` (TCP), source `0.0.0.0/0`, source port `All`, destination port `443`, `isStateless: true`.
2. **Egress rule**: allow protocol `6` (TCP), destination `0.0.0.0/0`, source port `443`, destination port **`1024-65535`** (the client ephemeral port range), `isStateless: true`.

If you forget the stateless egress rule or restrict destination port to `443` on egress, the web server receives the client SYN packet, attempts to reply to the client's random ephemeral source port, and OCI drops every SYN-ACK silently at the VNIC boundary. Similarly, for outbound calls from an instance using stateless rules, you need a stateless egress rule to the target service port and a stateless ingress rule permitting source port `<target-port>` back to local ephemeral ports `1024-65535`.

## Default Security List rules to review

When OCI creates a VCN with default resources, the Default Security List includes four starter stateful rules:

- **Ingress**: TCP port 22 (SSH) from `0.0.0.0/0` (open to the world if used on a public subnet).
- **Ingress**: ICMP Type 3, Code 4 (Fragmentation Needed) from `0.0.0.0/0` (required for Path MTU Discovery).
- **Ingress**: ICMP Type 3 (all codes) from the VCN CIDR block.
- **Egress**: All protocols (`all`) to `0.0.0.0/0`.

On production subnets, remove or restrict the `0.0.0.0/0` TCP 22 rule immediately so only your bastion subnet or corporate VPN CIDR can initiate SSH. Keep ICMP Type 3 Code 4 allowed so Path MTU Discovery functions cleanly across VPNs and peering links.

:::predict A subnet's Security List allows stateful TCP port 22 from `0.0.0.0/0`. An admin attaches an NSG to a database VNIC that only allows TCP port 1521 from `app-nsg`. Can an internet host still reach TCP port 22 on that database VNIC if it has a public IP?
Yes. OCI evaluates the union of the subnet's Security Lists and the VNIC's NSGs. Because the Security List already allows TCP 22 from `0.0.0.0/0`, the NSG cannot override or deny that rule. You must remove the broad TCP 22 rule from the Security List.
:::

## Interactive lab: OCI Security List and NSG union evaluation

In this allow-only policy simulator, inspect how OCI combines subnet Security Lists and VNIC NSGs. Disable the legacy broad Security List rule (`SL-LEGACY-SSH-ALL`) and enable the scoped NSG rule (`NSG-APP-TO-DB-1521`) so only approved paths pass and unauthorized traffic hits OCI's implicit deny.

```oca-lab
{
  "id": "oci-l-2-1d-nsg-security-rules",
  "type": "policy",
  "evaluation": "first-match",
  "title": "OCI Security List and NSG Allow-Only Evaluation",
  "prompt": "OCI security rules are allow-only with implicit deny. Disable the legacy broad Security List rule and enable the NSG rule for app-to-DB port 1521 so all four checks match least privilege.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "rules": [
    {
      "id": "SL-LEGACY-SSH-ALL",
      "effect": "ALLOW",
      "subject": "*",
      "action": "TCP-22",
      "resource": "*",
      "enabled": true
    },
    {
      "id": "NSG-BASTION-SSH",
      "effect": "ALLOW",
      "subject": "Bastion-NSG",
      "action": "TCP-22",
      "resource": "App-VNIC",
      "enabled": true
    },
    {
      "id": "NSG-APP-TO-DB-1521",
      "effect": "ALLOW",
      "subject": "App-NSG",
      "action": "TCP-1521",
      "resource": "DB-VNIC",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Bastion host initiates SSH (TCP 22) to App-VNIC",
      "subject": "Bastion-NSG",
      "action": "TCP-22",
      "resource": "App-VNIC",
      "expect": "ALLOW",
      "explain": "NSG-BASTION-SSH permits SSH specifically from Bastion-NSG to App-VNIC."
    },
    {
      "label": "App server connects on TCP 1521 to DB-VNIC",
      "subject": "App-NSG",
      "action": "TCP-1521",
      "resource": "DB-VNIC",
      "expect": "ALLOW",
      "explain": "Enable NSG-APP-TO-DB-1521 so App-NSG can reach the database listener on port 1521."
    },
    {
      "label": "Untrusted internet host attempts SSH (TCP 22) to DB-VNIC",
      "subject": "Internet-0.0.0.0/0",
      "action": "TCP-22",
      "resource": "DB-VNIC",
      "expect": "DENY",
      "explain": "Disable SL-LEGACY-SSH-ALL. Because OCI rules are allow-only and combined by union, leaving the Security List rule active exposes every VNIC in the subnet."
    },
    {
      "label": "Web proxy in the same subnet probes TCP 1521 on DB-VNIC",
      "subject": "Web-NSG",
      "action": "TCP-1521",
      "resource": "DB-VNIC",
      "expect": "DENY",
      "explain": "No NSG or Security List rule grants Web-NSG access to TCP 1521, so implicit deny drops the packet."
    }
  ]
}
```

## Creating NSGs and stateless rules via OCI CLI

Use `oci network nsg` commands to build NSG-to-NSG microsegmentation and verify security list attachments on existing subnets.

```bash
# Create an NSG for the database tier
oci network nsg create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name db-tier-nsg

# Add a stateful ingress rule allowing TCP 1521 from the application NSG OCID
oci network nsg rules add \
  --nsg-id ocid1.networksecuritygroup.oc1.iad.exampledbnsg \
  --security-rules '[
    {
      "direction": "INGRESS",
      "protocol": "6",
      "source": "ocid1.networksecuritygroup.oc1.iad.exampleappnsg",
      "sourceType": "NETWORK_SECURITY_GROUP",
      "isStateless": false,
      "tcpOptions": {
        "destinationPortRange": {"min": 1521, "max": 1521}
      }
    }
  ]'

# Inspect Security Lists in the VCN to audit broad 0.0.0.0/0 rules
oci network security-list list \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --output table
```

When writing JSON security rules for OCI CLI, TCP uses IANA protocol number `"6"`, UDP uses `"17"`, and ICMP uses `"1"`. Setting `"sourceType": "NETWORK_SECURITY_GROUP"` tells OCI to evaluate membership in the source NSG rather than matching a CIDR block.

:::exam-lens What 1Z0-1072-26 tests on Security Lists and NSGs
Expect questions testing that **NSGs apply at the VNIC level** and allow **NSG-to-NSG rules**, whereas Security Lists apply to every VNIC in a **subnet**. Remember that OCI evaluates the **union** of all Security Lists and NSGs (no explicit deny rules exist), **stateful** rules automatically track and allow return flows, and **stateless** rules require explicit bidirectional rules including ephemeral ports (`1024-65535`).
:::
