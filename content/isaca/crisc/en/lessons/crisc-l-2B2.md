---
id: crisc-l-2B2
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-2B2]
title: "Business impact analysis: turning disruption into recovery targets"
summary: "Explains how a business impact analysis identifies critical functions, quantifies the effect of disruption over time, and produces the recovery targets that continuity and risk decisions depend on."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["business impact analysis (bia)"]
  - url: https://csrc.nist.gov/pubs/ir/8286/d/upd1/final
    title: "NIST IR 8286D, Using Business Impact Analysis to Inform Risk Prioritization"
    checked: 2027-01-01
    expect:
      - "business impact analysis (bia) has historically been used to determine availability requirements for business continuity"
      - "process can be extended to provide a broad understanding of the potential impacts of any type of loss on the enterprise mission"
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "NIST SP 800-34 Rev. 1, Contingency Planning Guide"
    checked: 2027-01-01
    expect:
      - "purpose, process, and format of information system contingency planning development"
      - "business impact analysis"
  - url: https://csrc.nist.gov/glossary/term/business_impact_analysis
    title: "NIST Glossary: business impact analysis"
    checked: 2027-01-01
    expect:
      - "process of analyzing operational functions and the effect that a disruption might have on them"
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "business impact analysis (bia) the process of evaluating the criticality and sensitivity of information assets by determining the impact of losing the support of any resource to an enterprise"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Meridian Regional Health records platform review

Meridian Regional Health is preparing a business case for a new outpatient records platform. The program board has approved the spend but has not agreed how long radiology, pharmacy, and admissions can work without the platform. A vendor demonstration promises a four-hour recovery time objective, and the board treats that number as settled. The risk team notices that the number came from the vendor's reference architecture, not from any Meridian process owner. It runs a business impact analysis for the three functions before the contract signature. The result shows that admissions can tolerate a day offline, while radiology cannot tolerate more than two hours without losing scheduled scans.

:::

## What the BIA is asked to answer

A business impact analysis (BIA) starts from a simple question: if this function or its supporting service stops, what happens, how fast, and how much? The ISACA glossary frames the exercise around the criticality and sensitivity of information assets and the effect of losing the support any resource provides. NIST describes it as an analysis of operational functions and the effect a disruption might have on them. Both definitions point away from the technology inventory and toward the work the organization does.

The output is a set of business decisions expressed as targets and priorities. For each function you should be able to state the maximum tolerable outage, the amount of data loss the business can absorb, the loss that grows with time, and the resources without which recovery cannot start. Those statements belong to the process owner, not to the infrastructure team.

NIST IR 8286D makes the scope wider than continuity planning. It notes that business impact analysis has historically set availability requirements for business continuity, and that the same process can be extended to show the potential impact of many kinds of loss on the mission. That extension matters for risk work: a BIA can feed impact values and asset categorization into the enterprise risk process, not only into a recovery plan.

## Start with functions and the loss curve

The first practical step is to list functions in the language of the business: release a container, admit a patient, settle a payment, onboard a customer. Systems come later, as dependencies. A system-first list tends to reproduce the asset register and misses the fact that two systems may support one function or that one system may support several with very different tolerances.

For each function, ask what loss looks like at one hour, one day, and one week. The shape of that curve is often more useful than a single number. A payment function may lose little in the first hour, then lose transaction fees and customer confidence steadily. A safety function may be intolerable after minutes. The curve also shows where a manual workaround changes the slope.

| Impact category | Question for the process owner | Example measure |
|---|---|---|
| Financial | What does each hour of outage cost, directly and in lost margin? | Revenue, overtime, penalty, idle staff |
| Regulatory and contractual | What report, deadline, or service level is breached, and when? | Filing deadline, contractual uptime credit |
| Safety and clinical | Who can be harmed if the function is unavailable? | Delayed treatment, missed alert |
| Customer and reputation | What will customers or the public notice, and for how long? | Missed orders, public statement |
| Operational and legal | What work piles up and what claims follow? | Backlog, liability exposure |

## A worked example at Meridian

Meridian's risk team interviews the three process owners separately and builds the following first-pass table. The values are the owners' estimates, marked as ranges where the owner is unsure. The team records the source of each estimate so a later reviewer can challenge it.

| Function | Loss at 1 hour | Loss at 1 day | Maximum tolerable outage | Recovery point target |
|---|---|---|---|---|
| Radiology scheduling | 6 delayed scans, 2 urgent | 40 delayed scans, clinician escalation | 2 hours | 15 minutes |
| Pharmacy dispensing | 20 prescriptions queued | 150 queued, manual label process | 8 hours | 1 hour |
| Admissions | Slow check-in, paper forms | 80 patients on paper, billing delay | 24 hours | 4 hours |

Read the table by column. Radiology has the shortest tolerance and the highest immediate harm, so it drives the recovery order. Pharmacy can run on a manual label process for most of a shift, but the workaround needs trained staff and a printer that does not depend on the platform. Admissions can absorb a day, which gives the team room to restore it after the clinical functions.

