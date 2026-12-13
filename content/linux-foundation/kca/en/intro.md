---
exam: kca
lang: en
level: Associate
summary: Prepare to install and operate Kyverno, select and write policies, test them locally and in clusters, and interpret reports, exceptions, and metrics.
audience: Kubernetes administrators and platform engineers preparing for the Kyverno Certified Associate who can read manifests and want to review, test, and operate policy controls.
goal: Explain Kyverno architecture and lifecycle, install and configure its controllers, author and test scoped policies, and diagnose policy outcomes using cluster evidence.
topics:
- Policy and rule structure, YAML manifests, admission control, and OCI policy bundles
- Helm installation, CRDs, controller flags, RBAC, high availability, scaling, and upgrades
- Kyverno CLI installation, policy application, test fixtures, and CI integration
- Cluster policy application, resource selection, validation, preconditions, background scans, and reports
- Mutation, generation, image verification, variables, API calls, JSON Patch, auto-generation, cleanup, and CEL
- PolicyExceptions, report states, metrics, and operational investigation
origin: ai-draft
status: draft
sources:
- url: https://training.linuxfoundation.org/certification/kyverno-certified-associate-kca/
  title: Kyverno Certified Associate (Linux Foundation)
  checked: '2026-12-13'
  expect:
  - Fundamentals of Kyverno
- url: https://release-1-18-0.kyverno.io/docs/policy-types/cluster-policy/overview/
  title: ClusterPolicy Overview (Kyverno)
  checked: '2026-12-13'
  expect:
  - A Kyverno ClusterPolicy contains a list of rules.
  - Each rule consists of a match declaration
- url: https://kyverno.io/docs/guides/applying-policies/
  title: Applying Policies (Kyverno)
  checked: '2026-12-13'
  expect:
  - Kyverno runs as a dynamic admission controller

---

This course prepares Kubernetes administrators and platform engineers for the Kyverno Certified Associate. It covers the policy model, Kubernetes admission, and OCI policy bundles, then follows Kyverno through installation, configuration, scaling, and upgrades. You will practice with the Kyverno CLI before working through policy application and resource selection in a cluster.

The writing modules cover validation, preconditions, background evaluation, mutation, generation, image verification, variables, external API data, JSON Patch, automatic rule generation, cleanup, and CEL. The final modules focus on policy reports, scoped PolicyExceptions, and metrics. Each topic connects policy syntax to operational decisions such as rollout safety, least privilege, exception review, and troubleshooting. Examples use release-specific documentation where legacy ClusterPolicy syntax is involved, since Kyverno’s current CEL policy types have separate APIs.
