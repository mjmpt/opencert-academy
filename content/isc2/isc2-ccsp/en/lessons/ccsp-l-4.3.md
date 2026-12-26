---
id: ccsp-l-4.3
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-4.3]
lang: en
title: "Applying the secure SDLC in the cloud: threat modeling, secure coding and configuration management"
summary: "How to apply the secure SDLC to cloud applications: cloud-specific risks, threat modeling with STRIDE, DREAD, ATASM and PASTA, avoiding common vulnerabilities, secure coding standards such as ASVS and SAFECode, and software configuration management and versioning."
origin: ai-draft
sources:
  - url: https://owasp.org/www-community/Threat_Modeling
    title: "OWASP Threat Modeling"
    checked: 2026-11-24
    expect: ["threat model"]
  - url: https://owasp.org/www-project-application-security-verification-standard/
    title: "OWASP ASVS"
    checked: 2026-11-24
    expect: ["asvs"]
  - url: https://csrc.nist.gov/pubs/sp/800/218/final
    title: "NIST SP 800-218, SSDF"
    checked: 2026-11-24
    expect: ["secure software development framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A healthcare startup is building a telemedicine platform on a public cloud: video calls, prescriptions and patient records. Before the first line of production code, the security lead wants the team to understand the cloud-specific risks, run a threat model, agree on secure coding standards and set up configuration management so every change is traceable. The developers ask which threat modeling method to use and how much process is enough.
:::

## What you need to know

### Cloud-specific risks to consider

The outline highlights risks that apply to cloud development:

- **Shared technology issues**: vulnerabilities in shared infrastructure (hypervisors, CPUs, multi-tenant services) can affect isolation.
- **CSP insider threats**: provider staff with privileged access.
- **Lack of visibility and control**: customers cannot see or control all layers; logging and assurance are limited to what the provider offers.
- **Legal and jurisdiction issues**: data location, foreign access laws, cross-border transfers.
- Others: management plane exposure, misconfiguration, API abuse, dependency on provider services.

### Threat modeling methods

| Method | What it is | Use |
|---|---|---|
| STRIDE | Categories of threats: Spoofing, Tampering, Repudiation, Information disclosure, Denial of service, Elevation of privilege | Systematically finding threats per component or data flow |
| DREAD | Rating model: Damage, Reproducibility, Exploitability, Affected users, Discoverability | Ranking threats (subjective, used less today) |
| ATASM | Architecture, Threats, Attack Surfaces, Mitigations | Structured walk-through from architecture to mitigations |
| PASTA | Process for Attack Simulation and Threat Analysis, a seven-stage risk-centric method | Business-aligned, attacker-focused analysis for critical systems |

A practical approach: draw a data flow diagram with trust boundaries, apply STRIDE to each element and flow, rate threats with a simple likelihood-impact scale, and record mitigations and owners. Use PASTA for systems where business impact and attacker simulation justify the effort.

### Avoiding common vulnerabilities

Use secure frameworks and libraries (parameterized queries, output encoding, CSRF protection), validate input, enforce authorization on the server for every request, manage sessions securely, handle errors without leaking details, and keep dependencies updated. Map these to OWASP Top 10 and API Top 10 categories.

### Secure coding standards

- **OWASP ASVS** provides verification requirements usable as coding and review standards.
- **SAFECode** (Software Assurance Forum for Excellence in Code) publishes fundamental practices for secure software development from industry experience.
- Language-specific guides and linters enforce rules automatically.

### Software configuration management and versioning

**Software configuration management (CM)** tracks and controls changes to code, configuration and infrastructure definitions:

- All code and infrastructure in **version control** with protected branches and reviews.
- **Semantic versioning** of releases; tags tie deployments to exact code.
- **Build reproducibility** and **artifact signing**.
- Configuration baselines and change records; environment configuration stored as code with secrets in a vault.
- Traceability from requirement to commit to release to deployment.

### Lightweight threat modeling in practice

Teams often avoid threat modeling because they imagine long workshops and thick documents. A lightweight version fits in an hour for most features: draw the data flow on a whiteboard, mark the trust boundaries, ask the four questions (what are we building, what can go wrong, what are we going to do about it, did we do a good job), apply STRIDE where the flow crosses a boundary, and record three to ten actions as backlog items. Store the diagram and actions next to the code, so the next change starts from them.

## How it works in practice

The startup's approach:

1. **Data flow diagram** of the platform: mobile app, API gateway, video service (third-party), prescription service, patient records database, pharmacy integration, admin portal; trust boundaries between internet, cloud tenancy, third-party video provider and pharmacies.
2. **STRIDE workshop** (half a day) produces 38 threats; examples:

| Element | STRIDE | Threat | Mitigation |
|---|---|---|---|
| API gateway | Spoofing | Stolen tokens used by attackers | Short-lived tokens, device binding, anomaly detection |
| Prescription service | Tampering | Changed dosage in transit to pharmacy | Signed prescriptions, mutual TLS |
| Records DB | Information disclosure | Admin with broad access reads records | Field-level encryption, JIT access, audit |
| Admin portal | Elevation of privilege | Support role escalates to admin | Separate roles, approval workflow |
| Audit logs | Repudiation | Doctor denies issuing a prescription | Signed audit events, strong authentication |
| Video service | Denial of service | Provider outage | Fallback to phone call, status monitoring |

3. **Cloud-specific risks**: records stored in an in-country region; customer-managed keys to reduce provider insider risk; provider audit reports reviewed; logs exported to the startup's own account for visibility.
4. **Coding standards**: ASVS level 2 as the review checklist; linters and SAST in the pipeline.
5. **Configuration management**: monorepo with protected main branch, two reviewers for security-sensitive paths, signed container images, Terraform for all infrastructure, release tags linked to tickets.

### When to update the threat model

Update the threat model when data flows change, new integrations are added, the trust boundaries move (a new third party, a new region), or after incidents. Keep it short and living rather than long and outdated.

:::predict One vendor proposal promises encryption, but does not state who controls keys, what support staff can access, or how deletion is verified. What should procurement do before approval?
Keep the proposal in review and convert each uncertainty into a documented requirement and evidence request. Ask the vendor to describe key ownership and administration, support access and approval, data locations, retention, deletion process, incident notice, subcontractors and audit evidence. Map the answers to the organization's classification, legal duties and risk assessment. A broad promise of encryption does not answer who can decrypt or how operational access is constrained. If the vendor cannot provide evidence for a requirement, record the gap, its business impact and the risk owner who can accept it. Approval should depend on closing required gaps or choosing a service whose controls and contract terms meet the need. Recheck material changes during the relationship.
:::

```oca-lab
{
  "id": "ccsp-vendor-review-v1",
  "type": "branch",
  "title": "Review a cloud provider",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A vendor says customer data is encrypted but cannot identify who controls keys or describe support access. What should procurement request?",
      "choices": [
        {
          "label": "Document key administration, support access controls and evidence for each requirement.",
          "verdict": "best",
          "outcome": "The review can assess actual responsibility and exposure.",
          "explain": "A general encryption claim does not answer these operational questions.",
          "next": "second"
        },
        {
          "label": "Approve based on the encryption statement alone.",
          "verdict": "avoid",
          "outcome": "Important access and accountability gaps remain unknown.",
          "explain": "Encryption wording alone does not establish who can use the keys."
        }
      ]
    },
    "second": {
      "prompt": "The vendor cannot provide evidence for one required control. What is the next step?",
      "choices": [
        {
          "label": "Record the gap, impact and risk owner, then close it or obtain an authorized decision.",
          "verdict": "best",
          "outcome": "Approval follows an accountable risk decision.",
          "explain": "Unverified requirements need evidence or explicit disposition."
        },
        {
          "label": "Assume the control exists because the service is widely used.",
          "verdict": "avoid",
          "outcome": "The organization has no evidence for its decision.",
          "explain": "Popularity is not control assurance."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Threat modeling once, at the start.** Systems change. Update with major changes.
- **Ignoring cloud-specific risks.** Jurisdiction, provider insiders and visibility gaps need explicit decisions.
- **Choosing a heavy method for everything.** Use STRIDE for most systems; reserve PASTA for critical ones.
- **Client-side authorization.** Attackers bypass it. Authorize on the server.
- **Untracked configuration.** Changes cannot be traced or reverted. Keep everything in version control.
- **Unsigned artifacts.** Tampered builds can be deployed. Sign and verify.

- **Threat models stored where nobody looks.** A document in a forgotten folder helps no one. Keep the model next to the code and review it in design discussions.
- **Mitigations without owners.** Threats are listed but never fixed. Turn mitigations into backlog items with owners.
:::

:::exam-lens Exam focus
- Identify cloud-specific risks: shared technology, CSP insiders, lack of visibility and control, legal and jurisdiction issues.
- Apply STRIDE, DREAD, ATASM and PASTA appropriately.
- Avoid common vulnerabilities with secure coding standards such as ASVS and SAFECode.
- Use software configuration management and versioning for traceability.
:::

## Summary

- Cloud development adds risks around shared technology, provider insiders, visibility and jurisdiction.
- Threat modeling finds threats early; STRIDE is the practical default.
- Secure coding standards and automated checks prevent common vulnerabilities.
- Configuration management makes every change traceable and reversible.
- Keep threat models and standards current as systems evolve.
- Use lightweight, hour-long threat models for most features and keep them next to the code.
