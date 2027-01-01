---
id: crisc-l-2B3
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-2B3]
title: "The risk register as a living record, not an archive"
summary: "Shows how to design and maintain a risk register whose entries support decisions, how to merge duplicate or inherited entries, and how local registers roll up into the enterprise risk profile."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["risk register"]
  - url: https://csrc.nist.gov/glossary/term/risk_register
    title: "NIST Glossary: risk register"
    checked: 2027-01-01
    expect:
      - "a repository of risk information including the data understood about risks over time"
      - "a central record of current risks, and related information, for a given scope or organization"
  - url: https://csrc.nist.gov/pubs/ir/8286/a/r1/final
    title: "NIST IR 8286A, Identifying and Estimating Cybersecurity Risk for ERM"
    checked: 2027-01-01
    expect:
      - "development of an enterprise risk register"
      - "additional detail regarding risk guidance, identification, and analysis"
  - url: https://csrc.nist.gov/pubs/ir/8286/r1/final
    title: "NIST IR 8286, Integrating Cybersecurity and Enterprise Risk Management (ERM)"
    checked: 2027-01-01
    expect:
      - "use of risk registers to set out cybersecurity risk"
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "risk register a repository of the key attributes of potential and known it risk issues"
      - "risk aggregation the process of integrating risk assessments at a corporate level to obtain a complete view of the overall risk for the enterprise"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Calderon Freight merges two risk registers

Calderon Freight acquires a regional rail operator and inherits its risk register along with the depots and locomotives. The combined file has 412 rows, 61 likely duplicate pairs, and three different definitions of a high score. Forty rows have no owner, and the most recent review date for half the file is two years old. The audit committee asks for a single top ten for the merged company. The new head of risk sees that joining two spreadsheets takes an afternoon, while agreeing what each row means will take a month.

:::

## What the register is for

A risk register is the shared record of what could go wrong, what the organization has decided about it, and who is watching. The ISACA glossary calls the register a store for the main attributes of IT risk issues, both those already known and those that may arise. NIST describes it as a central record of present risks and associated details for a defined scope, and adds that the record should preserve what was understood about those risks over time. The last part is the one most registers lose: they show today's score and forget the reasoning that produced it.

The register is not the risk process itself. Identification, analysis, response, and monitoring all happen in meetings, assessments, and control work. The register is where the outputs are stored so that a decision can be traced, compared, and revisited. If nobody outside the risk team opens it before making a decision, it has become a reporting artifact.

## Fields that earn their place

Every field costs effort to complete and maintain. A field earns its place if a reader uses it to make or challenge a decision. The table below is a workable minimum for an enterprise register, with the question each field answers.

| Field | Decision it supports | Example entry |
|---|---|---|
| Risk statement | What could happen, and why does it matter? | A misconfigured backup job leaves billing data unrecoverable after a storage failure |
| Scope and asset | Where does this apply? | Billing platform, production region |
| Cause and event | What leads to the loss, and what occurs? | Change error causes backup job to skip a volume |
| Owner | Who decides the response and owns the loss? | Director of billing operations |
| Inherent rating | How serious is this before the response? | High likelihood, high impact |
| Response and controls | What is being done about it? | Restore test each quarter, job alerting |
| Residual rating | What remains after the response? | Medium likelihood, high impact |
| Disposition and date | What is the decision and when is it reviewed? | Treat, review 2027-04-30 |

A register with twenty columns and half of them empty is harder to trust than one with eight fields that are current. Start with the fields a risk owner and an auditor both need, then add fields only when a named report or decision uses them.

## Cause, event, and impact in one row

Many weak registers list consequences as risks. Data loss is not a risk statement; it is an impact. Ransomware is not a risk statement; it is a threat event. A usable statement names a cause, an event, and an effect: a phishing message tricks a clerk into approving a payment change, which moves funds to an attacker and delays supplier payments.

Writing the three parts does more than improve grammar. It points to different responses. A cause that is a missing verification step calls for a control in the process. An event that is a stolen credential calls for authentication and monitoring. An impact that is a delayed payment calls for a contingency or a credit arrangement. When the parts are tangled, the response is usually a training slide that changes nothing.

It also makes duplicates visible. Two rows that name the same event and the same asset but different impacts are usually one risk with a broader consequence, or two risks that share a cause. Merging them after a discussion is better than keeping parallel rows that receive different scores from different reviewers.

## A worked example: merging two registers

Calderon's team runs a five-step merge. The sequence matters, because deduplicating after rescoring wastes the scoring effort and assigning owners before agreeing on statements creates arguments about ownership of the wrong thing.

