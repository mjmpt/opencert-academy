---
id: cism-l-3.b4
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-3b4]
title: Govern security across suppliers and downstream providers
summary: "Connect supplier selection, contract terms, oversight evidence, and service changes to business risk."
scenario: "A cloud provider’s subcontractor supports a production data pipeline. The primary contract names the provider but does not describe downstream access or how a material subprocessor change reaches the customer."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["management of external services"]
  - url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
    title: "Cybersecurity Supply Chain Risk Management Practices for Systems and Organizations"
    checked: 2026-12-31
    expect: ["Cybersecurity Supply Chain Risk Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Treat the service relationship as a risk boundary

External services can extend the organization’s capabilities and introduce dependencies. A supplier may process information, operate infrastructure, support users, or rely on downstream providers. Risk management should account for the full service relationship that matters to the organization, not only the company named on the invoice.

The data pipeline’s subcontractor may access production records or system components. Before continuing the service, identify what the subcontractor does, which data or systems it can reach, where it operates, and how the primary provider governs it. The customer should understand the service boundary and the evidence it can obtain.

Supplier risk is connected to business risk. A supplier may have strong security practices but still be unsuitable if the service lacks required availability, data location, or recovery. A lower-tier provider may create concentration risk or a single point of failure. Assess the relationship against the service’s purpose and impact.

## Assess before commitment and during service

Due diligence should begin before procurement decisions become hard to reverse. Review the service design, data flow, access model, security evidence, incident history, continuity arrangements, and relevant subcontractors. Tailor depth to risk. A low-impact service does not need the same review as a provider processing sensitive production information.

Do not treat a questionnaire as a complete assessment. Validate important answers with reports, interviews, demonstrations, contract terms, or testing. Check whether evidence covers the exact service, location, and period. If the supplier uses a subprocessor, determine whether the evidence includes that party or whether additional assurance is needed.

Monitoring continues after onboarding. Define which changes require notice, how findings are tracked, how incidents are escalated, and when renewal review occurs. A supplier can change technology, ownership, locations, and subcontractors over time. The customer should know which events trigger reassessment.

| Lifecycle stage | Management action | Evidence |
| --- | --- | --- |
| Selection | Identify service risk and assess provider capability | Due diligence record, architecture, assurance scope |
| Contract | Set duties and evidence rights | Security terms, notice requirements, audit clauses |
| Operation | Monitor service, findings, and changes | Performance reports, incidents, remediation status |
| Renewal or exit | Reassess suitability and data disposition | Updated assessment, deletion or transition evidence |

## Put responsibilities into contracts and workflows

A contract should translate required security outcomes into obligations that can be managed. Depending on the service, terms may address access, data use, locations, incident notice, subcontractors, audit evidence, continuity, vulnerability handling, retention, deletion, and exit support. Legal and procurement specialists should review enforceability and fit.

Contract terms need operational owners. If a provider must notify the customer of a subprocessor change, identify the contact and route the notice to the service owner, security, legal, privacy, and procurement as needed. Define how a materiality decision is made and who can approve continued use. A contractual clause that no one monitors may not provide practical assurance.

The customer and provider should have a shared understanding of incidents. Define what counts as notice, how quickly information is supplied under the agreement, which contacts are used, and how evidence is preserved. Avoid relying on vague terms that create confusion during an event. Confirm that the provider’s process can support the customer’s obligations.

## Manage downstream parties

A primary supplier may use fourth parties for hosting, support, analytics, or maintenance. The customer should assess whether those relationships affect its information or service. It may not need direct control over every downstream vendor, but it does need an appropriate level of visibility and assurance.

Request a dependency map or service description that identifies material downstream roles. Determine whether the provider can add or replace a subcontractor without notice. Review how security requirements flow through the chain and how exceptions are handled. If a downstream party has privileged access, the customer may need evidence about authorization, monitoring, and removal.

If the provider will not disclose a sensitive detail, assess alternatives. The customer might restrict the data, require independent assurance, negotiate a notice process, or select another service. The right choice depends on risk and legal context. Do not treat secrecy as proof of a problem, but do not assume undisclosed dependencies are harmless.

## Review evidence against the actual service

Provider evidence can include independent reports, certifications, penetration test summaries, incident records, recovery tests, and remediation plans. Check scope, dates, exclusions, exceptions, and the assessor’s method. Ask whether the report covers the relevant platform and downstream parties.

Compare evidence with contracts and architecture. If a report covers infrastructure but excludes the data pipeline, it does not prove pipeline controls. If the provider says data is deleted but offers no evidence for backups or subcontractors, clarify the lifecycle. If a finding is open, assess its severity, owner, due date, and interim safeguard.

Use service performance evidence too. Availability and incident response may indicate whether the provider meets business needs. A provider with few reported incidents might have strong controls or weak reporting. Ask how incidents are defined and communicated.

## Plan for failure and exit

Supplier risk includes interruption, insolvency, acquisition, legal change, and service termination. Define how the organization can continue critical operations or transition to another provider. Identify data return, deletion, access revocation, knowledge transfer, and evidence requirements. Test exit arrangements for critical services.

Continuity plans should reflect shared dependencies. A customer may have a backup platform but still depend on the supplier’s identity, DNS, or support portal. Map these dependencies and decide how to operate if the provider is unavailable. Contract rights should align with the technical exit path.

An exit plan that exists only in procurement documentation may not be executable. Assign an owner, retain current service information, and exercise key steps when the impact warrants it. Review after major changes in the supplier or customer architecture.

## Apply the exam lens

When a scenario includes a supplier or downstream provider, identify the service boundary, data, dependencies, contract duties, and owner. Assess evidence against the specific service and keep monitoring for changes. A primary supplier’s assurance does not automatically cover every subcontractor or customer responsibility.

A strong response connects contractual requirements to operational oversight. It assigns notice, review, remediation, and exit roles. If evidence is insufficient, limit exposure or present a decision to an authorized owner rather than assuming compliance.

:::brief Subprocessor review
The customer asks the primary provider for downstream access details, change notice, and evidence coverage. It blocks sensitive production transfer until the change is assessed. The service owner tracks the supplier’s remediation and tests the notification path during the next exercise.
:::

## Set measurable service expectations

Service expectations should define more than uptime. They can cover incident notice, evidence delivery, remediation, access review, and continuity testing. Each expectation needs a measurement source and an owner on both sides. If the primary provider reports that an issue is resolved, the customer should know what evidence confirms the service result. Review recurring misses for cause and impact. A contract remedy may address a failure, but the service owner still needs to decide whether the residual risk is acceptable while the provider corrects it.
