---
id: awsdop-l-011
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-2-1
lang: en
title: Build reusable infrastructure and manage its lifecycle
summary: Compose versioned infrastructure components, review stack changes, and select AWS configuration services
  for the lifecycle task.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain2.html
  title: DOP-C02 Domain 2 task statements
  checked: '2026-12-13'
  expect:
  - Define cloud infrastructure and reusable components
  - Composing and deploying IaC templates
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/modules.html
  title: CloudFormation modules
  checked: '2026-12-13'
  expect:
  - CloudFormation modules
  - reusable resource configurations
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
  title: CloudFormation change sets
  checked: '2026-12-13'
  expect:
  - change sets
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
A regional payments company has six AWS accounts, and each team has built its own VPC, logging, and deployment roles. A security review finds inconsistent flow log retention and public subnet defaults. The platform team needs reusable infrastructure that teams can consume, while changes remain reviewable and recoverable through the resource lifecycle.
:::

## What you need to know

### Reuse has several meanings

Infrastructure as code (IaC) describes desired infrastructure in versioned files, so an operator can review and reproduce changes. AWS tools include CloudFormation templates, AWS CDK applications that synthesize CloudFormation, and AWS SAM for serverless applications. Select a tool based on the team’s authoring needs and deployment model, then keep the deployed artifact and its parameters traceable to a source revision.

A reusable component should expose deliberate inputs and outputs. A CloudFormation nested stack composes a parent stack with a separately maintained template. A CloudFormation module packages a resource pattern behind a typed interface for use in templates. A CDK construct is a code-level abstraction that can synthesize one or more resources. These mechanisms work at different authoring layers. They do not remove the need to inspect the resulting resources, permissions, and lifecycle behavior.

Reuse should standardize safe defaults without hiding decisions that vary by environment. For example, a network component can require CIDR ranges and approved subnet counts as parameters, while consistently enabling required logging. Avoid overly broad parameters that let callers disable essential controls. Give parameters useful constraints and descriptions, and use outputs for values consumers genuinely need. A component with dozens of switches becomes a second programming language and is harder to validate than a few focused components.

### Lifecycle and change control

A stack is a managed unit with a template and parameters. Its lifecycle includes initial creation, updates, drift review, and eventual deletion or retention. Before an update, create and review a change set to understand proposed additions, modifications, and removals. A change set is a preview, not proof that the update will succeed. It does not validate every runtime condition, and a resource provider may still reject an operation.

Some property changes require replacement. Replacement can interrupt service or create temporary duplicate resources. Retention and deletion policies can protect selected data-bearing resources, but they must align with the intended decommission process. Treat logical IDs as stable identifiers within a template. Renaming one can appear as removing one resource and creating another, even if the new definition resembles the old one.

Configuration management complements provisioning. Systems Manager State Manager can maintain managed node configuration, AWS Config can evaluate resource configuration against rules, and AppConfig can manage application configuration and gradual deployments. Choose based on what changes: infrastructure resources, operating-system state, compliance evaluation, or application settings. A CloudFormation template alone is not a continuous compliance monitor for every manual or external change.

### Reusable governance

A component can encode security standards such as encryption settings, private networking, least-privilege roles, and required tags. Publish versions through a controlled repository or catalog. Consumers should know which version they use, and the platform team should test upgrades in a representative environment before broad adoption. AWS Service Catalog can provide governed products to internal consumers; a template repository by itself does not enforce who may launch a product.

| Mechanism | Reuse layer | Typical fit | Review concern |
|---|---|---|---|
| Nested stack | CloudFormation template composition | Split a large stack into maintained parts | Parent and child update dependencies |
| CloudFormation module | Typed template abstraction | Share a resource pattern across templates | Version and input contract |
| CDK construct | Programming model | Build abstractions in a supported language | Synthesized template and dependency behavior |
| Service Catalog product | Governed consumer offering | Let teams provision approved configurations | Portfolio access and product version |

## How it works in practice

The platform team starts by identifying the repeated baseline and separating fixed controls from environment-specific inputs. It builds a reusable logging component, tests it in a development account, then promotes an immutable template version. The template below shows a small part of a CloudFormation contract. It requires a bucket name prefix and turns on encryption; production policy may add organization-specific controls.

