---
id: crisc-l-4A8
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-4A8]
title: "Assessing emerging technology before the business commits"
summary: "Explains how to evaluate cloud, artificial intelligence, zero trust, and other emerging technologies for threats, vulnerabilities, and opportunities before a pilot becomes a dependency."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["emerging technologies"]
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "NIST AI Risk Management Framework"
    checked: 2027-01-01
    expect:
      - "voluntary artificial intelligence risk management framework (ai rmf 1.0, or framework 1.0)"
      - "manage risks associated with"
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "NIST SP 800-207, Zero Trust Architecture"
    checked: 2027-01-01
    expect:
      - "zero trust assumes there is no implicit trust granted to assets or user accounts"
      - "zero trust (zt) is the term for an evolving set of cybersecurity paradigms that move defenses from static, network-based perimeters to focus on users, assets, and resources"
  - url: https://csrc.nist.gov/pubs/sp/800/145/final
    title: "NIST SP 800-145, The NIST Definition of Cloud Computing"
    checked: 2027-01-01
    expect:
      - "five essential characteristics, three service models, and four deployment models"
      - "cloud computing is a model for enabling ubiquitous, convenient, on-demand network access to a shared pool of configurable computing resources"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Northline Freight's six-week pilot

Northline Freight wants a generative assistant to draft replies to customer service emails, and the operations director wants to replace the virtual private network with a zero trust design. The warehouse team has also proposed IoT cold-chain sensors and an invoice reading robot. The board has approved a six-week pilot. The vendor asks for 18 months of chat transcripts to tune the model, and the security team is told to approve the pilot before the next board meeting. The risk practitioner receives four proposals, one budget line, and almost no time. She decides to score the proposals on the same criteria and to attach conditions to any approval.

:::

## Emerging technology is still a risk decision

The word emerging describes how much is known about a technology, not whether it can be assessed. The outline for this domain asks the practitioner to weigh new technologies and shifts in the environment for threats, weaknesses, and opportunities. The method is familiar: understand the use case, the data, the dependency, and the exit path, then compare the result with the organization's risk appetite.

Novelty changes the uncertainty, not the question. A team that has never run a model in production does not know how it fails. A team that has never exited a cloud service does not know how hard it is to leave. Treat the first review as an evidence-gathering exercise. Ask the vendor for documentation, ask the business for the decision the pilot supports, and write down what would make the organization stop.

The evaluation should cover opportunities as well as threats. A new service may reduce manual handling, shorten recovery time, or remove a single point of failure. A risk review that only lists objections will be bypassed by a business sponsor who has a deadline.

## Cloud changes the boundary, not the accountability

NIST SP 800-145 defines cloud computing as a model that delivers network access, whenever and wherever it is wanted, to a pool of shared and configurable computing resources. The same definition notes five essential traits, three service models, and four deployment arrangements. Those categories are not trivia. The service model tells you which layer the provider operates and which layer your team still controls. The deployment model tells you who shares the infrastructure and where the data sits.

For Northline, the assistant runs as software as a service. The provider operates the model and the application, and Northline still owns the data it sends, the identities that reach the service, and the decision to keep or delete the output. The risk team asks four questions before the pilot: what data leaves the organization, who can access it inside the provider, where it is stored, and how it is returned or deleted at exit.

Cloud does not remove accountability. It moves the control boundary. The contract, the identity integration, the logging configuration, and the exit plan are the evidence that the boundary is managed.

## AI risk needs its own framing

NIST released a voluntary risk management framework for artificial intelligence (AI RMF 1.0, sometimes shortened to Framework 1.0) to help organizations handle the risks that come with artificial intelligence. The framework is intended for voluntary use and focuses on building trustworthiness into design, development, use, and evaluation. It is guidance, not a certificate, and using it does not prove that a model is safe.

A practical review asks what the model is allowed to do, what data it learns from, who reviews its output, and how a wrong answer is detected. For Northline's email assistant, the answers shape the pilot. The assistant drafts replies, and a human sends them. The vendor may not train on Northline data unless the contract says so. Prompts and outputs are logged for a limited period. The pilot excludes account numbers and complaint records until the data handling is agreed.

Write the answers into the pilot terms. A framework that lives only in a slide does not constrain the vendor, the data flow, or the person who wants to go live early.

## Zero trust is a design principle, not a product

NIST SP 800-207 describes zero trust as a set of approaches that shift protection away from fixed network boundaries and toward the people, the devices, and the services being used. It states that under zero trust, an asset or an account receives no automatic trust merely because of where it sits or who owns it. Authentication and authorization are treated as separate functions performed before a session to a resource is established.

