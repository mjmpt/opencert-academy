---
id: cisa-l-4B2
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4B2]
title: "Assess resilience across business services"
summary: "A customer portal remains online during a cloud region fault, but its identity provider and payment service are unavailable, so users cannot complete transactions."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["System and Operational Resilience", "ability to continue business operations"]
  - url: https://csrc.nist.gov/pubs/sp/800/160/v2/r1/final
    title: "Developing Cyber-Resilient Systems: A Systems Security Engineering Approach"
    checked: 2026-12-31
    expect: ["cyber resiliency", "anticipate, withstand, recover from, and adapt to adverse conditions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A customer portal stays reachable during a cloud region fault, but its identity provider and payment service are unavailable. Users can load the page but cannot complete transactions. Management describes the architecture as resilient because the web tier has multiple instances.
:::

## Define resilience in service terms

Resilience is the ability of a system or service to continue delivering acceptable outcomes through disruption, restore capability, and adapt based on experience. The exact definition and targets belong to the organization. An audit should examine the business service and its dependencies rather than count redundant servers.

The portal scenario illustrates the difference between component availability and service resilience. Web pages are reachable, but customers cannot authenticate or pay. Define what “available” means from a user and business perspective. Identify critical transactions, acceptable degraded modes, service boundaries, and the evidence used to determine whether customers can complete essential work.

Resilience includes preparation, response, recovery, and learning. It may involve technology architecture, operating procedures, people, suppliers, communications, data integrity, and decision authority. A design may prevent some failures, tolerate others, and recover from those it cannot prevent. No single control eliminates every disruption, so management should understand assumptions and residual exposure.

## Map failure modes and dependencies

Build a service map from user action through identity, application, network, data, payment, monitoring, and external providers. Identify shared dependencies across supposedly separate components. Two application instances in different zones may still rely on one directory, control plane, network route, software release, or privileged team. Redundancy helps only when the alternate path remains independent for the failure being considered.

Use threat and hazard scenarios grounded in the service. Examples include equipment failure, software defect, configuration error, malicious activity, loss of a facility, supplier outage, capacity exhaustion, and loss of key staff. Evaluate combinations where a primary failure also affects the recovery mechanism. The objective is to expose assumptions, not predict every possible event.

For each scenario, ask what fails, what is detected, what can continue, who decides, and what evidence confirms restoration. Consider whether service degradation is visible to monitoring and users. A healthy infrastructure metric can coexist with failed business transactions. Monitoring should cover important outcomes and dependencies, with clear ownership for investigating alerts.

## Assess architectural and operational safeguards

Review design choices that support continuity: distribution of critical components, capacity headroom, failure isolation, alternate connectivity, data replication, configuration control, and recovery procedures. Evaluate the design against identified scenarios. Avoid assuming that a technology feature automatically provides resilience; inspect its configuration, scope, limitations, and tested behavior.

Operational practices matter as much as architecture. Controlled changes reduce the chance that one deployment disables all redundant components. Capacity management can prevent overload during failover. Configuration baselines help restore known settings. Incident procedures should identify decision makers and communication paths. Staff must understand how to operate in a degraded state without creating unsafe or inconsistent records.

A failover mechanism may introduce a new risk. Automatic switching can move traffic to an unhealthy replica, or a shared credential can allow an attacker to affect both primary and alternate environments. A manual process may avoid an unsafe switch but take too long if authority is unclear. Test the actual decision and execution path rather than assuming either automation or human intervention is inherently safer.

## Evaluate recovery design and data consistency

Determine how the organization restores services and data after disruption. Identify recovery dependencies, sequence, required staff, alternate resources, and validation steps. A system should not be declared recovered merely because a process started. Confirm that users can perform priority transactions and that records are complete and consistent.

Replication and backups address different failure conditions. Replication can support availability, but may copy an erroneous or malicious change. A backup may preserve a prior state, but restoration takes time and may require separate credentials or infrastructure. The organization should understand these differences and test the path that matches the scenario.

For the portal, assess whether identity and payment providers have alternate arrangements, how customer sessions behave after failover, and whether transactions can be safely retried. A retry that duplicates a payment is a business failure even if the API returns success. Reconciliation and idempotent transaction handling may be part of the service's resilience evidence. Verify claims using test results and incident records.

## Exercise assumptions and learn from disruptions

Exercises should test a stated objective and reveal whether people, processes, technology, and providers work together. A discussion exercise may validate roles and decision paths. A technical failover test may validate a component under specific conditions. Neither alone proves full service recovery. Understand scope, exclusions, production risk controls, and whether exercise conditions resemble credible disruption.

Examine plans, scenarios, participant lists, observed timings, defects, and corrective actions. Ask whether the exercise tested dependencies and business outcomes. A test that confirms a backup file exists is narrower than a restore and application validation. A failover performed only in an isolated environment may not prove supplier coordination or customer communications.

Review actual incident reports for missed alerts, extended workarounds, data reconciliation problems, and unclear authority. Compare incident experience with the risk analysis and service map. Lessons should update design, procedures, training, supplier arrangements, or recovery priorities. Verify that corrective actions have owners and that later evidence demonstrates effectiveness.

## Use measures with context

Resilience indicators may include service transaction success, time to detect, time to restore, recovery test results, dependency coverage, unresolved exercise findings, or repeated incidents. Define how each metric is calculated and what decision it supports. A mean restoration time can hide a severe tail event or exclude business validation. Report distributions and exceptions where averages obscure material risk.

| Evidence | What it can establish | What it cannot establish alone |
| --- | --- | --- |
| Redundant component inventory | Some duplicate capacity exists | Independent failure domains or service continuity |
| Successful failover test | A specified path worked under test conditions | Recovery from every disruption or data integrity |
| Backup completion record | A backup process reported completion | Usable restoration and business validation |
| Availability dashboard | Defined technical checks passed | Successful end-to-end customer transactions |
| Incident review | Documented response and learning | That corrective actions remain effective |

## Form an assurance conclusion

The auditor should connect resilience objectives to service requirements, architecture, operating controls, exercises, and incidents. Obtain evidence across those layers. Interview statements help explain design, but corroborate them with configuration, monitoring, test outputs, and transaction validation. If a supplier controls a dependency, review available assurance and the organization's own monitoring and contingency arrangements.

For the portal, report that web tier redundancy does not preserve the customer transaction when identity and payment dependencies fail. Determine whether the business has approved this exposure and whether tested alternatives exist. A suitable recommendation might improve dependency mapping, validate end-to-end recovery, or establish a controlled degraded service. The exact action depends on impact and feasibility.

:::exam-lens Test the whole service under disruption
Assess dependency independence, detection, continuity, recovery, data integrity, exercise quality, and follow-up. Resilience evidence must show acceptable business outcomes, not merely redundant components.
:::
