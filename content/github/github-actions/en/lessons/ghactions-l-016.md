---
id: ghactions-l-016
exam: github-actions
objective_ids:
- gha-consume-4
lang: en
title: Diagnose workflow runs, logs, and artifacts
summary: Navigate a run from its summary to job and step logs, then retrieve and assess artifacts using their run
  and retention context.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/monitor-workflows/use-workflow-run-logs
  title: Using workflow run logs
  checked: '2026-12-13'
  expect:
  - view, search, and download the logs for each job
  - If the run failed, you can view and search the build logs
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/download-workflow-artifacts
  title: Downloading workflow artifacts
  checked: '2026-12-13'
  expect:
  - You can download archived artifacts before they automatically expire
  - By default, GitHub stores build logs and artifacts for 90 days
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Scenario
A finance application team receives a report that its nightly workflow failed after producing a signed test package. The on-call engineer needs to locate the failed step, distinguish the current attempt from prior attempts, and retrieve the package for a release investigation. The repository has several workflows with similar names, so identifying the correct run matters before sharing logs or artifacts.
:::

## What you need to know

### Start with the repository and workflow

The Actions tab presents workflows and their runs. Choose the workflow whose trigger and purpose match the incident, then select the run with the relevant branch, commit, event, and time. A recent run on the default branch may not be the same run as a pull request check. Verify the commit identifier and event details before drawing conclusions.

The run summary reports whether a run is in progress or complete and, when complete, its result. A workflow run contains jobs, and each job contains steps. The visual graph helps locate a failed job or a dependency that did not start. Open the job to see step status and logs. A skipped job is not equivalent to a failed job; inspect its dependencies and conditions.

Repository access controls visibility. A public repository's Actions data still requires a signed-in GitHub account for run information. Read access is needed for viewing logs and downloading artifacts. If a teammate cannot open the run, check repository access before assuming GitHub discarded the run.

### Read logs from the narrowest useful point

GitHub automatically expands failed steps in the job log view. Start with the first failing step, then read enough preceding output to identify inputs and setup. Later failures may be consequences. The `Set up job` and `Complete job` entries are added around the configured steps. The setup entry can show hosted-runner image information, while completion records the end of the job.

Logs can be searched, but only expanded steps participate in the search results. Expand the relevant steps first. A search for a distinctive error string across a job can locate repeated messages faster than scrolling. Copying a link to a specific log line gives a colleague a useful starting point, but that person still needs repository read access.

The workflow run view also supports downloading log archives. When only selected jobs are rerun, the archive for that partial rerun includes the jobs from that attempt. To reconstruct all logs for the complete history, retrieve archives from the earlier attempts as well. Preserve the attempt context when assembling incident evidence.

The GitHub CLI can list and inspect workflow runs and download logs. Use the repository and run identifiers to avoid choosing a similarly named workflow. CLI commands can be valuable during an incident, but they do not bypass the account's permissions. A successful command should be tied to a known repository and run ID rather than whichever recent run an interactive prompt selects.

### Separate logs from artifacts

Logs explain execution. Artifacts are files that a workflow uploads, such as a test report, package, or diagnostic bundle. An artifact exists only if a workflow step uploads it and the run reaches that step successfully. A failed workflow may still have artifacts from earlier successful jobs or steps. Conversely, a passing run can have no artifacts if none were uploaded.

In the run summary, locate the Artifacts section and select the needed artifact. GitHub CLI can download all artifacts for a run or a named artifact. When multiple artifacts are downloaded, the CLI places them in directories based on artifact names. Record the run ID, artifact name, and commit in the incident notes so the file can be traced to its source.

Artifacts and logs expire according to retention settings. GitHub documents a default retention period of 90 days, with customization available depending on repository type. A retention setting can be shorter. If an artifact is missing, check its expiration, whether upload occurred, and whether the viewer has read access. Do not assume the workflow failed to produce it until those possibilities are checked.

| Evidence | What it answers | What it does not establish |
|---|---|---|
| Run summary | Result, event, branch, commit, and run identity | Root cause of a failed command |
| Job and step logs | Which step failed and what it printed | That an uploaded file is unmodified after download |
| Artifact entry | Which files the workflow retained for download | That the workflow result was successful |
| Rerun attempt | Outcome of repeating selected work | Logs for jobs not rerun in that attempt's archive |
| Retention settings | How long logs and artifacts may remain available | Whether a specific upload step actually ran |

## How it works in practice

An on-call engineer receives run ID `8123456789` from a release alert. In the repository's Actions tab, the engineer opens the matching workflow and verifies the run's commit and branch. The summary shows a failed run and identifies `package` as the failed job. The engineer opens that job and reads the first failed step rather than starting with the last red item in the graph.

The step log reports that package signing could not read a required file. The previous build step passed. The engineer checks whether the expected report artifact exists, then uses GitHub CLI to retrieve that named artifact into a controlled working directory:

```sh
gh run download 8123456789 -n test-report
```

The CLI extracts a single selected artifact into the current directory. For several artifacts, it creates separate directories named for each artifact. The engineer checks the artifact name and the run's commit before using the report as incident evidence. If the run contains a partial rerun, the engineer also downloads the earlier attempt's logs for jobs that did not run again.

