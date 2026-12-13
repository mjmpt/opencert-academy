---
exam: istio-ica
lang: en
level: Associate
summary: Prepare and operate an Istio mesh across installation, workload enrollment,
  traffic control, security, upgrades, and troubleshooting.
audience: Kubernetes administrators and platform engineers preparing to deploy, secure,
  and troubleshoot Istio workloads.
goal: Make safe decisions across the Istio lifecycle, from installation and workload
  enrollment through traffic policy, security, and diagnostics.
topics:
- istioctl and Helm installation, configuration, and upgrades
- Sidecar and ambient data planes, enrollment, and workload connectivity
- Ingress, request routing, egress, retries, timeouts, and fault controls
- Workload identity, mutual TLS, JWT authentication, and authorization policy
- Telemetry, proxy configuration, control-plane status, and configuration analysis
origin: ai-draft
status: draft
sources:
- url: https://docs.linuxfoundation.org/tc-docs/certification/important-instructions-ica
  title: "Linux Foundation ICA candidate instructions"
  checked: 2026-12-13
  expect: ["Istio v1.31"]
- url: https://istio.io/latest/docs/ambient/overview/
  title: Ambient mode overview
  checked: '2026-12-13'
  expect:
  - secure overlay
  - L4 authorization
- url: https://istio.io/latest/docs/concepts/traffic-management/
  title: Traffic management concepts
  checked: '2026-12-13'
  expect:
  - Virtual services
  - Destination rules
- url: https://istio.io/latest/docs/concepts/security/
  title: Security concepts
  checked: '2026-12-13'
  expect:
  - mutual TLS
---

This course prepares administrators to install and operate an Istio service mesh in a Kubernetes environment. It starts with cluster context, `istioctl` profiles, Helm chart order, configuration review, and upgrade planning. It then compares sidecar and ambient data planes and covers workload enrollment and connectivity.

Traffic management topics include ingress gateways, host and path routing, subsets, weighted releases, external services, egress gateways, retries, timeouts, circuit breaking, and controlled fault injection. Security lessons cover workload mutual TLS, JWT request authentication, and authorization policy. The final units use telemetry, `istioctl`, and Envoy proxy configuration to trace requests and diagnose configuration problems. The ICA exam environment uses Istio v1.31. Course examples use v1.26. Check the syntax for your release before applying changes.
