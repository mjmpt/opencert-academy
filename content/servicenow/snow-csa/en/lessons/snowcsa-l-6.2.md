---
id: snowcsa-l-6.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-6.2]
lang: en
title: "Move customizations safely with update sets"
summary: "Capture changes in a named update set, preview and test before committing, and recover cleanly from collisions and partial commits."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/application-development/system-update-sets/system-update-sets.html
    title: "System update sets (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["group of configuration changes that can be moved from one instance to another"]
  - url: https://www.servicenow.com/docs/r/xanadu/application-development/business-rules-classic/c_BusinessRules.html
    title: "Classic Business rules (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["A business rule is a server-side script that runs when a record is displayed, inserted, updated, or deleted"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Two administrators edited the same incident form in development during the same week. Promotion to test committed one change and silently overwrote the other, and the service desk lost a field both teams needed. The administrator rebuilds the combined layout in development, captures it in a fresh named update set, previews conflicts before committing to test, and documents the overwrite so the team adopts one owner per configuration area.

## What you need to know

### Update sets group changes for movement

An update set is a group of configuration changes that can be moved from one instance to another, enabling administrators to group related customisations for promotion. Changes made while an update set is current are captured into it, including form layouts, rules, and properties. Naming and describing the set at creation is what makes a later audit intelligible. Unnamed default sets with weeks of mixed changes are the promotion equivalent of a junk drawer, and teams pay for them at every release.

One purpose, one named update set. Mixed sets promote accidents.

### Preview before commit, test after commit

Before an update set is committed on the target instance, administrators preview it to see the records it carries and detect conflicts with divergent target configuration. Committing applies the changes, merging conflicts by the recorded choice. Testing happens after commit on the target, because a set can apply cleanly and still break a process through logic interactions. The promotion ritual is therefore preview, commit, test, then announce, in that order, with the change window covering the whole sequence.

Preview shows content. Commit applies it. Test proves behaviour. Never skip the middle steps.

### Conflicts are decisions, not errors to hide

When the same configuration changed independently on source and target, the update set framework records a conflict for a human decision. Overwriting without reading the diff destroys work silently, as the incident form ticket proved. Conflict records must be resolved by comparing both versions against the process need, ideally by rebuilding the correct combined state on the source and promoting fresh. Teams that resolve conflicts by reflex overwrite train themselves to lose configuration quarterly.

Read both sides of every conflict. Rebuild combined correct state on the source when unsure.

### Rollback is a new change, not an undo button

Once committed, an update set does not offer a clean one click reversal on the target. Recovery means preparing a corrective update set on the source that restores the prior state and promoting it through the same preview and test ritual. Backups of configuration before promotion, such as exported records for critical items, shorten that recovery. Change plans that promise instant rollback of update sets mislead approvers, and the exam expects the candidate to describe recovery as a forward corrective promotion.

Recovery is a corrective update set promoted properly. There is no target side undo.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the overwritten form promotion and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Rebuild the combined incident form, promote it in a clean named set with preview, and document the overwrite recovery.

1. Create a named update set for the combined form change in development.
2. Reapply both teams layout needs on the source form and capture them in the set.
3. Retrieve the set on the test instance and preview every record it carries.
4. Commit in the change window, then test the form with both team scenarios.
5. Record the earlier overwrite, conflict decisions, and recovery steps in the ticket.

```text
Update set: INC form combined layout (named, described)
Preview reviewed: form layout records listed before commit
Commit: test instance in window, then agent scenario tested
Recovery note: prior overwrite rebuilt on source, no target undo used
```

The promotion entry reads as an audit trail: named set, preview evidence, timed commit, post commit tests. That sequence is what an approver needs to see, and it is repeatable for the production promotion that follows.

| Step | Where | Purpose |
|---|---|---|
| Capture | Source instance | Group related changes under one name |
| Preview | Target instance | See records and conflicts before applying |
| Commit | Target instance | Apply the set in the window |
| Test | Target instance | Prove behaviour after application |

## Common pitfalls

- **Mixed unnamed update sets.** Weeks of unrelated changes promote as one accident. Name per purpose.
- **Committing without preview.** Conflicts and surprise records land blind. Preview first.
- **Reflex overwriting conflicts.** Read both versions and rebuild combined state on the source.
- **Promising one click rollback.** Recovery is a corrective promotion through the same ritual.
- **Skipping post commit testing.** Clean application can still break processes. Test behaviour.

## Exam focus

- Capture related changes in named, described update sets.
- Preview every update set on the target before committing.
- Resolve conflicts by comparing versions against process need.
- Recover with corrective promotions, not imagined undo.

## Summary

- The overwritten form promotion comes first: read the current state before changing anything.
- **Update sets group changes for movement**: An update set is a group of configuration changes that can be moved from one instance to another, enabling administrators to group related customisations for promotion.
- **Preview before commit, test after commit**: Before an update set is committed on the target instance, administrators preview it to see the records it carries and detect conflicts with divergent target configuration.
- **Conflicts are decisions, not errors to hide**: When the same configuration changed independently on source and target, the update set framework records a conflict for a human decision.
- **Rollback is a new change, not an undo button**: Once committed, an update set does not offer a clean one click reversal on the target.
- Prove the end state with a fresh check as the affected user where access is involved.