For UI triage, the route is repository, Actions, workflow, run, job, failed step. Search within the expanded step after opening it. If the same message appears in multiple jobs, compare whether they use the same command or dependency. A shared error can indicate common configuration. An error isolated to one runner can reflect platform-specific behavior, but the log should demonstrate that connection.

If the artifact section is empty, the engineer checks the workflow file for the upload step and whether its conditions permitted execution. They inspect job dependencies and step status. A failed build that stops before upload leaves no package to download. If upload succeeded earlier but the artifact is no longer listed, the engineer checks retention policy and run age. These checks distinguish missing production from expired storage.

When sharing evidence, the engineer copies a permalink to the failing log line and records the run ID, job, attempt, commit, and artifact name. A link can make review faster, but it does not grant access. For an external incident reviewer, the team follows its access process rather than placing raw logs or packages in an unapproved public location. Logs may contain operational details, so sharing scope should match the incident audience.

### Worked diagnostic: preserve the attempt boundary

The release alert names run 8123456789, job package, and a signing error because a required file could not be read. The preceding build step passed. Start with that exact run and first failing step; do not jump to the newest workflow with a similar name. Confirm the branch, event, commit, job, and attempt so the report refers to the same execution that produced the package.

A test-report artifact does not prove that signing succeeded. Check whether upload ran, record the artifact name and commit, and keep it separate from logs. If only selected jobs were rerun, an archive from the latest attempt may omit jobs that ran in earlier attempts. Retrieve the earlier attempt's logs as needed and preserve the attempt context. A permalink to the failed line helps a teammate begin review, but repository read access is still required.

:::predict Evidence: run 8123456789 shows the build step passed and package signing failed because a required file was unreadable; a test-report artifact is listed from an earlier step. Does the artifact establish that a signed release package exists, and what should the on-call engineer inspect next?
No. The artifact is a test report and does not establish that signing completed. Inspect the failed signing step and its preceding setup, verify the artifact name and run commit, and check whether upload actually ran. If the run was partially rerun, include earlier-attempt logs before reconstructing the full history.
:::

```oca-lab
{
  "id": "gha-016-run-artifact-boundary",
  "type": "branch",
  "title": "Trace a failed release run and its artifact",
  "prompt": "Synthetic incident evidence: run 8123456789 failed in package during signing because a required file could not be read. The build step passed and a test-report artifact is listed. Choose what to inspect first, then how to handle a partial rerun.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "What is the first useful investigation step?",
      "choices": [
        {
          "label": "Open the newest workflow with a similar name and download every artifact.",
          "verdict": "avoid",
          "outcome": "A similarly named newer run may have another commit and does not explain the reported signing failure.",
          "explain": "Match repository, run ID, event, commit, job, and attempt first."
        },
        {
          "label": "Open the exact run, verify its commit and attempt, then inspect the first failed signing step and preceding setup.",
          "verdict": "best",
          "outcome": "This follows the evidence from the named run to the earliest relevant failure without assuming the package was signed.",
          "explain": "Run identity and first-failure evidence establish which execution is under review.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Only selected jobs were rerun, so the latest archive lacks other jobs. What should the incident record include?",
      "choices": [
        {
          "label": "Treat the latest archive as the complete history because the workflow is now finished.",
          "verdict": "avoid",
          "outcome": "A partial rerun archive can omit jobs from earlier attempts.",
          "explain": "Preserve attempt boundaries when reconstructing logs."
        },
        {
          "label": "Retrieve earlier-attempt logs as needed and record run ID, artifact name, commit, and attempt.",
          "verdict": "best",
          "outcome": "This traces the test-report artifact and restores the missing log context without claiming it is a signed package.",
          "explain": "Logs explain execution; the artifact name and commit identify the retained file."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Opening the newest run without verifying its commit can lead to analysis of a different change. Match branch, event, commit, and time to the alert.
- Searching logs before expanding the relevant step can return no match. Expand the step and search again.
- Treating every red item as the root cause ignores downstream failures. Begin with the first failed step in the job.
- Expecting a partial rerun archive to include every job's history omits earlier attempts. Download the archives for the other attempts too.
- Assuming an artifact is absent because the workflow failed overlooks whether upload ran, retention expired, or access is missing.
- Sharing a log permalink does not grant repository access. Confirm the recipient's read permissions.
:::

:::exam-lens Exam focus
- Navigate from a repository's Actions tab to a specific run, job, and step.
- Use expanded step logs and failure status to identify where execution stopped.
- Explain why a partial rerun's log archive may not contain other jobs' logs.
- Distinguish execution logs from uploaded workflow artifacts.
- Check artifact presence, permissions, and retention before concluding that output was never produced.
:::

## Summary

- Verify run identity by commit, event, branch, and time.
- Inspect the failed job and start with its first failed step.
- Expand steps before searching their logs, and use line links to share a precise location.
- Logs describe execution; artifacts are uploaded files associated with a run.
- Partial reruns have attempt-specific logs, so earlier attempts may also be needed.
- Retention and repository access affect whether artifacts remain available.
