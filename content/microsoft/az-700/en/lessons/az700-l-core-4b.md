---
id: az700-l-core-4b
exam: az-700
exam_version: "Skills measured as of July 27, 2026"
objective_ids: [az700-core-4]
lang: en
title: "Apply DDoS protection and assess network security findings"
summary: "Verify DDoS protection scope and distinguish attack telemetry from Defender for Cloud posture recommendations and modeled attack paths."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/ddos-protection/ddos-protection-overview
    title: "Azure DDoS Protection overview (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["provides enhanced DDoS mitigation features to defend against DDoS attacks"]
  - url: https://learn.microsoft.com/en-us/azure/defender-for-cloud/secure-score-security-controls
    title: "Secure score and security controls (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["The secure score aggregates security findings into a single score"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A public ticketing service experiences a large volume of inbound traffic during a scheduled event. The network team needs to confirm whether DDoS protection is configured, where to review attack telemetry, and how to prioritize separate Defender for Cloud findings about exposed network resources. The security manager wants evidence that distinguishes attack mitigation from posture recommendations.
:::

## What you need to know

### DDoS protection is an availability control

Azure DDoS Protection helps protect public-facing resources in virtual networks against distributed denial-of-service attacks. DDoS Network Protection is associated with a virtual network and protects eligible public IP resources in that network. The protection plan and network association must be part of the design. A public endpoint's existence alone does not demonstrate that the intended protection is active.

DDoS protection focuses on availability during network-layer attacks. It is not an application firewall, identity control, or replacement for secure application design. A web application firewall addresses HTTP application-layer threats through its own policies and rules. Network security groups filter traffic according to configured rules. These services address different threat layers and can be used together.

When protection is enabled, Azure monitors traffic patterns and applies mitigation when it detects an attack. Operators should know which virtual network and public IP resources are in scope, how to view attack telemetry and mitigation reports, and who receives alerts. A tabletop exercise should validate the incident contacts and the application team's response steps. Do not equate a configured plan with a tested incident process.

### Read Defender for Cloud findings as posture evidence

Microsoft Defender for Cloud provides recommendations and security posture context across cloud resources. Secure Score summarizes posture against recommendations and security controls. A network-related recommendation points to a configuration gap or improvement opportunity. It does not mean an active DDoS attack is occurring. Prioritize a recommendation by exposure, business criticality, exploitability and remediation impact, then assign an owner and due date.

Attack path analysis identifies paths that could allow an attacker to reach a high-value resource by combining relevant security conditions. The path helps teams understand how a configuration issue contributes to risk. Review the nodes and edges, validate that the resources and relationships are current, and identify the specific remediation that breaks the path. An attack path is a risk analysis result, not evidence that an attacker has traversed it.

Cloud Security Explorer lets security teams query and investigate cloud security posture and resource relationships. Use it to identify resources that match a risk question, such as publicly exposed assets connected to sensitive data. It complements recommendations and attack paths by supporting resource discovery and investigation. Validate scope, subscription selection and permissions before interpreting an empty result as proof that no resource is exposed.

### Keep operational signals separate

DDoS telemetry answers whether protection detected or mitigated an attack and how the protected resource behaved. Defender recommendations answer whether a resource's configuration meets a security control or best practice. Attack paths show a modeled route through conditions that can increase risk. Cloud Security Explorer supports queries over posture relationships. These are related security views, but their evidence and response actions differ.

A strong operational workflow ties each finding to a control owner. Network operations owns protection scope, telemetry and availability response. The cloud security team owns posture triage and risk prioritization. The application owner validates user impact and recovery. Each team should use timestamps, resource identifiers and incident references to correlate evidence without treating a score change as an outage alert.

## How it works in practice

Before a ticket launch, the company inventories the public IP resources that front its application. The network engineer verifies that the relevant VNet is associated with the intended DDoS Network Protection configuration and that the public IP resources are in scope. The team confirms access to monitoring views and tests the alert route with a nonproduction notification. The event runbook names the people who will examine attack telemetry and communicate with the application team.

During a traffic event, the operator checks the DDoS monitoring data and service health signals for the protected resources. If mitigation is reported, the incident record captures the affected public IP, start and end times, observed impact, and mitigation details. Application logs and the WAF's own telemetry help determine whether legitimate requests are also affected. Network DDoS protection does not explain every 5xx response or application slowdown.

