---
id: sscp-l-3.1
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-3.1]
lang: en
title: "Risk management: assessment, treatment and acceptance"
summary: "Risk management identifies threats and vulnerabilities, then ranks them by likelihood and impact. Treatment options are mitigation, transfer, avoidance and acceptance, chosen per risk. Qualitative ranking suits judgement calls, while quantitative estimates support cost decisions. Residual risk after treatment needs a named owner and periodic review. Risk registers keep threats, controls, owners and review dates in one living record."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "NIST SP 800-37 Rev. 2, Risk Management Framework (NIST)"
    checked: 2026-12-10
    expect: ["Risk Management Framework for Information Systems and Organizations"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "NIST SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)"
    checked: 2026-12-10
    expect: ["Guide for Conducting Risk Assessments"]
  - url: https://csrc.nist.gov/glossary/term/risk
    title: "NIST glossary, risk (NIST)"
    checked: 2026-12-10
    expect: ["risk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A housing association reviews risks before buying cyber insurance. One risk is ransomware encrypting tenant records, another is a flooded ground floor office destroying paper archives, and a third is a popular but unsupported accounting package. The board asks which risks to fix, which to insure, and which to accept, and wants reasons it can minute. This lesson gives the risk vocabulary and decision patterns behind those answers, from assessment through treatment to formal acceptance with an owner.
:::

## What you need to know

### Risk assessment steps

Risk management begins by understanding the organisation, its assets and the threats against them. Identification lists assets and data, threats that could harm them, vulnerabilities those threats could exploit, and existing controls. Analysis estimates likelihood and impact for each credible combination, producing a ranking rather than a vague concern list. Evaluation compares rankings against risk appetite, the level the organisation is willing to live with for each asset class. A tenant records database supporting legal duties carries low appetite for confidentiality loss. A training room projector carries high appetite because harm is minor and replacement is cheap. Assessment methods include structured frameworks such as the NIST Risk Management Framework, which runs through categorise, select, implement, assess, authorise and monitor steps. Practitioners adapt the rigour to stakes. Formal scoring helps board decisions and insurance discussions, while a small team may rank honestly with high, medium and low labels. Exam stems test whether candidates assess before treating. Buying controls before ranking risks usually spends money on visible worries while credible high impact paths stay open.

### Qualitative and quantitative analysis

Qualitative analysis uses ordered judgement such as likelihood rare, possible or likely combined with impact minor, serious or severe. Its strength is speed and communicability. Boards understand a red cell in a matrix, and teams can rank dozens of risks in a workshop. Its weakness is imprecision: two serious risks can differ tenfold in expected cost while sharing a label. Quantitative analysis estimates numbers. A common teaching model multiplies single loss expectancy, the cost of one occurrence, by annualised rate of occurrence to give annualised loss expectancy. If ransomware would cost 200000 in recovery and downtime and is judged a 0.2 yearly event, expected yearly loss is 40000, and a control costing 15000 yearly that halves the rate earns its keep arithmetically. Numbers create false confidence when inputs are guesses, so record assumptions and ranges. Exam questions may ask for the simple multiplication or for choosing the method that fits available data. Use quantitative estimates for cost benefit decisions on major investments, and qualitative ranking for broad registers and early triage.

### Treatment options

Each assessed risk receives a treatment decision. Mitigation reduces likelihood or impact with controls such as patching, segmentation, backups and training. Transfer shifts part of the financial consequence, most commonly through insurance, while accountability for protecting people and data stays with the organisation. A contract can share tasks, but regulators and courts still address the data controller. Avoidance removes the activity that creates the risk, such as closing a public upload feature or retiring the unsupported accounting package rather than shielding it forever. Acceptance knowingly lives with the risk, ideally because likelihood and impact sit within appetite or treatment costs more than the harm. Many risks receive blended treatment: mitigate ransomware likelihood with patching and backups, transfer part of the residual financial shock through insurance, and accept the remainder formally. Exam stems signal treatments with verbs: patch and segment mean mitigate, insure means transfer, withdraw the service means avoid, and tolerate within appetite means accept. Choosing transfer for a risk the organisation must still prevent, such as unlawful disclosure of tenant records, exposes the confusion examiners are testing.

### Registers, appetite and review

A risk register turns assessment into management. Each row names the asset, threat, vulnerability, likelihood, impact, ranking, existing controls, treatment decision, owner and review date. Ownership matters because risks without owners are accepted silently by default. Risk appetite statements guide borderline decisions: safety and legal duties usually demand low appetite, while convenience systems tolerate more. After treatment, residual risk is reassessed and either accepted by an authorised owner or escalated for more work. Monitoring closes the loop. Threats change as attackers adopt new methods, vulnerabilities appear with software updates, and controls decay through drift. Review triggers include incidents, audits, major changes and the scheduled date in the register. Insurance renewal also forces honest numbers, since underwriters price the controls and history the register describes. In exam stems, prefer answers that name the owner, record the decision and set the review date over answers that declare a risk handled forever by a single purchase.

## How it works in practice

The association records three board risks with calculations shown. The extract below is the register section the board minutes adopted.

```text
Risk register extract, housing association board review
R1 Ransomware encrypts tenant records
  Likelihood possible, impact severe (legal duties, housing service halt)
  Single event cost estimate 180000, yearly rate estimate 0.25, expected yearly loss 45000
  Treatment: mitigate with patching, segmented backups tested monthly, staff training
  Transfer part of residual financial risk through cyber insurance
  Residual owner: operations director, review in 6 months

R2 Flood destroys ground floor paper archive
  Likelihood rare, impact moderate (digital copies exist for most records)
  Treatment: mitigate by moving archive upstairs, accept remaining risk
  Owner: facilities manager, review yearly

R3 Unsupported accounting package with known flaws
  Likelihood likely if exposed, impact serious
  Treatment: avoid by retiring package and migrating accounts this quarter
  Owner: finance lead, migration date is the review trigger
```

The register shows blended thinking. Ransomware is mitigated and partly transferred, because insurance pays money while backups restore service. Flood risk is mitigated cheaply by relocation, then accepted at a level digitisation already reduced. The unsupported package is avoided entirely, because shielding abandoned software forever costs more than migration. Numbers support the ransomware decision without pretending precision: the expected loss estimate justifies funded controls, while qualitative labels carry the risk ranking to the board. For the exam, compute simple expected loss when numbers are given, name the treatment verb correctly, and always attach an owner and review date to accepted residual risk.

### Comparison

| Treatment | What changes | Typical exam clue |
| --- | --- | --- |
| Mitigation | Likelihood or impact is reduced by controls | Patch, segment, back up and train against the threat |
| Transfer | Financial consequence partly shifts to insurer | Cyber insurance purchased for residual losses |
| Avoidance | Risky activity is removed or never started | Retire the unsupported package, close the feature |
| Acceptance | Organisation knowingly lives within appetite | Low impact risk tolerated with owner signature |
| Residual risk | Risk remaining after treatment | Reassessed row with owner and review date |

Insurance transfers money consequences, not accountability for protecting people. Acceptance needs authority and appetite, while avoidance removes the activity itself.

:::predict A manager signs an exception for an unsupported application. The register now marks the risk as resolved, although the replacement is six months away. What should the register show?
Record the authorized acceptance of residual risk, its review date, owner and interim safeguards. The condition still exists. Keep the migration milestone visible so continuing exposure is reconsidered if the replacement slips.
:::

```oca-lab
{
  "id": "sscp-3.1-review",
  "type": "branch",
  "title": "Review an exception request",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The risk assessment assumes a daily backup. The service owner finds no successful backup for nine days. What changes first?",
      "choices": [
        {
          "label": "Update the exposure estimate using the actual recovery evidence.",
          "verdict": "best",
          "outcome": "The decision reflects the current recovery gap.",
          "explain": "An assumed safeguard cannot justify the same residual rating when its operation is unverified.",
          "next": "second"
        },
        {
          "label": "Preserve the old rating until the next annual assessment.",
          "verdict": "avoid",
          "outcome": "The decision depends on an outdated assumption.",
          "explain": "The failed backups materially affect the expected impact."
        }
      ]
    },
    "second": {
      "prompt": "A restore now succeeds. Who should decide whether the remaining exposure is acceptable?",
      "choices": [
        {
          "label": "Submit the revised assessment to the designated risk owner.",
          "verdict": "best",
          "outcome": "The decision reaches the accountable authority.",
          "explain": "Technical verification supports the decision without transferring acceptance authority."
        },
        {
          "label": "Treat the restore operator’s test result as formal acceptance.",
          "verdict": "avoid",
          "outcome": "No authorized acceptance is recorded.",
          "explain": "A successful restore covers recoverability only."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Buying controls before assessing likelihood, impact and existing controls.
- Treating insurance purchase as risk elimination rather than financial transfer.
- Accepting risks silently with no owner, appetite test or review date.
- Presenting guessed quantitative estimates as precise facts without assumptions.
- Forgetting that treatment leaves residual risk needing reassessment and ownership.
:::

:::exam-lens Exam focus
- Assess assets, threats, vulnerabilities, likelihood and impact before treating risks.
- Choose qualitative ranking or quantitative expected loss for the decision at hand.
- Distinguish mitigation, transfer, avoidance and acceptance by their verbs.
- Record residual risk with an owner, appetite basis and review trigger.
- Monitor registers as threats, vulnerabilities and controls change.
:::

## Summary

- Risk management identifies threats and vulnerabilities, then ranks them by likelihood and impact.
- Treatment options are mitigation, transfer, avoidance and acceptance, chosen per risk.
- Qualitative ranking suits judgement calls, while quantitative estimates support cost decisions.
- Residual risk after treatment needs a named owner and periodic review.
- Risk registers keep threats, controls, owners and review dates in one living record.