That definition changes the question Northline should ask. The question is not "which product says zero trust on the box" but "which resources does this session reach, and what proves the user and device should reach them". A vendor can sell a gateway, a posture check, or a micro-segmentation tool. The architecture is the set of decisions about identity, device state, resource sensitivity, and logging.

A reasonable first phase limits access to the most sensitive application, requires strong authentication, and records every session. The team measures how many access paths still depend on the old network location. A pilot that only renames the virtual private network has not tested the design.

## Worked example: scoring four proposals

Northline's risk team scores the four proposals on the same four dimensions: data sensitivity, reversibility, dependency on the vendor, and the ability to detect a failure. The table records the result and the decision.

| Proposal | Data involved | Reversibility | Vendor dependency | Detectability | Pilot decision |
|---|---|---|---|---|---|
| Email drafting assistant | Customer messages, no account numbers | High, drafts only | High, model and platform | Drafts reviewed by a person | Approve with data limits and human review |
| Zero trust network replacement | Session and resource access metadata | Medium, phased by application | High, gateway and identity provider | Session logs and policy decisions | Pilot on one sensitive application |
| IoT cold-chain sensors | Temperature and location | Medium, hardware installed | High, device firmware and cloud | Device alerts, limited by coverage | Defer until device standard is agreed |
| Invoice reading robot | Supplier invoices | Low, feeds payment system | Medium, model and workflow | Sampling and reconciliation only | Reject for now, revisit with a separate control |

The email assistant scores well on reversibility because a person sends every reply. It scores poorly on data handling until the contract blocks training on Northline data and sets a retention period. The pilot is approved with those conditions and a review date.

The zero trust proposal is a design change rather than a new data store. It reduces implicit network trust but adds a dependency on the identity provider and the gateway. The pilot is limited to one sensitive application, with strong authentication, per-session authorization, and logging, and a measure of how many access paths still rely on the old network.

The sensor proposal looks simple and is not. The devices will sit in warehouses for years, need identity and patching, and create a dependency on a vendor that may change ownership. The decision is to defer, not because sensors are bad, but because the organization has no device lifecycle standard to apply.

The invoice robot is rejected for the pilot because an error flows directly into payment. That does not close the idea. It moves the conversation to a narrower use case with a reconciliation control and a sample audit.

## Run the pilot with exit criteria

A pilot is a bounded experiment with a decision at the end. Use a short sequence to keep it bounded.

1. State the hypothesis and the measure that would support scaling or stopping.
2. Classify the data and limit the pilot to the least sensitive set that can test the hypothesis.
3. Agree contract terms for training, retention, access, breach notice, and deletion.
4. Put controls in place: single sign-on, least privilege, logging, human review, and a kill switch.
5. Monitor usage and collect evidence for the review date.
6. Decide to scale, extend with new conditions, or stop, and record the reason.

The exit criteria should be written before the pilot starts. A pilot that ends with "the users liked it" has measured enthusiasm, not risk. A pilot that ends with evidence on data flows, error rates, and control operation gives the board something it can approve or reject.

:::predict A vendor says its product "delivers zero trust" because it checks device posture at login. Northline still lets any company laptop on the office network reach every internal application without another check. Is the design zero trust?

No. A posture check at login is one input. Zero trust assumes no implicit trust based on network location, and it authorizes each session to a specific resource. The office network still grants broad reach to internal applications. The team should map resource access, require authentication and authorization for each session, and reduce lateral movement before calling the design zero trust.

:::

:::exam-lens Evaluating emerging technology threats and opportunities

Emerging technologies call for an evaluation of threats, vulnerabilities, and opportunities before adoption moves ahead. A scenario may describe a cloud service, an artificial intelligence pilot, or a zero trust proposal with a vendor claim attached. The decisions to separate are the service and deployment model, the data and control boundary, the voluntary nature of a risk framework, and the difference between a product feature and an architecture principle. Common confusions include treating cloud as automatically less secure or automatically compliant, treating the AI risk framework as a certification, treating zero trust as a network segment or a single product, and treating a pilot approval as a production approval. The safe pattern is to bound the pilot, limit the data, write exit criteria, and keep the decision with the business owner.

:::

## Back to Northline's pilot

The board receives a one-page decision. The email assistant runs for six weeks with a limited mailbox, no account numbers, human review, and a contract that blocks training on Northline data. The sensor proposal waits for a device standard. The invoice robot returns as a narrower experiment with a reconciliation step.

The risk team also gives the operations director a zero trust map: which resources are reachable from the office network, which sessions rely on location rather than identity, and which application should be the first to require per-session authorization. The pilot has not made Northline zero trust. It has given the organization a way to test the claim and a record of what still has to change.
