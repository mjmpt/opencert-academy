---
exam: cnpa
lang: en
level: Associate
summary: Build and measure a self-service platform that helps application teams ship changes safely.
audience: Administrators, developers and platform engineers preparing for the CNPA exam.
goal: Design a repeatable path from a developer request to a running service and use delivery evidence to improve
  it.
topics:
- Declarative resources and Kubernetes controllers
- Observability, security and conformance checks
- Continuous delivery, GitOps and incident response
- Self-service APIs, operators and infrastructure provisioning
- Internal developer platforms, service catalogs and developer experience
- Platform efficiency and DORA metrics
origin: ai-draft
status: draft
sources:
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Objects In Kubernetes
  checked: '2026-12-13'
  expect:
  - record of intent
  - desired state
- url: https://kubernetes.io/docs/concepts/architecture/controller/
  title: Controllers
  checked: '2026-12-13'
  expect:
  - control loops that watch the state
---

A developer needs a test environment for a new service. The current process takes three tickets and a week of waiting. Your team wants to offer a portal where developers can request an environment and see whether it is ready.

Follow the request from a catalog entry to a platform API and the controller that provisions resources. Decide which checks belong in the delivery pipeline and which controls the platform should enforce at runtime. Use logs and metrics to investigate failures, then compare delivery times and failure rates to see whether the new process helps developers.
