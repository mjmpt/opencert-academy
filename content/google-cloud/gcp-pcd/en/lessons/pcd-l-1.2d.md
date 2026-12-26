---
id: pcd-l-1.2d
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.2]
lang: en
title: "Restrict application network paths to required services"
summary: "Choose ingress and egress controls, private connectivity, and service perimeters from the application threat boundary."
origin: ai-draft
sources:
  - url: https://cloud.google.com/run/docs/securing/ingress
    title: "Restrict Cloud Run ingress"
    checked: 2026-12-19
    expect: ["network ingress settings", "Cloud Run services"]
  - url: https://cloud.google.com/vpc-service-controls/docs/overview
    title: "VPC Service Controls overview"
    checked: 2026-12-19
    expect: ["service perimeter", "data exfiltration"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A clinical document service runs on Cloud Run and reads protected files from Cloud Storage. The service needs requests from an internal portal and a private batch processor, but the default public endpoint is reachable from the internet. The security architect must restrict ingress and reduce the chance that a compromised workload can send sensitive data to an unintended Google Cloud project.
:::

## What you need to know

### Ingress controls limit who can reach a service

Ingress settings define the network paths that can reach a Cloud Run service. A service may accept traffic from all sources, only internal sources, or internal sources and a supported load balancer path. Choose a setting that matches the actual caller topology. A private endpoint is not useful if the intended client cannot route to it, and an internet-facing endpoint may be unnecessary for a service used only internally.

Authentication and ingress are separate layers. Ingress controls network reachability. IAM controls which authenticated principal may invoke a private service. A public network path can still require authentication, and a private path should still use identity controls. Do not treat internal IP connectivity as proof that the caller is trusted.

For outbound calls, choose a VPC connectivity path when the application must reach private addresses or use controlled egress. Configure firewall rules and routes to permit only required destinations. Avoid broad egress access if the workload handles sensitive data. Test DNS, routes, and service endpoints from the deployed runtime because a laptop's network path differs.

### Service perimeters reduce data exfiltration risk

VPC Service Controls create service perimeters around supported Google Cloud resources to help reduce data exfiltration risk. A perimeter can restrict access to protected services based on identity, network, and access conditions. It complements IAM rather than replacing it. IAM determines resource permissions; a service perimeter adds a boundary around data access paths for supported services.

Perimeter design requires care with legitimate integrations. A service outside the perimeter may be blocked even if IAM grants access. Access levels, ingress and egress policies, and project placement must reflect the intended data flow. Test application deployment, logging, backups, and support workflows before enforcing a perimeter broadly.

Service perimeters do not block every possible data exfiltration path. They apply to supported services and configured boundaries. Network controls, application authorization, encryption, audit logging, and data classification remain necessary. Review the current list of supported services and limitations before relying on a perimeter for a specific data path.

### Layered network controls should be observable

A denied request should be diagnosable without exposing sensitive data. Record network or authorization failures with request ID, target service, and sanitized error class. Audit logs and policy diagnostics can help distinguish a route issue from a perimeter violation or missing IAM permission.

Network restrictions can break health checks, third-party integrations, package downloads, or telemetry export. Inventory egress needs before restricting outbound access. Where a service needs a public API, use an approved proxy or gateway and allowlist documented endpoints. Avoid silently permitting all outbound traffic because one dependency is not understood.

| Control | Main boundary | Does not replace |
|---|---|---|
| Cloud Run ingress | Network sources that can reach the service | IAM authentication and authorization |
| IAM Invoker | Principals allowed to invoke a private service | Network routing and egress controls |
| VPC firewall | Network flows to and from VPC resources | Application identity checks |
| VPC Service Controls | Access to supported protected Google Cloud services | IAM, encryption, or all network controls |
| Egress proxy or policy | Outbound destination set | Application-level data handling |

## How it works in practice

The portal and batch processor use internal routes to invoke the Cloud Run service. Each caller has a dedicated service identity and receives Invoker permission. The service's runtime identity can read only the required bucket. The platform team restricts ingress to the intended path and configures VPC connectivity only for the private resources the application uses.

The data team places the storage project within a service perimeter after reviewing supported service behavior. It configures the necessary ingress and egress rules for approved consumers. The team first tests in a nonproduction perimeter and verifies that application reads, deployment, logging, and backup workflows still work.

```text
Portal identity -> internal ingress path -> Cloud Run Invoker check
Batch identity  -> internal ingress path -> Cloud Run Invoker check
Cloud Run runtime identity -> authorized bucket access
Perimeter policy -> restricts supported service access across boundary
```

When a request fails, operators check whether the service is reachable, whether the caller is authenticated, whether IAM grants invocation, and whether a service perimeter allows the data path. These checks occur at different layers. The runbook records the policy owner and safe test commands so a perimeter change does not become an unreviewed emergency bypass.

Map network flows from each caller to each service before choosing a control. Record direction, protocol, destination, authentication method, and whether the request crosses a project or perimeter boundary. This inventory should include service-to-service calls, health checks, build and deployment jobs, and telemetry export. A diagram that shows only user ingress will miss operational paths that fail after a security change.

Apply one restriction at a time in a test environment and inspect denied requests. A network deny, IAM deny, and perimeter violation can look similar to the application if errors are not captured. Use audit logs and policy diagnostics to identify the layer. Keep a reviewed emergency procedure for temporarily adjusting a rule, with an owner and expiration, so incident response does not create permanent broad access.

:::warning Common pitfalls
- **Equating internal ingress with authentication.** Keep IAM invocation checks.
- **Restricting ingress without mapping caller routes.** Test every intended client path.
- **Treating VPC Service Controls as a replacement for IAM.** Use both controls for their own purposes.
- **Assuming a service perimeter protects unsupported services.** Check service coverage and documented limits.
- **Blocking observability or backup traffic unintentionally.** Test operational paths before enforcement.
- **Allowing all egress to fix one integration.** Identify and permit required destinations deliberately.
:::

:::exam-lens Exam focus
- Distinguish ingress, IAM, firewall, egress, and service perimeter controls.
- Select network restrictions from the workload's caller and data paths.
- Explain how VPC Service Controls can reduce exfiltration risk.
- Diagnose a denied request by checking layers independently.
- Preserve necessary deployment, logging, and backup paths.
:::

### Evidence review

A change review should compare the intended path with observed traffic. For this service, capture the caller identity, source network, destination service, and result for portal and batch requests before and after the ingress change. A successful request from an administrator workstation is weak evidence because that workstation may use a different route and identity. The batch job is a separate caller and needs its own test. If portal requests succeed while batch requests fail, first compare their network path and Invoker identity rather than widening ingress for every source. If both reach the service but object reads fail, investigate the runtime identity and perimeter path. Keep a rollback condition tied to a measured failure, and restore only the specific rule required by the approved design.

:::predict The portal request succeeds from its approved internal route. The batch job receives a Cloud Run denial after the ingress setting changes, while its service identity still has Invoker permission. Which evidence should the operator compare first, and should the service be opened to all sources?
Compare the batch job route and the configured internal ingress path. Do not open the service broadly. Confirm whether the batch execution originates through a supported internal path, then check the request identity and logs. IAM permission cannot create network reachability, and network reachability cannot replace IAM authorization.
:::

## Summary

- Ingress determines which network sources can reach a service.
- IAM determines which identities can invoke or access resources.
- VPC Service Controls add boundaries for supported Google Cloud services.
- Test integrations and operational workflows before enforcing restrictions.
- Use logs and policy evidence to diagnose network and perimeter denials.