1. Normalize the scope. Map every row to the merged organization's functions and assets. Rows that describe a retired system are closed with a reason, not deleted.
2. Rewrite statements. Convert each surviving row to cause, event, and impact. Where two rows describe the same event on the same asset, hold them side by side for review.
3. Merge duplicates. Combine the descriptions, keep the more specific impact, and record both original ids so the history survives.
4. Reconcile ratings. Agree one criteria table for likelihood and impact, then rescore. Where the two legacy scores disagree, record why and who accepted the new value.
5. Assign owners and dispositions. Each row gets a named owner, a response status, and a review date. Rows with no owner are an open finding, not a footnote.

For the warehouse fire, the team finds three rows. One says warehouse fire, one says sprinkler system fails during a fire, and one says stock destroyed by fire. The rewritten statement is: a fire in the north depot overwhelms the sprinkler supply, destroying finished stock and halting shipments for the affected lines. One row replaces three, the owner is the depot operations manager, and the response combines a suppression inspection with a stock diversion plan.

## Rolling system registers into the enterprise view

An enterprise risk profile is only as good as the registers that feed it. NIST IR 8286 focuses on how risk registers present cybersecurity risk and explains why it helps to combine measures from systems and organizational units into an enterprise view. NIST IR 8286A supports the development of an enterprise risk register and describes documenting the likelihood and impact of threat events through registers that feed the enterprise risk profile.

Rolling up is not summing scores. If one division scores likelihood on a three-point scale and another on a five-point scale, addition produces a number with no meaning. The rollup needs a common criteria table, a stated time window, and a rule for how many entries a function can contribute. The ISACA glossary describes risk aggregation as the work of combining risk assessments at the corporate level so the enterprise sees its overall risk as a whole. That is a judgment built from mapped entries, not a sum of mismatched numbers.

A practical rollup table has four columns: enterprise risk, contributing local entries, aggregate rating under the common criteria, and the enterprise owner. The aggregate rating is documented with the entries that support it, so a reader can see which local rows produced the enterprise view.

## Status, ownership, and review dates

A register entry has a life cycle. It is identified, analyzed, assigned, treated or accepted, monitored, and eventually closed. The status field should make the current stage obvious: proposed, assessed, response planned, response in progress, monitored, accepted, closed. Each stage has an entry condition and an owner.

Review dates are commitments. A date that passes without a review is a signal that the register is not being used. Some teams set review dates by risk rating: higher-rated entries sooner, lower-rated entries on a longer cycle. Whatever the cycle, the review should record three things: whether the assumptions still hold, whether the response is operating, and whether the rating or disposition changed. A review that only updates a date is a data entry task, not a review.

:::warning The register that only grows

Calderon's inherited register grew because adding a row was rewarded and closing one was treated as hiding a problem. A register that only grows becomes a list of everything anyone ever worried about, and readers stop trusting the ranking. Set a closure rule: an entry closes when the risk is no longer relevant, when a response has reduced it and monitoring takes over, or when it has been merged into another entry. Record the reason and keep the history. A smaller register with current decisions is more useful than a complete archive with none.

:::

## Reading the register as a risk story

A register should answer questions a reader brings to it. Why is this risk rated high? Which entries depend on the same supplier? What changed since the last quarter? Which accepted risks are now outside tolerance? Those questions require links between entries and a record of changes, not just a current snapshot.

Calderon's team adds two simple features to support them. Each entry carries a short history line whenever the rating, owner, or disposition changes. Each entry also lists related entries, such as a shared supplier or a common control. The history makes trends visible, and the links turn a flat list into a map of dependencies that a board can question.

:::exam-lens Treating the risk register as a decision record

The risk register is the record that supports risk decisions, and this objective separates it from three near neighbours: an incident log, a control inventory, and a score archive. A scenario may show duplicate rows, missing owners, stale review dates, or registers from two units that use different scales. The judgment is usually about the quality of the record: rewrite statements, merge duplicates, agree criteria, assign owners, and connect local entries to the enterprise view. Common confusions include adding scores from different scales, deleting old rows to tidy the file, and treating a register with more fields as more complete. The test is whether a reader can trace a decision to the entry and see what changed over time.

:::

## Back to Calderon's audit committee

The merged register retains 351 rows: 290 active entries and 61 closed entries for retired assets. The 61 duplicate pairs were each merged into one row, reducing the original 412 rows to 351; the 61 closures remain in the register for history. Every active entry has a named owner and a statement with cause, event, and impact. The top ten is built from a common criteria table, and each top entry lists the local rows that support it. The three warehouse fire rows are one risk with a documented response.

The head of risk also includes a short page on what changed during the merge: which legacy entries were closed, which scores moved, and which owners accepted the new rating. The committee does not need to read the register to trust it. It can see how the record was built and who stands behind each decision, which is the purpose the register was always meant to serve.
