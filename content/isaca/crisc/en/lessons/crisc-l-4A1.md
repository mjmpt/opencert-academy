---
id: crisc-l-4A1
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-4A1]
title: "Technology principles: service models, trust boundaries, and resilience"
summary: "Explains the technology principles a risk practitioner uses to judge cloud designs, zero trust access, and resilience, and shows how to turn those principles into review questions and decisions."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["technology principles"]
  - url: https://csrc.nist.gov/pubs/sp/800/145/final
    title: "NIST SP 800-145, The NIST Definition of Cloud Computing"
    checked: 2027-01-01
    expect:
      - "cloud computing is a model for enabling ubiquitous, convenient, on-demand network access to a shared pool of configurable computing resources"
      - "five essential characteristics, three service models, and four deployment models"
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "NIST SP 800-207, Zero Trust Architecture"
    checked: 2027-01-01
    expect:
      - "zero trust (zt) is the term for an evolving set of cybersecurity paradigms that move defenses from static, network-based perimeters to focus on users, assets, and resources"
      - "zero trust assumes there is no implicit trust granted to assets or user accounts"
  - url: https://csrc.nist.gov/pubs/sp/800/160/v2/r1/final
    title: "NIST SP 800-160 Vol. 2 Rev. 1, Cyber Resiliency Engineering"
    checked: 2027-01-01
    expect:
      - "anticipate, withstand, recover from, and adapt to adverse conditions, stresses, attacks, or compromises"
      - "cyber resiliency engineering"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Northwind Freight's dispatch platform review

Northwind Freight's CIO wants to move the dispatch platform to a provider before peak season. The vendor calls the offering a private cloud because the servers sit in a dedicated rack. Internal audit finds that capacity is ordered by ticket, takes three weeks to arrive, and is billed as a fixed annual block. Separately, the security team proposes a virtual private network that trusts every company laptop once it connects. The risk committee has one meeting to decide whether the design meets the organization's technology principles before the contract is signed.

:::

## What technology principles are for

Technology principles are the design rules an organization uses to make consistent choices about systems, data, and infrastructure. They answer questions such as where a service should run, who authenticates a user, how a failure is contained, and what evidence shows the design works. Without them, each project reopens the same arguments.

For a risk practitioner, principles are a translation layer. Business objectives describe what the organization needs. Technology principles describe the properties a solution must have to support those objectives without creating unacceptable risk. The review then becomes concrete: does this design keep data recoverable, limit access to the session, and make failure visible?

This lesson focuses on three principles that appear in most infrastructure decisions: the cloud service model, the trust boundary, and resilience. They are not product features. They are ways to describe a design so that risk can be assessed and compared.

## Cloud is a model with five tests

NIST SP 800-145 defines cloud computing as a model that lets a customer reach a configurable pool of shared resources over the network, on demand and with little effort. The same definition says the model rests on five essential traits, offers three service models, and comes in four deployment arrangements. That structure matters because a vendor can use the word cloud while missing the characteristics that create the service's risk profile.

The five characteristics are on-demand self-service, broad network access, resource pooling, rapid elasticity, and measured service. A platform that requires a ticket for every server, takes weeks to add capacity, and bills a fixed annual block fails several of these tests. It may be a well-run hosted environment, but the risk conversation changes when capacity is not elastic and consumption is not measured.

The service model sets the control boundary. In infrastructure as a service, the provider supplies compute, storage, and network foundations while the customer builds and operates the stack above them. In platform as a service, the provider runs more of the runtime and middleware. In software as a service, the provider operates the application and the customer focuses on data, identities, configuration, and use.

| Service model | Provider operates | Customer still owns | Risk question |
|---|---|---|---|
| Infrastructure as a service | Hosting, hardware, network, virtualization | Operating systems, middleware, applications, data | Who patches the guest layer and proves it? |
| Platform as a service | Hosting, runtime, middleware, some services | Application code, configuration, identities, data | Which settings are the customer's responsibility? |
| Software as a service | Application, platform, infrastructure | Data, access, integration, retention choices | How is access reviewed and data handled? |

The table is a starting point. Real contracts split duties differently, so the risk practitioner reads the responsibility matrix and looks for gaps between what the provider covers and what the customer assumes.

## Zero trust replaces the perimeter assumption

NIST SP 800-207 describes zero trust as a set of approaches that shift protection away from fixed network boundaries and toward the people, the devices, and the services being used. The core assumption is that no implicit trust is granted to an asset or account because of its location or ownership. Authentication and authorization of the subject and the device happen before a session to a resource is established.

