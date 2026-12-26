---
id: sscp-l-1.1
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-1.1]
lang: en
title: "Codes of ethics and professional conduct"
summary: "A code of ethics sets the professional duties that apply even when a manager asks for the opposite. Public safety, honesty and client interests come before personal or employer advantage. Conflicts of interest must be disclosed early and recorded, not hidden until an audit finds them. Competence matters: accept only work you can do well, and ask for help outside that boundary. Ethical decisions are documented with facts, options considered and the rule applied."
origin: ai-draft
sources:
  - url: https://www.isc2.org/ethics
    title: "ISC2 Code of Ethics (ISC2)"
    checked: 2026-12-10
    expect: ["Code of Ethics"]
  - url: https://www.isc2.org/certifications/sscp
    title: "SSCP certification (ISC2)"
    checked: 2026-12-10
    expect: ["Systems Security Certified Practitioner"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A clinic administrator asks the practitioner to copy the current patient appointment export to a personal drive so that billing work can continue at home. The request would break the clinic privacy rule and the professional duty to handle client data with care, but the administrator says the month end deadline leaves no choice and asks for silence about the copy. The practitioner has one hour to answer, protect the data, and keep working relations intact. This lesson gives a calm method for that moment: name the duty that applies, refuse the unsafe shortcut, offer a lawful way to finish the work, and record what happened so the decision can be defended later.
:::

## What you need to know

### What a code of ethics does

A professional code turns broad values into duties that can be applied to a ticket, a log entry or a spoken request. It tells the practitioner to protect the public and the client, to tell the truth about findings, to avoid undisclosed conflicts, and to keep client information confidential. The code does not replace law, contract or employer policy. It sits beside them and applies when those sources are silent or when a request conflicts with them. In practice the code is a ranking tool. Safety of people comes first, then honesty to the client and the public, then loyalty to the employer within those limits, and only then personal convenience or career advantage. That order matters because pressure usually arrives dressed as loyalty. A manager may frame a shortcut as helping the team, yet the duty to the client whose data is at risk still outranks team convenience. Examiners test that ranking with short prompts: a colleague asks you to backdate a record, a vendor offers a gift during a tender, or an executive asks you to hide a failed control from an auditor. In each case the correct move is to name the duty, refuse the harmful part, and propose a compliant path.

### Conflicts, gifts and confidentiality

A conflict of interest exists when a personal interest could sway a professional judgement, whether or not the person actually bends the decision. Common forms include evaluating a vendor owned by a relative, holding shares in a supplier, or taking paid side work that uses employer data. Disclosure does not excuse the conflict. It lets the employer reassign the decision or add supervision, and it creates a record that the practitioner acted in good faith. Gifts and hospitality follow the same logic: small customary items may be acceptable, but anything that could reasonably look like payment for a favourable outcome must be declined or declared under local rules. Confidentiality is wider than passwords. It covers client data, unpublished findings, credentials, and even the fact that an investigation is under way. Sharing such material with unauthorized colleagues, family members or online forums breaks trust even if no file leaves the building. When in doubt, ask who has a business need to know, share the minimum, and store notes in approved systems rather than personal notebooks or drives.

### Competence, diligence and honesty in daily work

The duty of competence means accepting only work that matches training and experience, or working under supervision when the task exceeds current skill. A practitioner who has never run a firewall migration should say so, request a reviewer, and learn before the change window rather than during it. Diligence adds the habits that prove competence: verify facts before reporting, keep evidence intact, test changes where possible, and follow through until tickets close. Honesty covers reports as well as words. A scan result must not be softened to please a project deadline, and a failed backup test must not be marked passed because the previous test passed. If an error is discovered after a report was sent, the ethical move is prompt correction to everyone who relied on the report. Examiners often hide this point inside wording about loyalty. Staying loyal does not mean hiding bad news from the employer. It means giving the employer accurate information early enough to act, even when the news is unwelcome, and keeping that information free from personal spin.

### When a request conflicts with the code

Most ethical pressure arrives as an ordinary request, not as a dramatic order. The safe response follows four steps. First, pause and state the concern in plain facts: what data, system or record is involved and what harm could follow. Second, check the applicable rule in policy, law or the code itself, rather than relying on memory alone. Third, offer a compliant alternative that still meets the legitimate goal, such as using the approved remote access path, requesting a temporary exception through the change process, or exporting an anonymised summary for billing. Fourth, record the request, the decision and the alternative offered, and escalate through the designated channel if the pressure continues. Retaliation and quiet compliance are both failures. Quiet compliance spreads risk to clients who never agreed to it, while refusal without an alternative can push the requester toward a darker workaround. Documented escalation protects the practitioner and gives management a chance to fix the process that created the pressure.

## How it works in practice

The clinic ticket is closed with a short decision note. The note below shows the facts, the duty applied, the compliant alternative and the follow up owner, in the form an auditor can read a year later.

```text
Ticket INC-4182 decision note
Request: copy appointment export to personal drive for home billing work
Data involved: patient names, appointment times, clinician notes (sensitive client data)
Rule applied: employer privacy policy section 4 and professional confidentiality duty
Decision: request declined, no copy made, no data left clinic systems
Alternative offered: approved remote desktop session with multifactor sign in, 2 hours
Follow up: manager to review month end staffing so deadline pressure does not recur
Recorded by: practitioner on duty, ticket updated, copy retained in ticket system

What was said to the requester:
- The export stays inside approved systems.
- Remote access gives the same billing screens without a local copy.
- If remote access fails, raise a service ticket before any export is approved.
```

Notice what the note does not contain. It does not accuse the administrator of bad intent, and it does not hide the deadline problem. It separates the person from the request, which keeps the working relationship usable. The alternative matters as much as the refusal, because the billing goal was legitimate even though the method was not. Recording the follow up owner turns a one time refusal into a process fix: month end staffing, not individual virtue, created the pressure. In an exam stem, look for that structure. The winning option usually protects people and data first, tells the truth, discloses any conflict, and documents the decision. Options that hide the issue, blame a colleague in public, or accept a gift to smooth the decision fail even when they sound loyal or efficient.

### Comparison

| Situation | Duty that controls the answer | First correct move |
| --- | --- | --- |
| Manager asks you to hide a failed audit check | Honesty to client and public | Report the finding accurately and record the request |
| Vendor offers travel during a tender you score | Conflict disclosure | Decline or declare it and step back from scoring |
| Colleague asks for client data out of curiosity | Confidentiality | Refuse access and offer the approved request path |
| Task exceeds your skill before a change window | Competence | Ask for supervision or a reviewer before proceeding |
| You find your own earlier report was wrong | Honesty and diligence | Correct the report promptly to everyone who relied on it |

Use the table as a sorting test. Name the duty before you name the action, because two actions can look helpful while only one respects the duty that outranks the others.

:::predict A reviewer discovers that a relative owns one of the suppliers being scored. The scores are due today and the reviewer has already recorded a low rating for that supplier. Does the low score resolve the conflict?
Disclose the relationship through the review process and arrange independent scoring. A low rating cannot demonstrate impartiality. Preserve the existing notes so the replacement reviewer can distinguish documented findings from the original recommendation.
:::

:::warning Common pitfalls
- Treating loyalty to the employer as permission to hide bad news from auditors or clients.
- Accepting the request quietly because the deadline is real and the data seems harmless.
- Disclosing a conflict only after the decision, when disclosure can no longer change who decides.
- Sharing investigation details with helpful colleagues who have no business need to know.
- Refusing without offering a compliant alternative, which drives the requester to a hidden workaround.
:::

:::exam-lens Exam focus
- Rank duties when loyalty, safety, honesty and convenience point in different directions.
- Spot conflicts of interest and gifts, and choose disclosure or recusal over quiet acceptance.
- Apply confidentiality to data, findings and the existence of an investigation.
- Recognise the competence boundary and the duty to seek supervision beyond it.
- Choose the documented response: pause, cite the rule, offer an alternative, record and escalate.
:::

## Summary

- A code of ethics sets the professional duties that apply even when a manager asks for the opposite.
- Public safety, honesty and client interests come before personal or employer advantage.
- Conflicts of interest must be disclosed early and recorded, not hidden until an audit finds them.
- Competence matters: accept only work you can do well, and ask for help outside that boundary.
- Ethical decisions are documented with facts, options considered and the rule applied.
