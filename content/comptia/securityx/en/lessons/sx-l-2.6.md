---
id: sx-l-2.6
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-2.6]
lang: en
title: "Zero Trust architecture principles and logical components"
summary: "Design Zero Trust architectures using NIST SP 800-207 tenets, policy engine and enforcement points, control and data plane separation, and deployment patterns."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "NIST SP 800-207, Zero Trust Architecture"
    checked: 2026-12-22
    expect: ["Zero Trust Architecture"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/a/final
    title: "NIST SP 800-207A, A Zero Trust Architecture Model for Access Control in Cloud-Native Applications in Multi-Cloud Environments"
    checked: 2026-12-22
    expect: ["Zero Trust Architecture"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls"
    checked: 2026-12-22
    expect: ["Security and Privacy Controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A financial services firm operates three regional offices and supports remote staff connecting through a legacy VPN concentrator. Once authenticated to the VPN, every laptop lands on a flat corporate subnet with direct reachability to internal file shares, HR portals, and database management ports. An internal audit flags the lack of per-resource authorization and device posture validation. The security architect is tasked with drafting a Zero Trust Architecture (ZTA) blueprint grounded in NIST SP 800-207 before requesting multi-year engineering funding.
:::

## What you need to know

### Core tenets of Zero Trust (NIST SP 800-207)

Zero Trust shifts protection away from static, network-based perimeters toward individual assets, users, workflows, and data. Location on an office LAN or VPN subnet never confers implicit trust. NIST SP 800-207 defines seven tenets that anchor every ZTA design:

1. All data sources and computing services are considered resources.
2. All communication is secured regardless of network location.
3. Access to individual enterprise resources is granted on a per-session basis.
4. Access to resources is determined by dynamic policy, including identity, application state, and behavioral attributes.
5. The enterprise monitors and measures the integrity and security posture of all owned and associated assets.
6. All resource authentication and authorization are dynamic and strictly enforced before access is allowed.
7. The enterprise collects as much information as possible about the current state of assets, infrastructure, and communications to improve security posture.

Notice that Zero Trust is an architectural strategy, not a single vendor appliance. You cannot buy a firewall and declare the organization Zero Trust. The architecture coordinates identity management, endpoint telemetry, encryption, policy automation, and centralized logging around every resource access request.

### Control plane versus data plane

A foundational ZTA design principle separates the control plane from the data plane. All authentication, posture checks, policy calculations, and session approvals travel over the control plane. Actual application traffic flows over the data plane only after the control plane grants an explicit, time-bound decision.

This separation protects protected resources from unauthenticated probing. A subject must first authenticate and satisfy policy before learning the internal address or establishing a session to the target service. When a device's posture degrades mid-session, the control plane revokes authorization and instructs the enforcement layer to terminate the data plane connection.

### Core logical components

NIST SP 800-207 divides the policy decision point (PDP) into two logical functions, paired with a separate policy enforcement point (PEP):

- Policy Engine (PE): the ultimate decision-maker. It runs the trust algorithm to grant, deny, or revoke access using enterprise policy and external inputs such as identity state, device health, threat intelligence, and activity logs.
- Policy Administrator (PA): creates or shuts down the communication path between subject and resource. Once the PE decides, the PA sends commands or session-specific credentials to the PEP to open or close the channel.
- Policy Enforcement Point (PEP): enables, monitors, and terminates connections between a subject and an enterprise resource. The PEP never makes independent trust decisions; it enforces instructions from the PA.

Supporting data sources feed the PE without sitting directly in the user data path. These include Continuous Diagnostics and Mitigation (CDM) systems for device compliance, threat intelligence feeds, identity management systems, public key infrastructure (PKI), SIEM and activity logs, industry compliance rules, and data access policies. Each input improves accuracy, though architects must define fallback behavior if an input source becomes temporarily unreachable.

### Trust algorithm design choices

The trust algorithm evaluates whether a request should succeed. Criteria-based algorithms check deterministic rules (for example, valid certificate plus compliant OS version plus assigned role). Score-based algorithms assign weights to signals and compare the combined score against a resource risk threshold.

Architects also choose between singular and contextual evaluation. A singular algorithm evaluates each request independently, which is simpler to scale and debug. A contextual algorithm factors in recent subject history, peer behavior, and prior failed attempts, offering stronger anomaly detection at the cost of higher state management and tuning effort.

### ZTA deployment approaches

NIST SP 800-207 describes three main ways to deploy the core components depending on existing infrastructure and application mix:

| Deployment approach | How PEP connects | Best fit | Primary trade-off |
|---|---|---|---|
| Enhanced Identity Governance (EIG) | Policies enforce at resources or identity-aware proxies using user and device identity | SaaS-heavy or cloud-first organizations | Requires mature identity lifecycle and consistent SSO adoption |
| Microsegmentation | Local host agents, hypervisor firewalls, or service proxies sit beside each resource | Internal data centers and multi-tier enterprise apps | Policy authoring complexity increases with dynamic workloads |
| Network Infrastructure / Software-Defined Perimeter (SDP) | Client agent connects to a controller (PA), which provisions an encrypted tunnel to a gateway (PEP) | Remote workforce replacing broad VPN access | Legacy apps or unmanaged devices may require clientless gateways |

NIST SP 800-207A extends these concepts to cloud-native microservices and multi-cloud environments, highlighting how service meshes, workload identities, and sidecar proxies implement PEPs between east-west services without relying on flat VPC or cluster subnets.

## How it works in practice

The financial firm replaces its flat VPN for the HR and treasury applications with an identity-aware access gateway acting as the PEP. Each request flows through a strict sequence before reaching the target application:

```text
[User + Managed Laptop]
        |
        | 1. TLS request with device cert + SSO assertion
        v
[Policy Enforcement Point (PEP / Access Gateway)]
        |
        | 2. Control-plane authorization query
        v
[Policy Administrator (PA)] <---> [Policy Engine (PE)]
                                        ^
                                        | 3. Evaluate inputs:
                                        |    - IdP role & MFA assurance
                                        |    - CDM device posture
                                        |    - Threat intel & session risk
                                        v
                          [Grant / Deny / Step-up MFA]
        |
        | 4. Issue short-lived session token (if allowed)
        v
[PEP forwards encrypted data-plane session to HR App]
```

To document policy rules consistently before implementing them in the firm's policy platform, the architect encodes a declarative authorization decision rule:

```rego
package zta.treasury

default allow := false

allow if {
  input.subject.authenticated == true
  input.subject.mfa_phishing_resistant == true
  "treasury-analyst" in input.subject.roles
  input.device.managed == true
  input.device.disk_encrypted == true
  input.device.patch_compliant == true
  input.context.risk_level != "high"
  input.resource.app == "treasury-portal"
}
```

The team validates the policy offline against test payloads representing compliant employees, unpatched laptops, and unauthorized contractors before turning on enforcement in audit-only mode:

```sh
# Test policy decision against a compliant request
opa eval -d treasury.rego -i request-compliant.json "data.zta.treasury.allow"

# Test policy decision against an unpatched device request
opa eval -d treasury.rego -i request-unpatched.json "data.zta.treasury.allow"
```

Once audit-only logs confirm that legitimate workflows succeed with zero unexpected denials, the architect moves the treasury portal to enforcement mode and retires the legacy flat VPN route to that subnet.

:::predict A remote employee has a valid device certificate, but the device is out of compliance and the requested application contains sensitive payroll data. Should the policy engine grant access based on the certificate alone?
No. The certificate is one input to the access decision. The policy engine should evaluate identity, device state, resource sensitivity, and current context, then instruct the policy enforcement point to deny or constrain access until required posture is restored.
:::

:::warning Common pitfalls
- Treating Zero Trust as a single product purchase. Effective ZTA integrates identity, endpoint posture, encryption, segmentation, and telemetry across multiple systems.
- Confusing the PEP with the PE. Putting complex trust logic inside distributed gateways without a centralized Policy Engine creates policy drift and inconsistent access decisions.
- Allowing a failed CDM or threat feed to fail open for sensitive systems. Define explicit fail-closed versus grace-period behavior based on asset criticality.
- Relying on network location as a primary trust attribute. An office IP address still requires authentication, encryption, and resource-level authorization.
- Overlooking non-human identities and service-to-service traffic. APIs, batch jobs, and microservices require cryptographic identity and session policy just like human users.
- Enabling strict enforcement before observing baseline traffic in audit mode. Premature blocking disrupts legitimate business workflows and drives pressure for permanent policy bypasses.
:::

:::exam-lens Exam focus
- Identify and apply the seven NIST SP 800-207 tenets when evaluating legacy perimeter designs against Zero Trust requirements.
- Distinguish the responsibilities of the Policy Engine (PE), Policy Administrator (PA), and Policy Enforcement Point (PEP).
- Explain why separating the control plane from the data plane prevents unauthorized reachability and enables mid-session revocation.
- Compare criteria-based versus score-based and singular versus contextual trust algorithms.
- Select among Enhanced Identity Governance, microsegmentation, and SDP/network infrastructure deployments based on workload and user constraints.
:::

## Summary

- Zero Trust removes implicit trust based on network location and enforces dynamic, per-session authorization for every resource.
- The control plane evaluates identity, posture, and context before the data plane permits encrypted application traffic.
- The PE decides, the PA brokers or closes the session path, and the PEP enforces access directly in front of the resource.
- Trust algorithms combine policy rules with telemetry from CDM, IdP, PKI, threat intelligence, and audit logs.
- Choose EIG, microsegmentation, or SDP patterns according to whether resources live in SaaS, data centers, or cloud-native platforms.
