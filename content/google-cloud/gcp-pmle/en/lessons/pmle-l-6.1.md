---
id: pmle-l-6.1
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-6.1]
lang: en
title: "Identifying risks to AI solutions: a risk register for ML systems"
summary: "ML risks span data, model, operations and governance. Affected parties determine impact and controls. Lifecycle walkthroughs surface stage specific risks. Controls need signals and named owners. Registers live and change with the system."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini/platform/models/safety/responsible-ai
    title: "Responsible AI (Gemini platform)"
    checked: 2026-12-10
    expect: ["Responsible AI"]
  - url: https://cloud.google.com/learn/certification/machine-learning-engineer
    title: "Professional Machine Learning Engineer certification (Google Cloud)"
    checked: 2026-12-10
    expect: ["Professional Machine Learning Engineer"]
  - url: https://docs.cloud.google.com/iam/docs/overview
    title: "IAM overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["IAM overview"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A public sector supplier prepares a benefits triage model for procurement review. The assessor asks for the risk register: where could the model harm applicants, leak personal data, decay silently or fail operationally, and what monitoring covers each risk? The ML lead must move beyond generic statements about bias and produce a structured register tied to this system, its data, its users and its failure modes.
:::

## What you need to know

### Risk categories for ML systems

AI solution risks cluster into data risks, model risks, operational risks and governance risks. Data risks include biased or unrepresentative training data, leakage of personal information into features and logs, and stale data that misrepresents the population. Model risks include performance decay, segment failures hidden by averages and overconfident errors on novel inputs. Operational risks include serving outages, silent feature pipeline failures and cost runaway. Governance risks include unclear ownership, unapproved model changes and missing audit trails. The register names risks per category for the specific system rather than reciting categories in the abstract.

Responsible AI guidance for generative and predictive systems emphasises fairness, explainability, privacy and safety practices, and the exam build on that framing: identify where harm can occur in your lifecycle, assign an owner, and name the control and monitoring signal. A risk without an owner is a wish. A control without a signal is an unverified claim. The register format therefore carries risk, affected group or asset, likelihood factors, impact, control, signal and owner per row. Procurement assessors read for exactly those columns.

### Risk identification by lifecycle stage

Walk the lifecycle and ask risk questions at each stage. Data collection: whose data is missing, whose consent or lawful basis covers this use, and what sensitive attributes ride along in features? Training: what shortcuts could the model exploit, which segments are thin, and what would leakage through time look like here? Evaluation: which metrics hide segment harm, and whose labels define correctness? Deployment: who is affected by errors, what is the fallback, and who can halt the model? Operation: what drifts, what decays and who notices first? Each answer becomes register rows with controls owned by named roles.

Impact assessment needs the affected party named. A triage model that delays benefits harms applicants, a pricing model that misprices harms customers and the firm, and a content model that overblocks harms speakers. Different harmed parties imply different controls and escalation paths. Generic risk language about users hides those distinctions and produces generic controls. Specificity is the professional skill the exam objective tests when it asks candidates to identify risks in a scenario stem.

### From register to operating controls

The register is a living artefact reviewed on triggers: new data sources, new segments, model retrains, incidents and regulation changes. Each review asks whether likelihood factors moved and whether signals still fire in tests. Controls include data minimisation, access control, segment evaluation, human review queues, monitoring thresholds, rollback paths and change gates. The mapping from risk to control to signal is the audit trail assessors and incident reviewers both need.

Prioritise by impact and detectability. High impact risks with weak signals deserve investment first, because silent failures accumulate harm while dashboards stay green. Low impact risks with strong signals can ride routine monitoring. Record accepted risks explicitly with rationale and review dates, so acceptance is a decision rather than an oversight. The exam rewards registers that prioritise and assign, and penalises catalogues of risks with no ownership or signal.

## How it works in practice

The register excerpt below shows the columns the assessor expects. The team maintains the full register beside the model card and reviews it at each promotion.