Consider Northwind's virtual private network proposal. Once a laptop connects, the network trusts it to reach the dispatch database, the billing share, and the maintenance scheduler. If an attacker steals a laptop or a session token, the perimeter does not help. A zero trust design asks a narrower question at each request: who is the user, what device is presenting the request, and should this resource be available now?

That does not mean every access needs a new password prompt. It means the design uses identity, device posture, and policy to decide access per resource rather than treating the local network as a trusted zone. The risk practitioner checks where the decision is enforced, what happens when a device falls out of compliance, and whether the audit trail shows both the user and the device.

:::predict A laptop is stolen with an active session. Which design limits the damage?

A design that authorizes each session against user identity and device posture, and scopes access to the resources that session needs. A perimeter design that trusts any device on the local network continues to trust the stolen laptop until someone notices.
:::

## Resilience is designed before the incident

NIST SP 800-160 Vol. 2 describes cyber resiliency engineering as the capacity to look ahead, hold up under pressure, bounce back, and adjust when conditions turn adverse, whether from stress, attack, or compromise. The definition is useful because it names four capabilities, not one. Backups cover recovery. They do not cover anticipation, resistance during an attack, or adaptation after the event.

For Northwind, resilience questions appear at several layers. Can dispatch continue on a manual board if the platform is unavailable? Are backups isolated from the account that runs production? Has a restore been tested with the dispatch team, not only by the storage team? Does the design change after an incident, or does it return to the same configuration that failed?

A practical test is to ask what the service does at each phase. Withstanding means the service degrades in a controlled way instead of failing entirely. Recovery means the team has a sequence and evidence that it works. Adaptation means lessons from the event change the design.

## Worked example: Northwind's dispatch design

The committee reviews three claims from the proposal against the evidence it was given.

| Claim | Evidence reviewed | Gap | Decision |
|---|---|---|---|
| The offering is a private cloud | Dedicated rack, ticket-based capacity, fixed annual bill | On-demand self-service, rapid elasticity, and measured service are weak or absent | Describe it as hosted infrastructure; do not rely on cloud elasticity in the recovery plan |
| The virtual private network protects access | One login, then full local network reach | Trust is tied to network location, not to user and device per session | Require per-resource authorization and device posture checks for dispatch and billing |
| The provider handles availability | Provider uptime report only | No customer-side manual fallback or tested restore | Add a manual dispatch procedure and a quarterly restore test with dispatch staff |

The committee does not reject the provider. It corrects the labels and adds the controls the labels were hiding. Capacity becomes a constraint in the recovery plan, access moves to resource-level decisions, and dispatch gains a fallback it can run when the platform is down.

## Questions to ask before approval

Use these questions as a short review sequence for any infrastructure proposal.

1. Which service model is actually offered, and where does the responsibility matrix assign patching, identity, logging, and data handling?
2. Does the offering meet the cloud characteristics it claims, or is the label doing work the service cannot do?
3. Where is trust granted, and is it tied to a network location, a device, a user, or a specific resource request?
4. What happens when a device or account is compromised mid-session, and how quickly can access be removed?
5. Which failure modes are anticipated, how does the service withstand them, and when was recovery last tested?
6. What evidence will the risk committee receive after approval, and who owns the next review?

:::warning A label is not a control

Calling a service cloud, zero trust, or resilient does not create the property. Ask for the evidence behind each label: the responsibility matrix, the policy decision point, the restore test record. If the evidence is missing, record the gap in the risk register rather than accepting the adjective.
:::

## Where the decision turns

:::exam-lens Technology principles: labels, boundaries, and evidence

Applying technology principles means reading a design for what it actually provides and separating a real property from a marketing label. A scenario may describe a service called cloud that lacks elasticity, a network that trusts devices by location, or a recovery plan that assumes backups are enough. The assessment centers on the actual service model, the trust boundary, the resilience capability, and the evidence that shows each one. Common confusions include treating a dedicated rack as a cloud deployment model without checking the essential characteristics, treating a virtual private network as zero trust because it authenticates once, treating a backup as a complete resilience plan, and treating a provider's audit report as proof that customer-side controls operate.
:::

## Back to Northwind's contract

Northwind signs a revised statement of work. The provider keeps the dedicated rack, now called hosted infrastructure. The identity team replaces the flat network with per-resource authorization and device checks. Dispatch writes a manual fallback and runs a restore test before peak season. The committee records the remaining exposure: capacity still takes weeks.

The review needed no new product, only clear principles, evidence, and recorded gaps. That is the work objective 4A1 describes.
