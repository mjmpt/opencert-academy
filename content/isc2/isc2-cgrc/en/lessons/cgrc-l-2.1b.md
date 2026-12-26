---
id: cgrc-l-2.1b
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-2.1]
lang: en
title: "System categorization and impact levels: FIPS 199 thinking"
summary: "FIPS 199 impact levels describe potential harm, not current posture. The high water mark rolls information types up to system level. Separation must be proven before it lowers a category. Category selects baselines and oversight intensity. Triggers require recategorization as missions and data change."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/b/final
    title: "SP 800-53B, Control Baselines for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["baselines"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "SP 800-37 Rev. 2, Risk Management Framework for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["risk management framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/12/r1/final
    title: "SP 800-12 Rev. 1, An Introduction to Information Security (NIST)"
    checked: 2026-12-10
    expect: ["introduction to information security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A university research computing cluster serves public teaching workloads and unpublished grant data with commercial value. The information security office proposes one moderate rating for the whole platform. A principal investigator argues the grant data deserves high protection. Teaching staff fear controls that will slow public courses. The categorization decision needs impact analysis per information type, not a negotiation based on volume or loudest voice.
:::

## What you need to know

### Categorization follows potential impact, not current controls

FIPS Publication 199 categorizes information types and systems by the potential impact of a loss of confidentiality, integrity or availability. Impact levels are low, moderate or high, judged by harm to individuals, operations, assets or the mission. Current control strength does not lower the category. A poorly controlled high impact system stays high impact, which is exactly why it needs stronger controls. Exam scenarios confuse weak implementation with low impact. Keep the two judgments separate.

Categorization starts with information types and their impact, then rolls up to the system level using the high water mark principle for mixed systems. If one component processes high impact information in a way that loss affects the system mission, the system takes the higher level unless the design truly separates that information and risk. Separation claims need architecture evidence, not assertion. Document the roll up logic so assessors can reproduce it.

### Impact analysis needs harm statements

Impact levels become credible when tied to concrete harm. A moderate confidentiality impact might mean serious adverse effect such as loss of unpublished research advantage. High impact means severe or catastrophic effect such as major financial loss or harm to individuals. Write those harm statements per information type and review them with data owners. Generic labels without harm analysis produce arbitrary ratings that auditors cannot follow.

Availability and integrity often dominate the analysis outside government settings. A claims system with modest confidentiality needs can still be high impact through integrity loss that misdirects payments. Assess all three objectives for each information type. Availability harm grows when the system supports time critical operations with few workarounds. State dependencies and manual fallbacks explicitly, because they change realistic impact.

### Category drives baseline, monitoring and assessment depth

In NIST based programs, the categorization selects the SP 800-53B baseline and shapes assessment rigor and monitoring intensity. Higher impact normally means more controls, deeper testing and closer oversight. Category also informs incident severity expectations and recovery priorities. Changing category is a governance decision with cost consequences, which is why owners cannot downgrade ratings merely to ease an audit.

Recategorize on triggers: new data types, new missions, aggregation effects or serious incidents. Aggregation matters because many low sensitivity records can combine into a sensitive profile. Periodic reviews should confirm that information types and flows still match the register. A stale category undermines every downstream decision that trusts it.

### High water mark without theatre

Categorization in the research cluster tempts two shortcuts. Volume tempts the office to rate the whole platform moderate because teaching workloads dominate by count. Advocacy tempts the rating upward because a principal investigator argues loudly for grant data. FIPS 199 thinking rejects both. Impact follows potential harm per information type for confidentiality, integrity and availability, and mixed systems take the high water mark unless separation is real.

Separation claims need architecture, not adjectives. Asserting that public teaching and unpublished grant data are separate requires evidence about identity stores, storage segregation, network paths and administrative access. If the same administrators, backups and monitoring cover both, the separation is thinner than the diagram suggests. Assessors test the claim at those shared layers. Exam stems that offer asserted separation as a reason to lower the category are testing exactly this evidence burden.

Harm statements keep scoring honest. For grant data, describe severe effects in concrete terms: loss of competitive advantage, sponsor penalties, retraction and funding consequences. For teaching workloads, describe serious but recoverable effects of outage during term. Owners who must sign those harm statements score differently from teams voting on comfort. The worksheet, signed by information owners, is the artifact an authorizer can later defend.

Category is not a compliment or a punishment. It selects the baseline, monitoring depth and assessment rigor that follow. Teams sometimes argue impact downward to escape cost, which converts a budgeting preference into a false risk statement. The legitimate cost conversation happens after categorization, when leadership chooses funding, scope or separation investment with the harm on the table.

Objective 2.1 decision pattern: freeze a defensible boundary with owned components, labeled flows and recorded exclusions before any assessment planning. Contractor operated parts and export paths that carry production data belong inside the boundary or under governed interconnection agreements, never in silent omission. Categorization follows potential harm per information type with the high water mark applied, and separation claims need architecture evidence across identity, storage and networks.

## How it works in practice

Categorize the research cluster by information type, then roll up honestly.

1. List information types: public course content, student records, unpublished grant data.
2. Score confidentiality, integrity and availability harm for each type with owners.
3. Apply the high water mark and test whether separation is real or asserted.
4. Select the baseline that follows from the result and brief leadership on cost.
5. Set recategorization triggers for new data types and aggregation changes.

```text
CATEGORIZATION WORKSHEET (excerpt)
Public course content: C Low, I Low, A Moderate, HWM Moderate
Student records: C Moderate, I Moderate, A Low, HWM Moderate
Unpublished grant data: C High, I High, A Moderate, HWM High
System roll up: High unless grant enclave is separated and assessed
Separation claim: Shared identity and storage, separation not proven
Decision: System category High for grant boundary, Moderate for teaching boundary
Review trigger: New data type, enclave redesign, aggregation change
```

Categorize by information type first. List public course content, student records and unpublished grant data, score harm for confidentiality, integrity and availability with the responsible owners, then apply the high water mark. Test any separation claim against identity, storage and network evidence before accepting a split result. Brief leadership on the baseline and cost that follow, and set recategorization triggers for new data types or aggregation changes.

### Comparison

| Impact level | Harm meaning | Typical consequence |
| --- | --- | --- |
| Low | Limited adverse effect | Baseline controls, lighter monitoring |
| Moderate | Serious adverse effect | Standard baseline for many operations |
| High | Severe or catastrophic effect | Full baseline, deeper assessment |

Read the impact table as a language of harm. Limited, serious and severe outcomes select different baselines for reasons an authorizer can explain. When a stem mentions current control weakness as a reason to raise or lower impact, treat it as a distractor: categorization ignores how well protected the system currently is. Potential harm sets the category, controls answer to it, and the order is a favorite exam sorting test.

:::warning Common pitfalls
- Lowering impact because controls are weak or because downgrading is convenient. Category follows harm.
- Rating the whole mixed system by its largest volume instead of highest impact type.
- Claiming separation without architecture evidence for identity, storage and networks.
- Scoring confidentiality only and ignoring integrity or availability harm.
- Leaving categories unchanged after new data types enter the system.
:::

:::exam-lens Exam focus
- Judge potential impact per information type using harm statements.
- Apply the high water mark and test separation claims with evidence.
- Keep categorization independent from current control strength.
- Connect category to baseline selection, assessment depth and monitoring.
:::

## Summary

- FIPS 199 impact levels describe potential harm, not current posture.
- The high water mark rolls information types up to system level.
- Separation must be proven before it lowers a category.
- Category selects baselines and oversight intensity.
- Triggers require recategorization as missions and data change.

:::predict A cluster combines public teaching and unpublished grant data. Staff claim separate workloads, but identity and backups are shared. How should the system category be decided?
Score confidentiality, integrity and availability impact for each information type and retain the high water mark until architecture evidence proves effective separation across shared identity and backup layers.
:::
