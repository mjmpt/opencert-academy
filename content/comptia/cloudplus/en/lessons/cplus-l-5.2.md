---
id: cplus-l-5.2
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-5.2]
lang: en
title: "A CI/CD pipeline from commit to artifact and package"
summary: "Shows how a pipeline turns a commit into tested artifacts and packages, where jobs and runners fit, and how public or private repositories change who can pull the result."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/actions/get-started/understanding-github-actions
    title: "Understanding GitHub Actions (GitHub Docs)"
    checked: 2027-01-02
    expect:
      - "jobs a job is a set of steps in a workflow that is executed on the same runner ."
      - "github provides linux, windows, and macos virtual machines to run your workflows, or you can host your own self-hosted runners in your own data center or cloud infrastructure."
  - url: https://docs.gitlab.com/ci/
    title: "GitLab CI/CD (GitLab Docs)"
    checked: 2027-01-02
    expect:
      - "the .gitlab-ci.yml file defines the stages, jobs, and scripts that make up your ci/cd pipeline, including variables, job dependencies, and when and how each job runs."
      - "a runner then executes the pipeline's jobs."
  - url: https://docs.gitlab.com/ci/pipelines/merge_request_pipelines/
    title: "Merge request pipelines (GitLab Docs)"
    checked: 2027-01-02
    expect:
      - "run on the contents of the source branch only"
      - "tests the result of merging the source and target branches together"
  - url: https://docs.github.com/en/actions/using-workflows/storing-workflow-data-as-artifacts
    title: "Store and share data with workflow artifacts (GitHub Docs)"
    checked: 2027-01-02
    expect:
      - "passing data between jobs in a workflow"
      - "upload-artifact and download-artifact actions"
  - url: https://docs.gitlab.com/ci/jobs/job_artifacts/
    title: "Job artifacts (GitLab Docs)"
    checked: 2027-01-02
    expect:
      - "report artifacts (for example, junit test results) are not included in the artifacts archive downloaded by job name and branch."
  - url: https://docs.github.com/en/actions/security-for-github-actions/security-guides/automatic-token-authentication
    title: "Use GITHUB_TOKEN for authentication in workflows (GitHub Docs)"
    checked: 2027-01-02
    expect:
      - "permissions:"
      - "contents: read"
  - url: https://docs.gitlab.com/ci/variables/
    title: "CI/CD variables (GitLab Docs)"
    checked: 2027-01-02
    expect:
      - "code pushed to the .gitlab-ci.yml file could compromise your variables."
      - "connect with an external secrets management provider"
  - url: https://www.debian.org/doc/manuals/debian-faq/pkg-basics.en.html
    title: "Package management basics (Debian)"
    checked: 2027-01-02
    expect:
      - "if you do a default debian installation all the packages of priority standard or higher will be installed in your system."
      - "debian provides a mechanism so that, if more than one package which provide the same virtual package is installed on a system, then system administrators can set one as the preferred package."
  - url: https://rpm.org/
    title: "RPM Package Manager (rpm.org)"
    checked: 2027-01-02
    expect:
      - "changes to rpm version semantics and release cycle (may 11 2026) the major version number has always meant the rpm package format it produces, but the minor and micro versions have been less clear, to say the least."
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Skylark Tickets release audit

Skylark Tickets ships its box office application from a developer's laptop. The build script lives in a wiki page, the last three releases were compiled by hand, and the only copy of the version that ran last Saturday is a tar file in someone's downloads folder. When a customer reports a broken invoice export, nobody can say which commit produced the running build or rebuild it with confidence. The CTO gives the platform team one quarter to move every release onto a pipeline that builds, tests and publishes a named artifact for each commit.

:::

## Continuous integration turns each push into a build and a test run

Continuous integration is the habit of merging small changes often and letting an automated system verify each one on a clean machine. The pipeline checks out the commit, installs dependencies, compiles the code, runs the test suite, and reports a result. When the result is red, the author fixes the branch before it merges. The value is timing: an integration problem that would surface during a Friday release surfaces within minutes of the push.

Automation is what makes the loop dependable. A build that works only on one laptop has hidden inputs: a tool version, an environment variable, a file left from an earlier experiment. A runner starts from a known image, so those hidden inputs have to be declared in the pipeline definition. That declaration is also the documentation, because the next engineer reads the same file the runner reads.

## Check the commit that will actually be merged

A pipeline triggered by a push to a source branch checks that branch's commit. That is useful feedback, but it does not prove that the branch will pass after the target branch changes. GitLab makes the distinction explicit: a merge request pipeline runs on source-branch contents and ignores the target branch, while a merged results pipeline tests a temporary merge of source and target. The latter is a configured option, not an automatic property of every merge request pipeline. GitHub Actions can run workflows for pull request events, but the workflow trigger alone does not establish which commit or merge result a check evaluates. Inspect the event and checked-out ref before treating a green result as proof about the merge candidate.

