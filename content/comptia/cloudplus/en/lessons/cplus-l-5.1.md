---
id: cplus-l-5.1
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-5.1]
lang: en
title: "Branches, pull requests and a review that catches mistakes"
summary: "Explains what a commit, a branch and a pull request each record, how a review catches defects the author cannot see, and why the branch is deleted after the merge."
origin: ai-draft
sources:
  - url: https://git-scm.com/book/en/v2/Getting-Started-What-is-Git%3F
    title: "What is Git (Git SCM)"
    checked: 2027-01-02
    expect:
      - "with git, every time you commit, or save the state of your project, git basically takes a picture of what all your files look like at that moment and stores a reference to that snapshot."
      - "staged means that you have marked a modified file in its current version to go into your next commit snapshot."
  - url: https://docs.github.com/en/get-started/using-github/github-flow
    title: "GitHub flow (GitHub Docs)"
    checked: 2027-01-02
    expect:
      - "branch protection settings may block merging if your pull request does not meet certain requirements."
      - "delete your branch after you merge your pull request, delete your branch."
  - url: https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/proposing-changes-to-your-work-with-pull-requests/about-pull-requests
    title: "About pull requests (GitHub Docs)"
    checked: 2027-01-02
    expect:
      - "pull requests are useful in this model because they start code review and general discussion about a set of changes before the changes are merged into the main development branch."
      - "a pull request brings together the context reviewers need to understand a change."
  - url: https://git-scm.com/docs/git-merge
    title: "git-merge Documentation (Git SCM)"
    checked: 2027-01-02
    expect:
      - "join two or more development histories together"
      - "incorporates changes from the named commits"
  - url: https://git-scm.com/docs/git-rebase
    title: "git-rebase Documentation (Git SCM)"
    checked: 2027-01-02
    expect:
      - "transplant a series of commits onto a different starting point"
      - "replay the commits, one by one, in order"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Rooksbill Freight label service rollback

On a Thursday evening an engineer at Rooksbill Freight edits the shipping label service and pushes the change straight to the main branch. Nobody reads the diff before the release job runs. Two hours later half the regional depots print labels with the wrong barcode prefix, and the team restores the previous build from a laptop. The review finds the code itself was fine, a single missing configuration value. What failed was the process: no branch, no second pair of eyes, no record of why the change went in. The head of engineering asks for a workflow where every change is reviewed before it reaches main.

:::

## A commit records a snapshot and its reason

Git stores history as snapshots. The Git book describes a commit as a picture of what every file looked like at that moment, saved with a reference to the snapshot. That single idea explains most of the commands a team uses every day. A commit is not a patch waiting to be applied to someone else's copy. It is a complete state of the project tree plus a parent pointer, an author, a timestamp, and a message.

Before a commit, changes pass through the index, also called the staging area. The book defines a file as staged once you have marked its current version to go into the next snapshot. Staging lets an author choose which changes belong together, so one commit can carry a fix and a separate commit can carry the refactor that made the fix possible.

```sh
git switch -c fix/label-prefix
git add services/label/config.yaml
git commit -m "Read barcode prefix from depot config"
git push -u origin fix/label-prefix
```

Four commands, four distinct records. The branch gives the work a name. The commit captures a state. The push copies the commit and its history to the shared remote, where other people can see it and where it survives a lost laptop. Until the push happens, the work exists only on one machine.

A commit message is part of the review record. Write what changed and why, in the imperative mood, in one line when the change is small. A reviewer who reads "fix bug" learns nothing. A reviewer who reads "Read barcode prefix from depot config" knows which behavior to check.

## Branches keep unfinished work off the main line

A branch in Git is a movable pointer to a commit. Creating one is cheap, which is why teams often create one per change. In this workflow, the main branch is the version expected to deploy, and a separate branch holds work in progress until a reviewer accepts it.

The GitHub flow described in the GitHub documentation is a short loop around that idea: branch from the default branch, commit work to the branch, open a pull request, discuss and review the change, then merge. The same page recommends deleting the branch once the pull request is merged, so the list of active branches stays equal to the list of open changes.

Names matter less than consistency. A prefix such as fix/, feat/, or chore/ plus a ticket number tells a reviewer what kind of change to expect before the diff loads. Avoid long-lived branches that drift away from main for weeks. The longer a branch lives, the more the eventual merge becomes a second piece of work that nobody reviewed.

