---
id: cissp-l-1.1
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-1.1]
lang: en
title: "Professional ethics: the ISC2 Code of Ethics and your organization's code"
summary: "The four canons in priority order, how to apply them when they conflict, and what happens when a member breaks them."
origin: ai-draft
sources:
  - url: https://www.isc2.org/ethics
    title: "ISC2 Code of Ethics"
    checked: 2026-11-23
    expect: ["code of ethics", "protect society", "act honorably"]
  - url: https://www.isc2.org/about/governance/professional-conduct-committee
    title: "ISC2 Professional Conduct (Ethics) Committee"
    checked: 2026-12-12
    expect: ["ethical misconduct"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A CISSP holder works as security lead at a payments company. During a design review she finds that a new feature stores full card numbers in plain text in a database that three outside contractors can query. The sales director says the launch date is fixed by a contract with a retail partner and asks her to "keep this quiet until after launch". Her own manager is on leave for two weeks. She has no written authority to stop the release, but she knows what the data is worth to an attacker and what the card holders stand to lose. She has to decide what she owes to society, to her employer, to the profession and to her own integrity, and in which order.
:::

## What you need to know

### Why ethics is an exam topic

A security professional holds privileged knowledge. You can read mail, see salaries, switch off logging and decide which risks reach the board. Nobody can supervise all of that, so the profession depends on a shared code. ISC2 requires every member to accept its Code of Ethics. The exam does not test whether you can recite it. It tests whether you pick the answer a trustworthy professional would pick when duty to the employer, the law, the public and your own career point in different directions.

### The preamble and the four canons

The ISC2 code has a short preamble and four canons. The preamble says that the safety and welfare of society and the duty to our principals come first, and that acting ethically is a condition of holding the credential. The canons are listed in a priority order that matters when they collide.

| Order | Canon (our paraphrase) | What it asks of you |
|---|---|---|
| 1 | Protect society, the common good, necessary public trust and confidence, and the infrastructure | Public safety and the integrity of shared systems outrank any single employer or client |
| 2 | Act honorably, honestly, justly, responsibly and legally | Do not lie, do not hide known risks, obey the law of the places you work in |
| 3 | Provide diligent and competent service to principals | Do what your employer or client hired you to do, with the skill you claim to have |
| 4 | Advance and protect the profession | Share knowledge, mentor, and avoid acts that damage trust in security work |

The rule is simple to state. When two canons conflict, the lower number wins. A client instruction (canon 3) never justifies deceiving the public (canon 1 and 2). A wish to protect the profession's reputation (canon 4) never justifies hiding a breach from the people affected.

### Principals, and who counts as one

A principal is the party you serve: your employer, a client, or a customer you advise. Canon 3 says you serve principals well, but only inside the limits of canons 1 and 2. This is why "my boss told me to" is never a complete defense on the exam.

### Organizational codes and other codes

Your employer usually has a code of conduct with ethics rules. Professional bodies publish others, such as the codes used by IT audit and forensic associations. A good security leader helps write and enforce the organizational code, trains people on it, and uses it to settle gray areas. The organizational code adds duties (for example no personal use of monitoring data) but never lowers the bar set by law or by the ISC2 canons. When the two clash, law first, then the ISC2 canons, then the employer's rules.

### Typical ethical pressure points in security work

- **Privileged access**: reading data you have no business need to read, even when you can.
- **Monitoring**: watching staff beyond what policy and law allow, or using monitoring data for revenge.
- **Disclosure**: deciding how and when to report a vulnerability or a breach.
- **Competence**: accepting work in a domain you do not know, such as forensics or a regulated industry, and presenting guesses as facts.
- **Conflicts of interest**: recommending a product from a vendor that pays you, or auditing a system you built.
- **Misuse of tools**: testing systems you were not authorized to test.

### Reporting and complaints

To file a formal complaint with ISC2, identify the canon at issue and explain how the conduct harmed you. For canons 1 and 2, any member of the public who claims harm may file. For canon 3, the complainant must be a principal, such as the member’s employer or client under contract. For canon 4, only another certified or licensed professional who follows a code of ethics may file. The Professional Conduct Committee reviews the evidence submitted and makes recommendations to the board. It does not investigate on the complainant’s behalf.

## How it works in practice

### Applying the order to the payments scenario

A short decision method works for most exam scenarios and real cases.

1. State the facts without opinions: card numbers in plain text, three contractors with read access, launch in five days.
2. List who can be harmed or helped: card holders, the company, the retail partner, auditors, the profession.
3. Map each pressure to a canon: the director's request is a canon 3 pressure; the harm to card holders is a canon 1 issue; keeping quiet about a known flaw is a canon 2 issue.
4. Pick the action that satisfies the lowest-numbered canon at stake and does the least extra damage.
5. Record the decision and the path taken.

An ethics decision log entry for this case looks like this.

```
Date:        2026-11-23
Issue:       Card numbers (PAN) stored in clear text, contractor read access
Facts:       Found in design review; launch in 5 days; manager on leave
Canons:      1 (public trust) and 2 (honesty) outweigh 3 (deadline)
Options:     a) stay silent  b) escalate internally in writing
             c) refuse to sign off  d) go to the press
Decision:    b) and c). Written risk report to deputy CISO and risk committee,
             sign-off withheld until tokenization or encryption is in place
Outcome:     Launch moved 12 days, tokenization service added
Follow-up:   Add a PAN-storage check to the design review template
```

Notice what the log avoids. It does not leak to the press as a first step, because internal channels exist and have not yet failed. It does not quietly fix the flaw and hide that it existed. It does not accept the director's framing.

### The escalation ladder

Escalate in this order unless danger is immediate: your manager, the next level of management, the CISO or risk committee, internal audit or the legal function, the board's audit committee, then external bodies such as a regulator or law enforcement. Move up a rung when the previous one fails to act and harm is likely. Skip rungs only when there is an immediate threat to life or critical infrastructure, or when a person on the ladder is part of the wrongdoing. Put every step in writing.

### Related cases to practice

A consultant finds personal photos of an executive on a laptop under repair. He closes the files, tells nobody, and notes the access in the work order: that is honest, competent and respects the principal. An administrator is asked to read a departing employee's mail "to see who they talk to". She asks for written authorization from legal and HR, because her access exists for operations, not for curiosity. A vulnerability researcher finds a flaw in a supplier's portal and tells the supplier through its disclosure channel before posting anything public.

:::predict Evidence: the payments feature stores full card numbers in plain text, outside contractors can query them, and the sales director asks the security lead to wait until after launch. Which duty controls the next decision?
The security lead should document the exposure and escalate it through an appropriate internal risk or executive channel, while withholding security approval until an adequate protection is in place. The stated launch date is a business concern, but it does not remove foreseeable harm to card holders. Recording the facts, affected parties, and decision keeps the response accountable. The lead should avoid making unsupported claims about legal notification duties and involve counsel where those duties may apply. This response addresses the public interest and honest conduct while still giving the employer a practical path to reduce risk.
:::

:::warning Common pitfalls
- **Treating loyalty to the employer as the top duty.** Canon 3 is third. If following the instruction harms the public or requires dishonesty, the instruction loses.
- **Jumping straight to the press or social media.** Public disclosure can cause harm of its own. Use internal and formal channels first, and document them.
- **Fixing the problem quietly and saying nothing.** Concealment breaks canon 2 even when the technical outcome is good.
- **Taking on work you are not competent to do.** Say so, bring in a specialist, or decline. Canon 3 includes competence.
- **Confusing legal with ethical.** An action can be legal and still unethical, such as reading the mail of someone you dislike because your role technically allows it. Also remember the reverse: do not break a law to do the right thing.
- **Assuming the ISC2 code replaces the company code.** Both apply, and the stricter rule governs your behavior.
:::

:::exam-lens Exam focus
- Rank the canons and settle conflicts by priority: society first, then honesty and legality, then principals, then the profession.
- Choose the response that escalates through proper internal channels and documents the decision, not the one that hides the issue or goes public at once.
- Recognize that a manager's order, a deadline or a contract term does not excuse breaking the law or harming the public.
- Tell competence, conflict of interest and misuse of privilege problems apart and name the canon each one touches.
- Know that members can report others, that violations can cost the credential, and that organizational codes support but never override the ISC2 code and the law.
:::

## Summary

- The ISC2 Code of Ethics has four ordered canons: society, honorable and lawful conduct, service to principals, and the profession.
- Earlier canons win when two conflict, so the public interest outranks the employer's deadline.
- Escalate through internal channels in writing, and move outward only when those fail or danger is immediate.
- Do not hide known risks, accept work beyond your competence, or misuse privileged access.
- Organizational codes add to the ISC2 code and are bounded by the law and the canons.
- Keep a decision log so you can show later that you acted deliberately and honestly.
