---
id: pcse-l-4.1
exam: gcp-pcse
exam_version: "English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)"
objective_ids: [pcse-4.1]
lang: en
title: "Automating infrastructure and application security"
summary: "Automate CVE scanning in CI/CD with Artifact Analysis, enforce Binary Authorization on GKE and Cloud Run, harden VM and container images with VM Manager, and detect drift with Security Posture and SHA custom modules."
origin: ai-draft
sources:
  - url: https://cloud.google.com/artifact-registry/docs/analysis
    title: "Artifact Analysis and vulnerability scanning (Google Cloud)"
    checked: 2026-12-08
    expect: ["artifact analysis"]
  - url: https://cloud.google.com/binary-authorization/docs/overview
    title: "Binary Authorization overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["binary authorization"]
  - url: https://cloud.google.com/compute/docs/os-patch-management
    title: "About VM Manager Patch (Google Cloud)"
    checked: 2026-12-08
    expect: ["patch"]
  - url: https://cloud.google.com/security-command-center/docs/security-posture-overview
    title: "Security posture overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["security posture"]
  - url: https://cloud.google.com/security-command-center/docs/custom-modules-sha-overview
    title: "Overview of custom modules for Security Health Analytics (Google Cloud)"
    checked: 2026-12-08
    expect: ["security health analytics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A software-as-a-service engineering team runs microservices on Google Kubernetes Engine (GKE) and Cloud Run alongside legacy Compute Engine VMs. Last month, three production issues slipped past manual reviews: a developer pushed a container image with a critical OpenSSL CVE directly from a laptop into production GKE, twenty Compute Engine VMs missed emergency OS kernel patches for six weeks, and an engineer manually relaxed a firewall rule in the console causing infrastructure drift away from the approved Terraform baseline. You need to automate vulnerability scanning, deployment attestation, OS image hardening and patching, and posture drift detection across the entire pipeline.
:::

## What you need to know

### Automated CVE scanning in CI/CD with Artifact Analysis

**Artifact Registry** and **Artifact Analysis** (formerly Container Analysis) secure container images and language packages across the build and deployment lifecycle:

- **Automatic vulnerability scanning**: When you push a container image to Artifact Registry (or run on-demand scanning in CI/CD), Artifact Analysis inspects OS packages and supported language dependencies (Go, Java, Node.js, Python, Rust, Ruby, .NET) for known **CVEs** and writes vulnerability metadata (`VULNERABILITY` occurrences) tied to the image **SHA-256 digest**.
- **CI/CD pipeline gating (`gcloud artifacts docker images scan` / Cloud Build)**: Run on-demand scanning inside Cloud Build *before* pushing to the production registry, or block promotion if any `CRITICAL` or `HIGH` fixable CVE is detected.
- **SLSA build provenance**: Cloud Build automatically generates signed **SLSA provenance** metadata verifying which source repository commit, builder, and build steps produced the artifact, storing attestations in Artifact Analysis.

### Enforcing deployment trust with Binary Authorization

Vulnerability scanning alone does not stop someone from deploying an unscanned or third-party image from Docker Hub. **Binary Authorization** is a deploy-time admission control service for **GKE** and **Cloud Run** (and GKE Enterprise):

- **Digest-based enforcement**: Binary Authorization checks container images by immutable **SHA-256 digest** (never mutable tags like `:latest`) against a policy before allowing pods or Cloud Run revisions to start.
- **Attestors and cryptographic signatures**: An **attestor** represents a trusted verification authority (such as a QA scanner, vulnerability gate, or Cloud Build SLSA verifier) holding a Cloud KMS asymmetric signing key pair (or PKIX key). Only images carrying valid cryptographic **attestations** from every required attestor pass admission.
- **Evaluation modes and break-glass**:
  - `ALWAYS_ALLOW` or `REQUIRE_ATTESTATION` (`ENFORCED_BLOCK_AND_AUDIT_LOG`), plus `DRYRUN_AUDIT_LOG_ONLY` to test a new policy without breaking deployments.
  - **Built-in vs user-managed**: Supports `built-by-cloud-build` attestor checks and custom attestors created via `gcloud container binauthz attestors`.
  - **Break-glass**: Adding the `alpha.image-policy.k8s.io/break-glass` annotation allows emergency pod launches while logging an unmistakable break-glass alert in Cloud Audit Logs.

### Hardening and patching VM and container images

- **Golden VM images with Packer / Cloud Build**: Build hardened Compute Engine images regularly from minimal base images (CIS benchmarks, disabled root SSH, OS Login enabled, unnecessary packages removed), store them in a dedicated central `golden-images` project, and restrict projects via `constraints/compute.trustedImageProjects` so VMs can launch *only* from approved image projects.
- **Shielded VMs**: Enable **Secure Boot**, **vTPM**, and **Integrity Monitoring** (enforced via `constraints/compute.requireShieldedVm`) to detect bootkits and rootkits at startup.
- **VM Manager (OS Config)**: Automates OS inventory, **OS patch management** (`gcloud compute os-config patch-jobs execute` or recurring **patch deployments**), and **OS policies** across fleets of Linux and Windows VMs without SSH access.
- **Container hardening**: Use minimal/distroless base images (`gcr.io/distroless/...` or Google Cloud's curated images), run containers as non-root users, and rebuild images automatically on base-image updates rather than patching inside running containers.

### Managing policy and drift detection at scale

Preventing drift in multi-project organizations combines preventive guardrails with continuous posture detection:

- **Cloud Security Posture Management (CSPM) / Security Posture service**: Defines versioned **posture templates** (YAML bundles combining built-in and custom **Organization Policies** plus **Security Health Analytics** detectors), deploys them at the Organization or Folder level, and continuously detects **drift** whenever someone alters a policy or non-compliant resource out of band.
- **Custom Organization Policies**: Block non-compliant Terraform or console changes *before* creation (preventive control).
- **Custom modules for Security Health Analytics (SHA)**: Extend Security Command Center's built-in vulnerability/misconfiguration detectors using custom CEL rules on Google Cloud resource types (detective control). For example, trigger an SCC finding whenever a Cloud KMS key lacks a rotation period or a Compute Engine firewall rule allows broad ingress.
- **IaC validation**: Validate Terraform plans (`gcloud beta terraform vet` or SCC IaC Validation) inside pull-request pipelines before `terraform apply` runs.

### Comparing preventive vs detective supply-chain and posture controls

| Control | Stage | Enforces or detects | Key mechanism |
|---|---|---|---|
| Artifact Analysis | Build / Registry | Detects CVEs | Scans container & OS/language packages; stores metadata |
| Binary Authorization | Deploy time (GKE / Cloud Run) | Enforces (or dry-run) | Verifies KMS-signed attestations on image SHA-256 digests |
| `compute.trustedImageProjects` | VM creation | Enforces | Blocks VMs booting from unapproved public/external images |
| VM Manager Patch | Runtime VM fleet | Enforces updates | Scheduled OS patching and OS policy enforcement via OS Config agent |
| Custom Organization Policies | Resource create/update | Enforces (or dry-run) | CEL constraints blocking misconfigured resources at API call time |
| Security Posture & SHA Custom Modules | Continuous post-deploy | Detects drift & flaws | Compares live hierarchy against posture YAML; raises SCC findings |

## How it works in practice

You build an end-to-end automated pipeline and posture configuration resolving all three gaps.

First, automate **Artifact Analysis** scanning and **Binary Authorization** attestation signing in Cloud Build (`cloudbuild.yaml` step logic), and require the `vuln-attestor` on the production GKE cluster. Create a KMS asymmetric signing key, register an attestor, and configure the Binary Authorization policy (`binauthz-policy.yaml`):

```yaml
# binauthz-policy.yaml
defaultAdmissionRule:
  evaluationMode: REQUIRE_ATTESTATION
  enforcementMode: ENFORCED_BLOCK_AND_AUDIT_LOG
  requireAttestationsBy:
    - projects/prod-sec-01/attestors/vuln-attestor
globalPolicyEvaluationMode: ENABLE
admissionWhitelistPatterns:
  - namePattern: "gcr.io/google_containers/*"
```

Create the attestor and import the Binary Authorization policy (after testing in `DRYRUN_AUDIT_LOG_ONLY`):

```bash
# Create the Binary Authorization attestor backed by a Cloud KMS asymmetric signing key
gcloud container binauthz attestors create vuln-attestor \
  --attestation-authority-note=vuln-note \
  --attestation-authority-note-project=prod-sec-01 \
  --project=prod-sec-01

# Apply the Binary Authorization policy to block unattested images
gcloud container binauthz policy import binauthz-policy.yaml \
  --project=prod-sec-01

# Enforce Binary Authorization on the production GKE cluster
gcloud container clusters update prod-gke-cluster \
  --zone=us-central1-a \
  --binauthz-evaluation-mode=PROJECT_SINGLETON_POLICY_ENFORCE \
  --project=prod-app-01
```

Notice also for Cloud Run: pass `--binary-authorization=default` on `gcloud run services update` to enforce the same project policy.

Second, automate OS patching across the Compute Engine fleet with **VM Manager** (`osconfig.googleapis.com`) by creating a recurring weekly patch deployment targeting VMs labeled `env=prod` (and restrict VM creation to golden images using `constraints/compute.trustedImageProjects`):

```bash
# Create a recurring weekly OS patch deployment every Sunday at 02:00 UTC
gcloud compute os-config patch-deployments create prod-weekly-patch \
  --instance-filter-group-labels="env=prod" \
  --recurring-schedule-frequency=weekly \
  --recurring-schedule-weekly-day=SUNDAY \
  --recurring-schedule-time-of-day="02:00:00" \
  --recurring-schedule-time-zone="UTC" \
  --duration=3600s \
  --project=prod-app-01
```

Third, deploy a **Security Posture** with a custom **Security Health Analytics** module (`sha-custom-firewall.yaml`) attached to the `Production` folder so any manual firewall drift or overly permissive rule immediately generates an SCC finding:

```yaml
# Custom SHA module detecting Compute firewall rules allowing 0.0.0.0/0 on port 22
predicate:
  expression: "resource.direction == 'INGRESS' && resource.sourceRanges.exists(r, r == '0.0.0.0/0') && resource.allowed.exists(a, a.IPProtocol == 'tcp' && (!has(a.ports) || a.ports.exists(p, p == '22')))"
resourceSelector:
  resourceTypes:
    - compute.googleapis.com/Firewall
severity: CRITICAL
description: "Detects VPC firewall rules allowing SSH from 0.0.0.0/0."
```

Combine this with **Security Posture deployment** (`gcloud scc posture-deployments create`) so any deviation from approved organization policies or SHA detectors is flagged as posture drift in Security Command Center.

:::warning Common pitfalls
- **Referencing mutable container tags (`:latest`) in Binary Authorization or GKE manifests.** Binary Authorization verifies attestations tied to immutable **SHA-256 digests** (`image@sha256:...`). Deployments referencing mutable tags fail validation or bypass deterministic verification.
- **Forgetting to allowlist Google system images in Binary Authorization.** Setting `defaultAdmissionRule` to `REQUIRE_ATTESTATION` without including `globalPolicyEvaluationMode: ENABLE` or system image patterns (`gke.gcr.io/*`, `us-docker.pkg.dev/gke-release/*`) can block GKE control-plane add-ons from scheduling.
- **Enabling VM Manager Patch without the OS Config agent or IAM permissions.** VM Manager requires `osconfig.googleapis.com`, the `osconfig-agent` running inside the guest VM, and the metadata flag `enable-osconfig=TRUE`.
- **Confusing preventive organization policies with detective SHA custom modules.** Organization policies block non-compliant API requests at creation/update time, whereas Security Health Analytics custom modules monitor existing and new resources continuously and emit SCC findings without blocking the API call. Use both together.
- **Leaving `DRYRUN_AUDIT_LOG_ONLY` active indefinitely.** Dry-run validates your attestors safely during rollout, but you must switch to `ENFORCED_BLOCK_AND_AUDIT_LOG` to actually stop unapproved images.
:::

:::predict A release image has digest `sha256:7ac4...`, its scan report shows one fixable HIGH finding, and the production GKE policy requires a vulnerability attestation. The build job completed, but the image has no attestation for this digest. Should the release be admitted because the scan report exists?
No. The scan report is evidence for review, but it does not satisfy the configured admission requirement. Keep the release blocked, apply the team's documented severity policy, rebuild or remediate if required, then create and verify the required attestation for this exact digest before promotion. A tag or an attestation for a different digest cannot establish that the deployed artifact is the reviewed artifact.
:::

:::exam-lens Exam focus
- Know the supply-chain flow: **Cloud Build** (builds and emits SLSA provenance) -> **Artifact Registry + Artifact Analysis** (scans for CVEs on push/on-demand) -> **Attestor** (signs attestation with Cloud KMS) -> **Binary Authorization** (enforces digest-based admission on **GKE** and **Cloud Run**).
- Use **VM Manager** (`os-config`) for automated VM OS patching and OS policy enforcement, **Shielded VMs** for boot integrity, and `compute.trustedImageProjects` for golden image enforcement.
- Distinguish **Security Posture** (declarative org policy + SHA bundle with drift detection), **Custom Organization Policies** (preventive CEL guardrails), and **Security Health Analytics custom modules** (detective CEL rules generating SCC findings).
- Know how Binary Authorization **break-glass** works (annotation `alpha.image-policy.k8s.io/break-glass` bypasses admission in emergencies while logging an audit event).
:::

## Summary

- Artifact Analysis automates CVE scanning across OS and language dependencies in CI/CD and Artifact Registry, while Cloud Build provides signed SLSA provenance.
- Binary Authorization enforces deploy-time admission control on GKE and Cloud Run using cryptographic attestations tied to immutable SHA-256 image digests.
- Golden image pipelines (`compute.trustedImageProjects`), Shielded VMs, and VM Manager patch deployments keep Compute Engine fleets hardened and patched without manual SSH.
- Security Posture templates, Custom Organization Policies, and Security Health Analytics custom modules detect and prevent configuration drift at organization and folder scale.
