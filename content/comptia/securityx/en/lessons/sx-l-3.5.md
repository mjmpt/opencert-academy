---
id: sx-l-3.5
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-3.5]
lang: en
title: "Securing OT, ICS/SCADA, and IoT/embedded enterprise systems"
summary: "Protect operational technology, industrial control loops, and resource-constrained IoT fleets while prioritizing safety, availability, and segmented architecture."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/82/r3/final
    title: "NIST SP 800-82 Rev. 3, Guide to Operational Technology (OT) Security"
    checked: 2026-12-22
    expect: ["operational technology"]
  - url: https://csrc.nist.gov/pubs/sp/800/213/final
    title: "NIST SP 800-213, IoT Device Cybersecurity Guidance"
    checked: 2026-12-22
    expect: ["IoT"]
  - url: https://www.cisa.gov/topics/industrial-control-systems
    title: "Industrial Control Systems (CISA)"
    checked: 2026-12-22
    expect: ["industrial control systems"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A municipal water utility is integrating smart pressure sensors and automated pump telemetry into its enterprise reporting dashboard. During commissioning, the IT team runs a standard vulnerability scanner against the plant subnet and accidentally freezes two programmable logic controllers (PLCs), forcing operators onto manual bypass valves. You must redesign the network boundary, asset monitoring approach, and device onboarding controls so enterprise analysts receive timely telemetry without risking physical safety or interrupting continuous treatment operations.
:::

## What you need to know

### Safety and availability priorities in OT versus IT

Information technology (IT) teams normally rank confidentiality, integrity, and availability in that order for corporate data systems. Operational technology (OT) and industrial control systems (ICS), including SCADA networks, distributed control systems (DCS), and safety instrumented systems (SIS), invert that priority toward physical safety, reliability, and availability first, followed by integrity and confidentiality. A stalled email server causes inconvenience; a stalled cooling valve controller can damage equipment or injure personnel.

OT environments also run with tight real-time timing tolerances, long hardware lifecycles measured in decades, and strict vendor warranty constraints. Rebooting a PLC mid-cycle for an unscheduled patch can stop a production line or leave physical actuators in an unsafe state. Accordingly, NIST SP 800-82 Rev. 3 stresses risk-informed controls that match plant operational realities, coordinated maintenance windows, and physical safety overrides that operate independently of enterprise networks.

### The Purdue model and zone segmentation

The Purdue Enterprise Reference Architecture remains a foundational conceptual model for dividing enterprise IT from industrial control operations using security zones and conduits (also formalized in IEC 62443 concepts):

- **Level 0 (Process)**: Physical field devices such as sensors, pumps, valves, actuators, and motors.
- **Level 1 (Basic Control)**: PLCs, remote terminal units (RTUs), and safety controllers executing deterministic control loops.
- **Level 2 (Supervisory)**: Human-machine interfaces (HMIs), engineering workstations, and local control room displays.
- **Level 3 (Site Operations)**: Historians, batch scheduling servers, patch staging servers, and local asset management systems.
- **Level 3.5 (Industrial DMZ / IDMZ)**: Buffering boundary separating IT and OT. Data diodes, historian replication mirrors, jump hosts with multifactor authentication, and brokered file transfer services reside here so IT systems never initiate direct sessions into Levels 0 to 2.
- **Levels 4 and 5 (Enterprise IT)**: Business networks, ERP systems, email, and corporate identity providers.

A critical engineering rule for the IDMZ is terminating every session inside the DMZ. Enterprise users needing telemetry read a replicated historian copy in Level 3.5 rather than querying Level 1 PLCs directly. Where one-way telemetry export suffices, hardware-enforced unidirectional gateways (data diodes) physically block inbound return traffic at the optical layer, preventing remote commands from crossing into safety-critical zones.

### Protocol constraints and passive monitoring

Many legacy industrial protocols, such as Modbus TCP, DNP3, and older BACnet implementations, were designed for serial links and deterministic local reliability before internet exposure existed. They often lack native authentication, encryption, or replay protection. Anyone able to reach the TCP port on an unsegmented network can issue state-changing commands if compensating controls are absent.

Active vulnerability scanning or aggressive TCP port sweeps can crash fragile embedded network stacks on older PLCs and RTUs. Defensive teams rely instead on passive network monitoring connected to SPAN ports or optical network taps inside OT switches. Passive deep packet inspection tools learn normal asset inventories, firmware versions, communication pairs, and protocol function codes (for example, distinguishing read-only register queries from firmware-upload or stop-CPU commands) without injecting a single packet onto the control bus.

### IoT and embedded enterprise device challenges

Enterprise IoT fleets include badge readers, smart HVAC controllers, IP cameras, medical infusion pumps, and building sensors. As highlighted in NIST SP 800-213, these devices share constraints that break conventional endpoint security tooling: limited CPU and RAM prevent installing full EDR agents, fixed firmware may rely on vendor update schedules, default credentials are frequently embedded in web interfaces, and devices often sit in physically accessible corridors or ceilings.

Securing IoT and embedded systems requires lifecycle governance from procurement onward:

1. **Identity and onboarding**: Require unique device identities or certificates rather than shared factory passwords. Use IEEE 802.1X or MACsec where supported, and isolate devices unable to support strong network authentication into dedicated VLANs with strict ACLs.
2. **Firmware verification and patching**: Confirm whether the vendor provides signed firmware updates, a documented support horizon, and a vulnerability disclosure channel before purchasing.
3. **Egress restriction**: Restrict IoT devices to the exact vendor telemetry endpoints, NTP servers, and local gateways required for their function. Block general internet browsing and peer-to-peer lateral traffic between cameras or sensors.
4. **Physical protection**: Lock network closets, disable unused Ethernet jacks or configure port security, and seal exposed serial or USB maintenance ports where feasible.

### Comparison of OT, IoT, and enterprise IT security controls

| Characteristic | Enterprise IT | OT / ICS and SCADA | Enterprise IoT / embedded |
|---|---|---|---|
| Top priority | Confidentiality, then integrity and availability | Safety and continuous availability, then integrity | Operational reliability, safety (if physical), and data privacy |
| Typical asset lifespan | 3 to 5 years | 15 to 25 years | 3 to 10 years |
| Patching cadence | Monthly or immediate for critical flaws | Scheduled outage windows after vendor validation | Often slow or vendor-dependent; may hit end of life early |
| Vulnerability discovery | Active authenticated scanners and EDR agents | Passive taps, offline inventories, lab testing | Passive profiling, controlled non-intrusive checks, SBOM review |
| Network boundary | Zero Trust per-request identity proxies | Industrial DMZ, zones and conduits, data diodes | Dedicated IoT VLANs, strict egress allowlists, microsegmentation |

## How it works in practice

The utility isolates its water treatment control zone behind an IDMZ and defines protocol-aware egress controls alongside passive sensor monitoring. The illustrative firewall policy below enforces zone separation so that enterprise analysts reach only the replicated historian mirror in Level 3.5, while Level 1 controllers speak only approved Modbus TCP function codes to local Level 2 HMIs.

```yaml
# Illustrative OT zone and conduit policy baseline
zones:
  enterprise_it:    { level: 4, subnet: "10.10.0.0/16" }
  industrial_dmz:   { level: 3.5, subnet: "172.20.35.0/24" }
  site_operations:  { level: 3, subnet: "172.20.30.0/24" }
  control_zone:     { level: 1-2, subnet: "172.20.10.0/24" }

rules:
  - name: deny_direct_it_to_control
    from: enterprise_it
    to: control_zone
    action: deny
    log: true

  - name: historian_read_only_enterprise
    from: enterprise_it
    to: industrial_dmz
    service: "tcp/443 (TLS 1.3 read-only API)"
    action: allow

  - name: one_way_telemetry_push
    from: site_operations
    to: industrial_dmz
    mechanism: "hardware_data_diode"
    action: allow_unidirectional

  - name: hmi_to_plc_modbus_read_write
    from: "172.20.10.20" # Approved HMI
    to: "172.20.10.50"   # Pump PLC
    protocol: "modbus_tcp"
    allowed_functions: ["read_holding_registers", "write_single_register"]
    action: allow
    alert_on_denied_function: true
```

In addition to conduit rules, operators establish a passive monitoring workflow:

1. Mirror traffic from Level 2 and Level 3 switch ports through unidirectional SPAN ports or passive optical taps to an out-of-band OT sensor.
2. Baseline expected communicating pairs, protocol commands, and engineering workstation hours over 30 days.
3. Route read-only security alerts from the OT sensor through the IDMZ to the enterprise SIEM so SOC analysts detect anomalies such as unauthorized PLC firmware writes without gaining interactive network paths back into the plant.

:::predict The control network runs fragile PLCs using protocols without authentication, and safety availability is the top priority. How should the team establish visibility and reduce exposure?
Use passive monitoring from a SPAN port or optical tap, then segment OT zones and restrict conduits. Avoid active scans that could disrupt controllers.
:::

:::warning Common pitfalls
- Running standard IT active vulnerability scanners on live PLC or RTU subnets. Use passive monitoring and test active scans only on identical spare hardware in a lab.
- Allowing direct RDP, VPN, or database connections from corporate laptops straight into Level 2 HMIs or Level 1 controllers. Terminate remote access inside an IDMZ jump host with MFA, session recording, and time-bound approval.
- Putting smart building sensors, printers, and cameras on the same VLAN as corporate workstations or control systems. Segment IoT fleets with strict east-west blocking and egress allowlists.
- Leaving vendor default passwords or shared technician accounts active across field devices and engineering workstations. Replace defaults immediately and rotate vendor credentials after every maintenance engagement.
- Treating a dual-homed server with network cards in both IT and OT as an acceptable shortcut. Routing or bridging across IT and OT breaks the IDMZ boundary and creates a direct path for malware propagation.
- Failing to coordinate security patches with plant safety engineers and physical backup procedures. Always validate changes on test rigs and maintain tested offline golden backups of PLC ladder logic and HMI configurations.
:::

:::exam-lens Exam focus
- Prioritize physical safety, operational reliability, and availability when evaluating security controls for OT, ICS/SCADA, and safety systems.
- Map assets and traffic flows accurately across the Purdue model, placing jump hosts, replicated historians, and data diodes inside the Industrial DMZ (Level 3.5).
- Explain why passive packet inspection is preferred over active scanning in legacy OT environments.
- Address common IoT and embedded risks, including default credentials, resource limits, unencrypted legacy protocols, and missing EDR support.
- Design strict procurement, onboarding, and network egress rules for enterprise IoT fleets.
:::

## Summary

- OT and ICS environments invert typical IT priorities by placing human safety and continuous availability ahead of confidentiality.
- NIST SP 800-82 Rev. 3 recommends layered zones and conduits, terminating all IT-to-OT traffic in an Industrial DMZ (Level 3.5).
- Hardware data diodes provide physical unidirectional telemetry replication where inbound control paths are unnecessary.
- Passive monitoring captures asset inventory and protocol anomalies without risking unstable legacy embedded stacks.
- IoT and embedded systems require segmented VLANs, unique device identities, strict egress allowlists, firmware lifecycle governance, and physical port hardening.
