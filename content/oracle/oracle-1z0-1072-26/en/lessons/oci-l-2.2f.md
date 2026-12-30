---
id: oci-l-2.2f
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-2.2]
lang: en
title: "Network Command Center: Visualizer, Path Analyzer, Flow Logs, and VTAP"
summary: "Diagnose OCI network topology, verify control-plane reachability with Network Path Analyzer, audit traffic via VCN Flow Logs, and mirror packets using VTAPs and Capture Filters."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Network/Concepts/network_visualizer.htm
    title: "Network Visualizer (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Network Visualizer"]
  - url: https://docs.oracle.com/iaas/Content/Network/Concepts/path_analyzer.htm
    title: "Network Path Analyzer (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Network Path Analyzer"]
  - url: https://docs.oracle.com/iaas/Content/Network/Concepts/vcn_flow_logs.htm
    title: "Flow Logs (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Flow Logs"]
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/vtap.htm
    title: "Virtual Test Access Points (VTAPs) (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Virtual Test Access Points"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Silent Connection Timeout Across Peered VCNs
After a weekend routing change, an application node (`10.20.4.15`) in `App-VCN` can no longer reach an Oracle database (`10.40.2.20`) on TCP port 1521 across a DRG in `us-ashburn-1`. Before capturing live packets on production hosts, you need to visualize the cross-VCN topology, test whether route tables or NSGs drop the flow, audit whether rejected connection attempts appear in flow metadata, and mirror suspicious payloads to a security inspection appliance.
:::

## Choosing the right Network Command Center tool

OCI groups four complementary visibility and diagnostic tools inside **Network Command Center**. Each tool answers a different operational question:

| Tool | Inspection layer | Sends live packets? | Best diagnostic use case |
|---|---|---|---|
| **Network Visualizer** | Regional control-plane topology | No | Mapping VCNs, subnets, DRGs, LPGs, VPNs, FastConnect, and routing/security posture visually |
| **Network Path Analyzer** | Control-plane route and security simulation | No | Pinpointing the exact missing route rule, DRG route table, Security List, or NSG blocking a flow |
| **VCN Flow Logs** | Data-plane 5-tuple connection metadata (`ACCEPT` / `REJECT`) | Passive logging | Auditing which IPs/ports were actually accepted or rejected at a subnet or VNIC over time |
| **VTAP + Capture Filters** | Full data-plane packet mirroring (headers + payloads) | Mirrors live frames | Forwarding full packet copies from a VNIC/LB/DB to an IDS or deep packet analyzer behind an NLB |

### Network Visualizer

**Network Visualizer** generates an interactive diagram of your regional network architecture across compartments in a tenancy. You switch between a **Regional Network Topology** view (showing VCNs, DRGs, LPGs, FastConnect, Site-to-Site VPN, and peering links) and a **Virtual Cloud Network Topology** view (drilling down into subnets, route tables, gateways, security lists, and NSGs). Use Network Visualizer first during incident triage or onboarding to verify whether a DRG attachment or peering link is actually connected as documented, and export topology snapshots for architecture reviews or change-control signoff.

### Network Path Analyzer

**Network Path Analyzer** traces forward and optional return network paths between a specified source and destination (VNIC, IP address, subnet, or internet endpoint) across VCNs, DRGs, LPGs, gateways, Security Lists, and NSGs **without sending any live packets** onto the network.

Key operational traits of Network Path Analyzer:

- **Bidirectional analysis**: you can test forward-only or **bidirectional** paths (crucial for spotting asymmetric routing or stateless security rule gaps on the return path).
- **Zero agent requirement**: works entirely from OCI control-plane configuration, even when an OS firewall or stopped service inside the guest VM has not yet started.
- **Exact drop attribution**: when a path fails, Path Analyzer highlights the exact hop (for example, missing DRG import route distribution or missing NSG ingress rule) that blocks the packet.
- **Cross-VCN and hybrid tracing**: evaluates paths spanning VCNs, LPGs, DRGs, FastConnect circuits, and IPSec tunnels to pinpoint where route propagation stops.

### VCN Flow Logs

**VCN Flow Logs** record metadata about IP traffic entering and leaving VNICs inside a VCN and send logs to **OCI Logging** (where you can search them, build alarms, or stream them to OCI Connector Hub and SIEM platforms). Unlike packet captures, flow logs never store packet payloads; each record captures structured JSON fields including `sourceAddress`, `destinationAddress`, `sourcePort`, `destinationPort`, `protocol`, `bytesOut` / `bytesIn`, `packets`, `startTime`, `endTime`, and the security **action** (`ACCEPT` or `REJECT`).

