---
id: crisc-l-3A3
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-3A3]
title: "Managing risk across vendors and the supply chain"
summary: "Shows how vendor risk grows into supply chain risk when products and services depend on subcontractors, build systems, and components, and how due diligence, contract terms, and monitoring address that exposure."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["vendor/supply chain risk management"]
  - url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
    title: "NIST SP 800-161 Rev. 1, Cybersecurity Supply Chain Risk Management"
    checked: 2027-01-01
    expect:
      - "risks associated with products and services that may potentially contain malicious functionality, are counterfeit, or are vulnerable"
      - "decreased visibility into and understanding of how the technology they acquire is developed, integrated, and deployed"
  - url: https://csrc.nist.gov/pubs/ir/8272/final
    title: "NIST IR 8272, Impact Analysis Tool for Interdependent Cyber Supply Chain Risks"
    checked: 2027-01-01
    expect: ["cyber supply chain risk management (c-scrm)"]
  - url: https://csrc.nist.gov/pubs/sp/800/218/final
    title: "NIST SP 800-218, Secure Software Development Framework (SSDF)"
    checked: 2027-01-01
    expect:
      - "secure software development framework (ssdf)"
      - "core set of high-level secure software development practices that can be integrated into each sdlc implementation"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief A lab analyzer vendor with a hidden subprocessor

A hospital network buys a software component that reads lab analyzer results into the electronic record. The vendor's security questionnaire is complete and the contract includes a right to audit. Six months later a researcher reports that a library inside the product is unpatched and that the vendor's build server is managed by a subcontractor in another country. The procurement team says the contract transferred the risk. The security team says the questionnaire was passed. Neither team can describe how the component was built or which suppliers sit behind it.

:::

## Supply chain risk is wider than a vendor review

A vendor review usually asks whether a supplier can meet the organization's requirements at the point of purchase. Supply chain risk asks a larger question: what else has to work, or can fail, for the product or service to be trustworthy across its life? NIST SP 800-161 frames the concern around products and services that may contain malicious functionality, be counterfeit, or be vulnerable because of poor manufacturing and development practices. It also names the core difficulty: organizations often have decreased visibility into how the technology they acquire is developed, integrated, and deployed.

That definition matters for the hospital. The vendor is one node. The library maintainer, the build platform subcontractor, the hosting provider, and the shipping or update channel are other nodes. A questionnaire answered by the vendor describes the vendor's controls at a point in time. It does not describe the subcontractor's access to the build server, the library's patch history, or the path by which an update reaches the hospital.

The objective uses the combined phrase vendor and supply chain risk management because the two activities share a process. You assess the supplier, you set requirements, you monitor performance, and you plan an exit. The difference is scope. Vendor management stops at the contract boundary. Supply chain risk management follows the dependencies that cross it.

## Why visibility is the hard part

Visibility fails in ordinary ways. A product team buys a component and records the vendor name but not the open-source libraries inside it. A contract allows subcontracting without notification. A build pipeline pulls a package from a public repository with no integrity check. A vendor changes its hosting region and updates a status page that no one reads. None of these events looks like an attack. Each one removes a piece of the picture the organization needs to judge exposure.

NIST IR 8272 describes cyber supply chain risk management work that evaluates the potential impact of a cybersecurity event across interconnected supply chains. The publication's interdependency tool was later marked withdrawn by NIST, so treat the document as a description of the problem rather than a product recommendation. The problem remains: an event at one supplier can propagate through shared services, shared credentials, or shared code. A hospital that maps only its direct vendors will miss the path that runs through a common identity provider or a shared update service.

A practical response is to build a dependency map before an incident. For each critical product, record the direct supplier, the subprocessors that touch data or code, the components that are maintained outside the contract, and the party that controls updates. Mark which of those parties can reach the hospital's data, credentials, or production environment. The map does not need to be perfect. It needs to show where a single failure could reach more than one critical service.

## A worked example: tracing the lab component

The hospital's security team builds a dependency table for the lab component. The table uses four columns: tier, party, role, and evidence held.

| Tier | Party | Role in the service | Evidence held |
|---|---|---|---|
| Direct supplier | Analyzer software vendor | Sells and supports the component | Security questionnaire, contract, support contacts |
| Subcontractor | Offshore build operator | Manages the vendor's build server | Subprocessor list, access description, audit report |
| Component source | Open-source library maintainer | Publishes a parsing library used by the product | Component inventory, version record, patch feed |
| Hosting | Cloud provider | Runs the vendor's update service | Certification report, region notice, incident contacts |

