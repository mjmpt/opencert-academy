---
id: sx-l-2.6b
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-2.6]
lang: en
title: "Implementing Zero Trust microsegmentation and enterprise migration"
summary: "Plan phased Zero Trust migrations, design microsegmentation policies, enforce continuous verification, and handle legacy or unmanaged environments safely."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "NIST SP 800-207, Zero Trust Architecture"
    checked: 2026-12-22
    expect: ["Zero Trust Architecture"]
  - url: https://csrc.nist.gov/pubs/sp/800/204/b/final
    title: "NIST SP 800-204B, Attribute-based Access Control for Microservices-based Applications Using a Service Mesh"
    checked: 2026-12-22
    expect: ["Service Mesh"]
  - url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
    title: "Kubernetes Documentation, Network Policies"
    checked: 2026-12-22
    expect: ["Network Policies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A healthcare network completed a high-level Zero Trust roadmap last year and now must execute phase one without disrupting clinical care. Hospitals run modern cloud EHR portals alongside ten-year-old imaging appliances that cannot accept endpoint agents or modern authentication protocols. The infrastructure team wants to lock down every subnet overnight, while clinical operations refuses any downtime during patient rounds. The architect must design a phased migration with practical microsegmentation, continuous verification, and safe compensating controls for legacy gear.
:::

## What you need to know

### Mapping the protect surface before writing rules

A practical Zero Trust migration never begins by trying to classify every possible external threat. Instead, shrink the problem into small, manageable protect surfaces centered on critical assets:

- Data: regulated records, payment data, intellectual property, or operational telemetry.
- Applications: business systems, SaaS suites, APIs, and internal admin tools.
- Assets: workstations, servers, medical devices, IoT sensors, and virtual infrastructure.
- Services: DNS, directory services, PKI, CI/CD pipelines, and backup platforms.

Map transaction flows across each protect surface: who accesses the asset, from which devices, over what protocols, and with which dependencies. Flow discovery using read-only network logs and application telemetry reveals undocumented batch jobs and legacy dependencies before you block a single packet.

### Microsegmentation granularity and enforcement layers

Microsegmentation limits lateral movement by dividing environments into small logical zones with explicit allow rules between workloads. Unlike traditional VLANs anchored to switches and IP subnets, modern microsegmentation often binds policy to workload identity, labels, or cryptographic certificates. When an application autoscales or migrates to a new IP address, its identity-based policy moves with it.

Enforcement can happen at several layers:

- Host-based firewall agents: enforce L3/L4 and process-aware rules directly on servers and workstations. Effective on mixed virtual and bare-metal estates, though unsupported on closed appliances.
- Virtual switch or hypervisor firewalls: enforce traffic rules outside the guest operating system, protecting systems where installing agents is unsafe or impossible.
- Container NetworkPolicy and service mesh: enforce pod-level network policy and mutual TLS (mTLS) identity between cloud-native microservices.
- Identity-aware proxy or micro-gateway: place an inline PEP in front of legacy servers so users authenticate with modern MFA and posture checks before reaching the backend.

### Continuous verification and adaptive sessions

Zero Trust does not end at initial login. Continuous verification re-evaluates trust signals throughout an active session and triggers proportional responses when risk changes. Signals include device compliance drift, sudden location or network changes, unusual data download volume, expired certificates, or revoked group membership.

Responses should match confidence and business impact. A minor telemetry delay might prompt step-up authentication or reduce session duration. A confirmed revoked credential or disabled disk encryption triggers immediate session termination and token revocation. Avoid building brittle rules driven by a single noisy indicator, because frequent false lockouts encourage administrators to grant broad exemptions that weaken the entire architecture.

### Phased migration strategy and maturity tracking

Enterprise transitions follow incremental stages aligned to business risk rather than a single cutover weekend. Start with identity consolidation and phishing-resistant MFA across high-value apps and administrator accounts. Next, establish reliable asset inventory and device posture reporting. Follow with microsegmentation around the highest-impact protect surface, starting in observe-only mode to capture legitimate traffic baselines. Only after owners validate baseline flows do you switch to enforcement and expand to the next protect surface.

Measure maturity across independent pillars: identity, devices, networks, applications and workloads, and data, supported by cross-cutting visibility, automation, and governance. Tracking progress per pillar prevents a team with strong SSO from assuming its unsegmented server network or unclassified data stores are equally mature.

### Handling legacy systems and exceptions

Real enterprises always carry equipment that cannot run agents, support TLS 1.3, or speak modern federation protocols. Isolate those systems inside dedicated microsegments with strict allowlists permitting only required management jump hosts, monitoring collectors, and target application gateways. Place a modern compensating PEP in front of the legacy service to terminate authenticated TLS sessions from users before forwarding traffic over the isolated backend segment. Document every exception with an owner, compensating controls, business justification, and annual review date.

### Microsegmentation enforcement comparison

| Enforcement mechanism | Layer / identity basis | Handles agentless legacy devices? | Primary strength | Operational constraint |
|---|---|---|---|---|
| Host firewall agent | OS kernel, IP/port, optional process | No | Consistent across bare metal, VM, and cloud | Agent lifecycle and OS compatibility |
| Hypervisor firewall | Virtual NIC, VM tags/labels | Yes (if virtualized) | Isolates without guest OS changes | Limited to hypervisor-hosted workloads |
| Service mesh (mTLS) | Cryptographic workload identity, L7 HTTP/gRPC | No (requires sidecar or gateway) | Per-service authorization and encryption | Additional proxy complexity and latency |
| Inline micro-gateway / proxy | User identity, device posture, L7 path | Yes (protects backend) | Adds modern auth and TLS to legacy apps | High-availability and failover planning |
| Switch/NAC VLAN ACL | Port, 802.1X identity, MAC/IP | Yes (physical ports) | Isolates IoT and medical hardware on campus | Less flexible for dynamic cloud workloads |

## How it works in practice

The healthcare engineering team isolates a legacy imaging server cluster (VLAN 140) behind a dedicated gateway and applies strict host-level `nftables` filtering on the Linux-based DICOM relay host. First, they gather two weeks of passive flow logs to confirm only the clinical portal proxy (10.20.4.12) and the central monitoring collector (10.20.99.50) communicate with the relay.

Next, they deploy a default-drop `nftables` ruleset in observe mode (logging dropped candidates first) before enforcing:

```nft
table inet imaging_relay {
  chain input {
    type filter hook input priority 0; policy drop;

    iifname "lo" accept
    ct state established,related accept

    # Permit DICOM TLS only from the authenticated clinical proxy
    ip saddr 10.20.4.12 tcp dport 2762 accept

    # Permit telemetry export and SSH only from approved admin subnets
    ip saddr 10.20.99.50 tcp dport 9100 accept
    ip saddr 10.20.90.0/24 tcp dport 22 accept

    log prefix "ZTA-RELAY-DROP: " flags all counter drop
  }

  chain output {
    type filter hook output priority 0; policy drop;

    oifname "lo" accept
    ct state established,related accept

    # Permit outbound writes only to the imaging archive and DNS resolvers
    ip daddr 10.20.140.20 tcp dport 2762 accept
    ip daddr { 10.20.1.10, 10.20.1.11 } udp dport 53 accept
    ip daddr { 10.20.1.10, 10.20.1.11 } tcp dport 53 accept

    log prefix "ZTA-RELAY-OUT-DROP: " flags all counter drop
  }
}
```

During the approved maintenance window, the team validates syntax, applies the ruleset, and verifies hit counters without interrupting patient imaging workflows:

```sh
sudo nft -c -f /etc/nftables.d/imaging-relay.nft
sudo nft -f /etc/nftables.d/imaging-relay.nft
sudo nft list table inet imaging_relay
sudo journalctl -k -g "ZTA-RELAY-DROP" --since "30 min ago"
```

At the Kubernetes tier supporting the new clinical portal, the team adds mutual TLS authentication between API services via a service mesh so compromised pods cannot spoof backend identities. Unapproved connections trigger immediate alerts in the centralized SIEM, and the exception record for the legacy imaging appliances links directly to the compensating proxy and gateway rules.

:::predict After a microsegmentation pilot, application logs show the payroll service needs one documented connection to the reporting tier. The proposed exception permits the entire subnet to reach all payroll ports. What should the change owner approve?
Approve a narrowly scoped rule for the identified source, destination, protocol, and required service, with an owner and review date. The wider subnet rule exceeds the observed dependency and increases lateral reach. Validate the narrow rule in monitor mode before enforcement.
:::

```oca-lab
{
  "id": "sx26b-segment-rollout",
  "type": "branch",
  "title": "Stage a microsegmentation change",
  "prompt": "Use observed application dependencies and rollback evidence to choose a safe enforcement sequence.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "A pilot flow log records one payroll-to-reporting connection. The draft permits all office clients to reach every payroll port. Which change is ready for validation?",
      "choices": [
        {
          "label": "Replace the broad draft with the documented source, destination, and service, then observe it in monitor mode.",
          "verdict": "best",
          "outcome": "Controlled evidence-based decision",
          "explain": "The rule follows measured dependency and monitor mode can reveal missed legitimate flows before enforcement.",
          "next": "release"
        },
        {
          "label": "Keep the broad rule because the pilot has not reported an outage.",
          "verdict": "avoid",
          "outcome": "Control gap remains",
          "explain": "No outage under a broad rule does not prove that the additional reach is necessary."
        }
      ]
    },
    "release": {
      "prompt": "The narrow rule has passed the agreed observation window with no denied business flow. How should enforcement proceed?",
      "choices": [
        {
          "label": "Enforce it across every site immediately and remove the rollback plan.",
          "verdict": "avoid",
          "outcome": "Control gap remains",
          "explain": "A global change increases blast radius and removes a recovery path."
        },
        {
          "label": "Enforce for the pilot group, verify application transactions and logs, and retain the documented rollback owner and trigger.",
          "verdict": "best",
          "outcome": "Controlled evidence-based decision",
          "explain": "A bounded rollout checks real behavior while preserving a controlled recovery decision."
        }
      ]
    }
  },
  "trademark": "Illustrative defensive administration exercise. CompTIA and SecurityX are trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with or endorsed by CompTIA."
}
```

:::warning Common pitfalls
- Attempting a big-bang network lockdown across the entire enterprise. Always pilot one protect surface in observe mode, validate flows, and expand incrementally.
- Writing microsegmentation rules solely against ephemeral IP addresses in cloud or container environments. Bind policies to workload identity, certificates, or verified labels instead.
- Treating initial authentication as sufficient for long-lived sessions. Continuous verification must re-evaluate posture, tokens, and risk while sessions remain active.
- Leaving legacy appliances flat on clinical or corporate VLANs because they cannot run agents. Wrap them in dedicated network segments behind inline proxies and hypervisor or switch ACLs.
- Forgetting outbound (egress) rules when deploying host or container segmentation. Inbound-only policies still allow unauthorized outbound channels and internal pivoting.
- Ignoring operational ownership of policy rules. When an application owner cannot approve flow changes, shadow exceptions accumulate and defeat microsegmentation.
:::

:::exam-lens Exam focus
- Apply protect-surface scoping (data, applications, assets, services) and passive flow discovery prior to policy enforcement.
- Select the appropriate microsegmentation layer (host agent, hypervisor, service mesh, proxy, or NAC) for cloud, server, and agentless legacy systems.
- Design continuous verification workflows that balance adaptive session responses against operational availability.
- Sequence a phased Zero Trust migration starting with identity, device posture, and high-value protect surfaces.
- Architect compensating controls and documented exceptions for legacy systems that cannot support modern Zero Trust protocols.
:::

## Summary

- Scope Zero Trust migrations around small protect surfaces and verified application flow maps.
- Bind microsegmentation rules to stable workload identities, labels, and certificates rather than volatile IP addresses alone.
- Combine initial authentication with continuous verification and proportionate responses such as step-up MFA or session revocation.
- Use observe-only rollouts and pillar-based maturity tracking to avoid disrupting critical operations.
- Protect legacy agentless equipment through network isolation, inline identity-aware proxies, and documented exception reviews.
