---
id: ccnaauto-l-1.7
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-1.7]
title: "Use version control to manage automation changes"
summary: "Two engineers are updating the same branch template."
scenario: "Two engineers are updating the same branch template. One change improves address validation, while the other adjusts a routing policy. The team needs to see who changed each value, review both changes, and restore a known configuration if the combined result fails validation."
sources:
  - url: https://netascode.cisco.com/docs/labs/vxlan/reference/understanding-git
    title: "A brief look at Git, Network as Code"
    checked: 2026-12-19
    expect: ["track changes", "revert changes to the data model"]
  - url: https://developer.cisco.com/docs/network-automation-delivery-model/cicd/
    title: "CI/CD, Network Automation Delivery Model"
    checked: 2026-12-19
    expect: ["trace where it came from and when a change was introduced"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
Two engineers are updating the same branch template. One change improves address validation, while the other adjusts a routing policy. The team needs to see who changed each value, review both changes, and restore a known configuration if the combined result fails validation. Version control keeps a history of proposed and accepted changes so the team can compare, coordinate, and recover deliberately.
:::

## What you need to know
### A repository records how managed files change
Version control stores revisions of files and the relationships between those revisions. A commit records a snapshot and metadata such as its author, time, and description. In a distributed system such as Git, a developer has a local repository and can make many operations without a network connection. A remote repository is useful for sharing work and acting as a collaboration point, but local history still exists separately.

For network automation, tracked files may include code, configuration intent, tests, and documentation. The repository history can show when a value changed and how the current version differs from an earlier one. This evidence helps answer operational questions: which change introduced a new prefix, which review approved it, and which version should be examined after an outage? History is not a substitute for an approved source of truth or a deployment record, but it gives those processes a traceable change record.

### Version history supports comparison and recovery
Diffs show changes between revisions. A reviewer can inspect added, removed, and modified lines before accepting a change. If a proposed route changes the wrong site range, the reviewer can catch the difference before deployment. After a faulty change, a team can identify the responsible revision and create a corrective change or restore known content through its normal validation path.

Rollback needs care. Reverting files in the repository does not automatically undo a change already applied to a device. The team must run the approved deployment workflow to return infrastructure to a prior intended state, then verify the device state. If other changes were applied after the original one, restoring an old full snapshot may also remove valid later work. Use a targeted revert and review the resulting diff.

### Branches enable parallel work
A branch gives a line of development a separate name. Engineers can make changes on different branches without immediately altering the shared base. They can propose changes for review, run automated validation, and merge accepted work. This supports parallel work, but it does not eliminate conflicts. Two branches may edit the same lines or make individually valid changes that interact badly when combined.

Small, focused changes are easier to review and combine. A branch that mixes a routing update, a Python refactor, and documentation edits makes it difficult to identify which part caused a validation failure. Link commits or merge requests to a ticket and include the intended outcome, test results, and rollback considerations. Code review gives another person a chance to check operational meaning, not only syntax.

### Version control improves audit and collaboration
History can support an audit trail by associating a change with a person and a review. A commit message should explain why a meaningful change was made, because the diff alone may not preserve the operational context. Protect repository access and branch rules according to the organization's security requirements. A public or cloud-hosted remote may have constraints on what configuration or customer data can be stored there.

Do not commit passwords, tokens, private keys, or sensitive device data. Removing a secret in a later commit does not erase it from prior history. Use approved secret storage and rotate exposed credentials. Also avoid treating the Git server as the only copy of critical recovery material. Back up important repositories and make sure authorized operators can access them during an incident.

| Capability | Operational value | Limitation to remember |
| --- | --- | --- |
| History and metadata | Shows a sequence of recorded changes and their authors | Does not prove a change was deployed or approved unless linked to those records |
| Diff | Makes intended edits visible for review | A small text diff can still have a large network impact |
| Branches | Let engineers work in parallel and propose isolated changes | Conflicts and interactions still require resolution and testing |
| Revert or restore | Helps create a correction based on known repository content | Does not automatically restore live device state |
| Remote collaboration | Shares commits and supports review workflows | Access, data handling, availability, and backup still need control |

### Version control is part of a larger workflow
Version control is most useful when combined with validation, review, and deployment controls. A pipeline can test a proposed branch before merge. A protected main branch can require review. A deployment process can use an approved revision and record the result. The repository then connects the intended configuration, the evidence that checked it, and the change process that applied it.

Do not confuse version control with continuous delivery. Git records and shares revisions. A pipeline automates checks and may package or deploy changes. The team decides which automated steps can run without approval and where a human gate is required. In network environments, production deployment often needs a change window or an explicit approval, even when tests pass.

## How it works in practice
For the branch template change, an engineer starts from the shared repository, creates a focused branch, edits the intended files, and inspects the result before proposing it:

```bash
git clone "$REPO_URL"
cd branch-config
git switch -c fix/site-address-validation
git status --short
git diff
```

After adding tests and the template, the engineer reviews the staged diff and records a commit that describes the intent:

```bash
git add templates/branch.yaml tests/test_branch.py
git diff --cached
git commit -m "Validate branch management prefixes"
git push -u origin fix/site-address-validation
```

The team reviews the proposal, checks test output, and confirms that the change targets the intended site data. A merge should happen only through the team's review process. If a conflicting edit appears, inspect both sides and resolve it according to the intended network state. Do not select one side automatically just to remove the conflict marker.

If the change is later found to be wrong, inspect the history and current state first. Create a corrective commit or use the team's approved revert workflow. Run validation again and deploy the corrective revision through the normal change control. Then compare actual device state with the intended state. Keep the ticket, review, commit, and deployment result connected so recovery can be explained later.

:::warning Common pitfalls
- Treating a commit as proof that a configuration reached production. Check deployment records and device state.
- Assuming a repository revert changes live infrastructure. Run an approved corrective deployment and verify the result.
- Combining unrelated work into one large change. Keep proposals focused so reviewers can understand impact.
- Assuming branches prevent conflicting work. Review overlapping edits and test the combined result.
- Committing credentials because a file is private. Keep secrets outside version control and rotate anything exposed.
- Restoring an old full snapshot without checking later valid changes. Prefer a targeted correction and inspect its diff.
:::

:::exam-lens Exam focus
- Explain how history, diffs, and metadata support change tracking and review.
- Recognize how branches support parallel work and why conflicts still occur.
- Distinguish repository recovery from restoring the live network.
- Identify why version control should be combined with tests, review, access controls, and deployment records.
:::

:::predict A reviewed branch-template commit changes the `west-02` management prefix, and the deployment record shows that revision was applied; after validation fails, what does repository history establish and what recovery evidence is still required?
History establishes which recorded change introduced the prefix and supports preparing a reviewed corrective revision. It does not establish that live devices have returned to the prior state. The operator must use the approved deployment workflow and verify device state and deployment results.
:::

```oca-lab
{
  "id": "ccnaauto-1-7-prefix-history-recovery",
  "title": "Trace and correct a branch prefix change",
  "type": "branch",
  "start": "trace",
  "nodes": {
    "trace": {
      "prompt": "Validation fails after the west-02 management prefix change. The ticket names a commit and the deployment log names the same revision. What evidence should guide the correction?",
      "choices": [
        {
          "label": "Inspect the commit diff, review record, and current intended template before drafting a targeted correction",
          "verdict": "best",
          "outcome": "The changed value and intended state can be compared with traceable evidence.",
          "explain": "The commit and deployment record connect repository content to the change event. Reviewing current intent prevents an old snapshot from erasing later valid edits.",
          "next": "recover"
        },
        {
          "label": "Restore the oldest repository snapshot without inspecting intervening changes",
          "verdict": "avoid",
          "outcome": "Later approved changes could be removed from the intended configuration.",
          "explain": "An old snapshot may contain unrelated obsolete values. The reported failure concerns a specific prefix, so inspect its context before selecting a correction."
        }
      ]
    },
    "recover": {
      "prompt": "The diff confirms the west-02 prefix is incorrect, while a later commit contains a valid DNS update. How should the team recover?",
      "choices": [
        {
          "label": "Edit the device manually and close the ticket when the CLI accepts the command",
          "verdict": "avoid",
          "outcome": "The repository and device may diverge without a traceable correction.",
          "explain": "A successful command response does not update the source of truth or prove full service validation. Record the correction in version control and verify the resulting state."
        },
        {
          "label": "Create a reviewed targeted revert or corrective commit, deploy through change control, and verify device state",
          "verdict": "best",
          "outcome": "The faulty intent is corrected while preserving the valid DNS change.",
          "explain": "A focused correction limits scope. Deployment records and device checks establish whether live state matches the corrected repository intent."
        }
      ]
    }
  }
}
```

## Summary
- Version control records and compares revisions of automation code and configuration intent.
- Branches support isolated, parallel changes that can be reviewed and validated before merging.
- History aids investigation and recovery, but a repository revert does not change devices by itself.
- Keep changes focused, connect them to operational context, and protect secrets.
- Use version control with testing, approval, deployment evidence, and state verification.