```yaml
Parameters:
  LogBucketName:
    Type: String
    AllowedPattern: '^[a-z0-9][a-z0-9-]{2,40}$'
Resources:
  AuditBucket:
    Type: AWS::S3::Bucket
    Properties:
      BucketName: !Ref LogBucketName
      BucketEncryption:
        ServerSideEncryptionConfiguration:
          - ServerSideEncryptionByDefault:
              SSEAlgorithm: AES256
      PublicAccessBlockConfiguration:
        BlockPublicAcls: true
        IgnorePublicAcls: true
        BlockPublicPolicy: true
        RestrictPublicBuckets: true
```

The review process is explicit. First, validate the template and run policy checks used by the organization. Second, deploy to a nonproduction stack with representative parameters. Third, inspect the change set for replacements, deletions, and permission changes. Fourth, approve the change through the normal change record. Fifth, execute the update and verify stack status and service health. Finally, record the deployed template version and any intentional drift or exception.

A CLI workflow can separate preview and execution. Keep the template artifact and change set name associated with the reviewed commit. The sample uses a named stack and a local template file:

```sh
aws cloudformation validate-template --template-body file://baseline.yaml
aws cloudformation create-change-set \
  --stack-name platform-audit \
  --change-set-name review-2026-12-13 \
  --template-body file://baseline.yaml \
  --change-set-type UPDATE
aws cloudformation describe-change-set \
  --stack-name platform-audit \
  --change-set-name review-2026-12-13
```

Before execution, confirm the intended account and Region, compare the proposed actions with the change request, and verify that the template version is the one tested. If the stack reports drift, determine whether the difference is approved, accidental, or caused by a resource property that CloudFormation does not fully track. Reconcile deliberately. Blindly overwriting a manual change can remove a needed emergency fix, while accepting every drift can erase the value of managed configuration.

For shared components, establish a release process. The owner tests a new module or nested-template version, documents inputs and outputs, and publishes a new version. Consumer teams update their reference through code review. A rollback is not simply “use the old version” if the previous update changed data or replaced a resource. Check the resource’s reversibility and preservation settings before making a rollback plan.

:::predict A change set proposes replacing the shared logging bucket while six accounts consume the component. What should the platform reviewer do before execution?
Treat the replacement as a data and continuity risk. Check the bucket retention and deletion policies, consumer references, and the proposed replacement details. Confirm that existing logs remain available and that the replacement has been tested with representative parameters. If the change cannot preserve required data or service continuity, revise the component or plan a staged migration, then create and review a new change set tied to the approved version.
:::

:::warning Common pitfalls
- **Treating a successful template validation as a successful deployment guarantee.** Validation checks template structure, while permissions, quotas, service constraints, and runtime conditions can still fail.
- **Making every baseline behavior optional.** Required controls should not be easy to disable through casual parameters.
- **Assuming a change set is a complete safety proof.** It previews actions but cannot predict every service-side failure.
- **Changing logical IDs during a refactor without checking lifecycle effects.** A rename can cause replacement or removal and recreation.
- **Using IaC as the only configuration control.** Node state, application settings, and drift detection may need Systems Manager, AppConfig, or AWS Config.
- **Promoting mutable artifacts.** A reviewed deployment should identify the exact template or package version used.
:::

:::exam-lens Exam focus
- Choose among CloudFormation, CDK, SAM, nested stacks, modules, and configuration services based on the work required.
- Explain how reusable components encode standards while allowing controlled inputs.
- Inspect change-set actions and identify replacement, deletion, and lifecycle risk.
- Distinguish provisioning from ongoing configuration enforcement and compliance evaluation.
- Preserve traceability between reviewed source, deployed artifact, and resulting stack state.
:::

## Summary

- IaC makes infrastructure changes reviewable and repeatable when artifacts and parameters are controlled.
- Modules, nested stacks, constructs, and catalog products provide different forms of reuse.
- A change set previews stack actions but does not guarantee deployment success.
- Resource identity and replacement behavior matter during updates and refactoring.
- Use the appropriate AWS service for infrastructure, node configuration, application settings, or compliance checks.
- Test and version shared components before distributing them to consuming teams.
