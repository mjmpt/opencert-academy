---
id: sx-l-3.5b
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-3.5]
lang: en
title: "Compensating controls, isolation, and risk governance for legacy and specialized systems"
summary: "Contain unpatchable legacy platforms and specialized assets through compensating controls, formal risk exceptions, decommissioning plans, and validated recovery."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/82/r3/final
    title: "NIST SP 800-82 Rev. 3, Guide to Operational Technology (OT) Security"
    checked: 2026-12-22
    expect: ["operational technology"]
  - url: https://csrc.nist.gov/pubs/ir/8259/a/final
    title: "NISTIR 8259A, IoT Device Cybersecurity Capability Core Baseline"
    checked: 2026-12-22
    expect: ["IoT"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls"
    checked: 2026-12-22
    expect: ["controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional manufacturing firm operates three custom CNC controllers running an unsupported 32-bit operating system because the vendor software cannot run on a modern OS and replacement machines cost millions of dollars with an 18-month lead time. An external compliance audit flags the systems for missing security patches, weak TLS cipher support, and absence of host-based EDR. You cannot unplug the machines immediately without halting customer deliveries. You must design a defensible compensating-control wrapper, document a time-bound risk exception, and establish a realistic migration plan.
:::

## What you need to know

### Why specialized and legacy systems persist

Enterprise architects regularly inherit systems that violate standard security baselines: end-of-life operating systems, medical imaging appliances certified only against a frozen software build, proprietary RTOS firmware, mainframe subsystems, or field radios operating over low-bandwidth RF links. Replacing them instantly is often impossible because of regulatory re-certification costs, vendor lock-in, safety testing cycles, or capital procurement lead times.

Ignoring those systems leaves high-impact pivot points inside the network. Conversely, forcing incompatible agents or aggressive patching onto them risks halting revenue or violating medical and industrial safety certifications. The defensible engineering strategy applies layered compensating controls that reduce likelihood and blast radius while governance tracks an eventual retirement or modernization date.

### Designing effective compensating controls

As defined in NIST SP 800-53 Rev. 5, a compensating control is an alternative safeguard employed when the primary baseline control is technically infeasible or operationally prohibited. To be acceptable to auditors and risk committees, a compensating control must meet three criteria: address the equivalent risk objective, avoid introducing unacceptable new risks, and remain auditable and enforced continuously.

Effective compensating controls for legacy and specialized assets typically stack across four layers:

1. **Strict isolation and microsegmentation**: Place each legacy asset in an isolated VLAN or host-protected enclave with default-deny inbound and outbound rules. Permit only the exact source IP, destination IP, and port needed for business production. Block all internet egress, DNS outside internal resolvers, and east-west traffic between identical legacy machines.
2. **Protocol wrapping and reverse proxies**: Where a legacy platform lacks TLS 1.3 or modern authentication, terminate modern TLS and multifactor authentication at a hardened gateway or reverse proxy sitting directly in front of the asset. Keep the plaintext or legacy protocol segment strictly inside a private, non-routable local link or hardware enclave.
3. **Application allowlisting and write filters**: On legacy OS hosts that cannot run modern cloud-connected EDR, use lightweight offline application allowlisting (default-deny execution for binaries and scripts) and unified write filters or frozen image modes that discard unauthorized disk changes upon reboot.
4. **Physical and removable-media hardening**: Lock chassis cabinets, disable unused USB and Ethernet ports via firmware or port locks, and route any required maintenance files through a dedicated scanning kiosk (air-gap transfer station) that checks files for malware and records who transferred them.

### Isolation tiers: VLANs, air gaps, and data diodes

Not every system warrants the same isolation mechanism. Logical VLAN segmentation with strict ACLs works well for lower-criticality printers or badge readers, but relies on switch software integrity. A true air gap removes all physical network cables and wireless radios from the device. While strong against remote threats, air gaps are frequently degraded over time by informal USB transfers, vendor maintenance laptops, or temporary troubleshooting cables.

An electronic air gap using unidirectional hardware gateways (data diodes) provides a structured alternative when telemetry must leave a protected enclave. Hardware diodes ensure light or signal travels strictly outward, allowing historians, diagnostic tools, or SIEM collectors to receive data while preventing external networks from injecting packets back in.

### Risk governance, exceptions, and decommissioning

Technical containment must pair with formal governance so that "temporary" legacy exceptions never become permanent invisibility. A complete risk exception record captures:

- The exact asset identifiers, location, business owner, and operational impact if offline.
- The specific primary controls that cannot be met and why (for example, vendor certification lock or unsupported hardware).
- The compensating controls currently deployed and links to monitoring alerts verifying those controls stay active.
- The residual risk rating after compensating controls are applied, explicitly signed off by an accountable executive or risk owner (not just the IT team).
- A firm expiration and review date (typically 6 to 12 months) plus funded remediation milestones such as hardware refresh, virtualization behind a hardened broker, or vendor upgrade.

When a legacy system finally reaches retirement, follow controlled decommissioning: capture final regulatory archives, verify downstream dependencies are disconnected, revoke any certificates or service accounts issued to the asset, sanitize storage media according to documented standards, and remove firewall exceptions and static DHCP reservations so future devices do not inherit privileged rules.

### Comparison of containment strategies for legacy systems

| Control layer | Problem addressed | Strength | Limitation |
|---|---|---|---|
| Microsegmented VLAN + ACL | Flat-network lateral movement | Low cost, fine-grained port restrictions | Depends on switch config hygiene and ongoing rule audits |
| Hardened reverse proxy / gateway | Weak legacy auth or outdated TLS | Enforces modern MFA and TLS 1.3 externally | Legacy traffic still exists on the short backend link |
| Offline application allowlisting | No modern EDR agent support | Stops unauthorized binaries with minimal CPU impact | Requires strict change-control maintenance for approved updates |
| Hardware data diode | Bidirectional exposure of high-safety assets | Physical one-way telemetry guarantee | Higher cost; cannot support interactive inbound sessions |
| True physical air gap | Maximum remote threat exposure | Zero live network path into the asset | Hard to patch and vulnerable to unmanaged USB media |
| Formal risk exception + refresh plan | Missing executive visibility | Drives budget, expiration dates, and audit traceability | Governance alone does not stop threats without technical controls |

## How it works in practice

The manufacturing team wraps the three unsupported CNC controllers inside a dedicated containment zone using proxy termination, removable-media controls, and a time-bound exception artifact stored in the GRC system.

```json
{
  "exception_id": "RISK-EXC-2026-041",
  "assets": ["cnc-ctrl-01", "cnc-ctrl-02", "cnc-ctrl-03"],
  "system_owner": "VP of Plant Operations",
  "primary_control_gap": [
    "Unsupported 32-bit OS without vendor security patches",
    "No native TLS 1.3 or EDR agent compatibility"
  ],
  "compensating_controls": [
    "Isolated VLAN 410 with default-deny egress and zero east-west traffic",
    "Hardened gateway proxy enforcing mTLS and MFA for job uploads",
    "Read-only filesystem overlay reset on scheduled reboot",
    "USB ports physically locked; job files sanitized at kiosk-ot-01",
    "Passive switch tap exporting anomalies to SOC SIEM"
  ],
  "residual_risk": "Medium (accepted pending replacement)",
  "expiration_date": "2027-06-30",
  "remediation_milestone": "PO issued for replacement controllers; cutover Q2 2027"
}
```

Administrators verify the compensating controls continuously rather than assuming they remain intact:

1. Run automated configuration drift checks weekly against switch ACLs and gateway firewall rules protecting VLAN 410.
2. Monitor kiosk transfer logs for unexpected file types, oversized archives, or off-hours job submissions.
3. Verify offline golden backups of CNC machine parameters and firmware images quarterly by checking cryptographic checksums against an isolated store.
4. Trigger a mandatory executive review 60 days before `expiration_date` to confirm replacement procurement remains on track.

:::predict The CNC controllers cannot be replaced for 18 months, lack patches and EDR, and production cannot stop. What is the defensible near-term response?
Place the controllers behind compensating segmentation and tightly allowlisted conduits, document a time-bound risk exception with an owner, and track a funded migration plan.
:::

```oca-lab
{
  "id": "sx-l-3-5b-branch",
  "type": "branch",
  "title": "Contain a legacy controller safely",
  "prompt": "Choose a safe administrative action from the supplied evidence.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "A controller cannot be patched during production. Passive monitoring shows it only needs the engineering workstation and historian on documented ports. Which action should the team take first?",
      "choices": [
        {
          "label": "Apply an allowlist for those required peers and ports, then verify the approved traffic in passive monitoring.",
          "verdict": "best",
          "next": "verify",
          "outcome": "The controller retains its documented paths.",
          "explain": "Passive observation verifies that required operations continue."
        },
        {
          "label": "Allow the entire plant network to reach the controller.",
          "verdict": "avoid",
          "outcome": "Unrelated systems can reach the device.",
          "explain": "Only two peers need specific ports."
        }
      ]
    },
    "verify": {
      "prompt": "The allowed flows work. How should the patch exception be managed?",
      "choices": [
        {
          "label": "Leave the exception open until replacement funding appears.",
          "verdict": "avoid",
          "outcome": "The exposure has no review date or accountable decision owner.",
          "explain": "A time-bound exception keeps risk and migration decisions visible for review."
        },
        {
          "label": "Record the exception owner, expiration date, compensating controls, and migration milestone.",
          "verdict": "best",
          "outcome": "Risk acceptance and migration work become reviewable and time-bound.",
          "explain": "A named owner and expiry make the exception accountable."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Issuing open-ended risk exceptions with no expiry date or named business owner. Unreviewed exceptions turn into invisible permanent debt that stalls modernization budgets.
- Assuming an "air-gapped" network is immune without controlling vendor laptops, diagnostic tablets, and USB drives. Enforce dedicated scanning kiosks and temporary logged access workflows.
- Leaving broad outbound access or shared firewall rules attached to a legacy subnet after a migration concludes. Retire unused ACLs and service accounts immediately during decommissioning.
- Placing multiple legacy hosts in the same unrestricted subnet so one compromised host spreads laterally to the rest. Enforce microsegmentation that blocks peer-to-peer traffic even within the legacy VLAN.
- Treating IT security managers as authorized risk acceptors for business operations. Risk acceptance must come from the accountable business executive who owns the operational and financial impact.
- Skipping backup validation for specialized controllers. If an aging disk fails, an unverified configuration image may not restore custom machine calibrations.
:::

:::exam-lens Exam focus
- Select appropriate compensating controls when patching, EDR installation, or modern encryption cannot be deployed directly on a legacy or certified system.
- Compare isolation methods (VLAN microsegmentation, hardened proxies, data diodes, physical air gaps) based on cost, maintenance friction, and threat exposure.
- Verify that a compensating-control design addresses the same risk objective, does not add unacceptable side effects, and remains continuously monitored.
- Define required elements of a formal risk exception: asset scope, gap justification, compensating controls, residual risk, executive sign-off, expiration date, and funded remediation plan.
- Plan secure decommissioning so stale firewall rules, credentials, and media do not create residual exposure.
:::

## Summary

- Legacy and specialized platforms persist because of cost, hardware lifecycles, and regulatory certification constraints.
- Compensating controls protect unpatchable assets through strict microsegmentation, hardened protocol-wrapping proxies, offline allowlisting, and removable-media controls.
- Data diodes enforce physical one-way telemetry export, while true air gaps require strict USB and vendor-laptop discipline to remain effective.
- Formal risk exceptions convert undocumented technical debt into time-bound, executive-owned governance records linked to funded refresh milestones.
- Verify compensating controls through automated drift checks, passive monitoring, and tested offline configuration backups until secure decommissioning completes.
