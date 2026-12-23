---
id: pca-l-3.1d
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-3.1]
lang: en
title: "Secure remote access, software supply chain and securing AI"
summary: "How to secure access paths and delivery pipelines on Google Cloud: IAP, service account impersonation and Workload Identity Federation, Artifact Registry, Binary Authorization and SLSA-style provenance, and protecting AI systems with Model Armor and Sensitive Data Protection."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/workload-identity-federation
    title: "Workload Identity Federation"
    checked: 2026-11-24
    expect: ["workload identity federation"]
  - url: https://cloud.google.com/iam/docs/service-account-impersonation
    title: "Service account impersonation"
    checked: 2026-11-24
    expect: ["impersonat"]
  - url: https://cloud.google.com/binary-authorization/docs/overview
    title: "Binary Authorization overview"
    checked: 2026-11-24
    expect: ["binary authorization"]
  - url: https://cloud.google.com/software-supply-chain-security/docs/overview
    title: "Software supply chain security overview"
    checked: 2026-11-24
    expect: ["supply chain"]
  - url: https://cloud.google.com/security-command-center/docs/model-armor-overview
    title: "Model Armor overview"
    checked: 2026-11-24
    expect: ["model armor"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Zero-trust initiative secures remote engineers and container builds
A software company deploys to Google Cloud from GitHub Actions using a service account key stored as a repository secret. Engineers SSH into production VMs with personal keys. A dependency in a public package was compromised last month and shipped into a container image before anyone noticed. The company is also launching a customer support chatbot. The security team wants keyless access for pipelines and people, a supply chain that only runs verified images, and protection for the chatbot against prompt injection and data leaks.
:::

## Harden remote access, software supply chains, and AI workloads

### Secure remote access for people

- **Identity-Aware Proxy (IAP)** for web apps and **IAP TCP forwarding** for SSH and RDP, with IAM and context-aware access; no public IPs or bastions needed.
- **OS Login** ties Linux access to Google identities and IAM roles, with 2-step verification, instead of SSH keys in metadata.
- **Service account impersonation**: an engineer with the Service Account Token Creator role on a service account can get short-lived credentials to act as it for a task, with every use logged. This replaces sharing service account keys.

### Workload Identity Federation

**Workload Identity Federation** lets workloads outside Google Cloud (GitHub Actions, GitLab, other clouds, on-premises with an identity provider) exchange their own tokens (OIDC or SAML) for short-lived Google Cloud credentials. You create a **workload identity pool** and **provider** with attribute mappings and conditions (for example only the `main` branch of one repository), and allow that identity to impersonate a service account or grant roles directly. No keys are stored anywhere.

### Software supply chain

Attacks can enter through source code, dependencies, build systems and deployment. Google Cloud tools:

- **Artifact Registry** stores container images and packages, with vulnerability scanning and remote repositories that proxy and cache public sources.
- **Cloud Build** creates builds with **provenance** (a record of what was built, from which source, by which builder), supporting SLSA levels.
- **Binary Authorization** enforces deploy-time policy on GKE and Cloud Run: only images with required **attestations** (for example "built by our pipeline", "passed vulnerability scan") can run.
- **Assured Open Source Software** provides vetted packages built by Google.
- **Security Command Center** and software supply chain insights show risks across the pipeline.

### Securing AI systems

AI apps add new attack surfaces:

- **Prompt injection and jailbreaks**: inputs that try to make the model ignore instructions or reveal data.
- **Sensitive data leakage**: the model returns personal or confidential data from its context or training.
- **Harmful outputs** and **malicious URLs** in responses.

**Model Armor** screens prompts and responses for prompt injection, jailbreak attempts, sensitive data, harmful content and malicious URLs, applied through templates in front of model calls. **Sensitive Data Protection** masks personal data before it is sent to models or stored in logs. Other controls: least-privilege tools for agents, grounding only on data the user may see, evaluation sets that include attacks, and logging of model inputs and outputs under data protection rules.

### Threat model for an AI assistant

List what an attacker could try and the control for each: injecting instructions through user input or through retrieved documents (Model Armor screening and treating retrieved content as data, not instructions), extracting other customers' data (grounding only on the current user's records and checking authorization in the tools), making the agent take harmful actions (least-privilege tools and human confirmation for refunds or account changes), and abusing the service to run up costs (quotas and rate limits per user). Review the threat model when you add tools or data sources.