Flow logs are enabled as Service Logs on a **subnet** (applying automatically to every current and future VNIC in that subnet) or on an individual **VNIC** when you need targeted troubleshooting without logging an entire subnet. You can also attach a **`FLOWLOG` Capture Filter** to record only matching traffic (for example, logging only `REJECT` packets, excluding noisy health check traffic, or filtering specific CIDR blocks and ports) so security teams inspect anomalies quickly without flooding log retention quotas.

### Virtual Test Access Points (VTAPs) and Capture Filters

When 5-tuple metadata in VCN Flow Logs is not enough and security teams need **full packet payloads**, deploy a **Virtual Test Access Point (VTAP)**. A VTAP mirrors traffic passing through a **source** (such as a Compute instance VNIC, Load Balancer, or database system) to a **target** (an OCI **Network Load Balancer** sitting in front of packet inspection, IDS, or traffic analysis instances). The NLB then distributes mirrored frames across your inspection backend set while preserving packet details inside VXLAN encapsulation (`VXLAN` UDP port 4789), so your inspection appliance must support VXLAN decapsulation.

Remember three critical VTAP operational rules:

- **Capture Filter required**: every VTAP links to a **Capture Filter** (`filterType: "VTAP"`) containing ordered rules (`INCLUDE` or `EXCLUDE`) that specify direction (`INGRESS` or `EGRESS`), protocol, source/destination CIDRs, and port ranges to mirror. Without matching rules, nothing is mirrored.
- **Max packet size option**: you can optionally truncate mirrored packets with `maxPacketSize` when appliances only need packet headers rather than full application payloads.
- **Starts in `STOPPED` state**: creating a VTAP leaves it in `STOPPED` state by default. You must explicitly **start** the VTAP (`oci network vtap update --is-vtap-enabled true` or via Console) before mirrored traffic flows to the target NLB.

:::warning Path Analyzer verifies OCI configuration, not guest OS firewalls
If Network Path Analyzer reports `Reachable` across all VCN route tables, DRGs, Security Lists, and NSGs, yet TCP connections still time out, inspect the guest operating system firewall (`iptables`, `nftables`, `firewalld`) and confirm the application daemon is actually listening on the target IP and port.
:::

:::predict A compliance team requires full payload inspection of all TCP port 443 traffic reaching a payment API instance, without altering production latency. Which OCI feature should you configure?
Configure a **Capture Filter (`VTAP`)** matching TCP port 443 and attach a **VTAP** to the payment API VNIC targeting a **Network Load Balancer** connected to your packet inspection appliances, then enable the VTAP. VCN Flow Logs only record 5-tuple metadata, not packet payloads.
:::

## Interactive lab: OCI CLI read-only network diagnostics

Run read-only `oci network` diagnostic commands in this simulated OCI Cloud Shell session to inspect the VCN inventory, list `VTAP` capture filters, and verify whether the inspection VTAP is running or stopped.

