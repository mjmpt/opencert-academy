---
id: sx-l-2.1
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-2.1]
lang: en
title: "Place controls in a resilient system design"
summary: "Choose control locations, redundancy, scaling, and recovery behavior that protect service boundaries without creating an avoidable failure point."
origin: ai-draft
sources:
  - url: https://www.comptia.org/en-us/certifications/securityx/
    title: "CompTIA SecurityX certification page"
    checked: 2026-12-19
    expect: ["SecurityX (V5) exam objectives summary"]
  - url: https://csrc.nist.gov/pubs/sp/800/160/v1/r1/final
    title: "NIST SP 800-160 Vol. 1 Rev. 1, Engineering Trustworthy Secure Systems"
    checked: 2026-12-19
    expect: ["Engineering Trustworthy Secure Systems"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls"
    checked: 2026-12-19
    expect: ["Security and Privacy Controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional credit union is replacing a single web server with a customer portal that must stay available during routine maintenance and a local equipment failure. Its first design puts every security device in one network path and sends all application traffic through one gateway. The infrastructure lead asks for a design review before ordering equipment. The security architect must place controls by function, remove single points of failure, and preserve clear recovery behavior.
:::

## What you need to know

### Begin with service requirements and traffic flows

Resilient design starts with a service boundary and its requirements. Identify users, applications, data stores, external providers, administrative paths, and recovery dependencies. Record confidentiality and integrity needs alongside availability targets. A design that stays online but exposes account data does not meet the service requirement. A highly restrictive control that blocks legitimate transactions during a provider outage also harms the service.

Draw the expected traffic paths. A customer request may pass through a content delivery network, a web application firewall, a reverse proxy or load balancer, an application tier, and a data service. Administrative access may use a separate management path. Outbound calls to third-party services can use a controlled egress route. Place each control where it can observe or enforce the traffic it is meant to govern.

Avoid inserting controls without knowing their role. More devices can add latency, failure modes, and operational work. A control should have a defined policy owner, configuration process, logging destination, health check, and failure response. The architecture record should show which system owns each function and what happens when that component is unavailable.

### Match network controls to their function

A **firewall** enforces network traffic policy between interfaces or zones. Rules should reflect approved communication needs and have an owner and review process. Network segmentation reduces which systems can communicate directly. It does not replace identity controls inside an allowed zone.

An **intrusion detection system (IDS)** observes selected traffic or events and raises alerts. An **intrusion prevention system (IPS)** sits inline and can block traffic under configured conditions. Inline enforcement can reduce exposure, but a poor rule or unavailable appliance can interrupt valid traffic. For a critical path, the team must choose a documented failure mode, test it, and monitor both device health and policy changes.

A **web application firewall (WAF)** applies web-request controls at an application boundary. It can add a layer in front of an application, but it does not replace application access decisions, secure development, or network segmentation. A **reverse proxy** accepts requests on behalf of internal services and can help centralize routing and certificates. An outbound **proxy** mediates client requests to external destinations. They face different traffic directions and support different policy needs.

An **API gateway** provides a managed entry point for API clients. It can centralize functions such as routing, authentication integration, quotas, and request logging. It does not prove that the application correctly authorizes each user for each object. **Network access control (NAC)** can apply access policy to devices joining a network, using organization-defined identity and device conditions. **VPN** services create protected connectivity for remote or site-to-site access, but a VPN connection does not automatically grant application authorization.

Passive taps and collectors can help route telemetry to monitoring systems. Their placement should preserve the traffic path and provide the intended visibility. A monitoring appliance that receives no useful events or loses data during congestion creates false confidence. Document coverage and the owner who checks it.

### Design for failure and recovery

Redundancy can reduce dependence on one component, but only when the alternate path works and is maintained. Two gateways on the same power source or configuration repository may share a failure. Review power, network, identity, software, geographic, and administrative dependencies. A health check should reflect whether the service is able to perform its required function, not only whether a host responds.

A **load balancer** distributes requests across eligible service instances. It can help capacity and availability when health checks, session behavior, certificates, and data dependencies are designed consistently. It cannot make a database or identity provider available if that dependency remains a single point of failure. Failover needs an explicit trigger and a tested way to return to the primary path.

**Vertical scaling** increases resources assigned to one system. It can be simpler for software that cannot distribute work, but it retains a dependency on that system. **Horizontal scaling** adds instances and can spread capacity across failure zones, but applications need compatible configuration, data consistency, and session handling. The choice depends on workload behavior, cost, recovery expectations, and the team's ability to operate the design.

Persistence affects recovery and scaling. A stateful component stores session or business state locally. Replacing it may require data replication or recovery from a known copy. A stateless service keeps durable state in a separate managed store, which can make instances easier to replace, but the store and network path become critical dependencies. Neither pattern is automatically secure or available. Map the state, protect it, and test restoration.

Geography matters for latency, failure isolation, customer commitments, and data handling rules. Replicating data to another region can improve recovery options while creating additional access, retention, and residency obligations. Select locations with business and legal owners. Test the failover path and verify that logs, keys, identities, and provider limits support it.

### Keep integrations and control ownership clear

Interfaces between services create operational dependencies. Use defined identities, approved protocols, limited data exchange, and a named owner for each integration. Document rate or capacity assumptions, timeouts, retry behavior, and what the user sees when a dependency fails. Repeated retries can make an already impaired service worse, so use bounded retry behavior and a clear circuit or fallback response where the platform supports it.

Interoperability affects how control evidence and operational actions move between products. Confirm that logs can reach the monitoring service, alerts have an owner, and incident responders can access the required management plane during an outage. Avoid a design where all administration depends on the same failing identity service without a separately protected recovery process.

## How it works in practice

The credit union's portal has a public web tier, an application tier, a customer database, and a third-party identity service. The design review draws each request and administrative flow before choosing where components sit.

1. Put the public entry point behind a managed edge service and WAF. Route approved requests through redundant reverse proxies to the application tier.
2. Place the application and data services in separate network zones. Permit only the documented application-to-data communications.
3. Keep administrative access on a restricted management path with named identities and separate approval. Do not reuse the customer request path for routine administration.
4. Send network, application, identity, and control health events to a monitored collection service. Assign an owner to check missing sources and alert delivery.
5. Run multiple application instances across failure domains. Confirm that session state and customer data are available through the selected design.
6. Document how the service behaves when the identity provider, WAF, gateway, database, or monitoring path is unavailable. Decide which failures should stop transactions and which allow a bounded fallback.
7. Test failover and restoration during an approved exercise. Capture service health, data consistency, alert delivery, and the return to normal operation.

The design decision record might state:

```text
Service: Customer portal
Requirement: Preserve account data and restore transaction access within the approved window
Public path: Edge service, WAF, redundant reverse proxies, application tier
Data path: Application identity to customer database in a separate zone
Admin path: Restricted management access with named operators
Failure decision: Stop account changes if authoritative identity or data state is uncertain
Evidence: Failover result, data reconciliation, monitoring coverage, rollback record
```

This record makes trade-offs visible. It also gives operations a basis for reviewing a later change without assuming that adding another appliance automatically improves resilience.

## Comparison table

| Component or pattern | Primary role | Design concern | Not a substitute for |
|---|---|---|---|
| Firewall | Enforce allowed network flows | Rule ownership, zone boundaries, failover | Application authorization |
| IDS | Observe activity and alert | Coverage, event delivery, alert response | Inline traffic blocking |
| IPS | Enforce inline traffic decisions | False blocks, health, defined failure mode | Secure application design |
| WAF | Apply web request controls at an application boundary | Tuning, latency, protected application path | Identity and object-level authorization |
| Reverse proxy | Route inbound requests to internal services | Redundancy, certificate and routing ownership | Outbound access policy |
| API gateway | Manage API entry and shared API functions | Client identity, quotas, logging, availability | Application business authorization |
| Horizontal scaling | Add service instances | Shared state, consistency, health checks | Dependency recovery |
| Vertical scaling | Increase resources on one instance | Capacity ceiling and instance dependency | High availability by itself |

:::predict A design review lists encrypted storage and centralized logging for a claims service. The data owner says the service also exports daily reports to a managed analytics tenant, but that flow is absent from the architecture record. Can the design be approved based on the listed controls?
Not yet. The unrecorded export leaves the data boundary and responsibility model incomplete. Confirm report contents, destination, receiving owner, access path, retention, and provider responsibilities. Then determine whether encryption and monitoring cover that flow. Approval should cite the completed data-flow record and evidence for the relevant safeguards.
:::

:::warning Common pitfalls
- Putting every control on one device or power path. Identify shared failure domains and design alternatives.
- Treating a VPN or gateway login as application authorization. Apply the service's own identity and access policy.
- Assuming an IDS blocks traffic. Detection and inline prevention have different failure and response behavior.
- Adding a load balancer without checking data, identity, or session dependencies. Test the complete service path.
- Replicating data without checking residency, access, key management, and retention duties. Include governance owners in location decisions.
- Failing to define what happens during a control outage. State whether the service fails closed, fails open for a bounded function, or uses an approved fallback.
:::

:::exam-lens Exam focus
- Place network and application controls according to traffic direction and the boundary they protect.
- Compare detection with inline prevention and account for availability effects.
- Identify single points of failure across power, networks, identity, data, and administration.
- Choose vertical or horizontal scaling based on state, workload, and operating capability.
- Verify that recovery restores service, data consistency, monitoring, and control ownership.
:::

## Summary

- Resilient architecture starts with service, data, identity, and recovery requirements.
- Each control needs a defined position, owner, policy, health signal, and failure behavior.
- Redundancy helps only when alternate paths do not share the same critical dependency.
- Scaling and persistence choices affect recovery as well as capacity.
- Test the end-to-end service and control behavior during planned recovery exercises.
