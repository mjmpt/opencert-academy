---
id: encor-l-5.4
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-5.4]
lang: en
title: "Network security design components: threat defense and endpoint security"
summary: "Layered security assigns each control to a named attack step. Next generation firewalls inspect applications, users and intrusions beyond ports. Endpoint tools detect host behavior and support posture based admission. Segmentation limits lateral movement to explicitly allowed paths. Identity context lets policy follow users and devices across access methods."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc8446.txt
    title: "RFC 8446, The Transport Layer Security Protocol Version 1.3 (IETF)"
    checked: 2026-12-10
    expect: ["Transport Layer Security"]
  - url: https://www.rfc-editor.org/rfc/rfc4301.txt
    title: "RFC 4301, Security Architecture for the Internet Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Security Architecture for the Internet Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A hospital group reviews its security architecture after a phishing incident reaches a workstation and malware attempts lateral movement toward imaging systems. The current design relies on one perimeter firewall and antivirus on servers. The security architect must place threat defense and endpoint controls across user access, data center segmentation and remote access, using current Cisco component names in plain language. The review board needs a layered design where each component answers a named attack step.
:::

## What you need to know

### Layered design assumes several controls will be needed

Network security design begins from the assumption that a single perimeter device cannot inspect every path, identity and application behavior. Threat defense components inspect traffic for known and unknown attacks, endpoint security controls protect hosts after delivery, identity systems restrict access by user and device context and segmentation limits lateral movement after an initial compromise. The blueprint lists threat defense, endpoint security, next generation firewall, TrustSec and MACsec as components students must describe. Exam stems present an attack step and expect the component that interrupts that step. Phishing delivery to a workstation calls for endpoint detection and user controls. Malicious traffic crossing zones calls for firewall inspection and segmentation. An attacker moving between internal subnets calls for internal segmentation and identity policy. Naming the component without the attack step produces feature lists. Naming both produces design answers. The layered principle also explains why encrypted traffic inspection, DNS security and identity aware access appear together in modern designs: each observes a different signal that the others miss

### Next generation firewalls inspect beyond ports

A next generation firewall combines stateful packet filtering with application awareness, user identity integration, intrusion prevention and URL or file oriented controls depending on platform licensing. Traditional ACLs decide by addresses and ports. NGFW policy can decide that a permitted destination port carries an unauthorized application, that a user group lacks access to a business application or that a file transfer direction violates policy. The exam contrast is inspection depth and identity context. Malware command channels that use allowed web ports are the classic case where port based permission fails and application inspection matters. Threat defense licensing layers add intrusion prevention signatures and reputation based controls on supporting platforms. Performance and failure behavior belong in design answers: inline inspection devices must be sized for encrypted traffic growth and placed so a failure mode matches availability requirements. A stem that mentions application identification, user based policy or intrusion prevention points toward NGFW components. A stem that mentions only source and destination filtering points toward ACL behavior from the previous lessons

### Endpoint security covers hosts outside the inspection path

Endpoint security tools on laptops, servers and mobile devices detect malicious behavior, enforce encryption and posture checks, respond to process anomalies and isolate compromised hosts. Network controls cannot inspect activity inside an encrypted tunnel terminated on the endpoint or a process that behaves maliciously after legitimate delivery. Endpoint detection and response platforms therefore complement firewall inspection rather than duplicating it. Posture assessment can require disk encryption, current patches and supported operating systems before network access is granted through identity based admission. Exam stems signal endpoint responsibility with malware executing on a host, ransomware behavior observed by local processes or a device allowed on the network only after health checks pass. The network design role is integration: endpoint signals can trigger quarantine, segmentation policy can isolate a host group and firewall policy can block command paths. Recovery also needs endpoint tooling because removing network access does not clean an infected operating system. Layered answers assign delivery blocking to network controls and host remediation to endpoint controls, with identity systems connecting the two during response

### Identity and segmentation limit blast radius

Threat defense gains force when traffic identity travels with the session. User and device identity from authentication systems lets policy follow a clinician from a ward jack to wireless access without rewriting address based rules per subnet. Segmentation divides the estate into zones or groups with explicit allowed communication paths, so a compromised lobby workstation cannot freely reach imaging controllers. Microsegmentation at host or workload level extends the same principle inside data centers. The blueprint components TrustSec and MACsec, covered in the next lesson, are Cisco mechanisms that carry identity labels and protect links inside such a design. The design level principle for this lesson is blast radius: compromise should affect the smallest feasible group because reachable neighbors were decided in advance. Exam scenarios test that principle by asking which additional systems an attacker can reach after one host falls. A flat network answers everything. A segmented identity aware design answers only the paths policy explicitly allowed. Students should state allowed paths, denied paths and the component enforcing each path when describing a design