```oca-lab
{
  "id": "oci-l-2-2f-ncc-cli",
  "type": "terminal",
  "guidedCLI": true,
  "title": "Read-only OCI Network Command Center CLI diagnostics",
  "prompt": "Run the three read-only OCI CLI checks to verify the VCN ID, inspect VTAP capture filters, and check VTAP operational state.",
  "trademark": "Simulated OCI CLI session based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "hostTitle": "operator@oci-cloudshell: ~ (us-ashburn-1)",
  "envBadge": "Simulated OCI CLI (read-only)",
  "promptText": "operator@oci-cloudshell:~$",
  "inputLabel": "OCI CLI command input",
  "placeholder": "Enter an oci network command and press Enter...",
  "welcome": "Simulated OCI Cloud Shell (us-ashburn-1). All responses are local fixtures; no cloud API calls are executed.",
  "helpText": "Use Hint to view the exact read-only oci network command for the current step.",
  "tasks": [
    {
      "id": "oci-ncc-list-vcns",
      "prompt": "Task 1: List VCNs in compartment ocid1.compartment.oc1..prod using table output.",
      "promptText": "operator@oci-cloudshell:~$",
      "hint": "oci network vcn list --compartment-id ocid1.compartment.oc1..prod --output table",
      "accept": [
        "^oci\\s+network\\s+vcn\\s+list\\s+--compartment-id\\s+ocid1\\.compartment\\.oc1\\.\\.prod\\s+--output\\s+table$"
      ],
      "output": "+--------------------+----------------+------------------------------+-----------------+\n| cidr-block         | display-name   | id                           | lifecycle-state |\n+--------------------+----------------+------------------------------+-----------------+\n| 10.20.0.0/16       | app-prod-vcn   | ocid1.vcn.oc1.iad.appprod01  | AVAILABLE       |\n| 10.40.0.0/16       | db-prod-vcn    | ocid1.vcn.oc1.iad.dbprod02   | AVAILABLE       |\n+--------------------+----------------+------------------------------+-----------------+",
      "success": "Verified app-prod-vcn (ocid1.vcn.oc1.iad.appprod01) and db-prod-vcn.",
      "diagnostics": [
        { "match": "^oci\\s+network\\s+vcn\\s+(create|update|delete)", "why": "Use a read-only list command here; do not modify VCN resources." },
        { "match": "^oci\\s+network\\s+vcn\\s+list\\s+--compartment-id\\s+[^\\s]+$", "why": "Include --output table to format the compartment VCN table as requested." }
      ]
    },
    {
      "id": "oci-ncc-list-capture-filters",
      "prompt": "Task 2: List capture filters in compartment ocid1.compartment.oc1..prod.",
      "promptText": "operator@oci-cloudshell:~$",
      "hint": "oci network capture-filter list --compartment-id ocid1.compartment.oc1..prod",
      "accept": [
        "^oci\\s+network\\s+capture-filter\\s+list\\s+--compartment-id\\s+ocid1\\.compartment\\.oc1\\.\\.prod(\\s+--output\\s+(json|table))?$"
      ],
      "output": "{\n  \"data\": [\n    {\n      \"display-name\": \"vtap-tcp-1521-filter\",\n      \"filter-type\": \"VTAP\",\n      \"id\": \"ocid1.capturefilter.oc1.iad.cf1521\",\n      \"lifecycle-state\": \"AVAILABLE\"\n    }\n  ]\n}",
      "success": "Found capture filter vtap-tcp-1521-filter with filter-type VTAP.",
      "diagnostics": [
        { "match": "^oci\\s+network\\s+capture-filter\\s+(create|delete|update)", "why": "Keep this step read-only using capture-filter list." }
      ]
    },
    {
      "id": "oci-ncc-get-vtap",
      "prompt": "Task 3: Inspect VTAP ocid1.vtap.oc1.iad.appvtap01 to check whether packet mirroring is enabled.",
      "promptText": "operator@oci-cloudshell:~$",
      "hint": "oci network vtap get --vtap-id ocid1.vtap.oc1.iad.appvtap01",
      "accept": [
        "^oci\\s+network\\s+vtap\\s+get\\s+--vtap-id\\s+ocid1\\.vtap\\.oc1\\.iad\\.appvtap01$"
      ],
      "output": "{\n  \"data\": {\n    \"capture-filter-id\": \"ocid1.capturefilter.oc1.iad.cf1521\",\n    \"display-name\": \"app-to-db-vtap\",\n    \"id\": \"ocid1.vtap.oc1.iad.appvtap01\",\n    \"is-vtap-enabled\": false,\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"lifecycle-state-details\": \"STOPPED\",\n    \"source-id\": \"ocid1.vnic.oc1.iad.appvnic01\",\n    \"target-id\": \"ocid1.networkloadbalancer.oc1.iad.idsnlb01\"\n  }\n}",
      "success": "Diagnosed why no mirrored frames reached idsnlb01: the VTAP is still in STOPPED state (is-vtap-enabled: false).",
      "diagnostics": [
        { "match": "^oci\\s+network\\s+vtap\\s+list", "why": "Use vtap get with --vtap-id ocid1.vtap.oc1.iad.appvtap01 to inspect the specific VTAP state." },
        { "match": "^oci\\s+network\\s+vtap\\s+update", "why": "Diagnose the STOPPED state read-only first before scheduling a change to enable mirroring." }
      ]
    }
  ]
}
```

## Troubleshooting workflow across Network Command Center

When an incident ticket arrives, follow a disciplined progression from zero-impact control-plane inspection to deeper data-plane telemetry. Each stage narrows the root cause while preserving production bandwidth and avoiding unnecessary host restarts:

1. **Map the topology** with **Network Visualizer** to confirm attachments, DRGs, and subnets match your architecture diagram.
2. **Trace the flow** with **Network Path Analyzer** (bidirectional) to catch missing VCN routes, DRG route distribution gaps, or blocking Security List/NSG rules without touching production packets.
3. **Audit actual traffic decisions** in **VCN Flow Logs** (filtered via a `FLOWLOG` Capture Filter if needed) to verify whether OCI accepted or rejected live 5-tuple connections.
4. **Mirror packets** with a **VTAP** and `VTAP` **Capture Filter** to an NLB inspection fleet only when payload-level inspection or IDS analysis is required, and remember to verify `is-vtap-enabled: true` after creation.

:::exam-lens What 1Z0-1072-26 tests on Network Command Center
Match each troubleshooting goal to the exact service: **Network Visualizer** for regional topology diagrams, **Network Path Analyzer** for control-plane reachability verification (without sending packets, checking forward and return routes/security), **VCN Flow Logs** for 5-tuple `ACCEPT`/`REJECT` connection metadata in OCI Logging, and **VTAPs + Capture Filters** for mirroring full packets to a Network Load Balancer (noting that VTAPs default to `STOPPED` when created).
:::
