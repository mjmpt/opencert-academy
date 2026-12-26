---
id: sx-l-2.5b
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-2.5]
lang: en
title: "Securing cloud-native workloads: containers, serverless, SaaS, and control planes"
summary: "Protect cloud-native deployments by hardening container images, orchestrator control planes, serverless functions, SaaS integrations, and metadata services."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/190/final
    title: "NIST SP 800-190, Application Container Security Guide"
    checked: 2026-12-22
    expect: ["Application Container Security Guide"]
  - url: https://kubernetes.io/docs/concepts/security/overview/
    title: "Kubernetes Documentation, Cloud Native Security"
    checked: 2026-12-22
    expect: ["Cloud Native Security"]
  - url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
    title: "Kubernetes Documentation, Pod Security Standards"
    checked: 2026-12-22
    expect: ["Pod Security Standards"]
  - url: https://csrc.nist.gov/pubs/sp/800/204/final
    title: "NIST SP 800-204, Security Strategies for Microservices-based Application Systems"
    checked: 2026-12-22
    expect: ["Microservices"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail company replaces a monolithic checkout service with containerized microservices on Kubernetes, event-driven serverless functions for receipt delivery, and a third-party SaaS customer support platform. Two weeks before peak season, an internal architecture review finds privileged containers running as root, a single over-privileged IAM role shared by twelve serverless functions, and unreviewed SaaS OAuth integrations holding read access to customer orders. The security engineering lead must harden each cloud-native layer without delaying the seasonal freeze.
:::

## What you need to know

### Cloud-native defense in depth

The Kubernetes documentation describes cloud-native security as four nested layers: cloud (or datacenter), cluster, container, and code. Each layer protects the layers inside it, and a weakness at an outer layer undermines inner controls. NIST SP 800-190 organizes container risks around five components: images, registries, orchestrators, containers, and host operating systems. Treating containers as lightweight virtual machines leads teams to miss shared-kernel exposure and mutable image drift.

Immutable infrastructure is central to cloud-native operations. Instead of logging into running hosts or containers to patch packages, rebuild clean images in CI/CD pipelines, scan and sign them, and redeploy them. Runtime mutability creates configuration drift and breaks audit traceability between approved source code and production binaries.

### Container image, registry, and runtime hardening

Image security starts with minimal base images that omit shells, compilers, and unnecessary utilities. Pin dependencies by digest rather than floating tags like `latest` so deployments remain reproducible and traceable. Store images in private registries with strict push permissions, automated vulnerability scanning, and signature verification enforced at admission time.

At the orchestrator layer, restrict access to the control plane API server, encrypt stored cluster secrets at rest, and apply least-privilege RBAC to both human operators and service accounts. Avoid binding pods to default service accounts with broad cluster permissions. Apply Kubernetes Pod Security Standards (`restricted` profile for general workloads) through Pod Security Admission so pods cannot run as root, escalate privileges, or mount host paths unnecessarily.

Network segmentation inside a cluster requires explicit policy. By default, Kubernetes allows all pod-to-pod traffic. Apply NetworkPolicy resources to implement default-deny ingress and egress, permitting only documented service flows. Separate namespaces by environment and trust tier, and use runtime monitoring that observes unexpected process execution, sensitive file access, or unauthorized outbound connections without relying on intrusive container agents inside every image.

### Serverless functions and event-driven security

Serverless platforms remove host operating system administration, yet they introduce distinct architectural risks. Each function is triggered by an event source such as an HTTP gateway, object storage upload, message queue, or schedule. Because functions scale rapidly and run ephemerally, traditional perimeter firewalls and long-lived host agents do not cover them well.

Assign one dedicated execution role per function with permissions scoped strictly to the exact resources and actions that function needs. Avoid wildcard permissions across buckets, queues, or tables. Validate all event payloads strictly before processing, including internal queue messages, because event sources can carry unexpected sizes, formats, or untrusted fields. Store secrets in a dedicated secrets manager rather than environment variables or deployment packages. Configure concurrency limits and timeouts to protect downstream databases and limit billing or availability impact from unexpected traffic spikes.

### SaaS governance and cloud control plane protection

SaaS applications shift infrastructure management to the vendor, making identity, integration, and configuration controls your primary surface. Maintain an inventory of approved SaaS tenants, enforce enterprise SSO and phishing-resistant MFA, and classify data uploaded to each service. Review third-party OAuth integrations and API tokens through an approval workflow that checks requested scopes, data access, and revocation procedures. SaaS Security Posture Management (SSPM) tools automate detection of overly permissive sharing links, disabled MFA, and stale guest accounts.

Control planes govern every cloud-native workload. Protect instance and workload metadata services by requiring session-oriented token flows (such as IMDSv2) and restricting hop limits so containerized workloads cannot query host-level credentials. Isolate administrative API endpoints behind private connectivity or strict conditional access policies, and monitor audit logs for policy changes, new role assignments, admission controller bypasses, and cross-account trust updates.

### Cloud-native workload comparison

| Layer | Primary CSP responsibility | Primary customer responsibility | Key hardening control |
|---|---|---|---|
| Container on managed Kubernetes | Control plane uptime, underlying physical host | Images, RBAC, Pod Security, NetworkPolicy, node patching | Minimal signed images and `restricted` Pod Security |
| Serverless functions | Runtime OS, hypervisor, event scaling fabric | Function code, input validation, execution IAM role, timeouts | One least-privilege role per function and secrets manager |
| SaaS platform | Application code, infrastructure, tenant isolation | SSO/MFA, sharing rules, OAuth app scopes, data retention | SSPM monitoring and periodic integration reviews |
| Cloud control plane | API availability and cryptographic isolation | IAM policies, metadata service settings, audit logging | Conditional access, session-bound metadata, immutable logs |

### Protecting software supply chains for cloud-native workloads

Cloud-native workloads pull dozens of base images, packages, and infrastructure modules automatically during builds. Require a Software Bill of Materials (SBOM) for production images so incident responders can quickly identify affected services when a library vulnerability is announced. Enforce admission policies that accept only cryptographically signed images originating from approved registries, preventing unverified artifacts from reaching production even if a developer holds deployment permissions.

## How it works in practice

The retail engineering team enforces the `restricted` Pod Security Standard on the checkout namespace, applies a default-deny NetworkPolicy, and verifies compliance using `kubectl`. First, they label the namespace to enforce the restricted profile and audit future upgrades:

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: checkout-prod
  labels:
    pod-security.kubernetes.io/enforce: restricted
    pod-security.kubernetes.io/enforce-version: v1.30
    pod-security.kubernetes.io/audit: restricted
    pod-security.kubernetes.io/warn: restricted
```

Next, they define a default-deny NetworkPolicy combined with an explicit allowance for the payment service on TCP port 8443:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: default-deny-all
  namespace: checkout-prod
spec:
  podSelector: {}
  policyTypes:
    - Ingress
    - Egress
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-checkout-to-payment
  namespace: checkout-prod
spec:
  podSelector:
    matchLabels:
      app: checkout-api
  policyTypes:
    - Egress
  egress:
    - to:
        - podSelector:
            matchLabels:
              app: payment-service
      ports:
        - protocol: TCP
          port: 8443
```

Finally, the team audits running workloads for non-compliant settings and confirms no privileged containers remain during the release check:

```sh
kubectl apply -f checkout-namespace.yaml -f checkout-netpol.yaml

kubectl get pods -n checkout-prod \
  -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.spec.securityContext.runAsNonRoot}{"\t"}{.spec.serviceAccountName}{"\n"}{end}'

kubectl auth can-i --list \
  --as=system:serviceaccount:checkout-prod:checkout-api \
  -n checkout-prod
```

For the serverless receipt functions, the team splits the shared role into individual function roles limited to a single storage prefix and message queue. Secrets move out of plain configuration variables into a managed secrets store with automatic rotation. SaaS administrators revoke unapproved OAuth integrations and require security review before connecting new apps to customer order records.

:::predict A container image passes its registry signature check, but its runtime requests privileged mode and mounts the host filesystem. Does the valid signature establish that this workload is safe to deploy?
No. The signature supports provenance and integrity of the image, while the runtime settings still create excessive host access. Review image contents, permissions, secrets, and runtime policy separately, then approve only the minimum required capabilities.
:::

```oca-lab
{
  "id": "sx25b-image-runtime",
  "type": "branch",
  "title": "Review a cloud workload release",
  "prompt": "A registry signature is valid, but runtime access and SaaS permissions still need review.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "The deployment ticket requests privileged container mode and a host path. What is the release decision?",
      "choices": [
        {
          "label": "Approve because the signed image proves the runtime is trustworthy.",
          "verdict": "avoid",
          "outcome": "Control gap remains",
          "explain": "Image provenance does not validate runtime permissions. Privileged mode and host mounts need independent justification and least privilege."
        },
        {
          "label": "Hold the release, ask the owner to document the required host access, and test a restricted runtime profile.",
          "verdict": "best",
          "outcome": "Controlled evidence-based decision",
          "explain": "This preserves the provenance evidence while addressing excessive runtime authority before deployment.",
          "next": "release"
        }
      ]
    },
    "release": {
      "prompt": "The revised workload runs without host access. The SaaS integration requests broad tenant read access although it uses one project. What next?",
      "choices": [
        {
          "label": "Grant tenant-wide read access to avoid future integration failures.",
          "verdict": "avoid",
          "outcome": "Control gap remains",
          "explain": "The observed project workflow does not justify access to all tenant data."
        },
        {
          "label": "Scope the integration to the required project, record its owner, and review its permissions after a pilot.",
          "verdict": "best",
          "outcome": "Controlled evidence-based decision",
          "explain": "Narrow scope matches demonstrated need and creates an accountable review point."
        }
      ]
    }
  },
  "trademark": "Illustrative defensive administration exercise. CompTIA and SecurityX are trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with or endorsed by CompTIA."
}
```

:::warning Common pitfalls
- Sharing one IAM execution role across multiple serverless functions. A flaw in a low-risk notification function gains access to every resource used by higher-risk functions.
- Deploying container images using mutable tags like `latest`. You lose reproducibility and cannot prove which scanned build is running in production.
- Assuming namespaces alone isolate pod network traffic. Without explicit NetworkPolicy rules, compromised pods in one namespace can still reach services in another.
- Storing API keys or database passwords in serverless environment variables or container build layers. Anyone with read access to configuration metadata or image layers can recover them.
- Ignoring cloud metadata service exposure inside container nodes. Leaving unauthenticated metadata endpoints reachable allows workloads to retrieve host-level IAM credentials.
- Approving SaaS OAuth integrations permanently without reviewing requested scopes. Over-broad integrations persist even after the employee who authorized them leaves the company.
:::

:::exam-lens Exam focus
- Apply the four-layer cloud-native security model (cloud, cluster, container, code) and NIST SP 800-190 component protections.
- Harden container lifecycles with minimal immutable images, digest pinning, registry scanning, admission signing checks, Pod Security Standards, and NetworkPolicy.
- Scope serverless execution roles per function, validate event inputs, protect secrets externally, and set concurrency limits.
- Govern SaaS security through centralized SSO, MFA, OAuth integration reviews, data sharing controls, and SSPM monitoring.
- Protect cloud control planes and metadata endpoints with session-oriented token requirements, least-privilege IAM, and immutable audit logs.
:::

## Summary

- Cloud-native security relies on layered controls across the cloud, cluster, container, and code boundaries.
- Rebuild and sign immutable container images rather than patching running containers directly.
- Enforce `restricted` Pod Security Standards, least-privilege RBAC, and default-deny NetworkPolicy resources in production clusters.
- Isolate serverless functions with dedicated IAM roles, external secrets management, input validation, and bounded concurrency.
- Treat SaaS integrations, OAuth tokens, and cloud control plane metadata services as high-priority governance boundaries.
