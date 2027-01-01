---
id: crisc-l-3B1
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-3B1]
title: "Control frameworks, types, and standards"
summary: "Separates governance frameworks, control catalogs, configuration benchmarks, and standards, and shows how control types work together to treat a risk and produce assurance evidence."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["control frameworks, types, and standards"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls"
    checked: 2027-01-01
    expect:
      - "catalog of security and privacy controls for information systems and organizations"
      - "controls are flexible and customizable"
  - url: https://www.isaca.org/resources/cobit
    title: "COBIT (ISACA)"
    checked: 2027-01-01
    expect:
      - "governance objectives"
      - "align governance objectives with business priorities"
  - url: https://www.cisecurity.org/cis-benchmarks
    title: "CIS Benchmarks"
    checked: 2027-01-01
    expect:
      - "cis benchmarks"
      - "consensus-based effort of cybersecurity experts globally to help you protect your systems against threats"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief One control set for a company with three estates

A logistics company runs an on-premise warehouse system, a public cloud analytics platform, and a fleet of Windows laptops. The new chief information security officer is asked to produce one control framework for the board. Three teams send three different answers: IT sends a control catalog with twenty families, the cloud team sends a vendor configuration guide, and the internal audit team sends a governance framework with domains and objectives. The board asks which document is the standard and whether adopting all three means the company is compliant. The CISO realizes the question is not which framework wins. It is which layer each document answers.

:::

## Frameworks, catalogs, benchmarks, and standards

The word framework gets used for several different objects. That loose usage causes real confusion in board papers, because the documents answer different questions.

A governance framework describes how the organization directs and monitors technology. COBIT is the ISACA example. It sets out governance objectives and management objectives, and it is designed to align governance objectives with business priorities. It helps a board ask whether the right decisions are being made, who is accountable, and how performance is measured. It does not give a server administrator a list of settings.

A control catalog is a library of safeguards with a common structure. NIST SP 800-53 is a library of safeguards covering security and privacy for information systems and the organizations that run them. Its controls are flexible and customizable and are organized into families such as access control, incident response, configuration management, and supply chain risk management. A catalog gives you language and coverage; it does not tell you which controls apply to your system or how to configure a specific product.

A configuration benchmark is a product-level baseline. CIS Benchmarks come from a shared effort by security practitioners worldwide to help organizations defend their systems against threats, and they are organized around specific technologies and products. They answer a narrow question: how should this operating system or database be configured to reduce a known class of weakness? A benchmark is not a governance model, and it is not a complete control set for an organization.

A standard is a requirement that the organization has decided to follow. It may come from a regulator, a customer, an internal policy, or a recognized body. Standards tell you what must be true; frameworks, catalogs, and benchmarks help you organize and achieve it. The board's question, "are we compliant?", can only be answered against a named standard and a defined scope. Adopting three documents does not create compliance.

## Control types and what they are for

Controls are also classified by when they act and by how they are implemented. The common functional types are preventive, detective, corrective, directive, and compensating.

Preventive controls stop an event before it happens. Approval workflows, role-based access, encryption, and input validation belong here. Detective controls discover an event or a deviation after it happens: log review, file integrity monitoring, reconciliation, and exception reports. Corrective controls restore the desired state after an event: restore from backup, revoke a credential, apply a patch, or fail over to a secondary site. Directive controls tell people what to do: policies, standards, and procedures. Compensating controls provide an alternative safeguard when the primary control cannot be applied, such as extra monitoring around a legacy system that cannot enforce multifactor authentication.

The same risk usually needs more than one type. A preventive control can fail, so a detective control shows that it failed, and a corrective control limits the damage. A control set with only preventive controls gives no evidence of whether they are working. A control set with only detective controls learns about losses after they occur.

Controls are also described by implementation: administrative, technical, and physical. An approval workflow is administrative, a firewall rule is technical, and a locked door is physical. The labels help when you map a catalog to a real environment, because a single control objective may need several implementations across those categories.

## A worked example: one risk, five controls

A logistics company wants to treat the risk of unauthorized changes to its warehouse system. The table maps the control types to concrete controls and evidence.

| Control type | Example control | What it addresses | Evidence |
|---|---|---|---|
| Preventive | Change approval before production deployment | Stops unapproved changes | Approved change tickets and deployment logs |
| Detective | File integrity monitoring on production binaries | Finds changes that bypassed approval | Alerts, triage notes, monthly review record |
| Corrective | Restore from verified backup | Returns the system to a known state | Restore test report and recovery time |
| Directive | Change management policy and standard | Sets the rule and the roles | Policy approval and training record |
| Compensating | Manual comparison of production and repository builds | Covers the period before automated deployment controls mature | Comparison worksheet and reviewer sign-off |

Read the table as a set of dependencies. The preventive control depends on the directive policy and on the approval workflow. The detective control assumes someone reviews the alerts. The corrective control is only useful if the backup was tested. The compensating control has an owner and an expiry date, because it covers a gap rather than a permanent design.

## Choosing a framework for the question

Start with the decision you need to support. A board asking whether technology risk is governed properly needs a governance framework with clear objectives, roles, and performance measures. A security team building a control baseline needs a control catalog and a mapping to the standards it must meet. A platform team hardening a database needs a product benchmark. An audit team testing a specific requirement needs the standard and the assessment procedure.

COBIT's design guidance makes the same point from the governance side: a governance system has to fit the organization's unique goals, risks, and needs. You cannot copy another company's framework and expect it to answer your board's questions. NIST SP 800-53 makes the same point for controls: they are flexible and customizable, and they are meant to be selected as part of an organization-wide risk management process. Selection is a decision, not a download.

For the logistics company, the answer is a layered model. COBIT provides the governance structure and the objective language for the board. NIST SP 800-53 provides a control catalog to select from for the warehouse system, the cloud platform, and the endpoint fleet. CIS Benchmarks provide product baselines for the operating systems and databases inside those systems. Internal standards record which controls and baselines the company has adopted, for which scope, and with what exceptions.

## Mapping without pretending equivalence

Organizations often map one framework to another to reduce duplicate work. Mapping is useful when it shows coverage and gaps. It becomes dangerous when someone treats a mapping table as proof that meeting one control satisfies another. NIST publishes crosswalks and relationship tables, and it warns that mappings are not always one to one and that relationship analysis can be subjective.

Use a mapping for three tasks: find gaps in coverage, avoid duplicate evidence requests, and explain a control to an auditor who uses a different framework. Do not use a mapping to skip an assessment. If a control in one catalog is mapped to a requirement in another, the assessor still needs evidence that the control is designed and operating for the scope in question. The mapping tells you where to look. It does not tell you what you will find.

## Evidence and assurance

A control exists on paper until someone shows it works. For each selected control, record the control objective, the implementation, the owner, the frequency, the evidence, and the test method. The control objective is the statement of the desired result the control is meant to achieve. The test method explains how the assessor will sample or inspect the evidence. This structure connects the framework to the assurance process.

Assurance also has a maturity dimension. A manual approval that is consistently applied is a different level of confidence from an automated pipeline with enforced gates and logged exceptions. The framework choice does not set maturity; the operating evidence does. When the board asks whether controls are effective, the answer should name the scope, the evidence period, the test method, and the exceptions found.

:::predict The logistics company adopts CIS Benchmarks for every server and tells the board it is now compliant. What is missing from that claim?

The claim names a configuration baseline but no standard, scope, or assurance. CIS Benchmarks cover product settings, not governance, access review, incident response, vendor risk, or the many controls a full control set requires. The company also needs to show that the benchmarks were applied to the right systems, that deviations were approved, and that the settings remained in place over the evidence period. A benchmark is a useful layer. It is not a compliance conclusion.

:::

:::exam-lens Matching governance, control catalogs, and benchmarks

Frameworks, control types, and standards sit at different layers, and a scenario turns on placing the request in the right one. A question may describe a board asking for governance, a team looking for a control library, or an administrator hardening a database. Separate the governance framework from the control catalog, the configuration benchmark, and the mandatory standard. Also separate preventive, detective, corrective, directive, and compensating controls by what they do. Common confusions include treating a framework as a certification, treating a catalog as a list that must be implemented in full, treating a benchmark as a legal requirement, and calling a monitoring alert a preventive control.

:::

:::warning A control library is not a control program

Downloading a catalog and mapping every control to a spreadsheet creates the appearance of coverage without the work. A control program needs selection tied to risk, an owner for each control, evidence that it operates, and a test cycle that finds failures. If your framework project ends with a mapping workbook and no changes to who does what, you have produced a reference document, not a control environment.

:::

## Back to the logistics board

The CISO brings one page with four layers. COBIT gives the board the governance objectives and the accountability map. NIST SP 800-53 gives the security team a catalog from which it selects controls for each estate, with a short rationale for each selection. CIS Benchmarks give the platform teams configuration baselines, with approved deviations recorded. The internal standard names the adopted controls, the scope, and the test cycle. The board's question changes from "which framework do we adopt?" to "which risks are covered, who owns each control, and what evidence shows it works?"