## Apply IAP, Binary Authorization, SBOMs, and prompt-injection defenses

The architect's changes:

1. **Pipelines**: GitHub Actions authenticates with Workload Identity Federation; the provider condition allows only `repo:acme/app` on the `main` branch; the deploy service account has only Cloud Run and Artifact Registry roles. The stored key is deleted and key creation is blocked by organization policy.

```bash
gcloud iam workload-identity-pools providers create-oidc github \
  --location=global --workload-identity-pool=ci-pool \
  --issuer-uri="https://token.actions.githubusercontent.com" \
  --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository,attribute.ref=assertion.ref" \
  --attribute-condition="assertion.repository=='acme/app' && assertion.ref=='refs/heads/main'"
```

2. **People**: OS Login and IAP TCP forwarding for SSH; production access by impersonating a time-limited ops service account through an approval flow.
3. **Supply chain**: Artifact Registry remote repositories for npm and PyPI with scanning; Cloud Build produces provenance; Binary Authorization on Cloud Run requires an attestation from the build pipeline and a "no critical vulnerabilities" attestation.
4. **Chatbot**: Model Armor templates screen every prompt and response; Sensitive Data Protection masks account numbers in transcripts; the agent's tools can read only the current customer's tickets; the evaluation set includes 200 injection attempts.

The next compromised dependency is caught by scanning, and the image without a clean attestation is refused at deployment.

### Testing the controls

Controls that are never tested can silently fail. Add security tests to the pipeline and to regular exercises: try to deploy an unsigned image and confirm Binary Authorization blocks it, try to use the federated identity from a different branch and confirm the condition rejects it, run the chatbot evaluation set with injection prompts after every prompt or model change, and review IAP and impersonation logs monthly for unusual patterns.

Enforce IAM permissions on AI retrieval backends independently of model prompts so prompt injection cannot expose unauthorized records.

:::predict How does Binary Authorization protect GKE clusters during software delivery?
It enforces deployment policies that allow only cryptographically signed, verified container images from trusted build pipelines to run.
:::

:::warning Avoid opening SSH port 22 globally when Identity-Aware Proxy suffices
- **Service account keys in CI systems.** They leak and do not expire. Use Workload Identity Federation.
- **Federation without attribute conditions.** Any repository from the same provider could get access. Restrict by repository and branch.
- **Personal SSH keys on production.** Access is hard to revoke and audit. Use OS Login and IAP.
- **Scanning without enforcement.** Vulnerable images still deploy. Use Binary Authorization.
- **Treating AI apps like normal web apps.** Prompt injection and data leakage need specific controls such as Model Armor.
- **Agents with broad tool permissions.** A manipulated agent can act widely. Give tools least privilege.

- **Logging full prompts with personal data.** Logs become a new leak. Mask sensitive data before logging and restrict who can read model logs.
:::

:::exam-lens Secure developer access, build artifacts, and AI endpoints end to end
- Choose IAP, OS Login and service account impersonation for secure human access.
- Use Workload Identity Federation with attribute conditions for external workloads.
- Secure the supply chain with Artifact Registry, Cloud Build provenance and Binary Authorization.
- Protect AI systems with Model Armor, Sensitive Data Protection and least-privilege tools.

Key takeaways:

- People reach systems through IAP and OS Login; impersonation replaces shared keys.
- Workload Identity Federation gives external workloads keyless, conditional access.
- Scan, sign and attest artifacts, and enforce at deploy time with Binary Authorization.
- AI systems need prompt and response screening and data protection.
- Test security controls regularly to confirm they block what they should.
- Keep a threat model for each AI assistant and update it when tools or data sources change.
:::
