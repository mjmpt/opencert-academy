---
id: pcd-l-2.1b
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-2.1]
lang: en
title: "Select a managed development workspace for the team"
summary: "Use Cloud Shell or Cloud Workstations based on access, persistence, network, and environment consistency needs."
origin: ai-draft
sources:
  - url: https://cloud.google.com/shell/docs/overview
    title: "Cloud Shell overview"
    checked: 2026-12-19
    expect: ["interactive shell environment", "Google Cloud CLI"]
  - url: https://cloud.google.com/workstations/docs/overview
    title: "Cloud Workstations overview"
    checked: 2026-12-19
    expect: ["Cloud Workstations", "development environments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A consulting company has developers who need to inspect Cloud Run logs and make small configuration changes from customer environments. A separate team builds a large application that requires a consistent IDE, pinned language tools, and access to private dependencies. The manager considers giving everyone a persistent virtual machine, but wants to use a managed development environment where it reduces maintenance and risk.
:::

## What you need to know

### Cloud Shell suits short cloud administration and development tasks

Cloud Shell provides a browser-accessible shell environment with tools for working with Google Cloud. It is useful for running `gcloud`, inspecting resources, editing small files, and following tutorials without installing a full toolchain on a local machine. It can retain user files in a persistent home directory, but it is not a general production runtime.

Cloud Shell is tied to a Google account and project context. Confirm the active account and project before making changes. The environment is convenient for short tasks, but a team should not rely on an individual user's shell history as its release process. Use source control and reviewed automation for repeatable infrastructure changes.

Cloud Shell is not the same as Cloud Workstations. It offers an interactive environment intended for cloud access and developer tasks, while Workstations provides configurable managed development environments that can be standardized for a team. Select based on whether the need is a quick shell or a governed, persistent development workspace.

### Cloud Workstations can standardize team environments

Cloud Workstations provides managed development environments that can be configured through workstation clusters, configurations, and individual workstations. Teams can standardize base images, machine types, network access, and startup behavior. This can reduce workstation setup drift and support access to private resources without placing developer laptops on a trusted network.

Administrators should balance standardization with developer needs. A very small machine may slow builds; a large machine left running can increase cost. Define idle or startup behavior according to workflow. Workstation identity and access policy should be reviewed separately from the service account that the code uses to call Google Cloud APIs.

Persistent workspaces can retain state, which is convenient but can hide undeclared dependencies. A build that works only because a developer installed a package manually is not reproducible. Keep dependency manifests, container definitions, editor settings, and build scripts in version control. Rebuild or recreate a workstation periodically to verify that the project can bootstrap from source.

### Separate developer identity from application identity

Developers authenticate to the workspace with their user identity. The application being developed should use a distinct runtime service account in deployed environments. Local development may use Application Default Credentials from an authorized developer identity or a test service account, but production secrets and broad roles should not be exposed merely to simplify local testing.

A shared development workspace may contain source code, tokens, and build artifacts. Apply access controls, disk policies, network boundaries, and cleanup practices. Avoid storing production credentials in shell dotfiles. If a team uses remote repositories, verify that access tokens are scoped and removed when no longer needed.

| Need | Cloud Shell | Cloud Workstations |
|---|---|---|
| Quick `gcloud` inspection | Strong fit | More setup than needed for a one-off task |
| Consistent IDE and toolchain | Limited compared with a team configuration | Strong fit with managed workspace configuration |
| Private network access for development | Depends on available Cloud Shell features and access path | Can be designed through workstation network settings |
| Persistent project environment | Suitable for lightweight individual files | Suitable for managed, repeatable team workspaces |
| Repeatable deployment | Use reviewed source-controlled automation | Same, with workstation as the authoring environment |

## How it works in practice

The consulting team uses Cloud Shell for occasional log queries and resource inspection. Developers confirm the active account and project before they run a command. They do not manually edit production resources from an unreviewed shell session. Changes are made in source control and applied through the deployment pipeline.

The application team defines a Cloud Workstations configuration with a supported base image, expected CPU and memory, required network access, and editor tools. The repository contains bootstrap steps for language dependencies and local test commands. New workstations start from that configuration, and the team periodically verifies a clean bootstrap.

```sh
gcloud config list account
gcloud config list project
gcloud run services describe orders-api \
  --region=us-central1 \
  --format='value(status.url)'
```

These commands illustrate an inspection workflow. The developer checks account and project before querying the service URL. A project change should be explicit and follow the team's access policy. Production deployment remains a reviewed build or release task, not a side effect of shell convenience.

The workstation code uses a local test identity or synthetic project for development. CI runs tests from a clean environment and uses a separate build identity. The deployed service receives its own service account. This avoids turning a convenient IDE workspace into an implicit production credential store.

For a distributed team, a managed workstation can also reduce the number of copies of source code and credentials on unmanaged devices. It does not remove the need for endpoint security or repository access review. Decide which files persist, who can resume a workstation, and how access is revoked when a contractor leaves. These controls should be part of the workstation lifecycle rather than an informal developer checklist.

The manager can use separate configurations for a lightweight shell-oriented task and a resource-intensive application. Avoid a one-size-fits-all machine type if build workloads vary widely. Record expected startup time and monthly use, then review cost and developer feedback. A standardized development environment is useful only when it remains responsive enough for the tasks the team performs.


```oca-lab
{
  "id": "gpcd-21b-workspace-fit",
  "type": "branch",
  "title": "Match workspace to operating needs",
  "prompt": "Use the team requirements to choose a managed development environment.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "A developer needs a short gcloud query and no project files. A separate service team needs a pinned toolchain, persistent project workspace, and controlled network access.",
      "choices": [
        {
          "label": "Give every developer one persistent workstation with broad project permissions.",
          "verdict": "avoid",
          "outcome": "Short administrative checks now require overprivileged workstations.",
          "explain": "This adds unnecessary persistence and broad access to the short task, while permissions should follow job needs. Match each environment and identity to its use."
        },
        {
          "label": "Use Cloud Shell for the short query and evaluate Cloud Workstations for the recurring, controlled team environment.",
          "next": "decision",
          "verdict": "best",
          "outcome": "Each developer gets an environment suited to the task.",
          "explain": "The needs differ in duration, persistence, and environment control. Separate workspace choices can meet them without adding lifecycle management to a one-time task."
        }
      ]
    },
    "decision": {
      "prompt": "A workstation image update is planned. Several developers have uncommitted changes in persistent home directories.",
      "choices": [
        {
          "label": "Delete all workstation disks immediately because source control should contain every file.",
          "verdict": "avoid",
          "outcome": "Uncommitted changes may be lost.",
          "explain": "That assumption can destroy uncommitted work and local configuration. Confirm backup and recovery before deleting persistent state."
        },
        {
          "label": "Inventory and preserve required work, communicate the lifecycle change, then roll out the image update with a recovery path.",
          "verdict": "best",
          "outcome": "Local work can be recovered before retirement.",
          "explain": "Persistence creates an operational responsibility. Verify where source is stored and how the update affects developer state."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with Google."
}
```

:::warning Common pitfalls
- **Confusing Cloud Shell with a persistent build server.** Keep releases in repeatable CI.
- **Running commands against the wrong project.** Confirm the active account and project before changes.
- **Allowing manual workstation setup to become a dependency.** Put project setup in source control.
- **Leaving expensive workstations running without a policy.** Set lifecycle behavior and monitor use.
- **Using developer permissions as the production runtime identity.** Separate human and workload principals.
- **Keeping production tokens in shell startup files.** Use approved identity mechanisms and remove stale credentials.
:::

:::exam-lens Exam focus
- Select Cloud Shell for interactive cloud tasks and Workstations for standardized development environments.
- Identify the benefits and operational costs of persistent managed workspaces.
- Separate developer, build, and application runtime identities.
- Keep environment setup reproducible from source control.
- Confirm project context before running administrative commands.
:::

### Evidence review

Choose a workspace by matching the task to persistence and control needs. Cloud Shell is convenient for short command-line administration and provides a managed environment with Google Cloud CLI access. A team that needs repeatable project dependencies, a configured editor, and controlled workstation lifecycle may need Cloud Workstations. A browser-based environment does not automatically make data handling appropriate. Review identity, network access, storage persistence, idle behavior, and organization policy. Decide where source files live and how they are backed up. A developer who loses a temporary home directory should not lose the only copy of a change. Conversely, persistent workspace storage can retain sensitive material longer than intended. Standardize tool versions where build reproducibility matters, and keep production deployment permissions separate from routine editing access. Test the actual onboarding path with a least-privileged developer identity.

:::predict A developer needs a one-time gcloud query and has no project-specific IDE dependencies. A second team must use a pinned toolchain and private network access every day. Should both teams be moved to the same persistent workstation image?
No. Cloud Shell fits the short administrative query, while Cloud Workstations is a stronger match for the controlled, recurring environment. Confirm each team’s access and persistence requirements rather than standardizing on a tool that adds unnecessary lifecycle overhead.
:::

## Summary

- Cloud Shell offers a quick browser-based environment for cloud tasks.
- Cloud Workstations can provide managed, repeatable team development environments.
- Persistent state can hide undeclared dependencies, so bootstrap from source.
- Developer credentials should not become production runtime credentials.
- Use CI and reviewed deployment processes for repeatable releases.
