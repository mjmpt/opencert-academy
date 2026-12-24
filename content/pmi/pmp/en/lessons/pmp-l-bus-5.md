---
id: pmp-l-bus-5
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-bus-5]
lang: en
title: "Plan and manage risk: identification and analysis"
summary: "Identify risks, analyse probability and impact, and maintain responses in the risk register."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Project scenario
A flood barrier programme for a coastal town carries a risk register last updated at approval, nine months ago. Since then the steel supplier entered administration of a sister company, new storm surge data raised design water levels, and the town council election changed the political appetite for road closures. The register still lists generic weather risk with no owners. The programme manager must rebuild risk identification from current conditions, analyse risks quantitatively enough to prioritise, develop a risk management plan, and execute responses that survive contact with procurement and politics.
:::

## Identifying and analyzing project risks

### Identification uses current evidence, not approval era memory

**Identification uses current evidence, not approval era memory**: Identifying risks means scanning the project fresh: internal causes, external threats, suppliers, regulation, environment, and assumptions that expired. The flood programme adds steel supply concentration after the sister company administration, revised surge levels invalidating design assumptions, and council politics affecting closure permits. Identification methods combine checklists from past programmes, specialist workshops, assumption reviews, and supplier intelligence. Each risk is phrased as cause, event, and effect: because steel supply is concentrated, supplier failure could delay barrier fabrication by months. Cause phrasing matters because responses attack causes, while event only phrasing invites passive hope. Fresh identification at gates replaces the approval era register that quietly stopped describing the project.

Judge identification by whether each risk states cause, event, and effect from current evidence.

### Analysis prioritises by probability, impact, and exposure

**Analysis prioritises by probability, impact, and exposure**: Analysing risks scores probability and impact to rank attention, then quantifies exposure where money decisions follow. Steel failure at thirty percent probability with 200000 cost consequence gives expected monetary value of 60000. A drainage delay at twenty percent with 50000 consequence gives 10000. Total priced exposure of 70000 informs contingency discussions with arithmetic instead of adjectives. Qualitative scoring serves the wider register: surge level revision scores high impact because it touches design, permits, and public safety duties. Analysis also separates threats from opportunities, since revised funding rules might favour accelerated procurement. Ranked analysis directs response budgets toward exposure, not toward whichever risk owner argues longest.

Judge analysis by whether probability, impact, exposure, and EMV are recorded and summed where money follows.

### Responses are chosen per risk with owners and triggers

**Responses are chosen per risk with owners and triggers**: Risk responses for threats include avoid, transfer, mitigate, and accept, chosen by cost effectiveness and control. Steel concentration mitigates through dual sourcing qualification and early fabrication slots, accepted residual priced in contingency. Surge data risk mitigates through design review against new levels before fabrication locks. Political permit risk transfers partially through early council engagement and legal agreement on closure windows. Each response carries an owner, trigger or timing, cost, and residual exposure after treatment. Opportunity responses mirror the logic: exploit accelerated funding by locking steel prices early. Responses without owners are wishes, and wishes populate registers that look managed while exposure grows unmanaged.

Judge responses by whether strategy, owner, trigger timing, cost, and residual exposure are recorded per risk.

### The register and plan are maintained as live instruments

**The register and plan are maintained as live instruments**: Developing the risk management plan sets roles, cadence, scoring scales, budgets, and reporting products for risk work. Maintaining the register means monthly review at programme level, event driven updates when suppliers or regulations move, and retirement of risks that pass or materialise into issues. Poor IT security style risks in other programmes follow the same pattern: register entries decay into fiction without review rhythm. Status communication carries top exposures to the board with response progress, mirroring the impediment practice from the previous lesson. A maintained register is the difference between risk management as a project capability and risk management as an approval binder nobody opens again.

Judge maintenance by whether cadence reviews update entries, retire dead risks, and report top exposures upward.


## Scoring probability, impact and triggers

Rebuild flood barrier risk identification, analysis, responses, and the maintenance cadence.

1. Run fresh identification across suppliers, design data, politics, regulation, weather, and expired assumptions.
2. Phrase every risk as cause, event, and effect, with an accountable owner.
3. Score probability and impact, compute EMV for priced risks, and rank by exposure.
4. Choose avoid, transfer, mitigate, or accept per risk, with triggers, costs, and residuals.
5. Write the risk management plan: roles, cadence, scales, budgets, and board reporting.
6. Set monthly and event driven register reviews, retiring passed and materialised items.

```text
risk register extract (rebuilt, month 9)
R-03 steel supplier failure: 30 percent x 200000 = EMV 60000, mitigate dual source
R-07 drainage delay: 20 percent x 50000 = EMV 10000, mitigate sequencing
total priced EMV: 70000, contingency discussion basis
R-11 surge levels revised: impact high, design review before fabrication
R-14 closure permit politics: transfer via council agreement, owner sponsor
review cadence: monthly programme, event driven on supplier news
```

The rebuilt register prices what the board must fund and ranks what the team must act on first. Expected monetary value converts steel concentration from a worry into a 60000 exposure with a mitigation whose cost can be compared honestly. Cause phrasing exposes the interventions: dual sourcing attacks concentration, design review attacks stale surge assumptions. Monthly cadence plus event triggers keeps the register describing the current project instead of the approval ceremony.

