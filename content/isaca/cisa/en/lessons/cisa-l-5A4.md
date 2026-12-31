---
id: cisa-l-5A4
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-5A4]
title: "Assess network and endpoint security"
summary: "A remote laptop has current endpoint protection, but its user can reach sensitive servers from an unmanaged network and security teams cannot confirm that device settings remain compliant."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Network and End-Point Security"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["System and Communications Protection", "System and Information Integrity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A remote laptop has current endpoint protection, but its user can reach sensitive servers from an unmanaged network. Security teams cannot confirm that device settings remain compliant or that alerts are investigated. Management cites the installed agent as evidence that the endpoint is protected.
:::

## Assess the complete communication path

Network and endpoint security protect systems and data across devices, connections, and boundaries. Begin by mapping important assets, users, network segments, remote access paths, external connections, and management systems. A perimeter diagram rarely shows the whole path. Include wireless networks, remote access, cloud services, partner connections, administrative channels, and endpoint-to-endpoint traffic where relevant.

For a sensitive server, trace how an authorized user reaches it: device posture, identity, network path, application gateway, server permissions, and monitoring. Identify which controls apply at each point and how failures are handled. A secure network path does not compensate for excessive server rights, and endpoint software does not establish that the device is configured or monitored effectively.

Review whether network boundaries match the organization's trust assumptions. Segmentation can limit paths between systems, but a diagram or VLAN label is not evidence that traffic is restricted. Inspect rules, routing, exceptions, and representative connectivity tests. Confirm that business requirements for permitted communication are documented and that unnecessary paths are removed or approved.

## Review endpoint lifecycle and configuration

Identify endpoints by type, owner, location, operating environment, and management status. Include laptops, servers, mobile workstations, virtual desktops, and specialized devices. Compare the inventory with asset management, identity records, network observations, and endpoint management tools. Unknown devices can fall outside patching, monitoring, and incident response.

Configuration baselines should reflect device purpose and risk. Review settings for secure boot where applicable, local accounts, administrative rights, host firewall, storage protection, logging, software, and remote management. Compare observed configuration with approved requirements. Exceptions should have owners, rationale, compensating safeguards, and review dates.

Endpoint protection tools can prevent, detect, or respond to threats, but effectiveness depends on coverage, configuration, updates, policy, and operational response. Sample devices to verify agent health, policy assignment, telemetry, and alert handling. Look for devices that are offline, excluded, stale, or reporting incomplete data. A central console's healthy percentage may obscure the most important endpoints.

## Evaluate network controls and remote access

Assess how remote users and administrators connect. Review identity verification, device checks, access scope, session controls, logging, and termination. Determine whether users can bypass approved gateways or access sensitive services directly. Evaluate the organization's decision to permit unmanaged devices, including the data and functions available from them.

Network devices and security services require controlled configuration and change. Review administrative access, configuration backups, firmware or software maintenance, monitoring, and emergency change handling. Sample changes against approvals and observed configuration. Shared device credentials or untracked rule changes can make both prevention and investigation difficult.

Inspect filtering and detection at relevant boundaries. The auditor should understand the control objective and test representative rules, not assume a firewall's existence proves safe traffic. Review broad allow rules, temporary exceptions, stale objects, exposed management interfaces, and ownership of rule recertification. Confirm that alerts are routed to staff with authority and context to act.

## Patch, monitor, and respond

Patching reduces exposure to known weaknesses but depends on asset discovery, prioritization, testing, deployment, and verification. Review how the organization identifies applicable updates, handles unsupported devices, and records deferrals. Compare patch reports with independent inventory and vulnerability information. A deployment status of “sent” does not prove installation succeeded.

Monitoring should correlate endpoint and network information with identity, application, and threat context where possible. Determine which events are collected, how alerts are prioritized, and whether analysts can investigate a complete timeline. Test sampled alerts from creation through triage, containment, escalation, and closure. An alert backlog or repeated false positives can weaken actual detection.

Incident response procedures should cover lost devices, malware, compromised accounts, suspicious network activity, and vulnerable systems. Confirm that teams know how to isolate devices, preserve evidence, restore service, and communicate with affected owners. Isolation can itself disrupt business work, so decision authority and safe alternatives should be clear.

| Control claim | Evidence to compare | Audit concern |
| --- | --- | --- |
| Devices are managed | Asset list, console, network observations | Unknown or stale endpoints excluded |
| Baselines are enforced | Policy and sampled configuration | Exceptions bypass settings without review |
| Remote access is controlled | Gateway logs and access rules | Direct paths avoid device checks |
| Patches are current | Deployment and verification records | “Sent” status mistaken for installed |
| Alerts are handled | Case records and response timelines | Detection events remain unassigned |

## Analyze the remote laptop case

Select the laptop and trace its assigned user, management status, configuration, security telemetry, network route, and server permissions. Determine whether the device meets current requirements and whether noncompliance blocks or restricts access. Review the specific server path rather than relying on a broad statement that remote access is secure.

If the laptop is unmanaged, assess what information it can reach and how the risk is accepted. If it is managed but telemetry is stale, determine whether policy enforcement detects the gap. If alerts exist, inspect their handling. The auditor should distinguish missing technical controls from missing evidence and state the effect on assurance.

A strong conclusion links device and network controls to a defined security objective. Recommendations might improve inventory reconciliation, remote access conditions, configuration verification, or alert ownership. Follow-up should use technical evidence from actual devices and connections, not only an updated policy.

## Reconcile endpoint posture with network reach

Compare endpoint management status with network access decisions. Select devices marked compliant, noncompliant, and unknown. Verify the policy assigned, last contact, update state, and resources each can reach. Test whether a device that stops reporting is restricted or merely remains trusted based on an old status. Review how exceptions for specialized equipment are approved and isolated.

Network rules should have an owner, purpose, source, destination, service, and review date where the organization's process requires those attributes. Sample temporary rules after their stated end date and verify removal. For critical paths, compare firewall or gateway configurations with approved diagrams and application dependencies. This helps detect a permissive rule that was added for troubleshooting and never revisited.

## Review boundary changes after incidents

After a security event or network redesign, verify that temporary routes and device exceptions were removed or renewed through approval. Compare current rules with the change record and ask the service owner to explain business use. This catches exposure created by a valid emergency response that outlived its purpose.

:::exam-lens Follow the endpoint to the protected resource
Evaluate inventory, configuration, network paths, remote access, patching, monitoring, and response. Assess the combined controls and verify their operation with endpoint and connection evidence.
:::