## What a pull request adds before a merge

A pull request is a request to merge one branch into another, wrapped in the conversation around it. GitHub's documentation describes it as the place where review and open discussion about a group of changes begin, before those changes reach the main branch. It also says the pull request collects what a reviewer needs to understand a change: the diff, the commits, the checks that ran, and the comments.

That context is the point. On Rooksbill's Thursday evening the engineer could see the change; nobody else could see it in time. A pull request makes the change visible while it can still be stopped.

| Path to main | Who sees the change first | Evidence left behind | Fits |
|---|---|---|---|
| Direct push | Nobody until it lands | Commit and message only | A personal repository with one author |
| Branch with a pull request, one reviewer | One named reviewer | Review comments and an approval | Small teams and routine fixes |
| Pull request with required checks and two reviewers | Two reviewers plus automated checks | Approvals, check results, linked ticket | Production services and shared configuration |
| Fork with a pull request | Maintainers of the upstream repository | Public discussion on the pull request | External contributors to an open source project |

Branch protection turns the middle rows from habit into a rule. GitHub's flow page notes that protection settings can block a merge when a pull request does not meet the configured requirements. Required approvals, required status checks, and a required linear history all live at that gate. The gate is only as strong as the people it asks: if reviewers approve without reading, protection adds delay and no safety.

## Reviewing for the mistake the author cannot see

A code review is a second reading of a change by someone who did not write it. The reviewer's job is not to rewrite the author's style. It is to answer three questions. Does the change do what the linked ticket says? What breaks if this is wrong at 02:00? Is there a test or a check that would catch the failure next time?

Some defects are visible only to a reader who was not in the author's head. A configuration key spelled one way in the code and another way in the deployment file. A default that was safe in a test account and dangerous in production. A permission added to a service account to make a test pass. A secret pasted into a variable instead of read from a secret store. None of these need a senior engineer to spot them. They need a reader with the time to look.

:::warning The approval that nobody read

A team sets a rule that every pull request needs one approval. Within a month the median review takes forty seconds and most comments read "lgtm". The rule is satisfied and the defect rate has not moved. Two habits fix this: keep pull requests small enough to read in ten minutes, and ask the reviewer to state one sentence about what the change does before approving. A reviewer who cannot summarize the change has not reviewed it.

:::

Two conventions make review effective. First, separate mechanical changes from behavioral ones. A formatting commit reviewed on its own is quick, while a formatting change buried inside a logic fix hides the logic. Second, reply to every comment with either a fix or a reason. An unresolved comment that nobody answered is a decision that nobody recorded.

## Merge, push and delete the branch

When the review is complete and the checks pass, the branch is merged. Git offers three common shapes. A merge commit keeps the branch history and adds a commit with two parents. A squash merge combines the branch into one commit on main, which keeps main readable at the cost of the individual commits. A rebase replays the branch commits on top of the current main, producing a straight line of commits with new identifiers. The right choice depends on how the team reads history, and the team should pick one default rather than argue per change.

After the merge, teams often delete the branch to keep the active branch list focused on unfinished work. What remains reachable depends on the merge method. A merge commit keeps the branch commits in the target history. A squash merge puts the combined change in a new commit, so the original branch commit IDs are not necessarily reachable from main. A rebase creates new commit IDs for the replayed changes; the original IDs are not the ones on main. A hosting service may retain pull request discussion and refs for a time, but do not promise that deleting a branch preserves every original commit. Before deletion, check the repository's retention policy and whether anyone still needs the branch-specific history.

Push is a step in the loop, not an afterthought. A commit that lives only on a laptop is a snapshot with no witness. Pushing the branch early gives the reviewer a link, gives the continuous integration system something to build, and gives the team a copy that survives a stolen bag. Push the branch when the work starts, push again when it is ready for review, and let the pull request carry the conversation until the merge.

:::exam-lens Separating commit, branch, pull request and merge

Objective 5.1 tests whether you can name the unit each term refers to. A commit is a snapshot with its message and parent. A branch is a pointer that names a commit and can hold a separate line of work in the team's workflow. A pull request is a request to merge one branch into another, plus the review and checks around it. A merge is the act that brings the commits into the target branch. The common wrong turn is answering that a pull request is a Git command or that committing publishes work. Committing is local; pushing shares it. A second is treating branch protection as a review: it blocks a merge until requirements are met, but a reviewer still has to read the diff.

:::