| Risk | Exposure | Response |
|---|---|---|
| Steel failure | EMV 60000 | Mitigate dual source |
| Surge levels | High impact design | Mitigate review first |
| Permit politics | Schedule threat | Transfer via agreement |

## Watch for these delivery traps

- **Approval era registers.** Stale risks describe a project that no longer exists.
- **Event only phrasing.** Without causes, responses have nothing to attack.
- **Adjective analysis.** High and scary without probability or EMV cannot rank budgets.
- **Ownerless responses.** Strategies assigned to nobody are wishes filed as management.
- **Register reviewed never.** Monthly cadence is the difference between instrument and binder.

```oca-walkthrough
{
  "id": "pmp-l-bus-5-risk-lifecycle",
  "mode": "flow",
  "platform": "PMI Risk Management",
  "title": "End-to-end project risk management flow",
  "caption": "Identifying, scoring, prioritizing, and planning responses for both threats and opportunities.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "id",
      "label": "Identify Risks",
      "sub": "Threats & opportunities"
    },
    {
      "id": "qual",
      "label": "Qualitative Analysis",
      "sub": "Prob \u00d7 Impact scoring"
    },
    {
      "id": "resp",
      "label": "Plan Responses",
      "sub": "Owner & triggers"
    },
    {
      "id": "mon",
      "label": "Monitor & Review",
      "sub": "Residual & new risks"
    }
  ],
  "steps": [
    {
      "label": "1. Identify Early",
      "note": "Surface risks across workshops, checklists, assumptions, AI dependencies, and external scans.",
      "activeNodes": [
        "id"
      ]
    },
    {
      "label": "2. Analyze & Prioritize",
      "note": "Score probability, impact, and urgency to focus attention on high-exposure items.",
      "activeNodes": [
        "qual"
      ]
    },
    {
      "label": "3. Assign Responses",
      "note": "Name one risk owner, concrete response strategy, trigger condition, and contingency reserve if needed.",
      "activeNodes": [
        "resp"
      ]
    },
    {
      "label": "4. Monitor Continuously",
      "note": "Revisit the risk register in regular meetings to retire closed risks and catch secondary risks.",
      "activeNodes": [
        "mon"
      ]
    }
  ]
}
```

:::predict A team identifies 45 potential risks in a kickoff workshop and immediately asks the sponsor for contingency budget covering all 45. Why is this premature?
Perform qualitative (and where warranted, quantitative) risk analysis first to prioritize probability, impact, proximity, and urgency. Concentrate response budgets and owner attention on high-exposure risks rather than spreading effort evenly across trivial items.
:::

:::warning Include opportunities alongside threats
Risk management is not only defensive. Scan deliberately for positive opportunities (such as reusable AI tooling, lower-carbon infrastructure discounts, or parallel vendor synergies) that can accelerate value or reduce total lifecycle cost.
:::

### Broadening risk identification sources

Avoid relying solely on one brainstorming session at kickoff. Pull potential threats and opportunities from assumption logs, prior lessons learned, supplier financial health checks, regulatory roadmaps, sustainability assessments, and AI-dependency reviews. Scoring probability, impact, and proximity consistently lets the team direct mitigation budgets toward the few exposures capable of derailing business value.


:::exam-lens What the July 2026 ECO tests
- Identify risks fresh as cause, event, and effect with owners.
- Analyse probability, impact, and exposure, using EMV where money follows.
- Choose responses per risk with triggers, costs, and residual exposure.
- Maintain the register on a cadence with board exposure reporting.
:::


### Month-nine risk review and funding decision

The month-nine review starts with the steel supplier update, the revised storm-surge information, and the closure-permit discussion. The risk owner for R-03 confirms the source and date of the supplier information, then records the cause, possible event, and schedule or cost effect. At 30 percent probability and $200,000 consequence, the simple expected monetary value is $60,000. R-07’s 20 percent probability and $50,000 consequence produce $10,000. Their combined $70,000 is a planning exposure for discussion, not a guaranteed loss or an automatic contingency request. The finance owner checks whether the consequences overlap, whether the estimates are current, and whether the organization’s chosen quantitative method supports adding them.

Before funding dual sourcing, procurement identifies qualification lead time, capacity, quality evidence, and price basis. The risk owner compares response cost with the $60,000 exposure and records residual probability and impact after mitigation. The surge-level change is not reduced to an “impact high” label alone: engineering names the revised input, the design decision date, the analysis required, and the fabrication hold point. The sponsor owns the closure-permit relationship in this illustrative case, but the project team confirms actual authority and any required public process before relying on an agreement.

The register review records a decision for each entry: continue response, change response, accept residual exposure, escalate, convert a materialized event to an issue, or retire with rationale. Monthly review is the planned cadence in this scenario, while verified supplier, design, or political changes trigger an earlier update. The board receives the top exposures, response owners, due dates, changed assumptions, and decisions needed. A response is not complete because an action was assigned; the owner reports evidence and the remaining exposure at the next review.

All probabilities, dollar impacts, dates, and response assumptions here are fictional case inputs. The arithmetic illustrates expected monetary value and does not establish a real project contingency. PMI’s public [PMP certification page](https://www.pmi.org/certifications/project-management-pmp) and [new exam page](https://www.pmi.org/certifications/project-management-pmp/new-exam) provide exam context, not project-specific risk estimates.
