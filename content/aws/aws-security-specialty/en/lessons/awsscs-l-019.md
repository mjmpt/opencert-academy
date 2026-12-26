---
id: awsscs-l-019
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.2
lang: en
title: Build hardened compute images and assign workload roles
summary: Establish a repeatable image baseline and separate machine, task, and execution
  permissions.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: 'Content Domain 3: Infrastructure Security'
  checked: '2026-12-13'
  expect:
  - Design, implement, and troubleshoot security controls for compute workloads
  - Design and implement hardened Amazon EC2 AMIs and container images
- url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-security.html
  title: Security in Amazon EC2
  checked: '2026-12-13'
  expect:
  - Managing the guest operating system and software deployed to the guest operating
    system
  - Configuring the IAM roles that are attached to the instance
- url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task-iam-roles.html
  title: IAM roles for tasks
  checked: '2026-12-13'
  expect:
  - task role
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional payments company has three teams launching EC2 instances from manually maintained images. One image contains an old diagnostic agent and a shared SSH key. The security team needs a controlled baseline and a clear permission boundary for applications.
:::

## What you need to know

### Treat an image as a controlled release

A machine image is a starting point, not proof that a running workload remains secure. An EC2 Amazon Machine Image (AMI) packages the operating system and installed software used to launch instances. A container image packages an application filesystem and its dependencies. Both need an owner, a version, a review record, and a process for rebuilding when a dependency or base image changes.

A hardened baseline removes unnecessary packages and services, applies approved configuration, and avoids baked-in credentials. It should include the agents needed for management and monitoring, but each agent should have a defined purpose. Removing a package without understanding its dependency can break patching or telemetry. Keep the image construction process reproducible so a reviewer can trace what entered a release.

EC2 Image Builder automates creation, distribution, and maintenance of images. Systems Manager can manage instances after launch. These solve related but different problems. Image Builder creates a known starting artifact. Fleet management observes and changes deployed nodes. A good process uses both: build and test an image, deploy it gradually, then track the live fleet for drift and patch status.

Container image controls also need a pipeline. Pin base images to reviewed versions, minimize included tools, and scan the resulting artifact. A tag such as `latest` is mutable, so it is a poor audit identifier. Record the immutable image digest associated with deployment. A small image is not automatically safe, but it usually reduces unnecessary packages and the amount that must be reviewed.

### Separate identity by purpose

An EC2 instance profile delivers temporary role credentials to software on an instance. A workload should obtain credentials from its assigned role rather than from an access key placed in an image, environment file, or user data. The role policy should grant only the actions and resources the application needs. A fleet of unrelated applications should not share a broad role merely because it is convenient to attach.

Container services distinguish the task role from the task execution role. The task role grants permissions to code running in the container. The execution role grants permissions used by the container service or agent to start the task, such as pulling an image and sending configured logs. If application code can use an execution role with extra permissions, the service boundary has been blurred. Keep the roles separate and inspect both trust policies and permission policies.

Lambda functions similarly have an execution role. The function receives permissions from that role while it runs. The deployment identity and the function identity are separate principals. Granting a developer broad permissions does not replace a correctly scoped runtime role, and narrowing the developer role does not automatically narrow the function.

### Evaluate the boundary, not just the policy name

A role is useful only when its trust relationship permits the intended service or principal to assume it. Its permission policy then constrains what the assumed identity can do. Review both. For EC2, check which instance profile is attached and whether user processes can reach instance metadata. For containers, check which role is associated with each task definition and what the task's code can call.

When a workload spans accounts, use an explicit cross-account trust design and a resource policy where the service requires one. Avoid copying long-lived keys into the workload to bypass role assumption. Credentials rotate automatically when provided through supported role mechanisms, while a static key persists until someone replaces or revokes it.

## How it works in practice

The payments team creates a reviewed EC2 image pipeline. It launches a temporary build instance from an approved base, applies a defined patch set, installs only the monitoring and application prerequisites, runs validation, and publishes a versioned AMI to designated accounts. Production instances launch from the approved version and use a role limited to reading a specific configuration path and writing to one application queue.

A review can ask four concrete questions: Which source image was used? Which packages changed? Which tests passed? Which account and Region received the image? Store build output and approval evidence with the release record. If the build fails validation, do not mark the image as production eligible.