In a separate posture review, Defender for Cloud shows a network recommendation for a management endpoint exposed more broadly than required. The reviewer checks its scope, owner and remediation path. An attack path links that endpoint to a sensitive workload through an identity or network relationship. The team removes unnecessary exposure, validates the path is no longer present, and records the recommendation status. The remediation should be tested for operational impact before production rollout.

For a broader search, a security analyst queries Cloud Security Explorer for resources matching a defined exposure condition. The analyst records the query criteria and subscription scope, then validates representative results against the resource configuration. This avoids overclaiming based on a query that omitted a subscription or used an overly narrow condition.

| Evidence source | What it can establish | Response owner |
| --- | --- | --- |
| DDoS monitoring and mitigation reports | Protection activity and affected public resource during an event | Network operations |
| Defender for Cloud Secure Score | Posture recommendations and security control status | Cloud security and resource owner |
| Attack path analysis | A modeled path that increases risk to a resource | Security architecture and owners along the path |
| Cloud Security Explorer | Resources and relationships matching an investigation query | Cloud security analyst |
| WAF logs | Application-layer request inspection and rule outcomes | Application security |

:::predict A public application IP belongs to a VNet associated with DDoS Network Protection, but Defender for Cloud also shows a recommendation and an attack path to a sensitive workload. Does this prove an active attack, and what should each team check?
No. DDoS monitoring and mitigation telemetry is the evidence for a live network-layer event. The recommendation describes a posture gap, while the attack path models linked conditions that could increase risk. Network operations should verify the protected VNet and public resource scope and inspect event telemetry for the incident window. Cloud security should validate the recommendation, path nodes, resource relationships, and subscription scope, then assign a targeted remediation. The application owner should correlate service impact with application and WAF logs. A posture finding may deserve prompt remediation even when there is no active attack, but it should not be reported as proof of compromise. After a controlled configuration change, review whether the modeled path is gone and whether service behavior remains healthy.
:::
```oca-lab
{
  "id": "az700-core4b-risk-triage-v1",
  "type": "branch",
  "title": "Triage network risk evidence",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "A Defender for Cloud attack path names a public management endpoint and a sensitive workload. What should you verify before calling this an incident?",
      "choices": [
        {
          "label": "Declare compromise from the path result alone.",
          "verdict": "avoid",
          "outcome": "The incident claim is unsupported by runtime evidence.",
          "explain": "A modeled relationship does not establish that an attacker used it."
        },
        {
          "label": "Validate the current resources, relationships, and subscription scope.",
          "verdict": "best",
          "outcome": "The team knows whether the modeled path still applies.",
          "explain": "Attack path analysis models risk conditions and is not proof of traversal.",
          "next": "signal"
        }
      ]
    },
    "signal": {
      "prompt": "The path is confirmed, and the service reports a traffic spike. Which evidence should network operations use to assess DDoS mitigation activity?",
      "choices": [
        {
          "label": "Review DDoS monitoring and mitigation telemetry for the protected public IP and time window.",
          "verdict": "best",
          "outcome": "The team can assess protection activity and resource impact.",
          "explain": "DDoS telemetry reports network-layer detection and mitigation for resources in scope."
        },
        {
          "label": "Use Secure Score as the live attack signal.",
          "verdict": "avoid",
          "outcome": "Posture evidence is mistaken for runtime telemetry.",
          "explain": "Secure Score summarizes recommendations and control status."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating DDoS protection as a web application firewall. They address different traffic layers and signals.
- Assuming every public IP in the subscription is protected. Verify the VNet association and resource scope.
- Reading a Defender recommendation as evidence of an active attack. It reports posture, not live attack traffic.
- Treating an attack path as proof of compromise. It models risk relationships and calls for validation and remediation.
- Interpreting a higher Secure Score as proof that a service is healthy. Posture and runtime availability are different measures.
- Trusting an empty Cloud Security Explorer result without checking query scope and permissions.
:::

:::exam-lens Exam focus
- Select DDoS Network Protection for network-layer availability protection of in-scope public resources.
- Distinguish DDoS mitigation from WAF inspection and NSG filtering.
- Interpret Secure Score and recommendations as posture evidence.
- Use attack path analysis to understand linked risk conditions, not to assert compromise.
- Use Cloud Security Explorer to query resource relationships and verify the search scope.
:::

## Summary

- DDoS protection addresses network-layer availability attacks for resources in scope.
- WAF, NSGs and DDoS protection cover different controls and evidence.
- Defender for Cloud recommendations and Secure Score describe security posture.
- Attack paths model risk relationships and guide targeted remediation.
- Cloud Security Explorer supports scoped investigation of resources and their relationships.
