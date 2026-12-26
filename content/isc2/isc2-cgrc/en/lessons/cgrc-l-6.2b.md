---
id: cgrc-l-6.2b
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-6.2]
lang: en
title: "Communicating residual risk: authorizer decisions, conditions and denial"
summary: "Four decisions give authorizers proportionate options. Conditions need reporting and automatic consequences. Narrowing scope preserves value while excluding harm. Denial protects when harm exceeds benefit. Complete presentation earns authorizer trust."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "SP 800-37 Rev. 2, Risk Management Framework for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["risk management framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "SP 800-39, Managing Information Security Risk (NIST)"
    checked: 2026-12-10
    expect: ["managing information security risk"]
  - url: https://www.isc2.org/certifications/cgrc/cgrc-certification-exam-outline
    title: "CGRC certification exam outline (ISC2)"
    checked: 2026-12-10
    expect: ["governance, risk and compliance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A defense logistics agency reviews a warehouse automation system with five open findings. The program requests full authorization. The authorizer reads the posture statement and sees two findings affecting safety interlocks, interim procedures staffed by overtime that expires next month, and milestones dependent on a vendor whose last two deliveries slipped. The authorizer considers a narrowed authorization for non safety functions with monthly conditions. The program team must learn to present residual risk in a form that supports any of the four decisions honestly.
:::

## What you need to know

### Four decisions structure every authorization

Authorizers can authorize operation, authorize with conditions, authorize a narrowed scope, or deny authorization. Each decision is legitimate when the residual risk picture supports it. Programs that present only the first option force authorizers into delay or denial when the picture is mixed. Presenting all four with evidence lets the authorizer choose proportionately, and narrowed authorizations often preserve mission value that outright denial would destroy.

### Conditions must be enforceable and reported

Conditions convert approval into managed risk acceptance. Each condition names the milestone or protection required, its owner, reporting cadence and the consequence of a miss. Safety interlock findings with vendor dependent milestones need conditions that trigger narrowed operation or suspension when dates slip, stated before approval. Conditions without reporting duties are wishes recorded in a decision letter. Authorizers ask who reports what, by when, and what happens automatically on a miss.

### Narrowing scope is a risk control

Scope narrowing removes the highest harm functions from the authorization while preserving mission value elsewhere. Warehouse automation without safety interlock functions can operate under manual interlock procedures with dedicated staffing while the vendor completes repairs. The narrowed boundary, protections and expiry must be explicit, with retesting required before scope expands again. Exam options that treat narrowing as failure miss a proportionate authorizer tool that protects both mission and safety.

### Denial and delay are protective decisions

Denial is correct when residual harm exceeds mission benefit or protections cannot operate. Delay with a credible retest path differs from denial only in timing and alternatives. Programs should present denial and delay consequences honestly, including harm from stopping operations, so authorizers decide with full context. Refusing to name denial as an option does not remove it. It removes program credibility when the authorizer reaches it alone.

### Dissent and assumptions stay in the record

Assessor dissent, vendor delivery history and overtime staffing limits all belong in the residual risk presentation, because authorizers rely on the whole picture. Selective presentation that omits expiring interim staffing converts a known condition risk into a surprise. Decision records that preserve dissent and assumptions protect authorizers later and teach programs to present complete pictures the first time.

### Presenting denial without losing the mission argument

Programs fear presenting denial because denial sounds like failure. Authorizers experience selective presentation as pressure, and pressure destroys trust in the remaining evidence. Presenting denial and delay with their mission costs intact demonstrates that the program understands risk ownership. The warehouse manual operation cost, throughput loss figures and safety staffing needs make narrowed authorization a reasoned middle path instead of a compromise invented in the meeting.

Conditions deserve the same completeness scrutiny as findings. A condition tied to a vendor with two slipped deliveries needs milestone evidence, fallback operation and automatic narrowing triggers, because optimism has a track record here. Authorizers should see vendor history stated plainly. Programs that volunteer adverse delivery history earn credibility for their remaining claims. Concealment discovered later converts a manageable condition into a trust failure.

Decision records protect everyone after the meeting. Conditions, dissent, assumptions and scope limits written into the authorization decision prevent reinterpretation as staffing changes. When the safety interlock retest arrives, the record shows exactly what evidence expansion requires. Programs that treat the decision letter as bureaucracy relearn its contents during the next incident review.

Objective 6.2 decision pattern: determine posture from open finding harm, operating interim protection, milestone trajectory and mission alternatives, including the harm of delay itself. Credit only evidenced protection operating today, discount promised controls to zero, surface aging items and expiring protections as triggers, and date the statement. Present all four authorizer decisions with enforceable conditions, owners, reporting cadence and automatic consequences, preserving dissent and assumptions in the decision record.

Two traps recur in posture stems. The first reports finding counts as risk posture without harm, protection or trajectory. The second presents only the proceed recommendation, hiding conditioned, narrowed and denial alternatives. Answers that weigh operating protection, aging, mission benefit and delay harm, then date the statement with triggers, give authorizers a posture they can actually decide on. Posture reviews should be rehearsed before authorizer meetings, with finding owners able to defend trajectory and protection expiry from evidence rather than optimism.

## How it works in practice

Prepare the warehouse decision presentation with all four options costed.

1. State safety interlock residual risk in harm terms separate from lower risk findings.
2. Show interim staffing expiry dates and the protection gap that follows.
3. Price full authorization, conditioned operation, narrowed scope and denial or delay.
4. Draft enforceable conditions with owners, reporting cadence and automatic consequences.
5. Record dissent, vendor history and assumptions in the decision pack.

```text
AUTHORIZER OPTIONS (excerpt)
Full authorize: Safety findings open, vendor milestones slipped twice, not recommended
Conditioned: Monthly reporting, missed milestone narrows scope automatically
Narrowed: Non safety functions only, manual interlocks staffed days, retest required
Deny or delay: Manual warehouse operation, overtime cost, throughput falls 30 percent
Recommendation: Narrowed authorization, 60 day conditions, retest before expansion
```

Prepare the warehouse presentation option by option. Price full authorization honestly against safety findings and vendor history, draft conditioned operation with automatic narrowing, describe narrowed scope with manual interlocks and staffing, and state denial costs in throughput and overtime. Recommend the proportionate option and record dissent.

### Comparison

| Decision | Risk effect | When it fits |
| --- | --- | --- |
| Authorize | Full residual accepted | Harm within appetite, protections operating |
| Authorize with conditions | Residual managed to milestones | Credible plans and interim protection |
| Narrowed authorization | Highest harm excluded | Mission value separable from risky functions |
| Deny or delay | Operation risk removed, mission harm accepted | Harm exceeds benefit or protection absent |

The options table is the presentation skeleton. Exam answers that present all four decisions with enforceable conditions and recorded assumptions beat answers that advocate one outcome without alternatives. Authorizers decide better when programs present completely.

## Present alternatives with explicit consequences

Before an authorization meeting, make the alternatives concrete enough that the decision owner can compare them. For the regional water billing service, full operation, operation with conditions, a narrower service boundary, and denial each have different effects on customers, staff, and residual exposure. A recommendation may favor one path, but the package should explain why other plausible paths are weaker. If a condition is proposed, name the role that reports progress, the evidence required, the date it is due, and the action that follows a miss. If the condition cannot be monitored, it cannot reliably constrain risk.

A disagreement about scope often looks like a disagreement about risk. Operations may say the new reporting module is optional, while customer service relies on its daily export to resolve disputed bills. Determine which users, data flows, and functions depend on it. Compare workflow records, service commitments, and the system boundary rather than settling the issue by title or ownership. If the module can be separated without disrupting the core service, a narrowed authorization may be credible. If dependencies make separation impractical, describe the real boundary and assess its risk. A paper exclusion that leaves production connections active is not a meaningful restriction.

Conditions should have a defined lifecycle. Record the starting evidence, due date, owner, reporting cadence, verifier, and response to failure. State whether a missed report pauses a function, triggers a new review, or requires another protective measure. Avoid conditions that rely on a future vendor promise as if it were current control performance. Where interim protection is used, explain its operating evidence and limitations. A condition should be proportionate to the risk and feasible for the organization to enforce. If it is not feasible, the honest alternatives may be narrowing or delaying authorization.

Denial can be the responsible outcome when harm remains unacceptable or essential evidence is absent. Explain what would need to change before reconsideration, who is responsible, and what service alternatives are available during the delay. This keeps denial connected to a path forward without disguising it as conditional approval. Likewise, approval with conditions should not be used merely to avoid difficult discussion if the organization cannot meet the conditions. The authorizer’s job is to decide based on residual risk and mission context; the program’s job is to present a complete and credible basis for that decision.

Record assumptions and dissent in a way that future reviewers can interpret. A technical lead may disagree with the likelihood estimate, while the mission owner may accept the service impact in exchange for continuity. Capture the basis of each material view, the evidence considered, the decision owner, and any conditions adopted. Do not turn disagreement into a list of names without reasoning. If an assumption later proves false, the record should show which decision depended on it and what trigger should reopen review. This is how a time-bounded decision remains governable as the system and its evidence change.

:::predict Decision packet evidence: the core billing service can operate without a reporting module, but customer service depends on its export; the module has an unverified vendor access path, and the team cannot enforce the proposed weekly vendor report. Which decision options should the package compare and what must it establish?
Compare a defensible narrowed boundary, enforceable conditional operation, delay or denial, and any full-scope option supported by evidence. Map the export dependency and vendor path, then show whether the boundary can actually be separated and whether any condition has an owner, evidence, deadline, and consequence.
:::

:::warning Common pitfalls
- Presenting full authorization as the only option.
- Conditions with no reporting duty or consequence.
- Hiding expiring interim staffing from the authorizer.
- Treating narrowed scope as failure instead of proportional control.
- Omitting assessor dissent and vendor delivery history.
:::

:::exam-lens Exam focus
- Present authorize, condition, narrow and deny options with evidence.
- Make conditions enforceable with owners, cadence and consequences.
- Use scope narrowing to exclude highest harm functions.
- Record dissent and assumptions in the decision.
:::

## Summary

- Four decisions give authorizers proportionate options.
- Conditions need reporting and automatic consequences.
- Narrowing scope preserves value while excluding harm.
- Denial protects when harm exceeds benefit.
- Complete presentation earns authorizer trust.
