---
id: cisa-l-2B2
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-2B2]
title: "Maintain oversight across the vendor lifecycle"
summary: "A utility outsources customer identity verification to a provider. The service is business critical, but procurement, security, and operations each hold different pieces of the contract and oversight record."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["IT Vendor Management", "Evaluate whether IT vendor selection and contract management processes meet business, legal, and regulatory requirements"]
  - url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
    title: "Cybersecurity Supply Chain Risk Management Practices for Systems and Organizations"
    checked: 2026-12-31
    expect: ["risks associated with products and services", "risk assessments for products and services"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A utility outsources customer identity verification to a provider. The service is business critical, but procurement, security, and operations each hold different pieces of the contract and oversight record.
:::


## Outsourcing does not outsource accountability

Vendors can supply software, infrastructure, specialist skills, data processing, and operational services. They can also introduce dependencies that the organization cannot fully observe. Management remains accountable for deciding whether the service is suitable, defining oversight, and understanding residual risk.

The utility depends on a provider for identity verification. If the service is unavailable, new customers may not be able to open accounts. If the provider mishandles data, the utility may face customer, legal, and operational consequences. The audit should inspect how the organization selected the provider, what the contract requires, how performance is monitored, and how the relationship can be changed or ended.

:::brief Procurement approved the provider, but service owners cannot find the test results
The provider passed a procurement review three years ago. The service now handles more data and supports additional account types. Security holds a questionnaire, procurement holds the contract, and operations holds incident records. Effective oversight connects these views and repeats due diligence when the service, risk, provider, or requirements change.
:::

## Assess risk before selection

Due diligence should match the service's importance and exposure. Review provider capability, ownership, financial and operational stability, security practices, subcontractors, data locations, continuity, and relevant incidents. The organization should identify which risks it can accept and what evidence is needed before onboarding.

The audit should determine whether the review covered the actual service and data. A general security questionnaire may not address a critical identity workflow. A certification may show that a provider maintains a management system, but its scope and period matter. A report can omit the service, control, location, or complementary customer responsibilities that matter to the organization.

Selection should also consider alternatives and concentration. If only one provider can supply a critical capability, the organization should understand exit difficulty and fallback options. A lower price does not remove a resilience or privacy concern. Business owners should know tradeoffs before approval.

## Make the contract operational

Contracts establish responsibilities and remedies. Relevant terms may include service scope, availability, incident notification, security requirements, data use, retention, subcontracting, audit evidence, change notice, continuity, support, and termination. Exact terms depend on the service and applicable obligations. The auditor should verify that the signed agreement matches the service actually delivered.

Service-level agreements need defined measures, sources, reporting periods, exclusions, and consequences. A target that excludes maintenance windows may not reflect customer impact. A provider can meet a response-time target while taking too long to restore service. Review what the metric measures and how failures are handled.

The contract should give the organization an appropriate way to obtain assurance. This may involve reports, testing results, incident information, or audit rights. A contractual right that operations cannot exercise may be ineffective. Determine who requests evidence, who interprets it, and how gaps are escalated.

| Vendor lifecycle stage | Governance question | Evidence |
| --- | --- | --- |
| Selection | Were risks and alternatives considered? | Due diligence, business case, approvals |
| Contracting | Are responsibilities and evidence rights clear? | Signed terms, service schedules, data clauses |
| Onboarding | Were access and integration controls tested? | Configuration, test results, owner sign-off |
| Operation | Are performance and risk monitored? | Service reports, incidents, reviews, remediation |
| Change | Are material service changes assessed? | Change notices, impact analysis, approvals |
| Exit | Can data and service transition safely? | Exit plan, export tests, deletion evidence |

## Monitor provider performance and risk

Ongoing monitoring should include service performance, incidents, changes, security evidence, open actions, and provider risk. Frequency should match criticality and change. A critical identity service may need frequent review of incidents and availability. A low-risk commodity provider may need less intensive oversight.

The service owner should understand what a provider report proves. Review scope, period, exceptions, subservice organizations, and complementary controls. If the report identifies an exception, determine whether it affects the utility and what action is needed. A clean report from a prior period does not prove current performance.

Monitor changes to ownership, subcontractors, hosting, data use, and support. A contract may require notice, but the organization needs a process to review it. If a new subcontractor receives customer data, confirm that privacy and security conditions still apply. If the provider changes its platform, assess integration and recovery effects.

## Control vendor access and integration

Provider staff may need privileged access, support access, or data interfaces. Access should be approved, limited, monitored, and removed when no longer needed. Use organization-controlled identities where feasible, and establish how emergency access is reviewed. Shared or persistent vendor accounts can make attribution and revocation difficult.

Trace an access request from contract authorization to system permissions and activity records. Check whether provider staff can reach only the relevant service. Inspect how access changes are approved and how logs are reviewed. A clause stating that the provider uses access controls is not evidence that the utility has verified its own integration.

Data and service interfaces should have owners, secure transfer methods, validation, error handling, and reconciliation. Test an event from the utility's system through the provider and back. If a failed request is queued, determine who monitors and resolves it. Interface failure can create both operational and data-quality risk.

## Plan for failure and termination

Business continuity planning should consider provider outage, cyber incident, loss of a key subcontractor, and inability to obtain records. The organization needs to know which functions can operate manually, for how long, and with what risk. Exercise the plan with realistic dependencies.

Exit plans should cover transition, data export, knowledge transfer, access revocation, continued service, and verified deletion where appropriate. A plan that says “move to another vendor” is not enough. Determine whether the data can be exported in a usable form and whether another provider can support the process. Exercise critical steps before a crisis when practical.

If the relationship ends, retain evidence that access was removed and data was returned or deleted according to the agreement. Check provider-held backups and subprocessor records as relevant. The organization should preserve records needed for audit, legal, or business purposes through an approved method.

## Work through the identity service

The auditor reviews the original risk assessment and asks why it has not been refreshed since the service expanded. The team compares contract scope with current data flows and account types. It inspects provider assurance evidence, open exceptions, incident notifications, service reports, and access records. It tests a customer verification from submission through decision and examines how failed cases are handled.

The provider's report covers the hosting platform but not the utility's account configuration. The utility has no evidence that it tested the new integration. The report should state this boundary and assess whether the missing test leaves a material control gap. It should not claim the provider is insecure based only on a scope limitation.

## What this objective tests

Look for risk-based selection, clear contractual responsibilities, active monitoring, controlled access, and a tested exit or continuity plan. The strongest response identifies what evidence the organization must obtain and how it follows up when a vendor report or service measure reveals a gap.

:::exam-lens Follow oversight through the relationship
Choose the action that evaluates the provider in context, checks contract and operating evidence, and preserves accountability with the organization. Vendor assurance is useful only when its scope matches the service and the organization acts on exceptions.
:::