```text
Risk register excerpt: benefits triage model
R1 Segment error gap | applicants in region group |
   control: segment floors in gate | signal: weekly segment report
R2 Personal data in logs | applicants | control: log redaction rules |
   signal: log sampling audit
R3 Silent feature decay | operations | control: freshness validation gate |
   signal: landing time alerts
R4 Unapproved model change | governance | control: registry promotion only |
   signal: deployment record review
```

Each row connects a harm, a control and a signal with an owner in the full register. The segment row ties directly to evaluation gates from the pipeline lessons, so the control is enforced by the system rather than promised in prose. The log row ties to reviewer sampling, because redaction rules need verification. Review the excerpt in the procurement meeting and walk each signal to its dashboard or report. Any row whose signal nobody can show is reclassified as an open action with an owner and date, which is the honest status assessors respect.

Prioritisation turns the register from catalogue into plan. The lead scores each row by impact on named parties and by detectability through existing signals. High impact risks with weak signals rise first: segment harm measured only by overall accuracy, silent feature decay without freshness alerts and unapproved deployments without registry checks. Controls for those rows enter the next pipeline or monitoring sprint with owners and dates. Lower impact risks with strong signals ride existing dashboards and join the review queue. Accepted risks carry rationale and review dates, especially where business value justified proceeding despite residual harm. Procurement assessors probe exactly the weak signal rows, asking to see the dashboard or gate for each claimed control. Rows that cannot produce evidence become funded actions rather than prose. Incident history feeds reprioritisation quarterly: every production incident maps to register rows, and rows without incidents despite weak signals earn monitoring investment before they produce their first harm. The register then functions as the operating conscience of the ML programme, allocating scarce engineering attention to silent high impact failure modes instead of to whichever risk was mentioned most recently in a meeting.

### Comparison

| Risk family | Example in this system | Control and signal |
| --- | --- | --- |
| Data risk | Biased history learned as policy | Segment evaluation and data review |
| Privacy risk | Applicant data in prediction logs | Redaction rules and sampling audits |
| Model risk | Segment errors hidden by averages | Segment floors in promotion gates |
| Operational risk | Silent feature pipeline failure | Freshness gates and landing alerts |
| Governance risk | Unapproved deployment path | Registry only promotion with records |

A credible risk register is specific, owned and signalled. Categories organise the workshop, affected parties set impact, and controls wired into pipelines and monitoring provide the evidence. The register then feeds evaluation design, monitoring thresholds and incident priorities for the life of the model.

:::predict A claims model has a low average error, but an audit finds that one language group has twice the manual-review rate and a recent policy change is absent from the risk register. Which action should the owner take first?
Update the risk register with the group-level disparity and the policy-change exposure, assign owners, and identify controls and evidence for each. The low average error does not resolve a concentrated impact, and the missing policy change means the register is not current enough to support a risk decision.

Risk review should connect each concern to an observable control and a decision owner. For the claims service, the language-group disparity belongs alongside data representativeness, label quality and business impact risks. The missing policy change adds a separate governance risk because the current threshold may no longer match approved use. One explanation for higher manual review is a legitimate change in incoming case mix. Another is a feature or process that burdens one group. Compare like-for-like cases, validate group labels and inspect downstream review outcomes before assigning cause. The register should state what evidence will settle the question, who collects it and when the team will reassess. A risk entry without a control owner is only a concern list. A control without a measurable check cannot show whether exposure is falling. This makes the register useful during ordinary release decisions, not only during an annual audit.
:::

:::warning Common pitfalls
- Generic risk statements naming no affected party, owner or signal.
- Controls asserted in prose with no dashboard or gate enforcing them.
- Risks identified once at launch and never reviewed after changes.
- Averages hiding segment harm in risk discussions as in metrics.
- Accepted risks recorded nowhere, so acceptance looks like oversight.
:::

:::exam-lens Exam focus
- Categorise risks across data, model, operations and governance.
- Name affected parties and impacts per system.
- Walk lifecycle stages asking stage specific risk questions.
- Tie every risk to a control, a signal and an owner.
- Review the register on change triggers and incidents.
:::

## Summary

- ML risks span data, model, operations and governance.
- Affected parties determine impact and controls.
- Lifecycle walkthroughs surface stage specific risks.
- Controls need signals and named owners.
- Registers live and change with the system.