The table exposes three gaps. The hospital has no contractual notice requirement for the subcontractor. The component inventory came from the vendor's marketing sheet, not from a software bill of materials. The hosting region changed last year without a notification to the hospital. Each gap becomes a risk entry with an owner: procurement for the notice clause, the application owner for the component inventory, and the vendor manager for the region notice.

The team then asks a different question for each tier. For the direct supplier, can the vendor demonstrate secure development practices? For the subcontractor, who can access the build system and how is that access reviewed? For the library, how quickly can the hospital learn about and deploy a fix? For hosting, what happens to the service if the region fails? These questions turn a generic vendor review into a set of testable requirements.

## Due diligence before signature

Due diligence should match the access and criticality of the product. A component that reads lab results and writes to the patient record deserves more than a standard questionnaire. Ask for evidence, not assertions: a recent independent assessment, a component inventory, the vendor's vulnerability disclosure process, its patch timeline for critical defects, and the list of subcontractors that handle data or code.

NIST SP 800-218 provides a common vocabulary for secure software development. Its secure software development framework is a core set of high-level practices that can be integrated into each software development life cycle, and NIST notes that purchasers can use the framework to communicate expectations to suppliers during acquisition. For the hospital, that means asking the vendor to describe how it reviews code, manages dependencies, protects the build environment, and produces evidence for each practice. The framework does not certify the vendor. It gives both sides the same list of questions.

The output of due diligence is a decision with conditions. The hospital may sign, sign with a remediation plan, or decline. It should record which requirements are met by evidence, which are met by contract, and which remain open risks accepted by a named owner. A questionnaire score without that split tells the risk committee very little.

## Contract terms and monitoring after signature

Contracts allocate obligations; they do not remove the hospital's accountability for patient data. Useful terms include a notice requirement for subcontractors and material changes, a right to audit or to receive independent reports, minimum patch and notification timelines, an obligation to provide component inventory on request, and a clear exit or data return process. Each term should have an owner in the hospital who monitors it. A clause no one reads is not a control.

Monitoring after signature is where vendor risk programs often lose momentum. Set triggers rather than an annual calendar. Reassess when the vendor changes a subprocessor, when a critical vulnerability affects a component in use, when a new region or hosting model is introduced, or when the service's criticality changes. Add a feedback path from incident management and from the service desk. A support ticket that says the vendor's update service was unavailable for a day is supply chain evidence, even when no data was lost.

:::predict A vendor passes its annual security assessment, then discloses that a new subcontractor will manage its build pipeline next month. The contract has no notice clause. What should the risk practitioner recommend?

Treat the disclosure as a change that requires assessment before the subcontractor takes over. The hospital needs to know what the subcontractor can access, how its staff are vetted, where the build runs, and what evidence supports its controls. If the contract lacks a notice clause, add one for future changes and use the current disclosure as leverage to obtain the information. The risk owner then decides whether to accept the new arrangement, require controls, or delay the transition. The annual assessment does not cover a party it never examined.

:::

:::exam-lens Managing supply chain dependencies and accountability

In practice, you manage vendor and supply chain risk by telling three situations apart: a direct supplier issue, a dependency that runs through a subcontractor or component, and a contractual allocation that leaves accountability with the organization. A scenario may describe a vendor that passes a questionnaire while a fourth party holds build access, or a contract that is treated as a transfer of all risk. Separate the obligation from the residual risk. Common confusions include assuming outsourcing removes accountability, treating a one-time assessment as continuous monitoring, and ignoring components that are maintained outside the contract. Another trap is mapping only tier-one suppliers when the exposure runs through shared code or shared infrastructure.

:::

:::warning Concentration risk hides behind a healthy vendor list

A vendor list can show twenty suppliers and still hide a single point of failure. Check whether several critical services depend on the same identity provider, the same cloud region, the same build tool, or the same open-source library. If one event could interrupt more than one critical service, the concentration belongs in the risk register with its own owner and an exit or fallback plan. A healthy list of vendor assessments will not show that exposure.

:::

## Back to the hospital's lab component

The hospital reopens the vendor file with a dependency map and three requirements. The vendor adds a subcontractor notice clause, provides a component inventory for the parsing library, and commits to a patch notification window for critical defects. The hospital's application owner takes the inventory, the vendor manager takes the notice clause, and the risk owner accepts the remaining exposure until the next reassessment. The contract still allocates obligations to the vendor. The hospital now knows which risks it still carries and who can see them coming.
