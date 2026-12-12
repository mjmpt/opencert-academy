---
id: itil-l-7.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-7.2]
lang: en
title: "ITIL with PRINCE2 and project management"
summary: "Explain why project management matters in ITIL and how PRINCE2 complements the product and service lifecycle."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["works alongside frameworks such as PRINCE2", "governance, project management, and delivery frameworks", "What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A council funds a case management upgrade as a nine month project with a fixed scope and a stage gate at go live. Three months after launch, the service team discovers the new workflows clash with staffing rotas, training was skipped for budget balance, and the benefits case assumed efficiencies nobody measures. The project delivered its outputs on time. The service never gained the outcome. The review that follows puts project discipline and service management in one lifecycle: projects create or change services, and service management proves whether the change delivered value.

## What you need to know

### Projects are how many changes get delivered

Project management matters in ITIL because new or changed products and services rarely arrive through routine operations alone. A project is a temporary organisation with a defined outcome, budget, timeline, and governance that assigns work and accepts risk for a bounded effort. ITIL lifecycle activities such as discover, design, build, and transition often run as projects or project like efforts. Without project discipline, funding, responsibilities, and acceptance criteria drift, and services inherit half finished changes.

When a scenario involves bounded funding, a deadline, or a go live decision, project management is in scope even inside an ITIL organisation.

### PRINCE2 brings controlled stages and accountability

PRINCE2 provides a structured project method: defined themes such as organisation, plans, risk, and progress, processes from starting up through closing a project, and governance by exception within agreed tolerances. Stage boundaries force evidence based decisions about continuing, correcting, or stopping. Roles separate directing, managing, and delivering so accountability is clear. For ITIL contexts, PRINCE2 discipline protects service changes from vague sponsorship and mid flight scope growth.

Match PRINCE2 terms to their job: tolerances bound exception, stage gates evidence continuation, closing verifies handover to service ownership.

### Projects end at handover, services prove the value

Complementarity sits in the handover. PRINCE2 closing transfers products, documentation, training needs, and operational readiness into service ownership. ITIL practices then run the service, measure outcomes and experience, manage incidents and problems that emerge, and feed continual improvement. Benefits reviews after go live test whether the project business case was real. The council case failed at exactly this seam: outputs were accepted without operational readiness or benefit measures, so value leaked after closure.

Complete the lifecycle past go live in your reasoning. Acceptance by operations and measured benefits belong in the answer.

### Governance connects project and service decisions

Shared governance prevents the project and service worlds from optimising against each other. Investment decisions weigh project cost against service outcomes over the full life. Risk registers carry project risks into problem and supplier management where relevant. Continual improvement lessons from operations reshape the next project brief. ITIL works alongside PRINCE2 and other governance and project frameworks to help organisations adopt change responsibly, with each framework doing the job it is built for.

Prefer options that connect project governance to service outcomes, operational readiness, and post project benefit review.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the council case management upgrade and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Join a PRINCE2 style project to service handover and benefits review for a council upgrade.

1. Write the business case in service outcome terms, with measures owned after go live.
2. Run stage gates on evidence: readiness, training, support, and supplier terms, not dates alone.
3. Define tolerance limits so exceptions escalate before they consume the budget quietly.
4. Close the project by transferring products, runbooks, training, and open risks to the service owner.
5. Review benefits at agreed points after go live against the baseline recorded at the start.
6. Feed operational lessons into the next project brief through continual improvement.

```text
business case: service outcomes and measures
stage gate evidence: readiness, training, support
tolerances: cost, time, scope, quality bounds
closing: products and risks to service owner
benefits review: baseline versus live outcomes
```

The exam pattern is seam work. PRINCE2 controls the bounded project effort with stages, tolerances, and accountable roles. ITIL ensures the changed service lands in a managed lifecycle with ownership, measures, and improvement. Answers that stop at go live miss the point of the pairing, because value appears only when operations runs the change and benefits evidence confirms the case.

| Concern | PRINCE2 handling | ITIL lifecycle handling |
|---|---|---|
| Starting the change | Business case, roles, tolerances | Discover demand and expected outcomes |
| Delivering the change | Stage plans and exception control | Design, build, and transition activities |
| Proving value | Closing report and lessons | Operate, measure outcomes, improve continually |

## Common pitfalls

- **Declaring victory at go live.** Handover readiness and benefits decide real success.
- **Fixed scope with shifting service needs.** Stage evidence must test outcomes, not only outputs.
- **Skipping operational readiness.** Training, support, and runbooks are project products too.
- **Losing the baseline.** Benefits reviews need the before measures recorded at the start.
- **Running project and service governance separately.** One investment logic covers build and run.

## Exam focus

- Explain why project management is necessary inside ITIL lifecycle work.
- Describe PRINCE2 control through stages, tolerances, roles, and exception handling.
- Complete the story past closure: handover to service ownership and benefits review.
- Connect project governance to service outcomes and continual improvement lessons.

## Summary

- the council case management upgrade Start from the stated outcome, name the owner, and check the record that proves the result.
- **Projects are how many changes get delivered**: Project management matters in ITIL because new or changed products and services rarely arrive through routine operations alone.
- **PRINCE2 brings controlled stages and accountability**: PRINCE2 provides a structured project method: defined themes such as organisation, plans, risk, and progress, processes from starting up through closing a project, and governance by exception within agreed tolerances.
- **Projects end at handover, services prove the value**: Complementarity sits in the handover.
- **Governance connects project and service decisions**: Shared governance prevents the project and service worlds from optimising against each other.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