The vendor's four-hour promise looks different beside these numbers. Four hours satisfies pharmacy and admissions, and it fails radiology by two hours. The team does not reject the vendor. It asks for a design change, a warm standby for the scheduling service, or a documented manual fallback with a named owner. The BIA has converted a technical claim into a requirement with a reason.

## From impact to recovery targets

Three terms carry most of the weight in the output. The maximum tolerable outage, sometimes called the maximum tolerable downtime, is the longest the process owner can accept before the impact becomes unacceptable. The recovery time objective is the target the recovery team commits to for restoring the service, set below the maximum tolerable outage with some margin. The recovery point objective is the acceptable amount of data loss measured in time before the disruption.

These are business targets, not engineering settings. A process owner who says two hours has made a decision about staffing, cost, and risk. The technology team then decides whether replication, backups, or a manual procedure can meet the target, and what it will cost. When the two sides disagree, the gap is a risk to record, not a number to average.

NIST SP 800-34 places this work inside contingency planning. It covers why information system contingency plans are developed, how that work proceeds, and what the resulting document looks like, and it treats the BIA as the input that identifies which systems and operations need contingency plans and how urgent those plans are. The BIA template in that guidance is a reminder that the analysis produces documented decisions, not a conversation.

## Dependencies and the workarounds that fail

An impact estimate is only as good as the dependency list behind it. Meridian's first pass lists the platform, the database, and the network. The interviews add people, facilities, and suppliers: the pharmacy technicians who know the manual label process, the badge system that controls access to the store room, the courier who moves paper orders, and the clearing house that accepts claims.

Two tests expose weak assumptions. First, name the person who will perform the workaround at 3 a.m. on a weekend. If the answer is a role rather than a roster, the workaround is unproven. Second, check what the workaround itself depends on. A manual process that needs a shared drive on the same failed network is not a fallback.

The team also asks each owner what they would stop doing first. Priorities are clearer when a function is asked to shed work. Radiology can postpone routine screening for a day but not urgent reporting. Admissions can stop collecting non-essential demographic fields. That ranking feeds the recovery sequence and keeps the plan short enough to use.

:::predict Meridian's admissions owner says the function can tolerate a 24-hour outage because staff can use paper forms. The team finds that only two of the fourteen admissions clerks have used the paper process, and the forms are stored in the same building as the failed network switch. What should the BIA record for admissions?

The tolerance is unproven, not 24 hours. The paper workaround depends on trained staff and on access to forms, and neither has been demonstrated under the assumed conditions. The BIA should record the estimate as provisional, set an exercise to test the workaround, and treat the gap as a risk until the exercise passes. The process owner may still accept the 24-hour target, but the acceptance now rests on evidence rather than a document.

:::

## Keeping the analysis honest

A BIA ages quickly. A new supplier, a merged team, a changed regulation, or a migrated system can move a loss curve. Three habits keep the document usable. Review the critical functions on a fixed schedule and after any major change. Keep the interview notes and the assumptions beside the numbers, because a target without its reasoning cannot be defended when a budget challenge arrives. Re-run the exercise for any workaround that the plan relies on.

There is also a boundary to respect. The BIA does not choose the risk response. It shows the consequence of disruption and the targets the business needs. Whether to fund a second site, accept a longer outage, or transfer the loss to an insurer is a risk decision made with that information. Mixing the two conversations produces targets that are really budget wishes.

:::exam-lens Using business impact analysis to set recovery priorities

Business impact analysis supplies the impact and targets that risk assessment and continuity decisions depend on. A scenario may give you a disruption, several functions, and conflicting estimates from owners, vendors, or technology teams. The decision is usually about which function drives the recovery order, which target is a business decision, or what evidence is missing before a tolerance can be trusted. Common confusions include treating the recovery time objective as a technical setting, accepting a vendor's recovery claim as the business requirement, and using a system inventory in place of a function list. Another trap is treating the BIA as the response decision; it supplies impact and targets, while the response choice belongs with the risk owner.

:::

:::warning A single number with no owner

A BIA that ends in one recovery number for the whole platform invites false comfort. Different functions share the platform and tolerate different outages. When the output is a single target, the shortest tolerance is hidden inside an average, and the process that cannot wait gets the same recovery order as the one that can. Publish targets per function, name the owner who set each one, and state the workaround assumptions beside them. If a target has no owner, it is an assumption waiting for an incident to test it.

:::

## Back to Meridian's contract review

By the end of the week the risk team has a two-page impact summary for the platform. Radiology carries a two-hour tolerance and a fifteen-minute recovery point target. Pharmacy carries eight hours with a tested manual label procedure as a condition. Admissions carries twenty-four hours and an exercise to prove the paper process.

The vendor is asked to respond to those three rows rather than to a generic four-hour promise. The procurement team adds a clause that requires an annual recovery test and a report on the results. The board still approves the platform, and now the approval rests on what the hospital actually needs rather than on a reference architecture.