Two branches that each pass their own tests can still conflict when combined. A target-branch change can also invalidate an assumption in the source branch. Choose a merge-result or merged-results check when the platform and project configuration support it, and confirm the status belongs to the current candidate. Keep a source-branch run as fast feedback, but do not describe it as a tested merge result.

## Jobs, runners and where the pipeline is defined

A pipeline definition is a file in the repository. On GitHub Actions the file lives in the workflows folder and declares triggers, jobs and steps. Each job is a set of steps that runs on the same runner, and the runner can be a GitHub hosted virtual machine on Linux, Windows or macOS, or a self-hosted machine inside a private network. On GitLab the single file at the repository root declares stages, jobs and the scripts each job runs, along with variables and dependencies between jobs, and a runner picks up and executes those jobs.

```yaml
name: build
on:
  push:
    branches: [main]
  pull_request:
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: make test
  build:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: make build
```

```yaml
stages: [test, build]
test:
  stage: test
  script:
    - make test
build:
  stage: build
  script:
    - make build
  artifacts:
    paths:
      - dist/
```

The two snippets describe the same idea in different syntax. A trigger starts the pipeline, and stages or job dependencies control ordering. A dependency such as `needs: test` makes `build` wait for `test`; it does not make both jobs use the same runner or filesystem. GitHub-hosted jobs normally run on separate runner instances. To pass a file between jobs, upload it as an artifact in the producing job and download it in the consuming job. The GitLab equivalent is to declare `artifacts:paths` in the producer and a dependency or `needs` relationship that makes the artifact available to the consumer. Declare the path and producer explicitly. A job that merely runs later cannot assume the prior job's workspace still exists.

Hosted runners are the default because they need no maintenance. Self-hosted runners matter when a job needs a private network path, a licensed tool, or more memory than the hosted size offers. The trade is operational: a self-hosted runner is a machine the team must patch, scale and secure, and a compromised runner can reach whatever the network allows.

## Stages that gate a deployment

Most pipelines follow the same order, with names that vary by tool. A lint or format stage catches style failures cheaply. A unit test stage runs fast tests on individual components. An integration stage starts dependencies and tests the pieces together. A security stage scans dependencies, checks for committed secrets, and builds the image so it can be scanned. A package stage produces the installable format. A publish stage pushes the artifact to a repository. A deploy stage hands the artifact to an environment, often after a manual approval.

Each stage should fail the pipeline rather than warn, unless the team has written down why a finding is acceptable. A security scan that reports and continues trains everyone to ignore it. A test stage that retries until green hides a flaky test that will fail during a release.

## Artifacts are outputs; packages are installable formats

An artifact is any file a job keeps after it finishes: a compiled binary, a container image, a virtual machine image, a test report, or an archive. Later stages download it instead of rebuilding it, which is how a pipeline guarantees that the thing tested is the thing deployed. A package is a more specific kind of output: a bundle in a defined format that a package manager can install on a target system.

| Output | What it contains | How it is consumed | Produced by |
|---|---|---|---|
| Container image | Application files plus runtime layers | Container runtime or orchestrator | Build stage after tests |
| VM image | Bootable disk with operating system and application | Hypervisor or cloud compute | Image build stage |
| RPM package | Files and metadata for rpm based systems | Package manager on the target host | Package stage |
| Debian package | Files and control metadata for dpkg based systems | Package manager on the target host | Package stage |
| tar or ZIP archive | Directory tree, often source or binaries | Unpacked by a script or installer | Archive step |
| Flat file | One configuration or data file | Copied into place by a deployment job | Export step |

Package managers bring their own rules, and a pipeline that publishes packages inherits them. On Debian systems a default installation pulls in packages of priority standard or higher, and administrators can mark one of several packages that provide the same virtual package as the preferred choice. On the RPM side, the project's news page notes that the rpm major version has always meant the package format it produces, so the rpm version that built an artifact is worth recording beside it. A team that builds packages should test installation on a clean host of each target distribution, not only on the build runner.

Artifacts also cost storage. Skylark's pipeline runs about 24 builds a day and each build keeps a 420 MB container image and a 90 MB archive, so one day of artifacts is 24 times 510 MB:

```text
daily_artifact_mb = builds_per_day x (image_mb + archive_mb)
                  = 24 x (420 + 90)
                  = 24 x 510
                  = 12,240 MB  (about 12.2 GB per day)

retention_30_days = 12,240 x 30
                  = 367,200 MB  (about 367 GB)
```

That arithmetic is why retention settings belong in the pipeline design. Keep artifacts long enough to redeploy any release the business still supports, expire the rest, and keep test reports short-lived. Report artifacts such as JUnit results are often stored for the test view and are not part of the archive downloaded by job name and branch, which is worth knowing when someone asks why the XML file is missing from a downloaded bundle.

## Public and private repositories for pipeline outputs