## How it works in practice

The hospital redesign places NGFW inspection at zone boundaries, endpoint controls on clinical workstations and identity based admission on access ports. The IOS XE style evidence below shows a zone policy concept and an endpoint quarantine workflow record.

```text
HOSP-EDGE# show running-config | section policy-map
policy-map ZONE-INTRANET
 class CLASS-CLINICAL
  police rate 500000000 bps
 class CLASS-IMAGING
  match access-group 121
HOSP-PC# show security posture
  Disk encryption: compliant
  OS patch level: compliant
  EDR agent: active, last check-in 2 minutes ago
Ticket note: host isolated by identity policy after EDR high severity alert
```

The evidence pairing shows the layered model in operation. The perimeter and zone policy decide which application flows may cross between clinical, imaging and administrative zones under the NGFW design. The endpoint posture record proves that the workstation presented a compliant encrypted disk and active detection agent before admission. When the EDR alert later fires, identity policy can quarantine that host group without shutting down the imaging zone. Each control answered the step it owns: admission checked posture, segmentation limited neighbors and endpoint tooling detected local behavior.

The incident review records the residual paths honestly. A fully compromised but still credentialed device can use allowed application paths until behavior detection reacts, which is why monitoring and response speed appear in the design alongside prevention. The board accepts that limit because the architecture goal is layered interruption and containment rather than a claim of perfect prevention. That honest boundary statement is the professional form of the blueprint component list

### Comparison

| Component | Attack step interrupted | Exam signal |
| --- | --- | --- |
| Next generation firewall | Unauthorized application or intrusion crossing zones | Application, user or IPS language |
| Endpoint security | Malware executing or behaving on the host | EDR alert or posture failure on a device |
| Segmentation policy | Lateral movement from a compromised host | Question asks what else the attacker can reach |
| Identity aware access | Wrong user or device reaching a resource | Policy follows identity across access methods |

## Case evidence and competing explanations

In the hospital ticket, the imaging workstation reaches its approved archive service, but its endpoint agent records an unexpected process tree and a new outbound session. Two explanations compete. A perimeter ACL change could block the destination, while endpoint detection could isolate the host. The destination alone does not establish that the archive service is malicious, and a broad ACL would interrupt every imaging workstation. The process evidence is local to one host, so the first containment action belongs to endpoint response, with identity policy moving that host into a quarantine group. The NGFW then blocks unauthorized egress at the zone boundary while preserving the explicit archive path for healthy systems. The team should compare the host alert timestamp with firewall session records and authentication identity before declaring a root cause. If the flow is permitted and the process is still abnormal, port filtering was never the relevant control. If several hosts show the same approved process and destination, investigate a deployment change before isolating the entire group. This evidence-based sequence keeps containment narrow and leaves the clinical service available.

:::warning Common pitfalls
- Describing a perimeter firewall as sufficient after malware is already executing on a workstation.
- Permitting a destination port and assuming the application inside that port is authorized.
- Quarantining a host at the network while forgetting endpoint cleanup and credential reset.
- Designing zones by building geography instead of allowed communication paths and risk.
- Claiming prevention is total and omitting detection, containment and recovery stages.
:::

:::predict The EDR record for workstation IMG-17 shows a suspicious child process at 09:14, while the NGFW log shows the workstation used its permitted HTTPS archive flow at 09:15. Which control should isolate IMG-17 first, and why is a blanket archive ACL change unsupported by these records?
The endpoint response should quarantine IMG-17 through identity policy because the anomalous process evidence is host-specific. The firewall record confirms an allowed destination flow, not that every archive session is unsafe. Preserve the approved archive path for unaffected systems, then correlate process, identity, and flow evidence during investigation.
:::

:::exam-lens Exam focus
- Match each attack step to threat defense, endpoint, NGFW or segmentation responsibility.
- Contrast port based ACL decisions with application and identity aware NGFW policy.
- Place posture and EDR signals into admission and quarantine workflows.
- State blast radius limits by naming allowed and denied paths after compromise.
:::

## Summary

- Layered security assigns each control to a named attack step.
- Next generation firewalls inspect applications, users and intrusions beyond ports.
- Endpoint tools detect host behavior and support posture based admission.
- Segmentation limits lateral movement to explicitly allowed paths.
- Identity context lets policy follow users and devices across access methods.
