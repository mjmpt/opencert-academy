---
id: cisa-l-3A2
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-3A2]
title: "Challenge the business case and feasibility assumptions"
summary: "A credit union proposes replacing its customer platform. The case forecasts shorter service times and lower support cost, but depends on a vendor interface, a large data conversion, and staff who are already committed to other work."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Business Case and Feasibility Analysis", "Evaluate whether the business cases related to information systems meet business objectives"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["System and Services Acquisition", "mission and business needs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A credit union proposes replacing its customer platform. The case forecasts shorter service times and lower support cost, but depends on a vendor interface, a large data conversion, and staff who are already committed to other work.
:::


## A business case is a decision model

A business case explains why an organization should invest in an information system and what results it expects. It should connect the proposal to enterprise objectives, compare feasible options, describe cost and benefit assumptions, identify risks, and explain how outcomes will be measured. A business case is not only a funding request. It is a basis for deciding whether the expected value justifies the investment and its exposure.

The credit union expects faster service and lower support cost from a platform replacement. Those outcomes depend on a vendor interface, data conversion, and staff capacity. The auditor should test whether the proposal includes these dependencies and realistic costs. If it does not, the forecast may understate time, cost, or risk.

:::brief The “do nothing” option is missing
The proposal compares two vendor products but does not estimate the cost of retaining the current platform with targeted remediation. The current platform has rising support costs, but a full replacement may introduce conversion and outage risk. The decision maker needs a credible comparison that includes status quo, incremental improvement, and replacement where each is technically and operationally feasible.
:::

## Confirm strategic fit and scope

The business case should identify the problem or opportunity and the enterprise objective it supports. If the stated goal is shorter customer wait time, define the affected process and baseline. If the goal is reduced operating cost, identify which costs are expected to fall and which new costs will appear.

Check whether the project scope matches the need. A platform replacement can become a broad transformation if teams add new channels, processes, and integrations. Scope changes may be justified, but their effects on benefits, cost, schedule, controls, and risk should be assessed. Uncontrolled scope expansion makes the original business case less meaningful.

Identify who owns the benefits after launch. Project teams often measure delivery milestones because they are easy to count. The business owner should define outcome measures and collect baseline data. Benefits such as faster service should be measured from the customer's process, not inferred from a technology installation.

## Compare realistic alternatives

Options can include retain and repair, buy a package, build internally, use a hosted service, or defer. Each should be evaluated against the same objectives and decision criteria. A recommendation that compares only two vendor offers may exclude alternatives that better fit risk or capacity.

Technical feasibility asks whether the option can meet architecture, integration, performance, data, and security needs. Operational feasibility asks whether the organization can support the process and system. Economic feasibility compares costs and expected value. Legal and compliance feasibility considers applicable obligations and contract terms. Schedule feasibility evaluates dependencies and delivery constraints. These dimensions can interact.

The auditor should not decide which vendor the organization should select. Audit can evaluate whether selection criteria were approved, applied consistently, and supported by evidence. Review scoring, demonstrations, reference checks, risk assessments, and conflict disclosures. If the selected option scored lower, inspect the documented rationale and approval.

| Feasibility area | Questions for the decision maker | Evidence to examine |
| --- | --- | --- |
| Strategic | Does it support the stated business objective? | Strategy mapping, benefit owner, baseline |
| Technical | Can it integrate and meet architecture needs? | Designs, interface tests, capacity assumptions |
| Operational | Can staff and support teams run it? | Skills plan, service model, staffing assessment |
| Economic | Are lifecycle costs and benefits realistic? | Cost model, assumptions, sensitivity analysis |
| Legal and compliance | Are requirements and contracts addressed? | Applicability analysis, terms, approvals |
| Schedule | Are dependencies achievable? | Milestones, vendor commitments, resource plan |

## Examine assumptions and estimates

Forecasts depend on assumptions about user adoption, transaction volume, conversion quality, supplier performance, staff availability, and support effort. Record significant assumptions and the source of each estimate. If the project assumes that all users will adopt the new service within six months, determine whether evidence supports that timeline.

Separate one-time implementation costs from recurring costs. Include licensing, hosting, support, training, data conversion, security testing, integration, vendor oversight, and decommissioning. A cheap purchase can become expensive if it requires extensive customization. A hosted service may reduce infrastructure work but still require integration, monitoring, and exit planning.

Use sensitivity analysis for uncertain assumptions. Ask how benefits or costs change if adoption is slower, migration takes longer, a vendor milestone slips, or more staff are needed. A single-point estimate can hide risk. The goal is not exact prediction; it is to show leaders which assumptions drive the decision.

Check estimate independence. A supplier's estimate may be useful, but the organization should assess it against its own environment and contract. A project sponsor may have incentives to overstate benefits or understate cost. Independent review can challenge assumptions before funding is committed.

## Evaluate risk and nonfinancial effects

Benefits and costs are not only financial. A platform can improve customer access or reduce manual errors. It can also introduce privacy, availability, fraud, vendor concentration, and conversion risks. The business case should identify material risks and explain response options. An expected benefit does not erase a risk; leaders should consider both.

The credit union's conversion may affect account balances, customer identifiers, permissions, and history. The case should identify data quality and reconciliation needs, test resources, rollback conditions, and service disruption scenarios. If the conversion cannot be reversed easily, the organization needs stronger validation and an informed cutover decision.

Risk acceptance should occur at the appropriate level. A project manager may manage schedule risk within approved limits, but may not have authority to accept significant customer data exposure. The auditor should verify whether risk decisions were made by accountable leaders with relevant evidence.

## Test benefits after implementation

The business case should define how benefits will be checked and when. Compare actual outcomes to a baseline. If support cost was expected to decline, inspect staffing, vendor, and incident costs after launch. If service time was expected to improve, measure the the complete customer process and examine whether exceptions or abandonment increased.

Post-implementation review should also consider delivery performance, control effectiveness, defects, user impact, and lessons. A system can deliver planned functionality while failing to deliver value. If benefits did not occur, determine whether assumptions were wrong, adoption was low, controls limited use, or implementation changed scope.

## Work through the credit union proposal

The auditor examines the problem statement, alternatives, cost model, benefits, risk assessment, supplier evidence, conversion plan, and approval record. The team finds that the forecast excludes two years of parallel support and assumes the vendor interface will be ready before data testing. Staffing records show the conversion team is also assigned to a regulatory project.

The auditor traces those assumptions to the final decision. If decision makers were not informed, the business case may not provide a reliable basis for approval. The report should state the omitted costs and dependencies, explain their effect on the expected outcome, and recommend a revised decision analysis. Audit should not choose the product or take over project planning.

## What this objective tests

Look for strategic fit, credible alternatives, complete lifecycle costs, feasible dependencies, risk analysis, and measurable benefits. The strongest response tests important assumptions and checks whether leaders received enough information to authorize the investment.

:::exam-lens Test the assumptions behind the proposal
Choose the response that compares realistic options, validates cost and benefit assumptions, and makes risks and dependencies visible. A polished forecast is not persuasive when key assumptions lack evidence.
:::
