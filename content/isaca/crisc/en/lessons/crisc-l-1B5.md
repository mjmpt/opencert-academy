---
id: crisc-l-1B5
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-1B5]
title: "Frameworks, law, and contracts: the obligations a risk program must respect"
summary: "Shows how legal, regulatory, contractual, and framework requirements differ, how to turn contract clauses into control obligations, and how to run an alignment review when requirements overlap or change."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["risk frameworks, legal, regulatory, and contractual requirements"]
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "NIST SP 800-39, Managing Information Security Risk"
    checked: 2027-01-01
    expect:
      - "structured, yet flexible approach for managing information security risk"
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "NIST SP 800-37 Rev. 2, Risk Management Framework"
    checked: 2027-01-01
    expect:
      - "describes the risk management framework (rmf)"
      - "plan of action and milestones"
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls"
    checked: 2027-01-01
    expect:
      - "catalog of security and privacy controls for information systems and organizations"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Atlas Pay enters a new market with three sets of rules

Atlas Pay processes card payments for online merchants and is opening an office in the European Union. A large retail customer signs a contract that requires breach notification within 24 hours, annual audit rights, and storage of payment data in the region. A financial regulator asks Atlas to show how it manages technology risk across its operations. The company already holds an ISO 27001 certificate and has used a control checklist for years. The head of risk is asked whether the existing framework is enough and where to start.

:::

## Three sources of obligation

Risk programs answer to several kinds of requirement at once. They are not interchangeable, and each one has a different owner, enforcement mechanism, and consequence.

| Source | Who imposes it | Example | Consequence of a miss | Typical owner |
|---|---|---|---|---|
| Legal and regulatory | Legislatures, regulators, supervisory bodies | Breach notification rule, data protection law, payment industry regulation | Fines, sanctions, license conditions, enforcement action | Compliance and legal |
| Contractual | Customers, vendors, partners, insurers | 24-hour breach notice, audit rights, data residency, service levels | Breach of contract, penalties, termination, lost business | Contract owner and legal |
| Framework or standard | Standards bodies, industry groups, or the organization itself | NIST RMF, COBIT, ISO 27001, internal control baseline | Certification loss or audit finding if adopted; otherwise internal gap | Risk and security leadership |

A framework is not a law. It becomes binding when a regulator expects it, a customer requires it, or the organization adopts it as its own standard. A certificate is not proof of compliance with every contract. The three sources can overlap, and they can conflict. The risk program has to see all of them and decide which requirement controls when they do not agree.

The CRISC outline puts frameworks, legal, regulatory, and contractual requirements in one objective because the practitioner's job is to connect them. A control that satisfies a framework may not satisfy a regulator, and a contract may demand more than both. The alignment work is the skill.

## What frameworks provide and what they cannot

NIST SP 800-39 sets out an approach to information security risk management that is structured yet flexible. It provides a way to organize the program across the organization, define roles, and connect risk decisions at different levels. NIST SP 800-37 describes the risk management framework, a disciplined process that includes categorization, control selection, implementation, and assessment, authorization of systems and common controls, and continuous monitoring. NIST SP 800-53 collects security and privacy controls into a catalog that covers information systems and organizations, with the explicit note that controls are flexible and customizable.

Those qualities are strengths, and they are also limits. A framework gives you a structure and a vocabulary. It does not tell you which law applies to your new office, what a specific customer contract says, or whether your evidence would satisfy a regulator. It also does not make a decision for you. A control catalog lists options; the organization still has to choose, implement, and test them in its own context.

Atlas can use its framework to organize the work. It should not assume the certificate covers the new obligations. The first task is to inventory what applies, then map the obligations to controls and evidence.

## Reading a contract as a risk document

A contract clause that mentions security is an obligation with a deadline, an owner, and usually an evidence requirement. The risk team should read the clause, restate it as a requirement, and link it to a control. The table below shows the pattern for Atlas's customer contract.

| Clause | Obligation it creates | Risk if missed | Control and evidence | Owner |
|---|---|---|---|---|
| Breach notification within 24 hours | Detect, assess, and notify the customer within one day of a confirmed incident | Contract breach, customer loss, regulatory exposure | Incident response plan, notification template, contact list, test record | Security operations |
| Annual audit rights | Allow the customer or its auditor to assess controls each year | Customer escalates or terminates; audit findings | Control matrix, evidence repository, assessment reports | Compliance |
| Data residency in region | Store and process payment data in approved locations | Contract breach and regulatory exposure | Cloud region configuration, data flow map, configuration check | Platform engineering |
| Subcontractor flow-down | Ensure vendors meet the same obligations | Risk enters through the supply chain | Vendor register, contract terms, due diligence record | Procurement and risk |
| Data return on exit | Return or destroy data within a stated period | Data retained after termination; breach | Exit plan, deletion procedure, certificate of destruction | Service owner |

Two things happen when a team writes the table. It discovers obligations that no control currently owns, and it discovers clauses that overlap with existing controls. Both results are useful. The gap list becomes work; the overlap list reduces duplication.

## Worked example: one control, three obligations

Atlas's risk team compares the customer contract, the regulator's expectations, and its framework baseline for the same set of controls. The table shows where one control satisfies several obligations and where the strictest requirement wins.

