---
id: cisa-l-2A1
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-2A1]
title: "Determine which external requirements apply to IT"
summary: "A regional health network opens an online service in three countries. Its technology team has a list of laws and standards, but nobody can show which services, records, or vendors each requirement affects."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Laws, Regulations, and Industry Standards", "Evaluate the organization's management of IT policies and practices"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["requirements derived from mission and business needs, laws, executive orders, directives, regulations, policies, standards, and guidelines", "catalog of security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A regional health network opens an online service in three countries. Its technology team has a list of laws and standards, but nobody can show which services, records, or vendors each requirement affects.
:::


## A requirement needs an accountable owner

Organizations face requirements from laws, regulations, contracts, professional standards, and internal commitments. The auditor should determine which requirements apply to the systems and processes in scope. A list of names is not enough. For each requirement, the organization needs to understand its source, applicability, accountable owner, related controls, evidence, and process for monitoring changes.

The health network's service spans several countries and uses vendors. Applicability may depend on where a person is located, where records are processed, what service is provided, and which legal entity operates it. The audit team should not assume that one jurisdiction's rule applies everywhere or that a vendor's assurance statement resolves the customer's obligations. Legal and compliance specialists should interpret requirements. Audit evaluates whether the organization has an effective process to identify and meet them.

:::brief A requirement list with no service mapping
The compliance office stores a spreadsheet of laws and industry standards. It has no link to applications, data types, vendors, or control owners. The auditor should select a material requirement and trace it through the service inventory, data flow, assigned control, and evidence of operation. Missing mappings indicate a governance gap even if the spreadsheet itself is current.
:::

## Separate the source from the control

A law or regulation states an obligation. A standard may provide a common control or management approach. A contract may create a specific commitment. An internal policy translates requirements into organizational rules. Procedures explain how staff carry them out. These layers are related but not interchangeable.

For example, a requirement to protect personal information does not specify every configuration setting for a cloud service. The organization should identify relevant risks, select controls, assign owners, and monitor whether the controls operate. A standard can inform that design, but the organization remains responsible for determining applicability and meeting its obligations.

The auditor should inspect the requirement mapping and ask how it was created. Does the organization track which legal entities, countries, products, and data types are in scope? Does the process include new service launches and acquisitions? Are changes reviewed by qualified people? Are exceptions approved and time-bound? A requirement can be missed if the mapping process depends only on annual manual review.

## Trace requirements into evidence

Select a requirement and follow the chain. Identify the source and effective date. Determine which service, data, or activity it covers. Find the internal policy and control designed to address it. Identify the responsible owner and the evidence expected to show operation. Then test whether that evidence exists and is reliable.

For a privacy obligation, the chain might start with a requirement governing personal data. It continues through data inventory, purpose and retention rules, access controls, vendor terms, and a process for handling data subject requests. The audit should establish which portions apply to the service under review. It should not infer compliance from the existence of a privacy policy alone.

For a security standard, the organization may map requirements to access, monitoring, configuration, and incident controls. The auditor should understand whether the chosen framework is mandatory, contractually required, or adopted voluntarily. The same control can support several requirements, but one control does not automatically satisfy every clause. Evidence must demonstrate the particular obligation being tested.

| Mapping element | Audit question | Evidence to inspect |
| --- | --- | --- |
| Requirement source | What authority created the obligation? | Official text, contract clause, standard edition |
| Applicability | Which entity, service, location, data, and period are covered? | Legal analysis, service inventory, data-flow map |
| Control owner | Who is accountable for implementation and monitoring? | Responsibility matrix, policy assignment |
| Control design | How does the organization address the obligation? | Policy, architecture, process, configuration |
| Operating evidence | What demonstrates performance during the period? | Logs, approvals, reports, cases, test records |
| Change monitoring | How are new and revised requirements detected? | Review workflow, alerts, change records, approvals |

## Evaluate change monitoring

Requirements change. A new service, law, regulator interpretation, contract renewal, or technology deployment may change scope. The organization should use a defined process to detect relevant changes and assess their effect. It may involve legal, privacy, security, procurement, architecture, and business owners.

The auditor can test that process with a recent change. Trace the source notice to an applicability decision, impacted services, assigned control updates, and implementation evidence. Determine whether the change reached the right owners and whether the organization tracked completion. A newsletter subscription is not proof that the organization assessed the change.

Check for multiple change triggers. A company can discover a new requirement through a regulator notice, a business expansion, vendor contract terms, or a customer commitment. If the process monitors only legal publications, it can miss obligations created by a new product or agreement. If teams depend on one compliance analyst, test whether the process survives absence or turnover.

## Handle gaps and exceptions

When a control does not meet a requirement, identify the affected scope, evidence, and risk. Determine whether the issue is a control design gap, a failure of operation, an incomplete mapping, or an evidence weakness. These conditions require different responses. A control may operate consistently but fail to address the obligation. A suitable control may exist but lack evidence for the sampled period.

Exceptions should have an authorized owner, rationale, compensating measures, review date, and expiration or renewal condition. A general statement that “the business accepted the risk” is not enough. Identify who had authority to accept it and whether the decision was informed by the relevant obligation. Some requirements may not permit a business exception. Audit should not imply that risk acceptance overrides a legal obligation.

If the auditor lacks expertise to interpret a legal clause, consult qualified counsel or compliance staff. Preserve the independence of the audit conclusion. The specialist clarifies the requirement; the auditor evaluates whether the process and controls operate as intended.

## Worked review of the health service

The team selects a requirement related to patient information and asks the network to identify covered services, jurisdictions, providers, and data stores. It compares the mapping with the service architecture and vendor contract. The privacy owner explains the control design. The auditor then selects records from the service launch and tests whether access, retention, and vendor oversight evidence matches the mapped obligation.

The team also traces a recent regulatory change through the compliance process. It inspects the notice, the applicability decision, the affected-service list, owner assignments, and completion records. If the network cannot show whether a vendor is in scope, the auditor reports the mapping and oversight gap, not an unsupported claim that the vendor violated the law.

## Communicate a bounded conclusion

The report should name the requirement source and describe the scope reviewed. Explain whether the organization identified applicability, assigned ownership, designed controls, and monitored changes. If the audit tested only one service or one period, state the boundary. Do not claim enterprise-wide compliance from a limited review.

A useful recommendation addresses the process weakness. It may call for a maintained requirement register linked to services and control owners, a review trigger for launches and contract changes, or evidence that exceptions receive authorized review. The organization chooses implementation, but should demonstrate how the action closes the gap.

## What this objective tests

Look for a complete path from source requirement to applicable service, control owner, operating evidence, and change monitoring. Distinguish legal interpretation from audit evaluation. The strongest response verifies applicability and evidence, then states the conclusion within the reviewed scope.

:::exam-lens Follow the requirement into operation
Choose an action that verifies what applies, maps it to controls and owners, and tests evidence from the period. A current policy list or a framework certificate does not by itself establish that the organization met each applicable requirement.
:::
