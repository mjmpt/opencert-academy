# Reviewing a course before release

Use this checklist for an authorized course, successor or translation. For maintenance, trace each change through all affected languages and dependent items. Preserve access and saved answers. A review request alone does not authorize edits to lessons, a push or a deployment.

## Plan the review

1. Read [workflow](content-workflow.md), [depth](content-depth.md), [accuracy](content-accuracy.md), [style](style-guide.md) and the [launch checklist](security/launch-checklist.md). Check local project instructions and current scope. Keep working files in project-local `_scratch/`.
2. Freeze the revision. Inventory the registry, introduction, objective map, lessons, widgets, questions, workshops, paths and exported banks by language. Count source items and rendered items separately. Include `data/workshops/<exam>/<lang>.json` even when reviewing a change under `content/`.
3. Compare the current official outline, supporting tasks, effective date, languages, format, fees, scoring, prerequisites and retirement notices with the registry. Distinguish taking the exam from earning the credential. Record the source section, checked date and limits. Resolve unknowns as specified in the workflow. Never present a simulation estimate as a vendor conversion.
4. Map each objective to instruction, an applied decision and assessment. Check that the coverage fits the actual task. Record why a broad objective needs several lessons or why a widget would add little.

## Read and test every item

| Review | Evidence needed before closing |
| --- | --- |
| Technical | Open the specific official section that supports the claim or answer. An outline proves scope. A landing page, title or matching phrase alone cannot prove a detailed rule. Separate vendor requirements, local policies and fictional assumptions. Check for outdated revisions and paraphrase source prose, including definitions below the automated overlap threshold. |
| Worked example | List visible inputs, scale bounds, units, denominator, direction, time window, assumptions and formula. Recompute from scratch. Reconcile the brief, table, prediction, explanation and final decision. Check that prerequisites precede milestones, every range includes its endpoints as intended and values beyond the last band have a defined response. Show how a method change affects comparison. Distinguish a target, a measured result and a worst case. If the example deliberately contains bad data, identify it in the solution. |
| Question | Hide the key. Solve from the prompt, then argue for every alternative. Record why one answer wins or why the specified set is complete. Supply missing facts in the prompt. Verify every rationale against its option and source. Test below, at and above each threshold. Check that verbs such as raise and lower agree with the figures even in distractors. Avoid repeating a lesson's names, figures and decision in a scored item. |
| Bank | Count questions by objective, domain and difficulty. Check weighted full attempts for shortages, duplicate IDs and repeated scenarios. Report the minimum overlap between attempts. Inspect answer length, grammar, specificity, position and implausible alternatives separately per language. Shuffling cannot conceal wording clues. |
| Project or lab | Solve from the visible brief before opening hints. Check the initial state, each wrong choice, feedback, retry, success and actual outcome. Verify each linked question supports the decision. Avoid copying its keyed answer into the project. Include the facts needed for every field. A solution cannot assume approval that the brief omitted. |
| Translation | Compare the final original and translation side by side, including headings, tables, hints, wrong options, feedback, workshops and introductions. Check actors, authority, negation, modality, conditions, numbers written as words, units and local magnitude conventions. Use one glossary per locale. Read the result independently for natural language. Check the meaning of each saved option ID against the previous release. |

### Depth and practice

- Follow the [question minimums](content-depth.md#questions). For two distinct-item attempts of size N drawn from B questions, at least `max(0, 2*N-B)` items must overlap. Domain constraints can increase this bound. A bank of 180 for a 150-item exam forces at least 120 repeats. Aim for two independently usable forms when repeat practice is a goal. Verify that disjoint forms are possible within every domain before promising them.
- Use linked decisions in a practical project. Have learners interpret evidence, choose an action and verify the outcome. A single selection is a quick check. Expand it or describe it as such. Include a realistic cross-topic case. Vary plausible alternatives so that picking the longest answer fails as a strategy.
- Run `python3 tools/content/review_bank.py _site <exam-id> <lang> [more-languages ...]` from the root against the approved export. Pass each offered language explicitly. Inspect the flagged items. Counts are diagnostic and cannot certify correctness.

## Preserve saved attempts

A published question ID and its option IDs belong to the learner's saved attempt. Keep the same decision and answer meanings across releases. Give a materially different case a new ID in every language. For a superseded question that is still safe to display, keep reviewed translations and set `saved_attempts_only: true` on its published English base. Update project references to active questions. Do not use this flag to publish unreviewed content or keep an incorrect key.

Compare the previous and proposed exports by ID, including the `saved` array. Verify every option, key and explanation after reordering new material. Restore an unfinished attempt with its original choices and deadline, finish it and check the score. Start a fresh attempt and verify that replay questions appear in neither the draw nor the coverage totals.

## Record and close findings

Keep a review record under `docs/reviews/<exam>/` for new releases. Use separate technical and editorial reviewers. Identify AI work accurately. Never infer independence from different labels. Record who checked each locale, what they actually read or ran and any missing review. An inventory row or automated pass cannot substitute for a reviewer.

For each finding record the revision, locale, item and field, severity, observed issue, supporting evidence, proposed correction, affected IDs, disposition and reviewer with date. Example of a retest record:

> Recovery exercise, all locales. The original prompt gave a backup interval only. The revised prompt states the incident and last recoverable timestamps. Recomputed the loss window in each language, checked every option and replayed the linked exercise.

- Block release of affected new work for wrong or ambiguous keys, unsupported material claims, contradictory examples, changed translation meaning, broken interactions, missing reviews or failed mandatory checks. Preserve existing learner access during corrections. Track minor style issues separately with a reason and follow-up.
- Reopen earlier findings against the final revision. After any edit, check the entire worked example, all linked questions, translations, workshop fields and rendered feedback. Close only after recording the actual result. A search-and-replace or a previous “fixed” label is insufficient.
- Follow the [release checklist](content-workflow.md#release-checklist-for-a-new-course-or-language). Record commands, counts, browser and offline results and unresolved source access. On an authorized release verify CI, Pages, live banks, lesson text and randomized checkpoint membership against the approved export. Separate current checks from inherited evidence. Report untested behavior explicitly.