| Control area | Contract requirement | Regulatory expectation | Framework baseline | Decision |
|---|---|---|---|---|
| Encryption of stored payment data | Encrypt card data at rest | Strong encryption for payment data | Encryption control in the baseline | One encryption standard, evidenced by configuration scan |
| Incident notification | Notify customer within 24 hours | Notify authority within 72 hours | Incident response process | Use the 24-hour contract deadline for customer notice and the regulatory clock for authority notice; record both |
| Access review | Annual audit rights over access | Periodic review of privileged access | Quarterly access review | Keep quarterly reviews; retain evidence for the annual customer audit |
| Data residency | Data stored in region | Local processing expectation | No explicit location requirement | Region restriction configured and tested; add location to the data flow map |
| Vendor assessment | Subcontractors meet contract terms | Oversight of critical providers | Vendor risk process | Apply the stricter contract terms to all critical vendors in the region |

The decision column is the important part. When two obligations differ, the team adopts the stricter requirement for the control and records the source of each deadline. It does not average the deadlines or pick the one that is easier to meet. The obligation register keeps the legal source, the contract reference, and the framework reference side by side so a reviewer can see why the control is set the way it is.

The team also checks for conflicts that cannot be resolved by taking the stricter rule. A contract may require data to stay in one country while a regulator requires access from another. A vendor's standard terms may limit audit rights that the customer contract promises. Those cases go to legal and to the risk owner. The risk practitioner documents the conflict, the options, and the decision. Resolving a legal conflict is not a technical control decision.

## Running the alignment review

The alignment review turns a pile of requirements into a plan. The sequence below is the one Atlas uses.

1. Inventory the obligations. List the laws, regulations, contracts, and adopted frameworks that apply to the scope. Record the source, the requirement, the date it takes effect, and the business owner.
2. Map each obligation to the framework and to the controls that address it. Use the control catalog as a reference, but write the mapping in plain language so a business owner can review it.
3. Assess the gap. For each obligation, state whether the control is designed, implemented, tested, and evidenced. Distinguish a design gap from an operating gap.
4. Create a remediation plan. For each gap, assign an owner, a date, and a required outcome. NIST SP 800-37 uses a plan of action and milestones for this kind of tracking, and the same discipline applies outside NIST environments.
5. Validate the evidence. Confirm that the evidence exists, is current, and would satisfy the source of the obligation. A policy document does not prove that a configuration is set.
6. Monitor change. Assign someone to watch for new regulations, contract renewals, and framework updates. Add a review trigger when the organization enters a new market or changes a critical vendor.

The review needs an owner with authority to resolve conflicts. NIST SP 800-37 describes a risk executive function and an authorizing official as roles that provide that kind of decision authority in its framework. The names differ across organizations, but the function does not: someone must be able to accept risk, approve an exception, and require remediation when the gap crosses a tolerance.

## When requirements conflict or change

Requirements move. A regulator issues new guidance, a customer renews with stricter terms, a framework releases a new version, or the company expands into another jurisdiction. The risk program needs a way to absorb the change without rebuilding everything.

The first move is to check whether the new requirement is actually new. Many updates change the evidence expected or the deadline, not the underlying control. Atlas's team keeps a mapping from each requirement to a control so it can see the blast radius of a change quickly.

The second move is to classify the conflict. If one requirement is stricter, adopt the stricter one and document why. If two requirements are mutually exclusive, escalate to legal and the risk owner with the options and the consequences. If the requirement is unclear, ask the source for clarification rather than guessing in a control document.

The third move is to update the record. The obligation register, the control matrix, and the risk register should agree. An exception that is approved in one system but missing from the others is an audit finding waiting to happen. The exception should name the requirement, the reason, the compensating control, the owner, and the expiry date.

:::exam-lens Aligning legal, contractual, and framework obligations

Legal and regulatory requirements, contractual obligations, and frameworks or standards pull in different directions, and this objective shows how a risk program aligns its practices with all three. A scenario may describe a company that holds a certificate but misses a contract clause, two jurisdictions with different notification deadlines, or a framework gap that a regulator treats as a finding. The practical route is to inventory obligations, map them to controls and evidence, adopt the stricter requirement when they differ, and escalate true conflicts. Common confusions include treating a framework or certificate as law, assuming one global policy satisfies every contract, and resolving a legal conflict inside a control document instead of escalating it.

:::

## Back to Atlas Pay

The head of risk starts with an obligation inventory rather than a new framework. The team finds 14 legal and regulatory requirements, 22 contract clauses from three customers, and a framework baseline that covers most of the technical controls. The gaps are concentrated in evidence: the company can show policies but not configuration checks, and two subcontractors have no flow-down terms.

The team builds a remediation plan with owners and dates. It adopts the 24-hour customer notice deadline, adds region checks to the data flow map, and revises vendor contracts. The regulator receives a clear mapping from requirement to control to evidence. The ISO certificate stays useful as a framework reference, but nobody claims it proves compliance with the new market.

:::warning A certificate is not a compliance answer

When a customer or regulator asks for evidence, a certificate answers a narrower question: an auditor found the management system conforms to a standard at a point in time. It does not show that a specific contract clause is met, that a configuration is correct today, or that a new regulation is covered. Keep the certificate, and keep the requirement-to-control-to-evidence mapping beside it. The mapping is what turns a framework into an answer.

:::
