---
id: vcfarch-l-1.5
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-1.5]
title: "Develop and document a risk mitigation strategy"
summary: "Identify, score, prioritize, and mitigate architectural and operational risks using structured risk registers and traceable controls in VMware Cloud Foundation 9.0."
scenario: "Before approving a production VCF 9.0 build, the risk committee rejects a design packet that lists technical risks without likelihood ratings, owners, residual risk, or concrete mitigation plans."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/10/28/application-versus-infrastructure-level-high-availability-with-vsan-in-vmware-cloud-foundation/
    title: "Application Versus Infrastructure-Level High Availability with vSAN in VMware Cloud Foundation"
    checked: 2026-12-18
    expect: ["fault domain"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/02/06/why-vcf-9-0-improves-it-operations-and-management/
    title: "Why VCF 9.0 Improves IT Operations and Management"
    checked: 2026-12-18
    expect: ["network metrics and properties", "network operations"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/11/04/announcing-vmware-compliance-and-configuration-management-for-continuous-enforcement-across-workloads/
    title: "Announcing VMware Compliance and Configuration Management for Continuous Enforcement Across Workloads"
    checked: 2026-12-18
    expect: ["unauthorized file changes", "auto-remediates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
Your team submits the logical design for a new VCF 9.0 platform to the enterprise architecture review board. Near the back of the document sits a bulleted list titled "Known Risks" containing entries like "rack power failure," "configuration drift," and "network congestion." The board immediately defers approval. Why? A bare list of bad outcomes gives leadership no way to judge probability, business impact, cost of prevention, or accountability.

A strong architect never expects to eliminate every risk completely. Hardware fails, human operators make mistakes during late-night change windows, and budgets cap redundancy. What stakeholders require is a repeatable, documented **risk mitigation strategy** that identifies risks clearly, assesses their severity objectively, chooses an appropriate response strategy, assigns owners, and records the residual risk left behind after controls are applied.
:::

## What you need to know

### Writing actionable risk statements

Every documented risk should follow a structured **cause, event, impact** format so reviewers immediately understand both the trigger and the consequence:

- **Weak statement**: "Storage outage risk."
- **Strong statement**: "Because all three vSAN hosts in the branch cluster share a single top-of-rack switch (cause), a switch failure or firmware crash (event) will isolate the cluster and take local workloads offline until the switch is replaced (impact)."

Clear phrasing also distinguishes **risks** from **issues**. An issue is a problem happening right now; a risk is an uncertain event that has not yet occurred.

### Assessing likelihood, impact, and risk score

Not all risks deserve the same budget or engineering effort. Architects prioritize risks using a qualitative or semi-quantitative matrix combining **likelihood** (how probable the event is) and **impact** (how severely it affects availability, revenue, security, or schedule):

- **Likelihood levels**: Low (unlikely within 12 months), Medium (possible within 12 months), High (likely or expected unless mitigated).
- **Impact levels**: Low (minor inconvenience, workaround exists), Medium (degraded service or non-critical SLA miss), High (major outage, regulatory penalty, data loss, or missed launch).

Multiplying or mapping likelihood and impact yields an **inherent risk score** (the severity before controls are applied). After implementing a mitigation control, you re-score the item to determine **residual risk** (the severity remaining afterward). Stakeholders sign off on residual risk, not wishful thinking that risk dropped to zero.

### The four standard risk response strategies

| Strategy | Meaning | When to use it | VCF 9.0 example |
| --- | --- | --- | --- |
| Mitigate (Reduce) | Lower the likelihood, the impact, or both through controls | Most technical, operational, and security risks | Configure vSAN fault domains across multiple racks, or enable continuous compliance that detects unauthorized file changes and auto-remediates drift. |
| Avoid | Change the design or scope to eliminate the risk source | High-impact, high-likelihood risks with unacceptable exposure | Cancel a stretched cluster across an unreliable WAN link and instead deploy independent regional instances with async replication. |
| Transfer (Share) | Shift financial or operational consequence to another party | Risks outside internal control or specialized domains | Purchase vendor mission-critical support SLAs, cyber insurance, or a managed colocation power-and-cooling guarantee. |
| Accept | Acknowledge the risk and take no extra preventive action | Low-score risks or cases where mitigation exceeds business value | Accept a single power feed in a non-production lab domain, documenting executive sign-off and a contingency rebuild procedure. |

Notice the distinction between **active acceptance** and **passive acceptance**. Active acceptance prepares a documented contingency plan (such as a rebuild runbook or spare parts kit) to use if the risk triggers. Passive acceptance simply logs the risk and accepts the loss if it happens.

### Building a complete risk register entry

A defensible VCF 9.0 risk register tracks these core columns for every risk:

1. **Risk ID**: unique identifier (for example, `RSK-014`).
2. **Description**: written in cause-event-impact format.
3. **Linked source**: reference to the constraint, assumption, or design decision that introduced the risk.
4. **Inherent rating**: likelihood, impact, and combined score prior to controls.
5. **Response strategy**: Mitigate, Avoid, Transfer, or Accept.
6. **Mitigation action and compensating controls**: concrete technical or procedural steps.
7. **Contingency (fallback) plan**: what operators do if the risk materializes anyway.
8. **Owner and review cadence**: named role responsible for executing and monitoring the control.
9. **Residual rating and status**: expected rating after mitigation, plus current state (Open, Mitigated, Accepted, Closed).

## How it works in practice

Apply this five-step workflow during every VCF 9.0 design phase and before every major change window:

1. **Identify risks from all four intake sources.** Review unvalidated assumptions, tight constraints, single points of failure in the logical/physical diagrams, and operational skill gaps. Common VCF 9.0 risk areas include single-rack power or switch dependencies, incomplete network operations visibility, untested DR runbooks, certificate expirations, and unauthorized configuration drift.
2. **Score inherent risk collaboratively.** Invite infrastructure engineers, security leads, and business owners to rate likelihood and impact together. Engineers understand failure probability; business owners understand financial and regulatory impact.
3. **Select proportional controls.** Pair each high or medium risk with a practical response. For example:
   - *Rack failure risk*: Mitigate by spreading hosts across dedicated vSAN fault domains and dual top-of-rack switches, or combine infrastructure availability with application-level high availability.
   - *Blind-spot troubleshooting risk*: Mitigate by centralizing network operations dashboards that expose network metrics and properties alongside compute and storage telemetry so operators spot congestion before packet drops cascade.
   - *Configuration drift risk*: Mitigate by deploying continuous compliance and configuration management that detects unauthorized file changes and auto-remediates non-compliant settings rather than relying solely on quarterly manual audits.
4. **Document residual risk and secondary risks.** Every mitigation can create a **secondary risk**. For example, enabling automated drift remediation fixes unauthorized file changes quickly (lower security risk), but an overly aggressive rule could revert an emergency troubleshooting change during an outage (new operational risk). Record that secondary risk and define an exception workflow.
5. **Review and close risks through the lifecycle.** Keep the risk register alive past go-live. During quarterly operations reviews, verify whether mitigation controls remained active, close risks tied to retired hardware, and re-score residual risks whenever workload criticality increases.

:::predict A production VCF design review finds two unresolved entries. RSK-014 says the branch hosts share one top-of-rack switch, but lists no likelihood, business impact, owner, or fallback. RSK-015 says quarterly manual reviews may miss unauthorized configuration changes; continuous compliance is proposed, but the team has not tested its exception workflow. What must the risk owner submit before the board can judge these responses?
For RSK-014, submit a cause-event-impact statement, inherent likelihood and impact, an accountable owner, a proportionate response, contingency, and expected residual rating. For RSK-015, document the control owner, how detection and remediation will be verified, and how approved emergency changes are handled so the control does not create an untracked operational risk. The board needs residual exposure and evidence, not a list of controls alone.
:::

:::warning Common pitfalls
- **Listing only mitigation ideas without recording residual risk.** Reviewers need to see what exposure remains after spending money on controls. Zero risk rarely exists in production IT.
- **Confusing a risk with a mitigation control.** Writing "Risk: no backups" names a missing control rather than the actual event (data loss or ransomware corruption) and its impact.
- **Assigning risks to "IT Team" instead of a named role or owner.** Shared ownership leads to nobody checking whether the control was actually implemented during deployment.
- **Ignoring secondary risks introduced by mitigations.** Adding complex clustering, manual approval gates, or strict auto-remediation policies solves one problem while potentially slowing recovery or breaking change windows if left undocumented.
- **Treating risk acceptance as silent.** If the business declines to fund redundant hardware to avoid a high-impact risk, require formal written acceptance from an accountable executive sponsor.
:::

These two entries should not receive the same treatment simply because both are technical. RSK-014 describes a concrete shared dependency: the branch hosts rely on one top-of-rack switch. That topology is evidence of a single point of failure, but it does not by itself establish the probability of failure or the business consequence. The risk owner should ask the network team for incident history, maintenance exposure, and replacement lead time. The branch service owner should state which services stop and how long the business can tolerate that interruption. Those facts support ratings that can be reviewed rather than guessed.

RSK-015 has a different evidence gap. The organization is concerned that periodic reviews may not detect changes promptly, and a continuous compliance capability has been proposed. The proposal is a mitigation candidate, not proof that the risk is closed. The team must identify which settings are monitored, who can approve an exception, how an emergency change is recorded, and how remediation is confirmed. An untested automated response could restore a baseline during incident response and disrupt a valid change. That secondary risk belongs in the register with its own owner and operating procedure.

The board should compare response options against the case facts. For the shared switch, mitigation could include reducing the dependency through a diverse network design, subject to physical feasibility, or accepting the exposure with a documented outage plan if the branch impact is low and leadership agrees. Transfer may cover some financial consequences under a service contract, but it does not make the branch service available when the switch fails. Avoidance could mean changing the branch service architecture, but that may conflict with the requirement to operate locally. The response is selected only after the business impact and constraints are known.

For the configuration concern, a control that detects unauthorized changes and supports remediation may reduce exposure, but it must be scoped and tested. The control owner should define a review interval, evidence retention, exception approval, and a rollback procedure. The residual score should reflect the tested detection and response capability, not the feature description in a product announcement. If exception handling remains untested, the residual risk cannot be marked closed merely because automation is planned.

A useful board packet keeps the chain visible: source assumption or design decision, cause-event-impact statement, inherent rating, chosen response, action owner, due date, contingency, verification evidence, residual rating, and approval status. Separate current issues from uncertain events. If the switch is already failing, track that as an issue with immediate remediation while retaining the broader risk entry if the dependency remains. Revisit ratings after the topology changes, the control is tested, or branch service criticality changes. This makes the register operational rather than ceremonial.

:::exam-lens Exam focus
On the 2V0-13.25 exam, `vmware-vcf-arch-1.5` tests both the **structure** of a risk mitigation strategy and your ability to pick the **best response** for a scenario:

- Choose **Mitigate** when a technical or operational control lowers probability or impact (redundancy, fault domains, network telemetry, continuous compliance enforcement, training).
- Choose **Avoid** when changing the architecture removes the exposure entirely (deciding not to stretch a cluster over an unstable WAN).
- Choose **Transfer** when shifting financial or SLA responsibility to a vendor, insurer, or service provider.
- Choose **Accept** when mitigation cost exceeds business impact or when leadership explicitly waives the control on low-criticality workloads.
- Watch for questions asking what **must be documented** alongside a mitigation: always include owner, likelihood/impact rating, mitigation steps, contingency plan, and residual risk (plus executive sign-off for accepted high risks).
:::

## Summary

- An effective risk mitigation strategy turns vague worries into structured **cause, event, impact** statements scored by likelihood and impact.
- Choose among four standard responses (**Mitigate**, **Avoid**, **Transfer**, **Accept**) proportional to business impact and cost.
- Every risk register entry must document inherent risk, mitigation actions, contingency plans, an accountable owner, **residual risk**, and any **secondary risks** introduced by the chosen controls.
- Continuous operational controls such as fault domain design, unified network operations metrics, and automated drift remediation keep VCF 9.0 risk posture verifiable after day one.
