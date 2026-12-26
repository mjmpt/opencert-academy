---
id: pmle-l-2.2
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-2.2]
lang: en
title: "Notebook environments for prototyping: Workbench and Colab Enterprise"
summary: "Managed notebooks keep prototyping inside project controls. Workbench suits project instances and custom environments. Colab Enterprise suits collaborative managed sessions. Environment and identity checks belong in starter cells. Promotion means a rerunnable script, not a session."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/notebooks/workbench/introduction
    title: "Introduction to Agent Platform Workbench (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to Agent Platform Workbench"]
  - url: https://docs.cloud.google.com/colab/docs/introduction
    title: "Introduction to Colab Enterprise (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to Colab Enterprise"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/experiments/intro-vertex-ai-experiments
    title: "Introduction to Gemini platform Experiments (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to Gemini platform Experiments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Two data scientists prototype in different places. One uses a shared notebook instance with company data mounted, the other uses a hosted notebook from a personal account and pastes results into chat. The engineering lead needs one standard: managed notebooks inside the project boundary, reproducible environments, and a clean path from exploratory cells to a training job the team can rerun. She must also explain when a lightweight hosted notebook is the right tool and when the managed environment is required.
:::

## What you need to know

### Managed notebooks inside the project

Agent Platform Workbench provides managed notebook environments, including user managed instances with JupyterLab access, where data access follows project identity and access control. The instance runs inside your project and network choices, with machine types and optional accelerators for heavier cells. That boundary matters when notebooks read production tables or write model artefacts: the same IAM controls that guard the data guard the notebook path. Colab Enterprise offers a managed notebook service with collaborative features and enterprise controls such as VPC Service Controls and customer managed encryption keys according to its documentation.

Choose by control needs and collaboration shape. Workbench instances suit longer running project work, custom environments and direct attachment to project resources. Colab Enterprise suits collaborative prototyping sessions where several people edit and run notebooks under enterprise controls without provisioning a personal virtual machine. Personal notebook services outside the project boundary break audit and access expectations for production data, however convenient they feel for a quick chart. The exam stem usually signals the answer with data sensitivity, sharing needs or environment control requirements.

### Environments, data access and cost hygiene

Notebook environments drift: packages installed by hand one afternoon vanish on the next instance, and results stop reproducing. Manage the environment as code where possible, record package versions with the notebook, and prefer platform images with the libraries your team needs. Data access should go through the same table and bucket permissions as production jobs, granted to the identity the notebook runs as. Shut down idle instances and use scheduled or auto stop behaviour where your organisation supports it, because a forgotten accelerator instance bills by the hour while producing no insight.

Secrets and credentials deserve the same discipline in notebooks as in pipelines. Do not paste keys into cells that get shared or committed. Use the identity attached to the environment, short lived access patterns your organisation approves, and project secret management for application secrets. Notebook files themselves should be saved to version control or a managed location with a clear owner. A prototype that only exists on one instance is a bus factor risk, and the team lead is right to treat its loss as a project failure rather than an inconvenience.

### From prototype to production job

A notebook is a laboratory, not a deployment mechanism. The promotion path extracts the definitive steps: data query, feature logic, training call and evaluation, into a script or pipeline component that reruns without interactive state. Cells that depended on execution order, hidden variables or manual file edits are the usual blockers, and cleaning them up is the real promotion work. Keep the notebook as documentation of exploration, and make the script the source of truth for training. That separation also makes experiment tracking straightforward, because the script run can log parameters and metrics the same way every time.

Collaboration patterns follow from that split. Exploratory notebooks can be personal and messy within project controls. Promotion notebooks should be reviewed like code, with data reads through approved paths and outputs written to locations the pipeline owns. When the team adopts experiment tracking, the notebook stage logs baseline runs so the production comparisons have a reference point. The exam expects recognition of this lifecycle: prototype in notebooks, then harden into a job or pipeline with logged, repeatable runs.

## How it works in practice

The lead standardises a starter notebook that checks its own environment and data access before any analysis. The first cells fail loudly if the environment is wrong, which saves hours of silent confusion later.

