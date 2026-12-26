---
id: kcsa-l-041
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-6.2
lang: en
title: Threat modeling Kubernetes with structured frameworks
summary: Threat modeling Kubernetes with structured frameworks.
origin: ai-draft
sources:
- url: https://owasp.org/www-community/Threat_Modeling
  title: Threat Modeling (OWASP)
  checked: '2026-12-13'
  expect:
  - identify, communicate, and understand threats
  - What can go wrong?
- url: https://attack.mitre.org/resources/
  title: Get Started with ATT&CK (MITRE)
  checked: '2026-12-13'
  expect:
  - knowledge base of adversarial techniques
  - tactics
  - techniques
- url: https://kubernetes.io/docs/concepts/security/
  title: Security (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Concepts for keeping your cloud-native workload secure
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional health provider is preparing a new Kubernetes namespace for a patient scheduling service. A security review finds that the design diagram shows only the ingress and application Pods, while the service account, image build pipeline, secrets, API server, and database connection are missing. The platform team needs a repeatable way to find design threats, assign mitigations, and show that the controls were checked before the change window.
:::

## What you need to know

### A threat model is a decision aid

Threat modeling is a structured way to describe a system from a security perspective, identify undesirable events, and connect each event to a mitigation and evidence. It is not a scanner, a certification, or a promise that every possible attack has been found. The model helps a team focus analysis on assets and trust boundaries that matter. It should record the system in scope, assumptions, threats, mitigations, owners, and validation results. A model without owners and follow-up checks becomes stale documentation.

Begin with the assets. In a Kubernetes application these may include patient records, service credentials, image signing keys, cluster configuration, availability, and the integrity of deployment manifests. Name the actors and components that can read or change them. A public user reaches an ingress controller. The controller forwards to a Service and selected Pods. A Pod may call another Service, mount a Secret, and use a service account token to call the Kubernetes API. The CI runner publishes an image to a registry, and a deployment identity changes the workload. Those paths reveal where a compromise could cross from one trust zone to another.

A data-flow diagram is useful when it clearly marks processes, stores, flows, and trust boundaries. It can be a simple drawing rather than a specialized tool. Show which identity initiates each flow, what data crosses it, and which component enforces the decision. For Kubernetes, distinguish the control plane from nodes, tenant namespaces from platform services, and the build environment from the runtime cluster. Do not assume that a namespace is a strong security boundary by itself. Record the actual RBAC, network, admission, and node controls that support isolation.

### Frameworks answer different questions

STRIDE is a threat category mnemonic: spoofing, tampering, repudiation, information disclosure, denial of service, and elevation of privilege. A team can apply these categories to each relevant component or data flow. For example, a stolen deployment credential raises spoofing concerns, an altered manifest raises tampering concerns, missing audit evidence raises repudiation concerns, exposed environment variables raise information disclosure concerns, exhausted API capacity raises denial of service concerns, and an overpowered service account raises elevation of privilege concerns. The categories prompt investigation. They do not prove that a particular threat exists.

MITRE ATT&CK serves a different purpose. It is a knowledge base of adversary tactics and techniques based on observed behavior. Tactics describe an adversary's goal, while techniques describe ways to achieve that goal. Defenders use ATT&CK to structure threat intelligence, map detection coverage, and plan defensive testing. It is not a system design checklist and should not replace analysis of the application’s own trust boundaries. A team may use ATT&CK to ask whether its telemetry would reveal a behavior, then use a system model to locate where that behavior could affect the service.

Risk analysis follows identification. Estimate likelihood and impact using the organization’s agreed method, note uncertainty, and prioritize risks that affect critical assets or cross important trust boundaries. Avoid giving an unexplained numeric score a false sense of precision. The decision should explain why a mitigation is proportionate, who accepts any remaining risk, and what condition triggers reassessment. Threat models need review after significant feature, architecture, infrastructure, or incident changes.

### Connect threats to Kubernetes controls

A threat statement should be concrete and testable. “The cluster is insecure” is not actionable. “A compromised frontend Pod can read the namespace’s payment Secret because its service account can list Secrets” identifies an asset, path, weakness, and consequence. The control could reduce permissions to the specific API verbs and resources required, remove unnecessary token mounting, and verify that the application still works. A separate network control might restrict paths to the payment service, but it does not repair excessive API permissions. Layered controls address different paths.

For a proposed workload, consider image origin and integrity, admission decisions, Pod security settings, service account permissions, network reachability, secret handling, audit events, node exposure, and recovery. Each control should map to a threat and a verification step. For example, if the concern is a container gaining host access, inspect the Pod security context and admission policy. If the concern is a malicious image update, verify that the deployment references an approved digest and that the image pipeline evidence corresponds to that digest. The threat model helps the team choose relevant checks rather than run an undirected checklist.

### Framework comparison

| Method | Main question it helps answer | Useful Kubernetes application | Limitation |
|---|---|---|---|
| STRIDE | What classes of threat could affect this component or flow? | Review API calls, secrets, image updates, and availability paths | Categories need system context and do not assign risk automatically |
| MITRE ATT&CK | What adversary behaviors should detection or response cover? | Map observed behaviors to telemetry and defensive tests | Does not model the application’s complete architecture |
| Data-flow threat model | Where do assets cross processes or trust boundaries? | Trace ingress, service accounts, API calls, and data stores | Diagrams become misleading if identities or flows are omitted |
| Risk register | Which threats need treatment, acceptance, or monitoring first? | Track owner, severity rationale, control, and evidence | Scores are weak when assumptions and impact are hidden |

## How it works in practice

The team scopes the review to the scheduling namespace, its ingress, deployment pipeline, cluster API access, and the database connection. It lists patient records, deployment credentials, and availability as protected assets. It records assumptions: the cluster control plane is operated by the platform team, the registry is shared, and the CI runner can publish images. It then draws a flow from source commit through CI and registry to the Kubernetes Deployment, and from ingress through the application to the database.

For each boundary, the reviewer asks what can go wrong. A STRIDE pass identifies a deploy credential used by an unauthorized actor, a changed image tag, a missing audit trail for a privileged action, a Secret exposed to a broad service account, resource exhaustion, and a workload that gains additional permissions. These are candidate threats, not conclusions. The team checks role bindings, Pod specifications, admission configuration, and network policy to determine which paths are actually open.

A compact record might look like this:

```text
Threat: Frontend workload reads payment Secret through Kubernetes API
Asset: Payment database credential
Path: Pod token -> API server -> Secret object
Precondition: Service account can list Secrets in namespace
Treatment: Remove list permission; mount only required Secret through workload spec
Owner: Application platform lead
Evidence: RBAC review and negative authorization check in staging
Revisit: Any service account or namespace permission change
```

The reviewer does not put real credentials in the model. The evidence should be safe to share with the change approvers. The team confirms the control in a non-production environment, captures the result, and checks that expected application behavior remains. It then reviews residual risk with the service owner. If a necessary control is deferred, the exception has an owner and an expiry or review trigger.

The model is stored with the service’s design record and linked to the change request. During implementation, a new external controller is added. That change creates a new process and new trust relationship, so the model is updated before launch. After deployment, security telemetry and incident findings can reveal incorrect assumptions. The model is then revised and the relevant mitigations retested. This lifecycle use is more valuable than treating the exercise as a one-time approval artifact.

### Reconstruct a configuration change

A threat review for an internal analytics service lists a public ingress, a workload identity, a mounted configuration Secret, and an administrator who can change admission policy. The team initially records only external attackers as a threat. A recent ticket shows an authorized deployment change accidentally exposed a debug endpoint, while no evidence indicates an external intrusion. The model should include mistakes and privileged changes as well as hostile external actors. Map each asset and trust boundary to a plausible threat, then choose controls that address the path, such as restricting ingress and reviewing policy changes. Keep the incident fact separate from hypothetical scenarios so the team does not overstate what occurred.

:::predict Which threat category is supported by the debug endpoint ticket, and how should it affect the model?
The ticket supports an accidental configuration error by an authorized actor, not evidence of external intrusion. Add that failure mode to the model and map it to ingress restrictions and reviewed policy changes while keeping confirmed incident facts distinct from scenarios.
:::

:::warning Common pitfalls
- **Starting with a threat list before defining scope.** First identify assets, components, actors, data flows, and boundaries so the analysis stays relevant.
- **Treating a namespace as proof of tenant isolation.** Examine actual authorization, admission, network, and node controls.
- **Using STRIDE as a severity score.** It categorizes possible threats. Apply the organization’s risk method separately.
- **Using ATT&CK as a complete design model.** Use it to organize adversary behavior and detection coverage, then use architecture-specific analysis for system paths.
- **Recording mitigations without evidence.** Name the owner and the test, review, or telemetry that demonstrates the control works.
- **Leaving the model unchanged after architecture changes.** Revisit it when new flows, identities, components, or incidents alter assumptions.
:::

:::exam-lens Exam focus
- Explain how threat models connect system scope, assumptions, threats, mitigations, and validation.
- Choose STRIDE when categorizing possible threat types around components or flows.
- Choose ATT&CK when organizing adversary behaviors, threat intelligence, or detection coverage.
- Identify Kubernetes trust boundaries and trace identities and protected data across them.
- Distinguish a candidate threat from a verified weakness and a tested mitigation.
:::

## Summary

- Threat modeling turns an architecture and its assumptions into a prioritized security work plan.
- Kubernetes models should include identities, control-plane interactions, workloads, data stores, build systems, and trust boundaries.
- STRIDE prompts threat categories; ATT&CK organizes observed adversary behavior.
- A threat record is useful when it names the asset, path, treatment, owner, and evidence.
- Update and validate the model as the service and its operating environment change.
