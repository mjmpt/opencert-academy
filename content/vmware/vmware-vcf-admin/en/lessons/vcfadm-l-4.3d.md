---
id: vcfadm-l-4.3d
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.3]
title: "Use health, diagnostics, and application monitoring"
summary: "Move from a health finding to scoped diagnostics and application-aware impact assessment."
scenario: "A payroll service has intermittent failures during a change window. VCF Operations reports a health finding, and the application team needs evidence that separates platform symptoms from application impact."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["a vcf fleet is a new vcf 9.0 term", "multiple instances of vcf can be deployed"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
    title: "Planning a Successful VMware Cloud Foundation 9.0 Deployment"
    checked: 2026-12-18
    expect: ["each workload domain is built with its own vcenter server", "a single instance of vcf operations and a single instance of vcf automation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
During a payroll processing window, users report intermittent failures. The platform operator sees a health finding for a workload-domain component and an application monitoring view shows a rise in response time. The incident lead must decide whether to restart a component, roll back a recent change, or gather more evidence. Payroll has a narrow processing window, so an unnecessary platform action could extend the outage.

Health, diagnostics, and application monitoring provide different evidence. Health assessment highlights conditions that may need attention. Diagnostics help narrow the condition to a component, object, or dependency. Application monitoring relates infrastructure behavior to a service or application view. None of these replaces incident ownership or proves root cause alone. The operator should work from service impact toward the relevant infrastructure, keeping scope and time aligned.
:::

## What you need to know

### Health is a starting point for investigation

Health status summarizes evaluated conditions across managed objects. A finding may indicate a fault, risk, capacity concern, configuration issue, or a condition requiring review. Read the finding details and identify the affected object, severity, time, and any recommended investigation. A health color or summary count is useful for triage, but it does not explain the complete service impact.

Look at object scope before acting. A cluster-level finding may affect multiple workloads, while a VM-level finding may be isolated. Identify parent and child relationships and check whether the finding is current. A stale finding can remain visible after a condition clears, while a collection gap can make a healthy object appear unknown. Confirm the latest data and correlate the finding with events, alerts, and metrics.

Health recommendations should be treated as operational guidance within the change process. Review prerequisites, impact, and rollback options before applying a remediation. A suggested action may be appropriate for a lab object but risky during a payroll window. Confirm that the action targets the intended instance, domain, and component.

### Diagnostics narrow the search

Diagnostics gather evidence about the state and relationships of components. Start with the affected service or object, then follow dependencies toward the platform. For a VM, examine its host, cluster, datastore, and network context. For a shared service, check the relevant management components and other dependent objects. Compare the affected path with a known healthy peer where possible.

Use diagnostic evidence to test hypotheses, not to confirm a favored explanation. A host warning and an application delay that happen at the same time may be related, but the timeline and object path must support that link. If the event began before the host warning, the warning may be secondary. If only one application component is affected, investigate guest and application dependencies before changing a shared cluster.

Preserve the details needed for escalation: object identity, time interval, current state, recent changes, event messages, and the diagnostic steps already performed. Avoid broad collection or disruptive tests unless approved. During an incident, gather the smallest evidence set that can distinguish the likely causes, then expand if uncertainty remains.

### Relate infrastructure to application impact

Application monitoring provides service-oriented context such as response behavior, availability symptoms, or relationships among application components, depending on the configured integrations. It helps operators ask which business service is affected and whether infrastructure signals overlap with user impact. Validate which application objects are represented and how they map to VCF inventory. An incomplete mapping can hide affected components or attach an alert to the wrong service.

Use a shared incident interval. Compare application symptoms with infrastructure observations in the same time range. Check whether the monitored application component runs on the affected VM or depends on the affected network or datastore. A correlation is a lead, not proof. Confirm with application logs, dependency tests, or the service owner before claiming causation.

Application health can also remain degraded after infrastructure recovers. A platform metric returning to normal does not prove that the application queue drained or that transactions succeeded. Verify the service-level outcome using an approved application check and confirm with the service owner. Conversely, an application symptom may arise from an external dependency not managed by VCF. Keep the boundary of responsibility clear.

| Evidence source | Useful for | Follow-up question |
|---|---|---|
| Health finding | Prioritizing an evaluated condition | Is it current, scoped correctly, and relevant to the service? |
| Component diagnostics | Narrowing an infrastructure hypothesis | Which dependency and time sequence support the finding? |
| Application monitoring | Relating platform state to service symptoms | Which mapped application component and user outcome are affected? |
| Service owner or application logs | Confirming transaction or business impact | Did users or scheduled work actually fail, and when? |

### Use safe operational judgment

The most visible finding is not always the highest priority. Rank work by customer impact, time sensitivity, scope, redundancy, and reversibility. During a constrained processing window, a read-only diagnostic may be preferable to a restart until the evidence identifies a failing component. If a security or availability risk is immediate, follow the escalation procedure rather than waiting for perfect evidence.

Before a corrective action, identify the target and expected outcome. Record a rollback condition, define how success will be measured, and coordinate with the service owner. After the action, verify both infrastructure health and application behavior. If health clears but the service remains impaired, keep the incident open and continue along the dependency chain.

## How it works in practice

The payroll application reports longer response times during a maintenance window. A health finding points to a host in the application workload domain.

1. Confirm the affected payroll service, application components, VM identities, workload domain, cluster, host, datastore, and network dependencies.
2. Set a common time range covering the start of user reports, the health finding, and the recent change. Verify collection freshness for the relevant objects.
3. Read the health finding details and determine whether it is active, stale, or based on incomplete collection. Record severity and affected scope.
4. Compare the affected VM with a healthy peer. Examine relevant host, storage, and network indicators without changing the environment.
5. Review diagnostic evidence and event history for the affected component. Align timestamps and identify whether a state change preceded or followed the application symptom.
6. Ask the application owner to verify transaction errors and dependency behavior. Confirm whether the monitored application topology maps to the affected infrastructure objects.
7. Decide whether the evidence supports escalation, a reversible platform action, or additional application investigation. For a change, state the target, expected result, rollback condition, and service validation.
8. After action or recovery, check both health state and an approved payroll transaction test. Keep the case open if user impact persists, even when infrastructure indicators recover.
9. Record the timeline, evidence, decision, and service-owner confirmation. Update the runbook if the diagnostic path or mapping was unclear.

This approach prevents a platform symptom from being mistaken for the whole incident. It also avoids declaring success solely because a health indicator changed color. The operational outcome is a verified service state, supported by infrastructure and application evidence.

Before accepting a quiet chart as evidence, check the collection interval and look for missing samples. Compare the affected transaction with another application on the same host and a payroll transaction on another host. This separates shared infrastructure from a dependency that follows payroll across hosts.

:::predict Which evidence should lead the next step? At 09:12 payroll errors begin, at 09:18 a host health finding appears, and peer workloads show no matching latency. Should the team remediate the host immediately?
No. Preserve the timeline and investigate payroll-specific dependencies alongside the host signal. The later, isolated finding is not enough to explain the earlier application errors.
:::

:::warning Common pitfalls
- Treating a health summary as a root-cause diagnosis. Open details and follow dependencies.
- Restarting a component because a recommendation exists. Check impact, prerequisites, and rollback first.
- Comparing health and application signals from different time ranges. Align the interval and collection freshness.
- Assuming an application view fully maps to VCF inventory. Confirm object relationships and integration coverage.
- Closing an incident when platform health recovers but service checks still fail. Verify the business outcome.
- Running disruptive diagnostics during a critical window without approval. Use read-only evidence first where appropriate.
:::

:::exam-lens Exam focus
- Interpret health status as an investigation entry point and confirm its scope and freshness.
- Use diagnostics and object relationships to test infrastructure hypotheses.
- Correlate application impact with platform evidence without claiming unsupported causation.
- Select safe next actions and verify service recovery after remediation.
:::

## Summary

- Health findings prioritize attention but do not independently establish root cause.
- Diagnostics should follow the affected object's dependencies and preserve useful evidence.
- Application monitoring connects platform observations to service symptoms when mappings are valid.
- Align timestamps and validate the application outcome with its owner or approved check.
- Close an incident only after both infrastructure state and service behavior are verified.