For ECS, define separate roles in the task definition. The execution role allows the service agent to retrieve the image and publish logs. The task role grants the application only its business permissions. For example, an invoice worker might read one encrypted object prefix and write status records, while it has no permission to change IAM or administer its cluster.

A deployment check should compare the task definition's role ARNs with the approved role list. It should also verify that the image reference is an approved digest, not a mutable tag. After deployment, inspect the actual task configuration and application behavior. A correct template can be overridden by a later manual change or a different deployment path.

### Compare image and role controls

| Control | Main purpose | Review evidence |
| --- | --- | --- |
| EC2 Image Builder pipeline | Produces a consistent AMI | Source, components, tests, version, distribution targets |
| Systems Manager fleet controls | Manages launched nodes | Inventory, associations, patch and compliance status |
| ECS task role | Authorizes application code | Trust relationship and narrowly scoped permissions |
| ECS execution role | Enables service startup integrations | Image pull and configured logging permissions |
| Lambda execution role | Authorizes function code | Function-to-role mapping and resource scope |

### Validate a least-privilege change

When an application reports access denied, do not solve the incident by attaching an administrator policy. Identify the API action, resource, and calling identity from logs. Confirm which role the process actually assumed. Then adjust the narrow policy statement and test the application path. If access is still denied, inspect the trust policy, permission boundary, organization policy, and resource policy before widening the action set.

:::predict A manually maintained AMI contains a shared SSH key, and an invoice worker is assigned a role used by unrelated applications. What should the next release change?
Build a reviewed image without the shared key, remove and rotate the exposed credential, and publish a versioned AMI only after its build checks pass. Assign the invoice worker a dedicated instance role scoped to its required configuration and queue actions. Verify the role trust and permissions, then inspect a launched instance to confirm the intended profile is attached. For containerized work, keep application permissions in the task role and service startup permissions in the execution role. Record the image version and role mapping with the deployment.
:::

```oca-lab
{
  "id": "awsscs-019-image-role-branch",
  "type": "branch",
  "title": "Repair image and workload identity",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A shared SSH key is baked into an AMI, and an invoice worker shares a broad role. What belongs in the remediation plan?",
      "choices": [
        {
          "label": "Keep the AMI and add an administrator policy to the worker.",
          "verdict": "avoid",
          "outcome": "The credential remains in every image copy and runtime access grows.",
          "explain": "A broad permission does not fix image provenance or exposed credentials."
        },
        {
          "label": "Remove and rotate the key, rebuild the image, and scope a dedicated worker role.",
          "verdict": "best",
          "outcome": "New launches avoid inherited credentials and unrelated permissions.",
          "explain": "Image contents and runtime identity are separate controls and both need correction.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The rebuilt image passed checks. What should verify the deployment boundary?",
      "choices": [
        {
          "label": "Launch a test instance and confirm its approved image version and attached role.",
          "verdict": "best",
          "outcome": "The deployed artifact and runtime identity match the reviewed release.",
          "explain": "Inspecting the actual launch catches drift from the template."
        },
        {
          "label": "Rely on the image scan as proof that the role is correct.",
          "verdict": "avoid",
          "outcome": "Artifact scanning does not validate attached runtime permissions.",
          "explain": "Verify image provenance and role assignment independently."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Baking a developer key into an image creates a credential that every copy inherits. Remove it, rotate it, and use an attached role.
- Treating an image scan as a complete security review misses unsafe configuration and excessive runtime permissions. Review the build and the identity separately.
- Giving container code the execution role can expose startup permissions to the application. Use the task role for code and the execution role for service operations.
- Reusing one role across unrelated workloads makes incident containment harder. Separate roles by application and purpose.
- Assuming a compliant image guarantees compliant instances ignores post-launch changes. Monitor the live fleet and rebuild from a clean baseline.
:::

:::exam-lens Exam focus
- Select hardened AMI or container-image processes that can be repeated and validated.
- Distinguish an EC2 instance profile from the IAM role permissions it conveys.
- Distinguish ECS task permissions from execution permissions.
- Trace the principal used by application code before changing a policy.
- Combine image provenance with runtime fleet visibility.
:::

## Summary

- Images provide a reviewed starting point, while fleet controls manage deployed systems.
- Build images reproducibly and keep credentials out of artifacts.
- Assign temporary role credentials to workloads instead of static keys.
- Separate application permissions from service startup permissions.
- Verify both role trust and permissions, then observe the running workload.