The registry or repository that holds artifacts and packages has a visibility setting, and it decides who can pull. A public repository lets anyone read and download images or packages, which suits open source projects and base images. A private repository requires credentials, which suits internal builds and anything that embeds customer data or proprietary code.

Visibility is not the only control. Give a workflow token only the permissions its jobs need, and keep credential values in protected secrets or an external secret store rather than the workflow file. GitHub Actions supports explicit token permissions. GitLab warns that changes to `.gitlab-ci.yml` can expose variables and documents external secret providers. Credential lifetime and scope depend on the provider and configuration, so verify them instead of assuming they are short-lived or narrowly scoped. Immutable tags tied to a commit identifier let a deployment refer to a specific build without ambiguity, while a moving tag such as latest can point to a different image between the test and the deploy. A public repository also makes every published layer visible, so a secret accidentally baked into an image is a public disclosure, not an internal mistake.

```oca-lab
{
  "id": "cplus-l-5.2-pipeline-check",
  "type": "branch",
  "title": "Trace the pipeline evidence",
  "prompt": "Follow the visible pipeline results and identify what each one does and does not prove.",
  "trademark": "Illustrative GitHub Actions and GitLab CI/CD exercise based on public product documentation. OpenCert Academy is independent of these vendors.",
  "start": "source",
  "nodes": {
    "source": {
      "prompt": "A source-branch pipeline is green. The target branch changed after that run. What evidence should you check before approving the merge?",
      "choices": [
        {
          "label": "Treat the source-branch result as proof because both branches passed separately, without checking their combined revision.",
          "verdict": "avoid",
          "outcome": "The combined candidate has not been tested by those two separate runs.",
          "explain": "Passing commits independently does not prove their combination passes."
        },
        {
          "label": "Check whether a current merge-result pipeline tested the source together with the changed target.",
          "verdict": "best",
          "outcome": "You are checking evidence for the current merge candidate.",
          "explain": "A source-branch result alone does not include later target-branch changes.",
          "next": "result"
        },
        {
          "label": "Approve because the pull request is open and the pipeline started, before its final status is known.",
          "verdict": "avoid",
          "outcome": "A started run is not a successful check of the current candidate.",
          "explain": "Verify both the final status and which revision the run evaluated."
        }
      ]
    },
    "result": {
      "prompt": "The project uses GitLab. Its green merge request pipeline ran on source-branch contents only. What does that establish?",
      "choices": [
        {
          "label": "It establishes that production deployment succeeded because the checks were green, even though no deployment job ran.",
          "verdict": "avoid",
          "outcome": "A passing test pipeline is not evidence that deployment ran or succeeded.",
          "explain": "Build, test, publish, and deploy are distinct pipeline activities."
        },
        {
          "label": "It establishes that the target branch was included because the pipeline belongs to a merge request, regardless of pipeline type.",
          "verdict": "avoid",
          "outcome": "The pipeline type, not the merge request label, defines the tested content.",
          "explain": "Source-branch merge request pipelines ignore target-branch content."
        },
        {
          "label": "It establishes that this source-branch revision passed its configured jobs, not that the source plus target merge result passed.",
          "verdict": "best",
          "outcome": "The conclusion is limited to the revision the pipeline actually ran.",
          "explain": "A merged results pipeline is a separate configured path for testing a temporary merge result.",
          "next": "handoff"
        }
      ]
    },
    "handoff": {
      "prompt": "The test job creates `dist/app.tar`. A later build job has `needs: test` and runs on another runner. How should the file be made available?",
      "choices": [
        {
          "label": "Upload `dist/app.tar` from test as an artifact, then configure the later job to download it.",
          "verdict": "best",
          "outcome": "The required file transfer is explicit and can be checked in the pipeline definition.",
          "explain": "Job ordering does not transfer a runner's local workspace."
        },
        {
          "label": "Keep `needs: test` and assume the later runner can read the earlier runner's filesystem because the test job completed first.",
          "verdict": "avoid",
          "outcome": "The dependency orders jobs but does not share the runner workspace.",
          "explain": "Declare an artifact path and its producing job."
        },
        {
          "label": "Rebuild a file with the same name in the later job and call it tested without verifying that its contents match.",
          "verdict": "avoid",
          "outcome": "The second output may differ from the file tested earlier.",
          "explain": "Transfer the tested output when the deployment must use that exact artifact."
        }
      ]
    }
  }
}
```

:::exam-lens Pipeline parts and their names

Objective 5.2 separates the workflow definition from the thing that runs it, and artifacts from packages. A workflow file declares triggers, jobs and steps; a runner executes jobs. An artifact is any output a job keeps, including a container image, a VM image, or a test report. A package is an installable bundle in a defined format such as RPM, Debian, ZIP or tar. The common wrong turn is calling every output a package, or answering that a pipeline needs a self-hosted runner to exist. Hosted runners are the default on GitHub Actions; self-hosted runners are an option for private networks or special hardware. Another wrong turn is storing credentials in the workflow file instead of a secret store.

:::
