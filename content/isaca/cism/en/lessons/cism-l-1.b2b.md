---
id: cism-l-1.b2b
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-1b2]
title: Govern architecture through acquisition and transition
summary: "Use architecture decisions to expose inherited risk, clarify target-state boundaries, and manage transition conditions."
scenario: "An acquisition combines two logistics businesses. One uses a central identity service and the other relies on local accounts. Leaders want a fast platform merge, but the teams have not mapped shared suppliers or recovery paths."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["enterprise architecture"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "Risk Management Framework for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["Risk Management Framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Treat an acquisition as an architecture change

An acquisition changes business boundaries, technology, people, suppliers, information, and authority. The architecture question is not only how to connect networks. Leaders must understand which capabilities will be combined, which services remain separate, and how the organization will manage risk during transition.

The logistics businesses use different identity models. A fast merge might create shared accounts, duplicate access, or a gap in offboarding. Both companies may depend on the same carrier or cloud provider without realizing the concentration. Recovery assumptions can differ. The transition plan needs a current view of each environment before choosing a target.

Assign architecture owners from both organizations and an executive sponsor who can resolve cross-company decisions. Include business process owners, security, identity operations, infrastructure, legal, procurement, and continuity. Each role brings information that a network-only design misses.

## Build a factual current state

Inventory critical business capabilities and the systems that support them. Identify identities, data stores, interfaces, suppliers, facilities, and recovery dependencies. Record who owns each service and which obligations apply. If the inventory is incomplete, state the gap and prioritize discovery around high-impact services.

Use diagrams at different levels. An executive view can show business capabilities and major dependencies. An architecture view can show identity, data flow, and trust boundaries. An operator view can show interfaces and recovery sequences. Each view needs scope, date, and an owner. Avoid diagrams that look polished but omit known uncertainty.

For the acquired companies, trace a shipment from order intake through warehouse work, carrier handoff, billing, and customer notice. Note where identity changes, where data is copied, and which systems could stop the process. This reveals which integration should happen first and which should remain isolated until controls are ready.

| Current-state question | Transition evidence |
| --- | --- |
| Which identity is authoritative for each worker? | Source records, account inventory, deprovisioning results |
| Which service depends on each supplier? | Contract map and service architecture |
| Where is shipment data copied or retained? | Data flow and storage inventory |
| Which recovery path is shared? | Dependency map and exercise record |
| Who owns each exception? | Decision rights and current risk register |

## Define a target and transition states

A target architecture describes where the organization intends to arrive. Transition architectures describe intermediate states. The target might use a shared identity service with controlled federation. The transition may temporarily retain local accounts, separate tenant boundaries, or duplicate data. Each transition state needs safeguards and an exit condition.

Do not treat the target as an excuse to ignore temporary risk. A six-month migration may leave a legacy account system active. Identify who reviews access, how exceptions are approved, how logs are correlated, and what events cause escalation. State when the interim design ends and who can approve an extension.

Compare transition options. A rapid connection can provide business value but may expand attack paths. A staged connection can limit exposure but require duplicate operations. A temporary service separation may preserve control while slowing data exchange. Present the service effect, cost, risk, and reversibility to the sponsor.

## Manage identity and access during integration

Identity migration is a business and security decision. Determine how users are matched across organizations, which roles are equivalent, and which accounts require removal. Do not merge accounts solely because names or email addresses look similar. Resolve ownership and authority first.

Use staged access. Begin with a limited group and defined services. Confirm authentication, authorization, logging, and recovery. Test joiner, mover, and leaver events across both organizations. Keep a rollback path if the integration creates access errors or service interruption.

Legacy accounts need named owners and review dates. Privileged access should be handled separately from routine access. External workers and suppliers may have accounts in both environments. Ensure that contract end dates and access removal responsibilities are aligned.

## Govern supplier and resilience dependencies

Acquisitions can create hidden supplier concentration. Both companies may use the same hosting or identity provider under different agreements. A failure at that provider could affect the combined business more than either team expected. Map critical providers, downstream parties, support paths, and recovery assumptions.

Contract terms can conflict. One contract may require a particular notification route while another sets different evidence expectations. Procurement and legal should review the changes. Business owners decide whether service terms support the target architecture. Security advises on risk and safeguards.

Test recovery across the combined service. A backup environment may depend on the identity service being migrated. A carrier connection may only accept addresses from the old environment. Exercise representative transactions and verify operational handoffs before retiring the legacy path.

## Record decisions and change triggers

Architecture decisions should state context, options, constraints, consequences, owners, and approval. Link them to risk assessments and investment plans. If a team deviates from the target, document the reason and review condition. An undocumented exception can become a permanent architecture.

Define triggers that require reassessment: a new supplier, a data-flow change, an access incident, a delayed migration, a new legal requirement, or a failed recovery test. Route these signals to owners who can act. Keep the architecture and inventory current as transitions complete.

## Apply the exam lens

When an acquisition changes enterprise architecture, map current capabilities and dependencies before selecting integration controls. Define the target and transition states, especially identity, data, suppliers, and recovery. Assign owners and manage temporary exposure through explicit safeguards and exit conditions.

A strong answer does not connect environments simply to speed a merger. It uses business objectives and risk context to sequence change, validates assumptions, and gives leaders a decision record they can revisit.

:::brief Integration gate
The sponsor approves federation for a limited service group, retains separate privileged accounts during the first phase, and requires offboarding reconciliation. A carrier transaction and recovery exercise must pass before the legacy identity platform is retired.
:::

## Govern integration standards and exceptions

An enterprise may define patterns for identity federation, data exchange, logging, and recovery. Those patterns reduce repeated design work, but acquired systems may not satisfy them immediately. The architecture owner should distinguish a temporary transition exception from a permanent target design. Record the affected service, business reason, safeguards, approval, and review trigger.

If a local account must remain during migration, identify who reviews it, what access it retains, and when it will be removed. The exception should not cover unrelated accounts. Test the removal process before decommissioning the old identity service. A transition record should link to the project milestone that ends the exception.

Use a governance forum to resolve conflicts between business speed and risk. Participants should see the options and consequences. The forum can approve an interim state within delegated authority or escalate to an executive when risk crosses a threshold. Preserve the decision and update diagrams after the outcome. Architecture review is a continuing governance practice, not a one-time project gate.