```python
import sys
import google.cloud.bigquery as bigquery

print(sys.version)
client = bigquery.Client()

# Fail early if the notebook identity cannot read the dataset.
table = client.get_table("lending_ml.applications")
print(table.full_table_id, table.num_rows)
```

Run the starter cells on every new instance before analysis begins. The version print exposes environment drift immediately, and the table read proves the notebook identity holds the permissions the analysis needs. If either check fails, fix the instance or grant before writing cells that depend on them. Save the notebook with its outputs for documentation, then extract the final query and training steps into a script for the pipeline. The script, not the notebook session, becomes the rerunnable artefact and the thing experiment tracking logs.

Environment discipline deserves a concrete example because it decides whether results survive staff rotation. A starter notebook that prints the Python version, key package versions and a test table read takes two minutes to run and prevents the most common notebook failure: a new team member reproducing different numbers from the same cells and assuming the model changed. When the lead later promotes a prototype, the first review question is whether the promotion script runs in a fresh environment built from the recorded versions. If it does, the notebook result was real. If it does not, the environment was part of the result and must be pinned before any quality claim is repeated. Data access checks belong in the same starter cells for a related reason. A notebook identity that cannot read the production table fails immediately in the starter check, while a notebook that silently reads a stale extract produces confident analysis on the wrong data. Managed instances make both checks natural: the identity is the project workload identity with known grants, and the environment is an image the team versions. Personal notebooks outside that frame can imitate the checks voluntarily, but nothing enforces them. The promotion path therefore rewards teams that start inside managed environments, because their prototypes arrive at review already carrying the evidence production needs.

### Comparison

| Need | Workbench instance | Colab Enterprise |
| --- | --- | --- |
| Project bound long running environment | Strong fit with managed instances | Managed service with enterprise controls |
| Collaborative hosted prototyping | Possible through shared instances | Built for collaborative notebook work |
| Custom environment control | Custom images and packages | Runtime templates per documentation |
| Direct attachment to project resources | Instances run inside the project | Enterprise access controls apply |
| Quick personal exploration on public data | More machinery than needed | Lightweight hosted session fits |

Pick the environment from control and collaboration requirements, then enforce the same data access rules inside it. The notebook choice enables prototyping quality, but the promotion path into scripts and tracked runs is what makes the result production worthy.

:::warning Common pitfalls
- Prototyping on production data from personal accounts outside project controls.
- Letting notebook environments drift until results cannot be reproduced.
- Hard coding credentials into cells that are shared or saved.
- Leaving accelerator instances running idle while billing accumulates.
- Promoting a notebook session with hidden state instead of a rerunnable script.
:::

:::exam-lens Exam focus
- Match Workbench and Colab Enterprise to control needs.
- Run notebooks under project identity and access control.
- Manage environments and record package versions.
- Extract a script or pipeline for production training.
- Log baseline runs so promotion comparisons exist.
:::

## Summary

- Managed notebooks keep prototyping inside project controls.
- Workbench suits project instances and custom environments.
- Colab Enterprise suits collaborative managed sessions.
- Environment and identity checks belong in starter cells.
- Promotion means a rerunnable script, not a session.

### Case evidence and decision

A prototype notebook produces a useful baseline, but a teammate cannot reproduce it a week later. The notebook records package names without versions, reads a manually uploaded CSV, and depends on a variable created in a cell that was run out of order. One explanation is that the source data changed. Another is hidden session state and environment drift. Re-run the notebook from a fresh managed session, capture package versions, identify the exact source table or object generation, and execute cells from top to bottom. If the result still differs, compare the input snapshot and query parameters; if the fresh run fails before reading data, repair environment and state dependencies. The promotion artifact should be a reviewed script or pipeline with explicit inputs, outputs, and logged parameters. Experiments provide a record of runs, but they do not make an irreproducible notebook reproducible by themselves. Keep notebooks under project identity when they access controlled data, and shut down idle resources after the work is complete.

:::predict A notebook result changes after a teammate opens it because a variable was set in an earlier interactive session and package versions were not recorded. What should be done before trusting the baseline?
Restart a managed session, execute top to bottom with recorded versions and a pinned input snapshot, then extract the reproducible steps into a script or pipeline.
:::
