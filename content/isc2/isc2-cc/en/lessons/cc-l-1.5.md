---
id: cc-l-1.5
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-1.5]
lang: en
title: "Professional and ethical conduct: the ISC2 Code of Ethics in practice"
summary: "The ISC2 Code of Ethics preamble and its four canons in priority order, how to apply them to real dilemmas at work, and how a professional reports a possible violation."
origin: ai-draft
sources:
  - url: https://www.isc2.org/ethics
    title: "ISC2 Code of Ethics"
    checked: 2026-12-23
    expect: ["code of ethics", "protect society"]
  - url: https://www.isc2.org/about/governance/professional-conduct-committee
    title: "ISC2 Professional Conduct (Ethics) Committee"
    checked: 2026-12-23
    expect: ["ethical misconduct"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Manager asks analyst to suppress an audit finding before launch
A junior security analyst at a payroll company finds that a colleague has been reading salary records of coworkers for no business reason. The same week, the analyst's manager asks them to sign off a vulnerability scan report as "clean" even though two critical findings remain open, because a client demo is tomorrow. The analyst holds the ISC2 CC certification and remembers agreeing to a code of ethics. They want to know what the code actually requires and in what order.
:::

## Apply the four ISC2 Code of Ethics canons in priority order

### Why a code of ethics

Security professionals have access to sensitive systems and information, and their advice affects other people's safety and money. A code of ethics sets expectations for behaviour beyond what the law requires. Every ISC2 member, including CC holders, agrees to follow the **ISC2 Code of Ethics**. Breaking it can lead to a complaint, an ethics review and loss of certification.

### The preamble

The preamble states that the safety and welfare of society and the common good, duty to principals (employers and clients) and duty to each other require that members adhere, and be seen to adhere, to the highest ethical standards of behaviour. Strict adherence to the code is a condition of certification.

### The four canons, in order

The code has **four canons**. When they conflict, the **order matters**: earlier canons take priority.

1. **Protect society, the common good, necessary public trust and confidence, and the infrastructure.**
   Think of the wider public first. Examples: do not hide a flaw that puts public safety at risk; support secure practices that keep trust in systems.
2. **Act honorably, honestly, justly, responsibly and legally.**
   Tell the truth, keep commitments, follow the law, avoid conflicts of interest, give fair and accurate advice.
3. **Provide diligent and competent service to principals.**
   Principals are your employer, clients and those you serve. Do the job well, stay within your competence, protect their confidential information, and keep skills current.
4. **Advance and protect the profession.**
   Support other professionals, share knowledge, avoid actions that damage the profession's reputation, and do not associate professionally with those who undermine it.

A memory aid: **society, honour, principals, profession**.

### Applying the order

The order resolves conflicts. If an employer (canon 3) asks for something dishonest (canon 2) or harmful to the public (canon 1), the higher canon wins. Loyalty to an employer never justifies lying or endangering the public.

### Reporting violations

To file a formal complaint with ISC2, identify the canon at issue and explain how the conduct harmed you. For canons 1 and 2, any member of the public who claims harm may file. For canon 3, the complainant must be a principal, such as the member’s employer or client under contract. For canon 4, only another certified or licensed professional who follows a code of ethics may file. The Professional Conduct Committee reviews the evidence submitted and makes recommendations to the board. It does not investigate on the complainant’s behalf.

### Ethics beyond the code

Most organizations also have their own **code of conduct** and **acceptable use policy**. Security staff often hold privileged access, so the expectation is higher: use access only for assigned work, respect privacy, report conflicts of interest and never use findings for personal gain.

### AI and ethics

Ethical questions now include AI: using AI tools only in ways the organization approves, not feeding confidential data into public models, being honest when AI produced part of a report, and raising concerns when an AI system could harm people through biased or unsafe decisions.

### Conflicts of interest

A **conflict of interest** arises when personal interests could influence professional judgment. Examples: recommending a product from a company you own shares in, auditing a system you built, or hiring a relative's firm as a supplier. The honest response is to **disclose** the conflict to your manager and, where needed, step back from the decision. Hiding a conflict breaks canon 2 even if the decision itself was sound.

### Confidentiality of what you learn

Security work exposes professionals to sensitive information: salary data, investigations, vulnerabilities, incidents. Canon 3 includes protecting the confidential information of principals. Do not discuss findings with friends, post details of an employer's incident on social media, or reuse a client's data in a training example without permission. Confidentiality continues after you leave a job.

### Competence

Canon 3 also asks for **competent** service. If a task is outside your skills, say so and get help instead of guessing. Keeping skills current through continuing education is part of that duty, which is one reason ISC2 certifications require continuing professional education credits.

## Resolve competing duties with documented ethical escalation

The analyst works through both situations:

```text
Situation 1: colleague browsing salary records
  Canon 2 (honest, legal) and canon 3 (protect principal's confidential data)
  Action: do not investigate alone or confront publicly; report to manager or
          security lead with facts (what was seen, when, which system)
  Do not: read the records yourself "to confirm"; share gossip

Situation 2: manager asks to sign off scan as "clean"
  Canon 2 (honesty) outranks canon 3 (service to employer)
  Canon 1 may apply if the flaws expose customer payroll data
  Action: refuse to sign a false report; offer an honest one:
          "two critical findings open, remediation plan, risk accepted by X"
  Escalate to security leadership if pressure continues
```

### An honest alternative

The analyst proposes a version of the report that is true and still helps the demo: findings listed, a remediation date for each, and a line for the manager to formally accept the risk until then. The manager signs the acceptance. The analyst has served the employer (canon 3) without breaking honesty (canon 2).

### Documenting decisions

The analyst keeps short notes of both conversations: dates, what was asked, what was done. If questions come later, there is a record that they acted in good faith.

### Escalate with facts and protect the evidence

The analyst's first duty is not to conduct a private investigation. Do not open the colleague's salary records to prove what happened, export more data, or circulate screenshots in a broad chat. Record only the facts already observed during authorized work: date and time, system, account shown by the approved audit view, and the exact request to falsify the scan result. Preserve the existing report and relevant records under the organization's evidence-handling process, and keep the notes restricted to people who need them to review the concern.

Because the manager is involved in the false sign-off request, the analyst should use the designated alternate route, such as security leadership, compliance, or the reporting channel in the organization's policy. State what is known, what remains unverified, and what decision is requested. The report should list the two open findings and their status without calling the system clean. If management accepts the remaining risk, record the authorized risk owner and the decision in the approved workflow; the analyst should not present that acceptance as evidence that the findings were fixed. ISC2's canons guide professional judgment, while the employer's reporting process handles the workplace record. A factual, limited report protects confidentiality and gives the proper reviewers a fair basis to act.

:::predict An employer asks a certified practitioner to delay disclosing a serious safety defect to protect stock price. Which canon takes priority?
Protect society, the common good, necessary public trust and confidence, and the infrastructure comes first among the four canons.
:::

:::warning Avoid placing employer loyalty above public safety
- **Putting the employer first** when the employer's request is dishonest or harms the public.
- **Taking matters into your own hands**, such as investigating a colleague's account without authority.
- **Using privileged access for curiosity.**
- **Thinking the code only applies at work.** It covers professional conduct generally.
- **Forgetting the canon order** when two duties conflict.
:::

:::exam-lens Rank ethics scenarios against the four canons
- State the four canons and their order.
- Apply the order to resolve a conflict between duties.
- Recognize honest, legal and competent behaviour in a scenario.
- Know that members agree to the code as a condition of certification and that complaints follow a formal process.

Key takeaways:

- Every ISC2 member agrees to the Code of Ethics.
- Canon order: protect society; act honorably and legally; serve principals diligently; advance the profession.
- Higher canons win when duties conflict.
- Report concerns through proper channels with facts.
- Privileged access brings a higher duty of care.
:::
